package cli

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// The remembered enrolment request (AD-8, R2-1) is the project and role a
// caller last named to enroll advance for one conversation. It lives in its
// own owner-only file, never in bearers.json, and holds no credential. Every
// read that selects a scope, every write and every removal holds the
// bearer-store lock, so a cancel's cleanup and an enrolment cannot interleave.
// A file that names neither is the marker a cancel leaves when it clears a
// request: enrolment has started for the conversation, and the role is asked for.
const enrollRequestRole = "enroll-request"

type enrollRequest struct {
	SchemaVersion int     `json:"schema_version"`
	Conversation  string  `json:"conversation_ref"`
	Project       *string `json:"project"`
	Role          *string `json:"role"`
	// Named is the role the caller last named, kept apart from the request:
	// a refused request for another role still records it (D107).
	Named *string `json:"named_role,omitempty"`
}

var enrollRequestShape = versioned(object(
	contract.RequiredMember("conversation_ref", conversationRef),
	contract.RequiredMember("project", nullable(slugShape)),
	contract.RequiredMember("role", nullable(slugShape)),
	contract.Member{Name: "named_role", Shape: nullable(slugShape)},
))

func decodeEnrollRequest(raw []byte) (enrollRequest, bool) {
	var r enrollRequest
	return r, decodeMachine(raw, enrollRequestShape, &r, unsafeLocation(enrollRequestRole)) == nil
}

func (l *Local) lockedEnrollRequest(fn func() error) error {
	return l.withBearersLocked(func(*bearerStore) (bool, error) { return false, fn() })
}

// selectEnrollRequest returns the remembered scope, or an empty one when
// there is none, and whether a request or a cancel's marker exists.
func (l *Local) selectEnrollRequest(conversation string) (scope JoinScope, started bool, err error) {
	err = l.lockedEnrollRequest(func() error {
		scope, started, err = l.loadEnrollRequest(conversation)
		return err
	})
	return scope, started, err
}

// saveEnrollRequest makes requested the remembered request and returns the
// scope the run continues with. If the file no longer holds what the run
// selected from, that selection is stale (a cancel cleared it, or another run
// replaced it): only the flags of this run are kept.
func (l *Local) saveEnrollRequest(conversation string, selected, requested, flags JoinScope) (JoinScope, error) {
	err := l.lockedEnrollRequest(func() error {
		current, started, err := l.loadEnrollRequest(conversation)
		if err != nil {
			return err
		}
		if current != selected {
			requested = flags
		}
		// A cancel's marker stays until a role is named.
		if requested == current || requested == (JoinScope{}) || started && current == (JoinScope{}) && requested.Role == "" {
			return nil
		}
		return l.writeEnrollRequest(conversation, requested)
	})
	return requested, err
}

// nameEnrollRole records role as the last one the caller named.
func (l *Local) nameEnrollRole(conversation, role string) error {
	return l.lockedEnrollRequest(func() error {
		scope, err := l.readEnrollRequest(conversation)
		if err != nil || l.namedEnrollRole(conversation) == role {
			return err
		}
		return l.putEnrollRequest(conversation, scope, role)
	})
}

// namedEnrollRole needs the bearer-store lock.
func (l *Local) namedEnrollRole(conversation string) string {
	path, _ := l.stateFile(enrollRequestRole, conversation, ".json", false)
	raw, _ := platform.ReadOwnerFile(path)
	if r, ok := decodeEnrollRequest(raw); ok && r.Conversation == conversation && r.Named != nil {
		return *r.Named
	}
	return ""
}

// NamedRoleConflict is the one guard of the last named role (D107): no join
// is sent or completed in another role unless the command run names that
// role. When pending is in another role than the last named one, it returns
// the command naming the last named role and the one naming the pending
// scope, with a refusal that carries both and no single command.
func (l *Local) NamedRoleConflict(conversation string, pending JoinScope) (commands []string, err error) {
	named := ""
	if lockErr := l.lockedEnrollRequest(func() error { named = l.namedEnrollRole(conversation); return nil }); lockErr != nil {
		return nil, lockErr
	}
	if named == "" || pending.Role == "" || named == pending.Role || !slugShape.Pattern.MatchString(pending.Role) {
		return nil, nil
	}
	commands = []string{enrollCommand(conversation, JoinScope{Role: named}), enrollCommand(conversation, pending)}
	return commands, contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"choices": []map[string]any{
		{"number": 1, "approver": "agent", "command": commands[0], "label": "Enrol as " + named + ", the role last named"},
		{"number": 2, "approver": "agent", "command": commands[1], "label": "Continue as " + pending.Role + ", the pending role"},
	}})
}

func (l *Local) clearEnrollRequest(conversation string) error {
	return l.lockedEnrollRequest(func() error { return l.removeEnrollRequest(conversation) })
}

// readEnrollRequest needs the bearer-store lock. A malformed file, or one
// written for another conversation, is refused.
func (l *Local) readEnrollRequest(conversation string) (JoinScope, error) {
	scope, _, err := l.loadEnrollRequest(conversation)
	return scope, err
}

func (l *Local) loadEnrollRequest(conversation string) (scope JoinScope, exists bool, err error) {
	path, err := l.stateFile(enrollRequestRole, conversation, ".json", false)
	if err != nil {
		return scope, false, err
	}
	raw, err := platform.ReadOwnerFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return scope, false, nil
	}
	r, ok := decodeEnrollRequest(raw)
	if err != nil || !ok || r.Conversation != conversation {
		return scope, false, unsafeLocation(enrollRequestRole)
	}
	if r.Project != nil {
		scope.Project = *r.Project
	}
	if r.Role != nil {
		scope.Role = *r.Role
	}
	return scope, true, nil
}

// writeEnrollRequest needs the bearer-store lock. It keeps the last named role.
func (l *Local) writeEnrollRequest(conversation string, scope JoinScope) error {
	return l.putEnrollRequest(conversation, scope, l.namedEnrollRole(conversation))
}

func (l *Local) putEnrollRequest(conversation string, scope JoinScope, named string) error {
	data, err := contract.Canonical(enrollRequest{1, conversation, optionalString(scope.Project), optionalString(scope.Role), optionalString(named)})
	if err != nil {
		return err
	}
	path, err := l.stateFile(enrollRequestRole, conversation, ".json", true)
	if err != nil {
		return err
	}
	return platform.WriteAtomic(path, data, 0600)
}

// removeEnrollRequest needs the bearer-store lock. It also removes a file
// that would be refused on read, but leaves a well-formed file written for
// another conversation: on a volume that ignores case, two conversation
// references can share one file name.
func (l *Local) removeEnrollRequest(conversation string) error {
	path, err := l.stateFile(enrollRequestRole, conversation, ".json", false)
	if path == "" {
		return err
	}
	if raw, err := platform.ReadOwnerFile(path); err == nil {
		if r, ok := decodeEnrollRequest(raw); ok && r.Conversation != conversation {
			return nil
		}
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return unsafeLocation(enrollRequestRole)
	}
	return nil
}

// scopeConflict reports whether a join in scope actual is a different project
// or role from the one requested. An unnamed project or role matches any.
func scopeConflict(requested JoinScope, actual *JoinScope) bool {
	return actual != nil && (requested.Project != "" && requested.Project != actual.Project || requested.Role != "" && requested.Role != actual.Role)
}

// enrollCommand is the one builder of enrol commands that carry a requested scope (R2-2).
func enrollCommand(conversation string, scope JoinScope) string {
	command := "agent-bus enroll advance --conversation " + conversation
	if scope.Project != "" {
		command += " --project " + scope.Project
	}
	if scope.Role != "" {
		command += " --role " + scope.Role
	}
	return command
}

// enrollConflict refuses a request for one scope while a join for another is
// pending (R2-3). It names both ways out and picks neither: no single command.
func enrollConflict(conversation string, pending JoinScope, intent string) *contract.Refusal {
	if !slugShape.Pattern.MatchString(pending.Project) || !slugShape.Pattern.MatchString(pending.Role) {
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	choices := []map[string]any{{"number": 1, "approver": "agent", "command": enrollCommand(conversation, pending),
		"label": "Continue the pending join of " + pending.Project + " as " + pending.Role}}
	if intentID.Pattern.MatchString(intent) {
		choices = append(choices, map[string]any{"number": 2, "approver": "agent", "command": "agent-bus session cancel --intent " + intent,
			"label": "Cancel the pending join of " + pending.Project + " as " + pending.Role})
	}
	return contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"choices": choices})
}

// enrollOffer refuses at an offer with its two answers and no single command.
// The answers are built here from the offered project and role, so an older
// server's answer that names neither cannot accept a later offer (R2-3).
func enrollOffer(conversation string, intent enrollIntent, reply Reply, conflict bool) *contract.Refusal {
	if intent.Scope == nil || !slugShape.Pattern.MatchString(intent.Scope.Project) || !slugShape.Pattern.MatchString(intent.Scope.Role) || !intentID.Pattern.MatchString(intent.ID) {
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	offered := intent.Scope.Project + " as " + intent.Scope.Role
	answer := "agent-bus session join --conversation " + conversation + " --project " + intent.Scope.Project + " --role " + intent.Scope.Role + " --from-intent " + intent.ID + " --choice "
	code := contract.CodeChoiceRequired
	if conflict {
		code = contract.CodeStateConflict
	} else if contract.Status(reply.Code) != "ok" {
		code = reply.Code
	}
	// Only the intent as received and the two answers: an ok reply's other members are not refusal data.
	var received struct{ Intent json.RawMessage }
	_ = json.Unmarshal(reply.Data, &received)
	return contract.Refuse(code).WithData(map[string]any{"intent": received.Intent, "choices": []map[string]any{
		{"number": 1, "approver": "agent", "command": answer + "accept_offer", "label": "Accept the offer of " + offered},
		{"number": 2, "approver": "agent", "command": answer + "decline_offer", "label": "Decline the offer of " + offered},
	}})
}

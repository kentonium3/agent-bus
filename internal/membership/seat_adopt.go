package membership

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// seatAdoptShape is the closed seat.adopt request (D122). The add form carries
// the whole seat configuration; the deferred form carries none of it.
var seatAdoptShape = func() *contract.Shape {
	configuration := []contract.Member{{Name: "project", Shape: slugShape}, {Name: "role", Shape: slugShape}, {Name: "machine", Shape: slugShape},
		{Name: "backend", Shape: strEnum("terminal")}, {Name: "provider", Shape: strEnum("claude_code", "codex")},
		{Name: "autostart", Shape: boolShape}, {Name: "workspace", Shape: seatPath},
		{Name: "operator_profile", Shape: nullable(object(contract.RequiredMember("config_home", seatNativePath), contract.RequiredMember("state_home", seatNativePath)))},
		{Name: "role_approval", Shape: boolShape}}
	shape := versioned(append([]contract.Member{seatMember, contract.RequiredMember("conversation_ref", seatConversationShape),
		contract.RequiredMember("session", sessionIDShape), contract.RequiredMember("agent", contract.PatternedString(`^a-[0-9a-z]{26}$`)),
		contract.RequiredMember("bearer_sha256", shaShape), contract.RequiredMember("provider_exited", boolShape),
		contract.RequiredMember("workspace_ref", workspaceReferenceShape)}, configuration...)...)
	shape.Check = func(o *contract.Object) *contract.Refusal {
		for _, member := range configuration {
			if o.Has(member.Name) != o.Has("backend") {
				return invalidSeatField("/"+member.Name, map[bool]string{true: "missing", false: "not_allowed"}[o.Has("backend")])
			}
		}
		if approval, given := o.Get("role_approval"); given && approval != true {
			return invalidSeatField("/role_approval", "format")
		}
		return nil
	}
	return shape
}()

type seatAdoption struct {
	Session    string  `json:"session"`
	Credential string  `json:"credential"`
	Reason     *string `json:"reason"`
	Candidate  string  `json:"candidate"`
}

// adoptSeat is seat.adopt (D122): it records that a terminal seat adopts a
// hand-started session, and moves the session's credential to the client's
// digest only on the exit proof. Every check runs before the first seat write,
// so a committing refusal commits the session's due transitions and nothing
// else. It never mints, returns or journals a secret: the reply names the
// candidate by a tag of the digest.
func (s *Service) adoptSeat(c *op.Call) (contract.Result, error) {
	var body struct {
		seatConfiguration
		Seat            string           `json:"seat"`
		Conversation    string           `json:"conversation_ref"`
		Session         string           `json:"session"`
		Agent           string           `json:"agent"`
		BearerSHA256    string           `json:"bearer_sha256"`
		ProviderExited  bool             `json:"provider_exited"`
		WorkspaceRef    string           `json:"workspace_ref"`
		Autostart       bool             `json:"autostart"`
		OperatorProfile *operatorProfile `json:"operator_profile"`
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	// The pipeline checked both credentials first; this is defence in depth.
	if c.Principal.Kind != op.Operator {
		return contract.Result{}, seatForbidden("operator")
	}
	if c.Subject == nil || c.Subject.Kind != op.Session || c.Subject.SessionID != body.Session || c.Subject.AgentID != body.Agent {
		return contract.Result{}, contract.Refuse(contract.CodeUnauthenticated)
	}
	r, err := s.seat(c.Tx, body.Seat)
	if err != nil {
		return contract.Result{}, err
	}
	// The seat is built in memory and written once, after the last check.
	add, next := body.Backend != "", r
	conflict := contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus seat status --seat " + body.Seat)
	switch {
	case !add && r.ID == "":
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	case !add:
		// The deferred form finishes a recorded adoption at the seat's start.
		conflict.WithCommand("agent-bus start --seat " + body.Seat)
	case r.ID == "":
		next = seatRecord{RecordMeta: storage.RecordMeta{ID: body.Seat}, seatConfiguration: body.seatConfiguration, State: "vacant"}
	case r.Project != body.Project || r.Role != body.Role || r.Machine != body.Machine || r.Provider != body.Provider ||
		r.Workspace != nil && *r.Workspace != *body.Workspace:
		return contract.Result{}, conflict
	}
	if add {
		next.Workspace, next.Autostart, next.OperatorProfile = body.Workspace, body.Autostart, body.OperatorProfile
	}
	session, found, err := s.loadSession(c.Tx, body.Session)
	if err != nil {
		return contract.Result{}, err
	}
	if !found || session.Agent != body.Agent || session.ConversationRef != body.Conversation {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound).WithCommand("agent-bus session status --project " + next.Project)
	}
	if _, err := s.advance(c.Tx, &session, c.Now); err != nil {
		return contract.Result{}, err
	}
	// A session that left or can no longer resume is not adopted: the seat starts new.
	if refusal, err := s.resumeDecision(c.Tx, session, c.Now); err != nil {
		return contract.Result{}, err
	} else if refusal != nil && refusal.Code == contract.CodeNotMember {
		return contract.Result{}, contract.Refuse(contract.CodeNotMember).WithData(map[string]any{"reason": "session_retired"}).
			WithCommand("agent-bus seat add --project " + next.Project + " --role " + next.Role + " --seat " + body.Seat).Committing()
	} else if refusal != nil {
		return contract.Result{}, refusal
	}
	role, exists, err := s.deps.Policies.Role(c.Tx, next.Project, next.Role)
	if err != nil {
		return contract.Result{}, err
	}
	// Another machine, provider or agent is refused with no next step.
	if !exists || session.Project != next.Project || session.Role != next.Role || next.Provider != "claude_code" {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if err := s.seatPrincipal(c.Tx, next, session.Agent, ""); err != nil {
		return contract.Result{}, err
	}
	// One seat per session and conversation. A seat that marks the session
	// records its conversation too, and so does an attended seat that took it.
	owner := s.conversationUnowned(c.Tx, next.ID, body.Conversation)
	if session.Seat != nil {
		owner = contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"seat": *session.Seat})
	}
	if refusal, owned := errors.AsType[*contract.Refusal](owner); owned {
		return contract.Result{}, refusal.WithCommand("agent-bus seat status --seat " + refusal.Data.(map[string]string)["seat"])
	} else if owner != nil {
		return contract.Result{}, owner
	}
	mark := next.PendingAdoption
	if next.State != "vacant" || next.Backend != "terminal" || next.Reservation != nil || next.BoundSession != nil ||
		next.ConversationRef != nil && *next.ConversationRef != body.Conversation || mark != nil && mark.Session != session.ID {
		return contract.Result{}, conflict
	}
	recorded, err := s.joinedWorkspace(c.Tx, session)
	if err != nil {
		return contract.Result{}, err
	}
	result := contract.Result{Code: contract.CodeOK}
	if recorded == "" {
		result.Warnings = []contract.Warning{{Code: contract.WarnWorkspaceUnverified}}
	} else if recorded != body.WorkspaceRef {
		return contract.Result{}, contract.Refuse(contract.CodeWorkspaceMismatch).WithData(map[string]string{"workspace_ref": recorded}).
			WithCommand("agent-bus seat add --project " + next.Project + " --role " + next.Role + " --seat " + body.Seat +
				" --conversation " + body.Conversation + " --workspace '<workspace>'")
	}
	tag := sha256.Sum256([]byte("agent-bus seat.adopt candidate\x00" + body.BearerSHA256))
	adoption := seatAdoption{Session: session.ID, Credential: "moved", Candidate: hex.EncodeToString(tag[:])}
	switch {
	case mark != nil && mark.Credential == "seat":
		// The credential moves once. A repeat for the same candidate answers
		// moved again and writes nothing; another candidate is refused.
		current := false
		if bearers, wired := s.deps.Credentials.(interface {
			SessionBearer(tx *storage.Tx, hash, agent, session string) (bool, error)
		}); wired {
			current, err = bearers.SessionBearer(c.Tx, body.BearerSHA256, session.Agent, session.ID)
		}
		if err != nil || !current {
			return contract.Result{}, cmp.Or(err, error(conflict))
		}
	case !add && mark == nil:
		return contract.Result{}, conflict
	case session.live() && body.ProviderExited:
		// The declaration never overrides a live lease. Nothing is written.
		return contract.Result{}, contract.Refuse(contract.CodeSessionLive)
	default:
		if mark == nil {
			mark = &pendingAdoption{Session: session.ID, Credential: "source", RecordedAt: contract.FormatTime(c.Now)}
		}
		switch {
		case session.live():
			adoption.Credential, adoption.Reason = "unchanged", new("session_live")
		case !body.ProviderExited:
			adoption.Credential, adoption.Reason = "unchanged", new("provider_exit_unconfirmed")
		default:
			// The exit proof holds: not live, no reservation, the mark null or
			// source. The subject's credential is revoked for the digest.
			if _, err := s.deps.Credentials.ReplaceSession(c.Tx, c.Subject.CredentialID, body.BearerSHA256); err != nil {
				return contract.Result{}, err
			}
			mark = &pendingAdoption{Session: session.ID, Credential: "seat", RecordedAt: mark.RecordedAt}
		}
		// The operator's request approves the workspace and the role with the
		// mark, from the authenticated credential and the server clock.
		if add && !role.NeedsApproval {
			next.RoleApproval = nil
		} else if add && next.RoleApproval == nil {
			next.RoleApproval = &seatApproval{By: c.Principal.CredentialID, At: contract.FormatTime(c.Now)}
		}
		next.ConversationRef, next.PendingAdoption = &body.Conversation, mark
		if !reflect.DeepEqual(r, next) {
			if err := s.saveSeat(c.Tx, next); err != nil {
				return contract.Result{}, err
			}
		}
	}
	result.Data = map[string]any{"seat": s.seatView(c, next), "adoption": adoption}
	return result, nil
}

// joinedWorkspace is the workspace reference the session's newest joined
// intent recorded, or "" when it recorded none.
func (s *Service) joinedWorkspace(tx *storage.Tx, session sessionRecord) (string, error) {
	intents, err := s.conversationIntents(tx, session.Agent, session.ConversationRef)
	var joined []intentRecord
	for _, intent := range intents {
		if intent.State == intentJoined && intent.Session != nil && *intent.Session == session.ID {
			joined = append(joined, intent)
		}
	}
	if newest := newestIntent(joined); newest.Workspace != nil {
		return newest.Workspace.Reference, err
	}
	return "", err
}

// adoptionPinned reports whether the seat carries an adoption mark whose
// session can still come back: it has not left, was not removed, and is not
// past its resume window. Such a mark pins the seat (D122).
func (s *Service) adoptionPinned(c *op.Call, r seatRecord) (bool, error) {
	if r.PendingAdoption == nil {
		return false, nil
	}
	session, found, err := s.loadSession(c.Tx, r.PendingAdoption.Session)
	if err != nil || !found {
		return false, err
	}
	if _, err := s.effective(c.Tx, &session, c.Now); err != nil || session.State != "retired" {
		return session.State != "left", err
	}
	return resumeWindowOpen(session, c.Now)
}

// replayAdoption serves a saved seat.adopt reply, which holds no secret by
// construction, only to the session it names.
func (s *Service) replayAdoption(c *op.Call, saved contract.Result) (contract.Result, error) {
	var data struct{ Adoption seatAdoption }
	if raw, _ := saved.Data.(json.RawMessage); len(raw) != 0 {
		if err := json.Unmarshal(raw, &data); err != nil {
			return contract.Result{}, err
		}
	}
	if c.Subject == nil || data.Adoption.Session != "" && c.Subject.SessionID != data.Adoption.Session {
		return contract.Result{}, contract.Refuse(contract.CodeUnauthenticated)
	}
	return saved, nil
}

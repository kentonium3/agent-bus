package cli

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func GenerateSecret() (string, error) {
	return core.GenerateSecret()
}

func (st *bearerStore) pending(ref string) *pendingEntry {
	i := slices.IndexFunc(st.Pending, func(p pendingEntry) bool { return p.Attempt == ref })
	if i < 0 {
		return nil
	}
	return &st.Pending[i]
}

func (st *bearerStore) dropPending(ref string) bool {
	size := len(st.Pending)
	st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool { return p.Attempt == ref })
	return len(st.Pending) != size
}

// AdoptJoinCandidate verifies the intent named by the server and retires the
// superseded candidate only if no unresolved attempt still needs that entry.
func (l *Local) AdoptJoinCandidate(conversation, intent, predecessor, superseded string) (bool, error) {
	if !intentID.Pattern.MatchString(intent) || intent == superseded {
		return false, nil
	}
	previous := optionalString(predecessor)
	found := false
	err := l.withBearersLocked(func(st *bearerStore) (bool, error) {
		found = slices.ContainsFunc(st.Pending, func(p pendingEntry) bool {
			return p.matchesJoin(&conversation, &intent, previous)
		})
		if !found {
			return false, nil
		}
		size := len(st.Pending)
		st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool {
			if !p.matchesJoin(&conversation, &superseded, previous) {
				return false
			}
			_, err := os.Lstat(l.attemptFile(p.Attempt))
			return errors.Is(err, os.ErrNotExist)
		})
		return size != len(st.Pending), nil
	})
	return found && err == nil, err
}

func (l *Local) sweepPending(st *bearerStore) bool {
	size := len(st.Pending)
	st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool {
		if p.Intent != nil {
			return false
		}
		_, err := os.Lstat(l.attemptFile(p.Attempt))
		return errors.Is(err, os.ErrNotExist) && syncAttemptDirectory(filepath.Dir(l.attemptFile(p.Attempt))) == nil
	})
	return size != len(st.Pending)
}

func (l *Local) mutateBearers(mutate func(*bearerStore) (bool, error)) error {
	return l.withBearersLocked(func(st *bearerStore) (bool, error) {
		swept := l.sweepPending(st)
		changed, err := mutate(st)
		return swept || changed, err
	})
}

func (l *Local) InstallOperator(tuple ProvisioningTuple, bearer string) (bool, error) {
	changed := false
	err := l.withBearersLocked(func(st *bearerStore) (bool, error) {
		if err := st.checkProvisioning(tuple); err != nil {
			return false, err
		}
		changed = l.sweepPending(st)
		if st.Operator == nil || st.Operator.Bearer != bearer {
			changed = true
			st.Origin, st.Hat, st.TrustRootSHA256 = tuple.Origin, tuple.Hat, tuple.TrustRootSHA256
			st.Operator = &operatorEntry{Bearer: bearer}
		}
		return changed, nil
	})
	return changed && err == nil, err
}

func registrationCredential(path string, expected *string) (string, string, error) {
	raw, err := platform.ReadOwnerFile(path)
	digest := sha256Hex(raw)
	bearer := strings.TrimSuffix(string(raw), "\n")
	if err != nil || expected != nil && digest != *expected || !retryKey.Pattern.MatchString(bearer) {
		return "", "", contract.Refuse(contract.CodeCredentialMissing)
	}
	return bearer, digest, nil
}

func (run *writeRun) prepareSecret(w writeCommand, cfg Config, body map[string]json.RawMessage) (bool, error) {
	a := &run.attempt
	p := pendingEntry{Attempt: a.Ref}
	switch a.Operation {
	case "identity.issue":
		p.Kind = "registration"
		path, err := filepath.Abs(w.Options["secret-out"])
		if err != nil || w.Options["secret-out"] == "" {
			return false, usage(run.cmd)
		}
		if err := checkProvisioningPath(path, "secret_out", false); err != nil {
			return false, err
		}
		a.Local.Output = &path
	case "identity.register":
		p.Kind = "base"
		path, err := filepath.Abs(w.Options["registration-secret-file"])
		if err != nil {
			return false, usage(run.cmd)
		}
		bearer, digest, err := registrationCredential(path, nil)
		if err != nil {
			return false, err
		}
		a.Local.Registration, a.Local.RegistrationDigest, run.bearer = &path, &digest, bearer
		body["machine"] = jsonValue(cfg.Machine)
	case "session.join":
		p.Kind, p.ConversationRef, p.ReplacesSession = "session", a.Scope.Conversation, optionalString(run.session.Session)
		project, role := fieldString(body, "project"), fieldString(body, "role")
		if !conversationRef.Pattern.MatchString(w.Request.Conversation) {
			return false, usage(run.cmd)
		}
		if slugShape.Pattern.MatchString(project) && slugShape.Pattern.MatchString(role) {
			p.Scope = &JoinScope{Project: project, Role: role}
		}
	case "identity.renew":
		// The attempt holds the conversation binding. Leaving it out of the
		// pending entry keeps this secret separate from join candidates.
		p.Kind = run.renewalKind()
	case "governance.acknowledge":
		if body["intent"] == nil {
			return false, nil
		}
		// Every acknowledgement of a join passes the guard of the last named
		// role (D107), whichever surface printed its command.
		for _, p := range run.store.Pending {
			if intent := fieldString(body, "intent"); p.Scope != nil && sameString(p.Intent, &intent) && sameString(p.ConversationRef, &w.Request.Conversation) {
				if _, err := run.client.local.NamedRoleConflict(w.Request.Conversation, *p.Scope); err != nil {
					return false, err
				}
			}
		}
		if nonce, ok := w.Options["channel-nonce"]; ok {
			if !retryKey.Pattern.MatchString(nonce) {
				return false, usage(run.cmd)
			}
			a.Local.Nonce = &nonce
		}
		return false, nil
	default:
		return false, nil
	}

	bearer, err := GenerateSecret()
	if err != nil {
		return false, err
	}
	p.Bearer = bearer
	l := run.client.local
	err = l.withBearersLockedThen(func(st *bearerStore) (bool, error) {
		l.sweepPending(st)
		tuple := run.store.tuple()
		if err := st.checkProvisioning(tuple); err != nil {
			return false, err
		}
		st.Origin, st.Hat, st.TrustRootSHA256 = tuple.Origin, tuple.Hat, tuple.TrustRootSHA256
		if a.Operation == "identity.register" {
			run.store.Base = st.Base
		}
		position := len(st.Pending)
		if a.Operation == "session.join" {
			attachIntent := w.Options["attach-intent"]
			if attachIntent != "" && !run.bound {
				return false, contract.Refuse(contract.CodeNotMember)
			}
			fromIntent := optionalString(fieldString(body, "from_intent"))
			for i, old := range st.Pending {
				matchesJoin := old.Kind == p.Kind && sameString(old.ConversationRef, p.ConversationRef) &&
					sameString(old.ReplacesSession, p.ReplacesSession) && sameScope(old.Scope, p.Scope)
				if fromIntent != nil {
					matchesJoin = old.matchesJoin(p.ConversationRef, fromIntent, p.ReplacesSession)
				}
				if matchesJoin && (attachIntent == "" || sameString(old.Intent, &attachIntent)) {
					p.Bearer, p.Intent = old.Bearer, old.Intent
					newScope := p.Scope != nil && !sameScope(old.Scope, p.Scope)
					if p.Scope == nil {
						p.Scope = old.Scope
					}
					// A scoped selection starts a new candidate. Keep the old
					// menu entry available until the selection has committed.
					if !newScope {
						position = i + 1
						// An unresolved attempt still needs its own reference.
						if _, err := os.Lstat(l.attemptFile(old.Attempt)); errors.Is(err, os.ErrNotExist) {
							st.Pending = slices.Delete(st.Pending, i, i+1)
							position = i
						}
					}
					break
				}
			}
			if attachIntent != "" && !sameString(p.Intent, &attachIntent) {
				return false, contract.Refuse(contract.CodeNotMember)
			}
		}
		st.Pending = slices.Insert(st.Pending, position, p)
		return true, nil
	}, func() error {
		// Keep sweeps out until the record exists. After a crash, the next
		// sweep can remove an unrecorded entry that has no server intent.
		published("pending_unrecorded")
		if a.Operation == "identity.register" && run.store.Base != nil {
			proof := sha256Hex(jsonValue(run.store.Base))
			if err := platform.WriteAtomic(l.predecessor(a.Ref), []byte(proof), 0600); err != nil {
				return unsafeLocation("attempts")
			}
		}
		if a.Operation == "identity.renew" {
			proof := run.renewalPredecessor(run.store)
			if err := platform.WriteAtomic(l.predecessor(a.Ref), []byte(proof), 0600); err != nil {
				return unsafeLocation("attempts")
			}
			run.renewalBearer = p.Bearer
		}
		body["bearer_sha256"] = jsonValue(sha256Hex([]byte(p.Bearer)))
		return run.recordIntent(body)
	})
	if err == nil {
		published("pending")
	}
	return err == nil, err
}

// Keep an acknowledgement's candidate under its own attempt until settlement.
func (run *writeRun) retainAcknowledgement() error {
	a := run.attempt
	var body map[string]json.RawMessage
	_ = json.Unmarshal(a.Intent.Body, &body)
	if run.bearer == "" {
		if err := run.selectAcknowledgementBearer(body["intent"] != nil); err != nil {
			return err
		}
	}
	if body["intent"] == nil {
		return nil
	}
	intent := fieldString(body, "intent")
	return run.client.local.withBearersLocked(func(st *bearerStore) (bool, error) {
		if st.pending(a.Ref) != nil {
			return false, nil
		}
		for _, p := range st.Pending {
			if p.Kind == "session" && a.Scope.Conversation != nil && sameString(p.ConversationRef, a.Scope.Conversation) &&
				p.Intent != nil && *p.Intent == intent && retryKey.Pattern.MatchString(p.Bearer) {
				old, found := st.sessionFor(*a.Scope.Conversation)
				if found && sameString(p.ReplacesSession, &old.Session) &&
					sameScope(p.Scope, &JoinScope{Project: old.Project, Role: old.Role}) {
					// Settlement removes this attempt's proof along with its journal.
					if err := platform.WriteAtomic(run.client.local.predecessor(a.Ref), []byte(old.Session), 0600); err != nil {
						return false, unsafeLocation("attempts")
					}
				}
				p.Attempt, p.Intent, p.ReplacesSession = a.Ref, nil, nil
				st.Pending = append(st.Pending, p)
				return true, nil
			}
		}
		return false, contract.Refuse(contract.CodeCredentialMissing)
	})
}

func sameScope(a, b *JoinScope) bool { return a == b || a != nil && b != nil && *a == *b }
func sameString(a, b *string) bool   { return a == b || a != nil && b != nil && *a == *b }

var intentID = contract.PatternedString(`^j-[0-9a-z]{26}$`)

type membershipView struct {
	Intent  core.IntentView
	Session *core.SessionView
}

func (run *writeRun) dropCancelledJoin(reply Reply) error {
	a := &run.attempt
	if (reply.Code != contract.CodeStateConflict && reply.Code != contract.CodeChoiceRequired) || a.Scope.Conversation == nil ||
		(a.Operation != "session.join" && (a.Operation != "governance.acknowledge" || a.Scope.Session != nil)) {
		return nil
	}
	var result membershipView
	if json.Unmarshal(reply.Data, &result) != nil || (result.Intent.State != "cancelled" && result.Intent.State != "expired") {
		return nil
	}
	dropped := false
	l := run.client.local
	err := l.mutateBearers(func(st *bearerStore) (bool, error) {
		p := st.pending(a.Ref)
		if p == nil {
			return false, nil
		}
		bearer := p.Bearer
		sameCandidate := func(old pendingEntry) bool {
			return old.Kind == "session" && old.Bearer == bearer && sameString(old.ConversationRef, a.Scope.Conversation)
		}
		dropped = slices.ContainsFunc(st.Pending, func(old pendingEntry) bool {
			return sameCandidate(old) && sameString(old.Intent, &result.Intent.ID)
		})
		if dropped {
			st.dropPending(a.Ref)
			st.Pending = slices.DeleteFunc(st.Pending, sameCandidate)
			if result.Intent.State == "cancelled" {
				// The server says the join was cancelled, so a cancel replayed later finds no entry.
				l.forgetCancelledRequest(*a.Scope.Conversation, result.Intent.Scope)
			}
		}
		return dropped, nil
	})
	if err == nil && dropped && run.stderr != nil {
		_, _ = io.WriteString(run.stderr, "agent-bus: the join ended (cancelled or expired). Run session join to start a new join.\n")
	}
	return err
}

// clearCancelledJoin applies a verified session cancel locally (R2-4). It
// drops the cancelled candidate's entries, which are the cancelled intent and
// the menu it answered. It removes that conversation's remembered request
// only when the request, read under the same lock, is for the cancelled
// intent's scope: a request for another role was made since and is kept.
// Another candidate's entries, and an acknowledgement kept under its own
// attempt (no intent), are left alone.
func (l *Local) clearCancelledJoin(reply Reply, intent string) error {
	var result membershipView
	if json.Unmarshal(reply.Data, &result) != nil || result.Intent.ID != intent || result.Intent.State != "cancelled" {
		return nil
	}
	return l.mutateBearers(func(st *bearerStore) (bool, error) {
		cancelled := slices.DeleteFunc(slices.Clone(st.Pending), func(p pendingEntry) bool {
			return p.Kind != "session" || p.ConversationRef == nil || !sameString(p.Intent, &intent)
		})
		for _, p := range cancelled {
			l.forgetCancelledRequest(*p.ConversationRef, result.Intent.Scope)
		}
		size := len(st.Pending)
		st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool {
			return p.Intent != nil && slices.ContainsFunc(cancelled, func(c pendingEntry) bool {
				return p.Kind == c.Kind && p.Bearer == c.Bearer && sameString(p.ConversationRef, c.ConversationRef)
			})
		})
		return size != len(st.Pending), nil
	})
}

// forgetCancelledRequest needs the bearer-store lock. When the cancelled
// join had a scope and the conversation's remembered request names no other
// project or role, a marker with no scope takes the request's place, also
// when there was none: later calls that name no role ask for one. A cancelled menu has no scope and
// clears nothing. A failure here does not undo the cancel.
func (l *Local) forgetCancelledRequest(conversation string, cancelled *JoinScope) {
	remembered, err := l.readEnrollRequest(conversation)
	if err != nil {
		_ = l.removeEnrollRequest(conversation)
	} else if cancelled != nil && !scopeConflict(remembered, cancelled) {
		_ = l.writeEnrollRequest(conversation, JoinScope{})
	}
}

// keptAcknowledgementOnly reports whether the conversation's pending entries
// are all acknowledgements kept for recovery. Such an entry keeps the scope of
// its join and no intent ID; it is not a join in flight.
func (l *Local) keptAcknowledgementOnly(conversation string) bool {
	st, err := l.loadBearers()
	kept := false
	for _, p := range st.Pending {
		if p.Kind == "session" && sameString(p.ConversationRef, &conversation) {
			a, err := l.readAttempt(p.Attempt)
			if p.Intent != nil || err != nil || a.Operation != "governance.acknowledge" {
				return false
			}
			kept = true
		}
	}
	return err == nil && kept
}

func (run *writeRun) promote(reply Reply) error {
	a, l := &run.attempt, run.client.local
	invalid := contract.Refuse(contract.CodeResponseInvalid)
	var body map[string]json.RawMessage
	_ = json.Unmarshal(a.Intent.Body, &body)
	hash := fieldString(body, "bearer_sha256")
	matches := func(bearer string) bool { return sha256Hex([]byte(bearer)) == hash }
	switch a.Operation {
	case "identity.renew":
		return run.promoteRenewal(matches)
	case "session.leave":
		if a.Scope.Conversation != nil {
			return l.clearEnrollRequest(*a.Scope.Conversation)
		}
	case "session.cancel":
		return l.clearCancelledJoin(reply, fieldString(body, "intent"))
	case "identity.issue":
		st, err := l.loadBearers()
		if err != nil {
			return err
		}
		p := st.pending(a.Ref)
		if a.Local.Output == nil {
			return invalid
		}
		path := *a.Local.Output
		if p == nil {
			bearer, _, err := registrationCredential(path, nil)
			if err != nil || !matches(bearer) {
				return invalid
			}
			return nil
		}
		if !matches(p.Bearer) {
			return invalid
		}
		if err := checkProvisioningPath(path, "secret_out", false); err != nil {
			return err
		}
		if err := platform.WriteAtomic(path, []byte(p.Bearer+"\n"), 0600); err != nil {
			return err
		}
		published("promoted")
		return l.mutateBearers(func(st *bearerStore) (bool, error) { return st.dropPending(a.Ref), nil })
	case "identity.register":
		var result struct {
			Agent, Base struct{ ID string }
		}
		_ = json.Unmarshal(reply.Data, &result)
		err := l.mutateBearers(func(st *bearerStore) (bool, error) {
			if st.Base != nil && st.Base.ID == result.Base.ID && matches(st.Base.Bearer) {
				return st.dropPending(a.Ref), nil
			}
			p := st.pending(a.Ref)
			proof, err := platform.ReadOwnerFile(l.predecessor(a.Ref))
			if p == nil || !matches(p.Bearer) ||
				st.Base != nil && (err != nil || string(proof) != sha256Hex(jsonValue(st.Base))) {
				return false, invalid
			}
			replacing := st.Base != nil
			st.Base = &baseEntry{result.Base.ID, result.Agent.ID, p.Bearer}
			if replacing {
				st.Pending = slices.DeleteFunc(st.Pending, func(entry pendingEntry) bool { return entry.Kind == "session" })
			}
			return st.dropPending(a.Ref), nil
		})
		if err == nil {
			published("promoted")
		}
		return err
	case "session.join", "governance.acknowledge":
		if a.Operation == "governance.acknowledge" {
			if body["intent"] == nil {
				return nil
			}
			proof, err := platform.ReadOwnerFile(l.predecessor(a.Ref))
			if !errors.Is(err, os.ErrNotExist) {
				var standing struct {
					Scope, State, Digest string
					AcknowledgedAt       string `json:"acknowledged_at"`
				}
				if err != nil || !sessionID.Pattern.Match(proof) || a.Scope.Conversation == nil ||
					json.Unmarshal(reply.Data, &standing) != nil || standing.Scope != "project" ||
					standing.State != "current" || standing.Digest != fieldString(body, "digest") ||
					!attemptTime.Pattern.MatchString(standing.AcknowledgedAt) {
					return invalid
				}
				if a.Local.Nonce != nil {
					if err := l.WriteNonce(*a.Scope.Conversation, *a.Local.Nonce); err != nil {
						return err
					}
					published("nonce")
				}
				return nil
			}
		}
		var result membershipView
		if json.Unmarshal(reply.Data, &result) != nil || a.Scope.Conversation == nil ||
			!intentID.Pattern.MatchString(result.Intent.ID) {
			return invalid
		}
		conversation := *a.Scope.Conversation
		s := result.Session
		scope := result.Intent.Scope
		if (s != nil) != (result.Intent.State == "joined") || s != nil &&
			(s.ConversationRef != conversation || !sessionID.Pattern.MatchString(s.ID) ||
				run.session.Session == "" && run.store.Base != nil && s.Agent != run.store.Base.Agent ||
				!slugShape.Pattern.MatchString(s.Project) || !slugShape.Pattern.MatchString(s.Role) ||
				scope != nil && (scope.Project != s.Project || scope.Role != s.Role)) {
			return invalid
		}
		if a.Operation == "governance.acknowledge" &&
			(result.Session == nil || result.Intent.ID != fieldString(body, "intent")) {
			return invalid
		}
		err := l.mutateBearers(func(st *bearerStore) (bool, error) {
			p := st.pending(a.Ref)
			current, found := st.sessionFor(conversation)
			if result.Session == nil {
				if p == nil && found && matches(current.Bearer) {
					return false, nil
				}
				if p == nil || !matches(p.Bearer) {
					return false, invalid
				}
				p.Intent, p.Scope = &result.Intent.ID, result.Intent.Scope
				return true, nil
			}
			ack := a.Operation == "governance.acknowledge"
			if p != nil && (p.Scope != nil && (p.Scope.Project != s.Project || p.Scope.Role != s.Role) ||
				p.ReplacesSession != nil && (*p.ReplacesSession != s.ID ||
					run.session.Project != s.Project || run.session.Role != s.Role)) {
				return false, invalid
			}
			if found && current.Session == s.ID && current.Project == s.Project && current.Role == s.Role &&
				(matches(current.Bearer) || ack && p != nil && current.Bearer == p.Bearer) {
				return !ack && p != nil && st.dropPending(p.Attempt), nil
			}
			if p == nil || !ack && !matches(p.Bearer) || found && current != run.session {
				return false, invalid
			}
			if ack && a.Local.Nonce != nil {
				if err := l.WriteNonce(conversation, *a.Local.Nonce); err != nil {
					return false, err
				}
				published("nonce")
			}
			next := sessionEntry{ConversationRef: conversation, Session: s.ID, Project: s.Project, Role: s.Role, Bearer: p.Bearer}
			if s.Seat != nil {
				next.Seat = *s.Seat
			}
			if !found {
				st.Sessions = append(st.Sessions, next)
			} else {
				st.replaceSessionIf(current, next)
			}
			if ack {
				bearer := p.Bearer
				st.Pending = slices.DeleteFunc(st.Pending, func(old pendingEntry) bool {
					return old.Bearer == bearer && sameString(old.ConversationRef, &conversation) &&
						sameString(old.Intent, &result.Intent.ID)
				})
				return true, nil
			}
			return st.dropPending(p.Attempt), nil
		})
		if err == nil {
			if result.Session != nil {
				published("session_entry")
				// A session exists, so the remembered request has done its work.
				// A failed removal does not undo the join: enrolment retries it.
				_ = l.clearEnrollRequest(conversation)
			}
			published("promoted")
		}
		return err
	}
	return nil
}

func fieldString(body map[string]json.RawMessage, key string) string {
	var value string
	_ = json.Unmarshal(body[key], &value)
	return value
}

func (l *Local) WriteNonce(conversation, nonce string) error {
	if !retryKey.Pattern.MatchString(nonce) {
		return contract.Refuse(contract.CodeRequestInvalid)
	}
	_, _, err := l.nonceCandidate(conversation, &nonce)
	return err
}

func (l *Local) TakeNonce(conversation string) (string, bool, error) {
	return l.nonceCandidate(conversation, nil)
}

func (l *Local) nonceCandidate(conversation string, value *string) (nonce string, found bool, err error) {
	path, err := l.stateFile("channel", conversation, ".nonce", value != nil)
	if err != nil {
		return "", false, err
	}
	if _, err := os.Stat(filepath.Dir(path)); value == nil && errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err := checkProvisioningPath(path+".lock", "channel", false); err != nil {
		return "", false, err
	}
	unlock, err := platform.Lock(path + ".lock")
	if err != nil {
		return "", false, unsafeLocation("channel")
	}
	defer func() { err = errors.Join(err, unlock()) }()
	if value != nil {
		return "", false, platform.WriteAtomic(path, []byte(*value+"\n"), 0600)
	}
	raw, err := platform.ReadOwnerFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	nonce = strings.TrimSuffix(string(raw), "\n")
	if err != nil || !retryKey.Pattern.MatchString(nonce) {
		return "", false, unsafeLocation("channel")
	}
	if err := os.Remove(path); err != nil {
		return "", false, err
	}
	return nonce, true, nil
}

package cli

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func GenerateSecret() (string, error) {
	var raw [32]byte
	_, err := rand.Read(raw[:])
	return base64.RawURLEncoding.EncodeToString(raw[:]), err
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

func (l *Local) sweepPending(st *bearerStore) bool {
	size := len(st.Pending)
	st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool {
		if p.Intent != nil {
			return false
		}
		_, err := os.Lstat(l.attemptFile(p.Attempt))
		return errors.Is(err, os.ErrNotExist)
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
	raw, err := readOwnerFile(path)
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
	case "governance.acknowledge":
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
		if p.Kind == "session" {
			for _, old := range st.Pending {
				if old.Kind == p.Kind && old.ConversationRef != nil && *old.ConversationRef == *p.ConversationRef &&
					sameScope(old.Scope, p.Scope) && sameString(old.ReplacesSession, p.ReplacesSession) {
					p.Bearer, p.Intent = old.Bearer, old.Intent
					// An unresolved attempt still needs its own reference.
					if _, err := os.Lstat(l.attemptFile(old.Attempt)); errors.Is(err, os.ErrNotExist) {
						st.dropPending(old.Attempt)
					}
					break
				}
			}
		}
		st.Pending = append(st.Pending, p)
		return true, nil
	}, func() error {
		// Keep sweeps out until the record exists. After a crash, the next
		// sweep can remove an unrecorded entry that has no server intent.
		published("pending_unrecorded")
		body["bearer_sha256"] = jsonValue(sha256Hex([]byte(p.Bearer)))
		return run.recordIntent(body)
	})
	if err == nil {
		published("pending")
	}
	return err == nil, err
}

func sameScope(a, b *JoinScope) bool { return a == b || a != nil && b != nil && *a == *b }
func sameString(a, b *string) bool   { return a == b || a != nil && b != nil && *a == *b }

var intentID = pattern(`^j-[0-9a-z]{26}$`)

type membershipView struct {
	Intent  core.IntentView
	Session *core.SessionView
}

func (run *writeRun) promote(reply Reply) error {
	a, l := &run.attempt, run.client.local
	invalid := contract.Refuse(contract.CodeResponseInvalid)
	var body map[string]json.RawMessage
	_ = json.Unmarshal(a.Intent.Body, &body)
	hash := fieldString(body, "bearer_sha256")
	matches := func(bearer string) bool { return sha256Hex([]byte(bearer)) == hash }
	switch a.Operation {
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
			if p == nil || !matches(p.Bearer) || !equalBase(st.Base, run.store.Base) {
				return false, invalid
			}
			st.Base = &baseEntry{result.Base.ID, result.Agent.ID, p.Bearer}
			return st.dropPending(a.Ref), nil
		})
		if err == nil {
			published("promoted")
		}
		return err
	case "session.join", "governance.acknowledge":
		var result membershipView
		if json.Unmarshal(reply.Data, &result) != nil || a.Scope.Conversation == nil || !intentID.Pattern.MatchString(result.Intent.ID) {
			return invalid
		}
		conversation := *a.Scope.Conversation
		if s := result.Session; s != nil && (s.ConversationRef != conversation || !sessionID.Pattern.MatchString(s.ID) ||
			a.Operation == "session.join" && result.Intent.State != "joined") {
			return invalid
		}
		if a.Operation == "governance.acknowledge" && (result.Session == nil || result.Intent.ID != fieldString(body, "intent")) {
			return invalid
		}
		if a.Operation == "governance.acknowledge" && a.Local.Nonce != nil {
			if err := l.WriteNonce(conversation, *a.Local.Nonce); err != nil {
				return err
			}
			published("nonce")
		}
		err := l.mutateBearers(func(st *bearerStore) (bool, error) {
			p := st.pending(a.Ref)
			if a.Operation == "governance.acknowledge" {
				i := slices.IndexFunc(st.Pending, func(p pendingEntry) bool {
					return sameString(p.ConversationRef, &conversation) && sameString(p.Intent, &result.Intent.ID)
				})
				if i >= 0 {
					p = &st.Pending[i]
				}
			}
			current, found := st.sessionFor(conversation)
			if result.Session == nil {
				if p == nil && found && matches(current.Bearer) {
					return false, nil
				}
				if p == nil || !matches(p.Bearer) {
					return false, invalid
				}
				p.Intent, p.Scope = &result.Intent.ID, result.Intent.Scope
				st.Pending = slices.DeleteFunc(st.Pending, func(old pendingEntry) bool {
					return old.Kind == "session" && sameString(old.ConversationRef, &conversation) &&
						old.Intent != nil && *old.Intent != result.Intent.ID
				})
				return true, nil
			}
			s := result.Session
			if found && current.Session == s.ID && (a.Operation == "governance.acknowledge" || matches(current.Bearer)) {
				return p != nil && st.dropPending(p.Attempt), nil
			}
			if p == nil || a.Operation == "session.join" && !matches(p.Bearer) ||
				found && current != run.session {
				return false, invalid
			}
			next := sessionEntry{conversation, s.ID, s.Project, s.Role, p.Bearer}
			if !found {
				st.Sessions = append(st.Sessions, next)
			} else {
				st.replaceSessionIf(current, next)
			}
			return st.dropPending(p.Attempt), nil
		})
		if err == nil {
			if result.Session != nil {
				published("session_entry")
			}
			published("promoted")
		}
		return err
	}
	return nil
}

func equalBase(a, b *baseEntry) bool { return a == b || a != nil && b != nil && *a == *b }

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
	raw, err := readOwnerFile(path)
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

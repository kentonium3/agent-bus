package cli

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/launcher"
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
			return p.matchesJoin(&conversation, &superseded, previous) && l.attemptGone(p.Attempt)
		})
		return size != len(st.Pending), nil
	})
	return found && err == nil, err
}

// attemptGone reports whether ref's record can't come back: it is absent or
// marked discarded, and the attempts folder is flushed. A record that can't
// be read isn't gone. Accepted limit: on Windows, if the state folder is on a
// network share that drops out for the record read and is back for the folder
// check, a record that still exists can count as gone.
func (l *Local) attemptGone(ref string) bool {
	a, err := l.readAttempt(ref)
	// The folder must exist: on Windows the flush of a missing one succeeds.
	_, statErr := os.Stat(filepath.Dir(l.attemptFile(ref)))
	return (errors.Is(err, os.ErrNotExist) || err == nil && a.State == "discarded") && statErr == nil &&
		syncAttemptDirectory(filepath.Dir(l.attemptFile(ref))) == nil
}

func (l *Local) sweepPending(st *bearerStore) bool {
	size := len(st.Pending)
	st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool {
		return p.Intent == nil && l.attemptGone(p.Attempt)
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

// resolveExisting resolves the links in the deepest existing part of path and
// keeps the missing rest.
func resolveExisting(path string) (string, error) {
	rest := ""
	for {
		real, err := filepath.EvalSymlinks(path)
		if err == nil {
			return filepath.Join(real, rest), nil
		}
		if !errors.Is(err, os.ErrNotExist) || path == filepath.Dir(path) {
			return "", err
		}
		path, rest = filepath.Dir(path), filepath.Join(filepath.Base(path), rest)
	}
}

var userHomeDir = os.UserHomeDir // replaced in tests

// accountHomeDir is the account's own home, which HOME doesn't change; replaced in tests.
var accountHomeDir = func() (string, error) {
	account, err := user.Current()
	if err != nil || !filepath.IsAbs(account.HomeDir) {
		return "", errors.Join(err, os.ErrNotExist)
	}
	return account.HomeDir, nil
}

// checkSecretOutput refuses a --secret-out file inside the client's config or
// state folder, or the default profile's two folders or the private terminal
// folder, which holds seat profiles, under the client's home, the reported
// home or the account's own home (D132), then applies
// the owner-only check. Not covered: another non-default profile, and a
// separate launch account's terminal folder. It compares folders by
// identity, and by path for a part that doesn't exist yet, along two chains
// of parents: the path as given, and the path with links resolved. A folder
// above the output that can't be inspected causes a refusal. Not detected: a
// Windows junction or a Linux bind mount that points to a subfolder of a
// client folder. When a client folder doesn't exist yet, the first check also
// misses an output folder that is a dangling link to it, or that names it in
// another letter case. The check before the write still refuses, and the
// client keeps the secret.
func (l *Local) checkSecretOutput(path string, recovery bool) error {
	bad := unsafeLocation("output_file")
	path, err := filepath.Abs(path)
	resolved, resolveErr := resolveExisting(path)
	home, homeErr := userHomeDir()
	account, accountErr := accountHomeDir()
	clientHome, clientErr := platform.ClientHome()
	// Either the reported home (none on Windows with no USERPROFILE) or the
	// account's (no entry in some containers) may be skipped, never both.
	if err != nil || resolveErr != nil || clientErr != nil || homeErr != nil && accountErr != nil {
		return bad
	}
	homes, clients := []string{clientHome}, []string{l.configDir, l.stateDir}
	if homeErr == nil {
		homes = append(homes, home)
	}
	if accountErr == nil {
		homes = append(homes, account)
	}
	for _, h := range homes {
		clients = append(clients, filepath.Join(h, ".config", "agent-bus"), filepath.Join(h, ".local", "state", "agent-bus"), launcher.PrivateTerminalDir(h))
	}
	for _, client := range clients {
		client, err := filepath.Abs(client)
		real, resolveErr := resolveExisting(client)
		folder, statErr := os.Stat(client)
		if err != nil || resolveErr != nil || statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
			return bad
		}
		for _, dir := range []string{path, resolved} { // The output itself counts: it may name a client folder.
			for parent := ""; dir != parent; dir, parent = filepath.Dir(dir), dir {
				info, err := os.Stat(dir)
				if err != nil && !errors.Is(err, os.ErrNotExist) {
					return bad
				}
				if dir == real || err == nil && folder != nil && os.SameFile(folder, info) {
					return clientDirectory(path, recovery)
				}
			}
		}
	}
	return checkProvisioningPath(path, "output_file", false)
}

func clientDirectory(path string, recovery bool) *contract.Refusal {
	labels := []string{"Use a file outside the client's config and state folders and its seat profiles, such as one in your home folder."}
	if recovery {
		labels = []string{"Repair the folder link, then run this attempt again.",
			"Discard this attempt, then issue a new secret to a file outside the client's config and state folders and its seat profiles."}
	}
	choices := make([]map[string]any, len(labels))
	for i, label := range labels {
		choices[i] = map[string]any{"number": i + 1, "label": label, "command": nil, "approver": "operator"}
	}
	data := map[string]any{"role": "output_file", "reason": "client_directory", "choices": choices}
	if utf8.RuneCountInString(path) <= 4096 {
		data["path"] = path
	}
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(data)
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
	case "identity.issue", "signal.issue":
		// A producer's secret waits as a registration secret does: it is
		// promoted to the --secret-out file and never to the store.
		p.Kind = "registration"
		path, err := filepath.Abs(w.Options["secret-out"])
		if err != nil || w.Options["secret-out"] == "" {
			return false, usage(run.cmd)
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
		// scope (D107), whichever surface printed its command.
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
			// join-entry is enrolment's check that the join the bus named is ours
			// (D117): the request names that join, and takes the credential of the
			// entry with this attempt reference. That entry stays until the reply.
			// The new one goes last, so that the next run starts from it, and
			// learns its intent from the reply.
			source := w.Options["join-entry"]
			installed, _ := st.sessionFor(w.Request.Conversation)
			for i, old := range st.Pending {
				// The bus refuses the hash of a credential that is already the
				// conversation's session credential, so a candidate with it is skipped.
				if old.Bearer == installed.Bearer {
					continue
				}
				matchesJoin := old.Kind == p.Kind && sameString(old.ConversationRef, p.ConversationRef) &&
					sameString(old.ReplacesSession, p.ReplacesSession) && sameScope(old.Scope, p.Scope)
				if fromIntent != nil {
					matchesJoin = old.matchesJoin(p.ConversationRef, fromIntent, p.ReplacesSession)
				}
				if source != "" {
					matchesJoin = old.Attempt == source && old.matchesJoin(p.ConversationRef, old.Intent, p.ReplacesSession)
				}
				if matchesJoin && (attachIntent == "" || sameString(old.Intent, &attachIntent)) {
					p.Bearer, p.Intent = old.Bearer, old.Intent
					newScope := p.Scope != nil && !sameScope(old.Scope, p.Scope)
					if p.Scope == nil {
						p.Scope = old.Scope
					}
					// A scoped selection starts a new candidate. Keep the old
					// menu entry available until the selection has committed.
					if source != "" {
						p.Intent = nil
					} else if !newScope {
						position = i + 1
						// An unresolved attempt still needs its own reference.
						if l.attemptGone(old.Attempt) {
							st.Pending = slices.Delete(st.Pending, i, i+1)
							position = i
						}
					}
					break
				}
			}
			if source != "" && p.Bearer == bearer {
				// The entry went after enrolment chose it. A new credential is never sent for the check.
				return false, errAttemptGone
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
			if err := l.savePredecessor(a.Ref, sha256Hex(jsonValue(run.store.Base))); err != nil {
				return err
			}
		}
		if a.Operation == "identity.renew" {
			if err := l.savePredecessor(a.Ref, run.renewalPredecessor(run.store)); err != nil {
				return err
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

// savePredecessor durably saves the proof that a recovery of ref checks.
func (l *Local) savePredecessor(ref, value string) error {
	if err := platform.WriteAtomicStrict(l.predecessor(ref), []byte(value), 0600); err != nil {
		return unsafeLocation("attempts")
	}
	return nil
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
	// A replay passes the guard of the last named scope too (D107): it can
	// have been named after the acknowledgement was saved.
	for _, p := range run.store.Pending {
		if p.Scope != nil && a.Scope.Conversation != nil && sameString(p.ConversationRef, a.Scope.Conversation) && (p.Attempt == a.Ref || sameString(p.Intent, &intent)) {
			if _, err := run.client.local.NamedRoleConflict(*a.Scope.Conversation, *p.Scope); err != nil {
				return err
			}
		}
	}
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
					if err := run.client.local.savePredecessor(a.Ref, old.Session); err != nil {
						return false, err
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

// dropCancelledJoin cleans up after a reply that says which joins are over
// (D117): first the unfinished acknowledgements of those joins, each with its
// copy, then the conversation's other pending entries in one store change. It
// reports whether the caller's own record went, as an unfinished
// acknowledgement of a join that is over. settle takes the store lock itself,
// so no record is removed inside the store change.
func (run *writeRun) dropCancelledJoin(reply Reply, over core.IntentView, open string) (settled bool, err error) {
	a, l := &run.attempt, run.client.local
	if over.ID == "" && open == "" || a.Operation == "session.cancel" && over.ID != ackIntent(*a) {
		return false, nil
	}
	st, err := l.loadBearers()
	if err != nil {
		return false, err
	}
	// The join's credential is the one in the caller's own entry. session.cancel
	// has neither an entry nor a conversation, so both come from the entry or
	// the record that named the intent before the request was sent.
	conversation, own := a.Scope.Conversation, st.pending(a.Ref)
	if a.Operation == "session.cancel" {
		if own = l.joinEntry(&run.store, over.ID); own != nil {
			conversation = own.ConversationRef
		}
	}
	if conversation == nil {
		return false, nil
	}
	gone := func(intent string) bool { return over.ID != "" && intent == over.ID || open != "" && intent != open }
	run.client.dropAcknowledgements(&run.store, *conversation, a.Ref, gone)
	if a.Operation == "governance.acknowledge" && a.Scope.Session == nil && gone(ackIntent(*a)) {
		if _, firstJoin := run.client.acknowledgementOwner(*a); firstJoin {
			if err := l.settle(a.Ref, true); err != nil {
				return false, err
			}
			settled = true
		}
	}
	if own == nil || over.State != "cancelled" && over.State != "expired" {
		return settled, nil
	}
	bearer, dropped := own.Bearer, false
	// The bus refuses the credential that a join sent by naming a cancelled
	// join without choices. With choices it names only the newest join, which
	// says nothing about that credential. A session's credential never gets
	// this refusal, so an unfinished acknowledgement whose copy holds the dead
	// credential recovers nothing, and goes too: the record first (D117).
	var data map[string]json.RawMessage
	_ = json.Unmarshal(reply.Data, &data)
	dead := over.State == "cancelled" && a.Operation == "session.join" && data["choices"] == nil
	if dead {
		held := bearerStore{Pending: slices.DeleteFunc(slices.Clone(run.store.Pending), func(p pendingEntry) bool { return p.Bearer != bearer })}
		run.client.dropAcknowledgements(&held, *conversation, a.Ref, func(string) bool { return true })
	}
	err = l.mutateBearers(func(st *bearerStore) (bool, error) {
		sameCandidate := func(old pendingEntry) bool {
			return old.Kind == "session" && old.Bearer == bearer && sameString(old.ConversationRef, conversation)
		}
		if over.State == "expired" {
			if a.Operation == "session.join" {
				st.dropPending(a.Ref)
			}
			// Cancelled ends the credential; expired ends only the intents. The
			// bus names an expired intent only when it is the conversation's
			// newest, so an intent stored before this request was sent is over.
			// An intent stored later belongs to another command and stays.
			for i, old := range st.Pending {
				before := run.store.pending(old.Attempt)
				if sameCandidate(old) && old.Intent != nil && before != nil && sameString(before.Intent, old.Intent) {
					st.Pending[i].Intent = nil
				}
			}
			l.sweepPending(st)
			dropped = true
			return true, nil
		}
		dropped = a.Operation == "session.cancel" || dead ||
			slices.ContainsFunc(st.Pending, func(old pendingEntry) bool {
				return sameCandidate(old) && sameString(old.Intent, &over.ID)
			})
		if dropped {
			// A copy stays for as long as its record does. Another command's entry
			// goes only as it was before the request was sent (D117) and, unless a
			// refused join showed the credential dead, if it names the cancelled join.
			st.Pending = slices.DeleteFunc(st.Pending, func(old pendingEntry) bool {
				before := run.store.pending(old.Attempt)
				return sameCandidate(old) && !l.copyKept(old) && (old.Attempt == a.Ref || before != nil && sameString(before.Intent, old.Intent) &&
					(a.Operation == "session.join" || sameString(old.Intent, &over.ID)))
			})
			// Later calls that name no role ask for one (D107).
			l.forgetCancelledRequest(*conversation, over.Scope)
		}
		return dropped, nil
	})
	if err == nil && dropped && run.stderr != nil && a.Operation != "session.cancel" {
		_, _ = io.WriteString(run.stderr, "agent-bus: the join ended (cancelled or expired). Run agent-bus session join --conversation "+*conversation+" to start a new join.\n")
	}
	return settled, err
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

// unansweredJoin returns the scope of the newest first join in the requested
// scope that has no reply yet, or nil: the bus may have opened it (D117).
func (l *Local) unansweredJoin(conversation string, requested JoinScope) (scope *JoinScope) {
	st, _ := l.loadBearers()
	newest := ""
	for _, p := range st.Pending {
		if p.Intent == nil && p.Scope != nil && !scopeConflict(requested, p.Scope) && p.matchesJoin(&conversation, nil, nil) {
			if a, err := l.readAttempt(p.Attempt); err == nil && a.Operation == "session.join" && a.Created >= newest {
				scope, newest = p.Scope, a.Created
			}
		}
	}
	return scope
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

func (run *writeRun) promote(reply Reply, open string) error {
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
	case "identity.issue", "signal.issue":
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
		if err := l.checkSecretOutput(path, true); err != nil {
			return err
		}
		if err := platform.WriteAtomicStrict(path, []byte(p.Bearer+"\n"), 0600); err != nil {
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
				// Only join candidates go. A renewal's entry names no conversation.
				st.Pending = slices.DeleteFunc(st.Pending, func(entry pendingEntry) bool {
					return entry.Kind == "session" && entry.ConversationRef != nil
				})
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
				if open != "" {
					// The bus says now that this join is open, so every other first
					// join of the conversation is over (D117). An entry of one goes if
					// it named that join before the request was sent and no record
					// needs it. An entry that replaces a session is a mark of an
					// earlier session and stays (D111). A saved reply or a refusal
					// never gets here.
					st.Pending = slices.DeleteFunc(st.Pending, func(old pendingEntry) bool {
						before := run.store.pending(old.Attempt)
						return old.matchesJoin(&conversation, old.Intent, nil) && old.Intent != nil &&
							*old.Intent != open && before != nil && sameString(before.Intent, old.Intent) && l.attemptGone(old.Attempt)
					})
				}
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

// withChannelLock runs fn with the conversation's file prefix. A bounded
// caller gets no result if the lock is still busy at its deadline.
func (l *Local) withChannelLock(conversation string, writing bool, deadline *time.Time, fn func(string) error) (err error) {
	path, err := l.stateFile("channel", conversation, ".nonce.lock", writing)
	if err != nil {
		return err
	}
	if !writing {
		if _, err := os.Stat(filepath.Dir(path)); errors.Is(err, os.ErrNotExist) {
			return nil
		}
	}
	base := strings.TrimSuffix(path, ".nonce.lock")
	if writing {
		// Check the existing candidate before waiting. A single open tolerates
		// a listener removing it concurrently and validates the opened object.
		f, err := platform.OpenOwnerOnly(base + ".nonce")
		if err == nil {
			if err := f.Close(); err != nil {
				return err
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return unsafeLocation("channel")
		}
	}
	var unlock func() error
	if deadline == nil {
		unlock, err = platform.Lock(path)
	} else {
		unlock, err = platform.LockWithin(path, false, max(0, time.Until(*deadline)))
		if errors.Is(err, platform.ErrLockTimeout) {
			return nil
		}
	}
	if err != nil {
		return unsafeLocation("channel")
	}
	defer func() { err = errors.Join(err, unlock()) }()
	return fn(base)
}

func removeChannelFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return unsafeLocation("channel")
	}
	return nil
}

func (l *Local) WriteNonce(conversation, nonce string) error {
	_, err := l.writeAnswer(conversation, nonce, nil)
	return err
}

func (l *Local) SubmitNonce(conversation, nonce string, deadline time.Time) (string, error) {
	return l.writeAnswer(conversation, nonce, &deadline)
}

func (l *Local) writeAnswer(conversation, nonce string, deadline *time.Time) (string, error) {
	if !retryKey.Pattern.MatchString(nonce) {
		return "", contract.Refuse(contract.CodeRequestInvalid)
	}
	var submitted string
	err := l.withChannelLock(conversation, true, deadline, func(base string) error {
		if err := removeChannelFile(base + ".submission"); err != nil {
			return err
		}
		published("submission_removed")
		if err := platform.WriteAtomic(base+".nonce", []byte(nonce+"\n"), 0600); err != nil {
			return err
		}
		published("candidate_written")
		if deadline == nil {
			return nil
		}
		id, err := GenerateSecret()
		if err != nil {
			return err
		}
		if err := platform.WriteAtomic(base+".submission", []byte(id+"\n"), 0600); err != nil {
			return unsafeLocation("channel")
		}
		published("submission_written")
		submitted = id
		return nil
	})
	if err == nil && deadline != nil && submitted == "" {
		// The lock stayed busy, so nothing was written.
		return "", contract.Refuse(contract.CodeBusy)
	}
	return submitted, err
}

func validSubmission(id string) bool { return len(id) == 43 && retryKey.Pattern.MatchString(id) }

func submissionID(base string) string {
	raw, err := platform.ReadOwnerFile(base + ".submission")
	id, ok := strings.CutSuffix(string(raw), "\n")
	if err != nil || !ok || !validSubmission(id) {
		return ""
	}
	return id
}

func (l *Local) CompareNonce(conversation string, compare func(string) string) error {
	return l.withChannelLock(conversation, false, nil, func(base string) error {
		raw, err := platform.ReadOwnerFile(base + ".nonce")
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		nonce := strings.TrimSuffix(string(raw), "\n")
		if err != nil || !retryKey.Pattern.MatchString(nonce) {
			return unsafeLocation("channel")
		}
		id := submissionID(base)
		if err := os.Remove(base + ".nonce"); err != nil {
			return err
		}
		removeErr := removeChannelFile(base + ".submission")
		outcome := compare(nonce)
		if id == "" {
			return removeErr
		}
		return errors.Join(removeErr, platform.WriteAtomic(base+"."+id+".receipt", []byte(outcome+"\n"), 0600))
	})
}

// AnswerReceipt consumes this submission's receipt. On the last poll it
// also withdraws a still-pending id, leaving the candidate for a late listener.
func (l *Local) AnswerReceipt(conversation, id string, deadline time.Time, withdraw bool) (string, error) {
	if !validSubmission(id) {
		return "", unsafeLocation("channel")
	}
	var outcome string
	err := l.withChannelLock(conversation, false, &deadline, func(base string) error {
		path := base + "." + id + ".receipt"
		raw, err := platform.ReadOwnerFile(path)
		if err == nil {
			if err := removeChannelFile(path); err != nil {
				return err
			}
			switch string(raw) {
			case "accepted\n", "stale\n", "already_confirmed\n":
				outcome = strings.TrimSuffix(string(raw), "\n")
				return nil
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return unsafeLocation("channel")
		}
		if withdraw && submissionID(base) == id {
			return removeChannelFile(base + ".submission")
		}
		return nil
	})
	return outcome, err
}

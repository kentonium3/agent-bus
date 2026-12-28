package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type bearerStore struct {
	SchemaVersion   int            `json:"schema_version"`
	Origin          string         `json:"origin"`
	Hat             string         `json:"hat"`
	TrustRootSHA256 string         `json:"trust_root_sha256"`
	Operator        *operatorEntry `json:"operator"`
	Base            *baseEntry     `json:"base"`
	Sessions        []sessionEntry `json:"sessions"`
	Pending         []pendingEntry `json:"pending"`
}
type operatorEntry struct {
	ID     *string `json:"id"`
	Bearer string  `json:"bearer"`
}
type baseEntry struct {
	ID     string `json:"id"`
	Agent  string `json:"agent"`
	Bearer string `json:"bearer"`
}
type sessionEntry struct {
	ConversationRef string `json:"conversation_ref"`
	Session         string `json:"session"`
	Project         string `json:"project"`
	Role            string `json:"role"`
	Bearer          string `json:"bearer"`
	Seat            string `json:"seat,omitempty"`
}
type pendingEntry struct {
	Attempt         string     `json:"attempt"`
	Kind            string     `json:"kind"`
	Intent          *string    `json:"intent"`
	ConversationRef *string    `json:"conversation_ref"`
	Scope           *JoinScope `json:"scope"`
	Bearer          string     `json:"bearer"`
	ReplacesSession *string    `json:"replaces_session"`
}

var (
	bearerID         = contract.PatternedString(`^c-[0-9a-z]{26}$`)
	sessionID        = contract.PatternedString(`^s-[0-9a-z]{26}$`)
	conversationRef  = contract.PatternedString(`^[A-Za-z0-9._:-]{1,128}$`)
	bearerStoreShape = versioned(object(
		contract.RequiredMember("origin", originShape), contract.RequiredMember("hat", slugShape),
		contract.RequiredMember("trust_root_sha256", contract.PatternedString(`^[0-9a-f]{64}$`)),
		contract.RequiredMember("operator", nullable(object(contract.RequiredMember("id", nullable(bearerID)), contract.RequiredMember("bearer", str)))),
		contract.RequiredMember("base", nullable(object(
			contract.RequiredMember("id", bearerID),
			contract.RequiredMember("agent", contract.PatternedString(`^a-[0-9a-z]{26}$`)),
			contract.RequiredMember("bearer", str),
		))),
		contract.RequiredMember("sessions", array(object(
			contract.RequiredMember("conversation_ref", conversationRef),
			contract.RequiredMember("session", sessionID),
			contract.RequiredMember("project", slugShape),
			contract.RequiredMember("role", slugShape),
			contract.RequiredMember("bearer", str),
			optional("seat", slugShape),
		))),
		contract.RequiredMember("pending", array(object(contract.RequiredMember("attempt", contract.PatternedString(`^[a-z0-9]{6,16}$`)),
			contract.RequiredMember("kind", &contract.Shape{Kind: contract.String, Enum: []string{"registration", "base", "session"}}),
			contract.RequiredMember("intent", nullable(contract.PatternedString(`^j-[0-9a-z]{26}$`))), contract.RequiredMember("conversation_ref", nullable(conversationRef)),
			contract.RequiredMember("scope", nullable(object(contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape)))),
			contract.RequiredMember("bearer", str), contract.RequiredMember("replaces_session", nullable(sessionID))))),
	))
)

func (l *Local) bearerFile() string { return filepath.Join(l.configDir, "bearers.json") }

func (l *Local) loadBearers() (bearerStore, error) {
	var st bearerStore
	if err := checkProvisioningPath(l.configDir, "config", true); err != nil {
		return st, err
	}
	data, err := platform.ReadOwnerFile(l.bearerFile())
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, unsafeLocation("bearer_store")
	}
	err = decodeMachine(data, bearerStoreShape, &st, unsafeLocation("bearer_store"))
	return st, err
}

// withBearersLocked holds an exclusive lock from before the read through durable
// publication. The stable sibling lock file is created owner-only by platform.Lock
// via platform.CreateOwnerOnly (0600 on POSIX, owner-only DACL on Windows) and
// checked like the bearer store. The callback must not do network I/O.
func (l *Local) withBearersLocked(fn func(st *bearerStore) (changed bool, err error)) error {
	return l.withBearersLockedThen(fn, nil)
}

// saveBearerStore is a seam: a test can make the store save fail.
var saveBearerStore = platform.WriteAtomicStrict

// afterPublish runs after a successful store write, before releasing the lock.
func (l *Local) withBearersLockedThen(fn func(*bearerStore) (bool, error), afterPublish func() error) (err error) {
	if err := l.ensureLeafDirectory(l.configDir, "config", "config"); err != nil {
		return err
	}
	path := l.bearerFile() + ".lock"
	if err := checkProvisioningPath(path, "bearer_store", false); err != nil {
		return err
	}
	unlock, err := platform.Lock(path)
	if err != nil {
		return writeRefusal(l, "bearer_store", err)
	}
	defer func() { err = errors.Join(err, unlock()) }()
	st, err := l.loadBearers()
	if err != nil {
		return err
	}
	changed, err := fn(&st)
	if err != nil {
		return err
	}
	if !changed {
		// The caller accepts what the store already holds, so confirm its last save.
		if syncAttemptDirectory(l.configDir) != nil {
			return unsafeLocation("bearer_store")
		}
		return nil
	}
	st.SchemaVersion = 1
	if st.Sessions == nil {
		st.Sessions = []sessionEntry{}
	}
	if st.Pending == nil {
		st.Pending = []pendingEntry{}
	}
	data, err := contract.Canonical(st)
	if err != nil {
		return err
	}
	if _, refusal := contract.Decode(data, bearerStoreShape); refusal != nil {
		return unsafeLocation("bearer_store")
	}
	if err := saveBearerStore(l.bearerFile(), data, 0600); err != nil {
		if l.writeDenied(err, "open", "write", "rename") {
			return notWritable("bearer_store")
		}
		return err
	}
	if afterPublish != nil {
		return afterPublish()
	}
	return nil
}

func (st *bearerStore) sessionFor(conversation string) (sessionEntry, bool) {
	for _, entry := range st.Sessions {
		if entry.ConversationRef == conversation {
			return entry, true
		}
	}
	return sessionEntry{}, false
}
func (st *bearerStore) replaceSessionIf(old, next sessionEntry) bool {
	if i := slices.Index(st.Sessions, old); i >= 0 {
		st.Sessions[i] = next
		return true
	}
	return false
}

func (st *bearerStore) removeSessionIf(old sessionEntry) bool {
	if i := slices.Index(st.Sessions, old); i >= 0 {
		st.Sessions = slices.Delete(st.Sessions, i, i+1)
		return true
	}
	return false
}

// dropSession clears a saved session only while the store still has the same
// provisioning tuple and holds exactly that entry. A different entry for the
// same conversation is a newer binding and is kept.
func (l *Local) dropSession(tuple ProvisioningTuple, entry sessionEntry) error {
	if entry.Session == "" {
		return nil
	}
	return l.mutateBearers(func(st *bearerStore) (bool, error) {
		return st.tuple() == tuple && st.removeSessionIf(entry), nil
	})
}

func (st *bearerStore) tuple() ProvisioningTuple {
	return ProvisioningTuple{st.Origin, st.Hat, st.TrustRootSHA256}
}

func (st *bearerStore) checkProvisioning(tuple ProvisioningTuple) error {
	if (st.Operator != nil || st.Base != nil || len(st.Sessions)+len(st.Pending) != 0) && st.tuple() != tuple {
		return contract.Refuse(contract.CodeStateConflict)
	}
	return nil
}

func (l *Local) CheckProvisioning(tuple ProvisioningTuple) error {
	st, err := l.loadBearers()
	if err != nil {
		return err
	}
	return st.checkProvisioning(tuple)
}

func (l *Local) ReadConversation(conversation string) (Conversation, error) {
	st, err := l.loadBearers()
	if err != nil {
		return Conversation{}, err
	}
	var found Conversation
	if st.Base != nil {
		found.Agent = st.Base.Agent
	}
	if session, ok := st.sessionFor(conversation); ok {
		found.Session, found.Project, found.Role = session.Session, session.Project, session.Role
	}
	for _, pending := range slices.Backward(st.Pending) {
		if pending.Kind == "session" && pending.ConversationRef != nil && *pending.ConversationRef == conversation {
			found.Pending = true
			if found.Session == "" && pending.Scope != nil {
				found.Project, found.Role = pending.Scope.Project, pending.Scope.Role
			}
			if pending.Intent != nil {
				found.Intent = *pending.Intent
				break
			}
		}
	}
	return found, nil
}

// matchesJoin identifies a candidate independently of its position in the store.
func (p pendingEntry) matchesJoin(conversation, intent, predecessor *string) bool {
	return p.Kind == "session" && sameString(p.ConversationRef, conversation) &&
		sameString(p.Intent, intent) && sameString(p.ReplacesSession, predecessor)
}

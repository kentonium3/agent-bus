package api

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/messaging"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestEnumeratePartialRegistrations(t *testing.T) {
	t.Run("operations", func(t *testing.T) {
		members := membership.New(nil, nil, membership.Deps{})
		messages := messaging.New(nil, nil, messaging.Deps{})
		_ = members.Ops()
		_ = messages.Ops()
	})
	t.Run("families", func(t *testing.T) {
		_ = Families()
	})
}

func TestFixtureStoreInitialMetadata(t *testing.T) {
	calls := 0
	check := func(tx *storage.Tx) error {
		meta, err := tx.Meta()
		if err == nil && (meta.Hat != "example" || meta.BusOrigin != "https://bus.example.test" ||
			meta.IdentityEpoch != 1 || meta.FormatVersion != storage.CurrentFormat || tx.Generation() != 1) {
			t.Errorf("fixture metadata = %+v at generation %d", meta, tx.Generation())
		}
		return err
	}
	store := storagetest.TempStore(t, nil, func(_ *storage.Store, tx *storage.Tx) error {
		calls++
		return check(tx)
	})
	if calls != 1 {
		t.Fatalf("first-write callback ran %d times", calls)
	}
	if err := store.View(check); err != nil {
		t.Fatal(err)
	}
}

func wireIdentity(store *storage.Store, clock platform.Clock, agents identity.Agents) *identity.Service {
	return identity.New(store.Owner("identity"), clock, identity.Deps{Agents: agents})
}

type fakeAuthenticator struct {
	Authenticator
	LookupFunc func(tx *storage.Tx, route op.BearerKind, bearer string) (op.Principal, error)
}

var _ Authenticator = (*fakeAuthenticator)(nil)

func (f *fakeAuthenticator) Lookup(tx *storage.Tx, route op.BearerKind, bearer string) (op.Principal, error) {
	if f.LookupFunc != nil {
		return f.LookupFunc(tx, route, bearer)
	}
	return f.Authenticator.Lookup(tx, route, bearer)
}

type fakeSessionGate struct {
	SessionGate
	AuthorizeFunc            func(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)
	Kinds                    []membership.Admission // the kind of every Authorize call, in order
	RenewFunc                func(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)
	GrantsFunc               func(tx *storage.Tx, sessionID string) ([]string, error)
	ConversationOfIntentFunc func(tx *storage.Tx, intentID string) (agent, conv string, ok bool, err error)
	StateFunc                func(tx *storage.Tx, sessionID string) (state string, ok bool, err error)
}

var _ SessionGate = (*fakeSessionGate)(nil)

func (f *fakeSessionGate) Authorize(tx *storage.Tx, sessionID string, now time.Time, kind membership.Admission) (core.SessionView, bool, error) {
	f.Kinds = append(f.Kinds, kind)
	if f.AuthorizeFunc != nil {
		view, err := f.AuthorizeFunc(tx, sessionID, now)
		return view, false, err
	}
	return f.SessionGate.Authorize(tx, sessionID, now, kind)
}
func (f *fakeSessionGate) Renew(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error) {
	if f.RenewFunc != nil {
		return f.RenewFunc(tx, sessionID, now)
	}
	return f.SessionGate.Renew(tx, sessionID, now)
}
func (f *fakeSessionGate) Grants(tx *storage.Tx, sessionID string) ([]string, error) {
	if f.GrantsFunc != nil {
		return f.GrantsFunc(tx, sessionID)
	}
	return f.SessionGate.Grants(tx, sessionID)
}
func (f *fakeSessionGate) ConversationOfIntent(tx *storage.Tx, intentID string) (agent, conv string, ok bool, err error) {
	if f.ConversationOfIntentFunc != nil {
		return f.ConversationOfIntentFunc(tx, intentID)
	}
	return f.SessionGate.ConversationOfIntent(tx, intentID)
}
func (f *fakeSessionGate) State(tx *storage.Tx, sessionID string) (state string, ok bool, err error) {
	if f.StateFunc != nil {
		return f.StateFunc(tx, sessionID)
	}
	return f.SessionGate.State(tx, sessionID)
}

// physicalTempDir returns a temporary directory without symlinked ancestors
// (macOS places t.TempDir under symlinked /var), as controller startup requires.
func physicalTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("cannot resolve temporary directory")
	}
	return dir
}

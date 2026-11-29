package roster

import (
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func tempStore(t testing.TB, families []storage.Family, first func(*storage.Store, *storage.Tx) error) *storage.Store {
	t.Helper()
	store, err := storage.Create(t.TempDir(), storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, first)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

type fakeSessions struct {
	Sessions
	CandidatesFunc func(tx *storage.Tx, project, role string) ([]core.SessionView, error)
	IdleSinceFunc  func(tx *storage.Tx, sessionID string) (*time.Time, error)
	AvailableFunc  func(tx *storage.Tx, project string) ([]core.AgentWaiting, error)
	AgentFunc      func(tx *storage.Tx, agentID string) (core.AgentView, error)
}

var _ Sessions = (*fakeSessions)(nil)

func (f *fakeSessions) Candidates(tx *storage.Tx, project, role string) ([]core.SessionView, error) {
	if f.CandidatesFunc != nil {
		return f.CandidatesFunc(tx, project, role)
	}
	return f.Sessions.Candidates(tx, project, role)
}
func (f *fakeSessions) IdleSince(tx *storage.Tx, sessionID string) (*time.Time, error) {
	if f.IdleSinceFunc != nil {
		return f.IdleSinceFunc(tx, sessionID)
	}
	return f.Sessions.IdleSince(tx, sessionID)
}
func (f *fakeSessions) Available(tx *storage.Tx, project string) ([]core.AgentWaiting, error) {
	if f.AvailableFunc != nil {
		return f.AvailableFunc(tx, project)
	}
	return f.Sessions.Available(tx, project)
}
func (f *fakeSessions) Agent(tx *storage.Tx, agentID string) (core.AgentView, error) {
	if f.AgentFunc != nil {
		return f.AgentFunc(tx, agentID)
	}
	return f.Sessions.Agent(tx, agentID)
}

type fakeRoles struct {
	Roles
	RoleFunc func(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error)
}

var _ Roles = (*fakeRoles)(nil)

func (f *fakeRoles) Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
	if f.RoleFunc != nil {
		return f.RoleFunc(tx, project, role)
	}
	return f.Roles.Role(tx, project, role)
}

type fakeLoad struct {
	Load
	OpenObligationsFunc func(tx *storage.Tx, sessionID string) (int, error)
}

var _ Load = (*fakeLoad)(nil)

func (f *fakeLoad) OpenObligations(tx *storage.Tx, sessionID string) (int, error) {
	if f.OpenObligationsFunc != nil {
		return f.OpenObligationsFunc(tx, sessionID)
	}
	return f.Load.OpenObligations(tx, sessionID)
}

type fakeReadiness struct {
	fallback      Readiness
	ReadinessFunc func(tx *storage.Tx, sessionID string, now time.Time) (core.ReadinessView, error)
}

var _ Readiness = (*fakeReadiness)(nil)

func (f *fakeReadiness) Readiness(tx *storage.Tx, sessionID string, now time.Time) (core.ReadinessView, error) {
	if f.ReadinessFunc != nil {
		return f.ReadinessFunc(tx, sessionID, now)
	}
	return f.fallback.Readiness(tx, sessionID, now)
}

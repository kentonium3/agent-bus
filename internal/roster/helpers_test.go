package roster

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type fakeSessions struct {
	Sessions
	CandidatesFunc func(tx *storage.Tx, project, role string) ([]core.SessionView, error)
	EffectiveFunc  func(tx *storage.Tx, id string, now time.Time) (core.SessionView, bool, error)
	listed         []core.SessionView
	IdleSinceFunc  func(tx *storage.Tx, sessionID string) (*time.Time, error)
	AgentFunc      func(tx *storage.Tx, agentID string) (core.AgentView, error)
}

var _ Sessions = (*fakeSessions)(nil)

func (f *fakeSessions) Candidates(tx *storage.Tx, project, role string) ([]core.SessionView, error) {
	if f.CandidatesFunc == nil {
		return f.Sessions.Candidates(tx, project, role)
	}
	listed, err := f.CandidatesFunc(tx, project, role)
	f.listed = listed
	return listed, err
}

// EffectiveSession falls back to the last listed candidate: these fakes hold no deadlines.
func (f *fakeSessions) EffectiveSession(tx *storage.Tx, id string, now time.Time) (core.SessionView, bool, error) {
	if f.EffectiveFunc != nil {
		return f.EffectiveFunc(tx, id, now)
	}
	for _, session := range f.listed {
		if session.ID == id {
			return session, true, nil
		}
	}
	return core.SessionView{}, false, nil
}
func (f *fakeSessions) IdleSince(tx *storage.Tx, sessionID string) (*time.Time, error) {
	if f.IdleSinceFunc != nil {
		return f.IdleSinceFunc(tx, sessionID)
	}
	return f.Sessions.IdleSince(tx, sessionID)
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

type fakeStanding func(tx *storage.Tx, sessionID string) (bool, error)

func (f fakeStanding) EffectiveStanding(tx *storage.Tx, sessionID string) (bool, []string, error) {
	current, err := f(tx, sessionID)
	return current, []string{"work"}, err
}

type effectiveStandingFake func(*storage.Tx, string) (bool, []string, error)

func (f effectiveStandingFake) EffectiveStanding(tx *storage.Tx, sessionID string) (bool, []string, error) {
	return f(tx, sessionID)
}

type fakeSelections func(tx *storage.Tx, project string) ([]WaitingSelection, error)

func (f fakeSelections) Waiting(tx *storage.Tx, project string) ([]WaitingSelection, error) {
	return f(tx, project)
}

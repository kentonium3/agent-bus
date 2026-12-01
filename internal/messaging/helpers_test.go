package messaging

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

type fakeMembers struct {
	Members
	SessionFunc     func(tx *storage.Tx, id string) (core.SessionView, bool, error)
	CurrentLeadFunc func(tx *storage.Tx, sessionID, project string, at time.Time) (bool, error)
	LiveInRoleFunc  func(tx *storage.Tx, project, role string) ([]string, error)
	ActivityFunc    func(tx *storage.Tx, sessionID string, presence *string, at time.Time) (core.SessionView, error)
}

var _ Members = (*fakeMembers)(nil)

func (f *fakeMembers) Session(tx *storage.Tx, id string) (core.SessionView, bool, error) {
	if f.SessionFunc != nil {
		return f.SessionFunc(tx, id)
	}
	return f.Members.Session(tx, id)
}
func (f *fakeMembers) CurrentLead(tx *storage.Tx, sessionID, project string, at time.Time) (bool, error) {
	if f.CurrentLeadFunc != nil {
		return f.CurrentLeadFunc(tx, sessionID, project, at)
	}
	if f.Members != nil {
		return f.Members.CurrentLead(tx, sessionID, project, at)
	}
	session, found, err := f.Session(tx, sessionID)
	return found && session.Project == project && session.Role == "lead" && liveSession(session), err
}

func (f *fakeMembers) LiveInRole(tx *storage.Tx, project, role string) ([]string, error) {
	if f.LiveInRoleFunc != nil {
		return f.LiveInRoleFunc(tx, project, role)
	}
	return f.Members.LiveInRole(tx, project, role)
}
func (f *fakeMembers) Activity(tx *storage.Tx, sessionID string, presence *string, at time.Time) (core.SessionView, error) {
	if f.ActivityFunc != nil {
		return f.ActivityFunc(tx, sessionID, presence, at)
	}
	return f.Members.Activity(tx, sessionID, presence, at)
}

type fakePolicy struct {
	Policy
	RoleFunc   func(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error)
	ExpiryFunc func(tx *storage.Tx, project string) (core.Expiry, bool, error)
}

var _ Policy = (*fakePolicy)(nil)

func (f *fakePolicy) Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
	if f.RoleFunc != nil {
		return f.RoleFunc(tx, project, role)
	}
	return f.Policy.Role(tx, project, role)
}
func (f *fakePolicy) Expiry(tx *storage.Tx, project string) (core.Expiry, bool, error) {
	if f.ExpiryFunc != nil {
		return f.ExpiryFunc(tx, project)
	}
	return f.Policy.Expiry(tx, project)
}

type fakeEligibility struct {
	Eligibility
	CheckFunc func(tx *storage.Tx, project, sessionID string, opts core.EligibilityOptions) ([]string, error)
}

var _ Eligibility = (*fakeEligibility)(nil)

func (f *fakeEligibility) Check(tx *storage.Tx, project, sessionID string, opts core.EligibilityOptions) ([]string, error) {
	if f.CheckFunc != nil {
		return f.CheckFunc(tx, project, sessionID, opts)
	}
	return f.Eligibility.Check(tx, project, sessionID, opts)
}

type fakeStallHook struct {
	StallHook
	StalledFunc func(tx *storage.Tx, ref core.DeliveryRef, rule string, at time.Time) error
}

var _ StallHook = (*fakeStallHook)(nil)

func (f *fakeStallHook) Stalled(tx *storage.Tx, ref core.DeliveryRef, rule string, at time.Time) error {
	if f.StalledFunc != nil {
		return f.StalledFunc(tx, ref, rule, at)
	}
	return f.StallHook.Stalled(tx, ref, rule, at)
}

type fakeStanding struct {
	StandingFunc func(tx *storage.Tx, sessionID string) (SessionStanding, error)
}

func (f *fakeStanding) Standing(tx *storage.Tx, sessionID string) (SessionStanding, error) {
	if f.StandingFunc != nil {
		return f.StandingFunc(tx, sessionID)
	}
	grants := []string{"send", "respond", "work"}
	if sessionID == leadID {
		grants = append(grants, "assign")
	}
	return SessionStanding{Current: true, Grants: grants}, nil
}

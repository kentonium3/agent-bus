package membership

import (
	"encoding/json"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type fakeCredentials struct {
	Credentials
	HashTakenFunc      func(tx *storage.Tx, hash string) (bool, error)
	CreateSessionFunc  func(tx *storage.Tx, hash, agent, sessionID string) (string, error)
	ReplaceSessionFunc func(tx *storage.Tx, oldCredID, hash string) (string, error)
	RevokeSessionFunc  func(tx *storage.Tx, credID string) error
	BaseRevokedFunc    func(tx *storage.Tx, agent string) (bool, error)
}

var _ Credentials = (*fakeCredentials)(nil)

func (f *fakeCredentials) HashTaken(tx *storage.Tx, hash string) (bool, error) {
	if f.HashTakenFunc != nil {
		return f.HashTakenFunc(tx, hash)
	}
	return f.Credentials.HashTaken(tx, hash)
}
func (f *fakeCredentials) CreateSession(tx *storage.Tx, hash, agent, sessionID string) (string, error) {
	if f.CreateSessionFunc != nil {
		return f.CreateSessionFunc(tx, hash, agent, sessionID)
	}
	return f.Credentials.CreateSession(tx, hash, agent, sessionID)
}
func (f *fakeCredentials) ReplaceSession(tx *storage.Tx, oldCredID, hash string) (string, error) {
	if f.ReplaceSessionFunc != nil {
		return f.ReplaceSessionFunc(tx, oldCredID, hash)
	}
	return f.Credentials.ReplaceSession(tx, oldCredID, hash)
}
func (f *fakeCredentials) RevokeSession(tx *storage.Tx, credID string) error {
	if f.RevokeSessionFunc != nil {
		return f.RevokeSessionFunc(tx, credID)
	}
	return f.Credentials.RevokeSession(tx, credID)
}

func (f *fakeCredentials) BaseRevoked(tx *storage.Tx, agent string) (bool, error) {
	if f.BaseRevokedFunc != nil {
		return f.BaseRevokedFunc(tx, agent)
	}
	return false, nil
}

type fakePolicies struct {
	Policies
	CurrentFunc         func(tx *storage.Tx, project string) (core.PolicyView, bool, error)
	RoleFunc            func(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error)
	RolesFunc           func(tx *storage.Tx) ([]core.ProjectRole, error)
	ApprovalFunc        func(tx *storage.Tx, intentID string) (core.ApprovalView, bool, error)
	ConsumeApprovalFunc func(tx *storage.Tx, id string) error
	ProjectFunc         func(tx *storage.Tx, project string) (bool, error)
	ExpiryFunc          func(tx *storage.Tx, project string) (core.Expiry, bool, error)
}

var _ Policies = (*fakePolicies)(nil)

// Expiry is the settings read. Without ExpiryFunc it gives the built-ins,
// with the timers CurrentFunc sets for a project it knows laid over them, so
// a fixture that sets timers through CurrentFunc also sets what the
// controller evaluates. A zero timer there is unset.
func (f *fakePolicies) Expiry(tx *storage.Tx, project string) (core.Expiry, bool, error) {
	if f.ExpiryFunc != nil {
		return f.ExpiryFunc(tx, project)
	}
	expiry := settingstest.BuiltIn()
	if f.CurrentFunc == nil || project == "" {
		return expiry, true, nil
	}
	policy, ok, err := f.CurrentFunc(tx, project)
	if err != nil || !ok {
		return expiry, true, err
	}
	var set, all map[string]int
	raw, _ := json.Marshal(policy.Expiry)
	_ = json.Unmarshal(raw, &set)
	raw, _ = json.Marshal(expiry)
	_ = json.Unmarshal(raw, &all)
	for name, value := range set {
		if value != 0 {
			all[name] = value
		}
	}
	raw, _ = json.Marshal(all)
	return expiry, true, json.Unmarshal(raw, &expiry)
}

func (f *fakePolicies) Current(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
	if f.CurrentFunc != nil {
		return f.CurrentFunc(tx, project)
	}
	return f.Policies.Current(tx, project)
}
func (f *fakePolicies) Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
	if f.RoleFunc != nil {
		return f.RoleFunc(tx, project, role)
	}
	return f.Policies.Role(tx, project, role)
}
func (f *fakePolicies) Roles(tx *storage.Tx) ([]core.ProjectRole, error) {
	if f.RolesFunc != nil {
		return f.RolesFunc(tx)
	}
	return f.Policies.Roles(tx)
}
func (f *fakePolicies) Approval(tx *storage.Tx, intentID string) (core.ApprovalView, bool, error) {
	if f.ApprovalFunc != nil {
		return f.ApprovalFunc(tx, intentID)
	}
	return f.Policies.Approval(tx, intentID)
}
func (f *fakePolicies) ConsumeApproval(tx *storage.Tx, id string) error {
	if f.ConsumeApprovalFunc != nil {
		return f.ConsumeApprovalFunc(tx, id)
	}
	return f.Policies.ConsumeApproval(tx, id)
}
func (f *fakePolicies) Project(tx *storage.Tx, project string) (bool, error) {
	if f.ProjectFunc != nil {
		return f.ProjectFunc(tx, project)
	}
	return f.Policies.Project(tx, project)
}

type fakeHolds struct {
	Holds
	HeldClaimsFunc  func(tx *storage.Tx, sessionID string) ([]core.HeldClaim, error)
	StallHeldByFunc func(tx *storage.Tx, sessionID string, at time.Time) ([]contract.Effect, error)
}

var _ Holds = (*fakeHolds)(nil)

func (f *fakeHolds) HeldClaims(tx *storage.Tx, sessionID string) ([]core.HeldClaim, error) {
	if f.HeldClaimsFunc != nil {
		return f.HeldClaimsFunc(tx, sessionID)
	}
	return f.Holds.HeldClaims(tx, sessionID)
}
func (f *fakeHolds) StallHeldBy(tx *storage.Tx, sessionID string, at time.Time) ([]contract.Effect, error) {
	if f.StallHeldByFunc != nil {
		return f.StallHeldByFunc(tx, sessionID, at)
	}
	return f.Holds.StallHeldBy(tx, sessionID, at)
}

type fakeLeadHook struct {
	LeadHook
	LeadArrivedFunc func(tx *storage.Tx, project, sessionID string, at time.Time) error
}

var _ LeadHook = (*fakeLeadHook)(nil)

func (f *fakeLeadHook) LeadArrived(tx *storage.Tx, project, sessionID string, at time.Time) error {
	if f.LeadArrivedFunc != nil {
		return f.LeadArrivedFunc(tx, project, sessionID, at)
	}
	return f.LeadHook.LeadArrived(tx, project, sessionID, at)
}

// LeadDeparted is a no-op: the lead-absent vector owns departure reporting.
func (f *fakeLeadHook) LeadDeparted(*storage.Tx, string, time.Time) error { return nil }

type fakeNotifications struct {
	Notifications
	LastNotifiedFunc func(tx *storage.Tx, sessionID string) (*time.Time, error)
}

var _ Notifications = (*fakeNotifications)(nil)

func (f *fakeNotifications) LastNotified(tx *storage.Tx, sessionID string) (*time.Time, error) {
	if f.LastNotifiedFunc != nil {
		return f.LastNotifiedFunc(tx, sessionID)
	}
	return f.Notifications.LastNotified(tx, sessionID)
}

type fakeWorkspaces map[[3]string]string

func (f fakeWorkspaces) ResolveWorkspace(_ *storage.Tx, _ string, base, project, reference string) (string, bool, error) {
	id, ok := f[[3]string{base, project, reference}]
	return id, ok, nil
}

type fakeReadiness func(*storage.Tx, string, time.Time) (core.ReadinessView, error)

func (f fakeReadiness) Readiness(tx *storage.Tx, id string, at time.Time) (core.ReadinessView, error) {
	return f(tx, id, at)
}

func (f fakeReadiness) ReadinessForLaunch(tx *storage.Tx, id, _ string, at time.Time) (core.ReadinessView, error) {
	return f(tx, id, at)
}

type fakePrograms map[string]ProgramView

func (f fakePrograms) Program(_ *storage.Tx, id string) (ProgramView, bool, error) {
	p, ok := f[id]
	return p, ok, nil
}

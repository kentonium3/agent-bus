package api

import (
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/manager"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/messaging"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/roster"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

type components struct {
	Identity      *identity.Service
	Membership    *membership.Service
	Messaging     *messaging.Service
	Manager       *manager.Service
	Authenticator Authenticator
	SessionGate   SessionGate
	Notifier      requestNotifier
	Sweeper       *manager.Sweeper
	Ops           []op.Op
}

// Families supplies the complete product registration set for the controller.
func Families() []storage.Family { return migrate.Families() }

func wire(store *storage.Store, clock platform.Clock, origin, hat string) *components {
	governanceService := governance.New(store.Owner("governance"), clock, governance.Deps{Source: governance.SpecKittyExport{}})
	statusService := status.New(store.Owner("status"), clock, status.Deps{})
	memberService := membership.New(store.Owner("membership"), clock, membership.Deps{
		Policies: governanceService, Notifications: statusService, Origin: origin, Hat: hat,
		Workspaces: governanceService, Programs: programViews{governanceService}, Readiness: statusService,
	})
	identityService := identity.New(store.Owner("identity"), clock, identity.Deps{Agents: memberService})
	notifier := &messaging.Notifier{}
	messageDeps := messaging.Deps{Members: memberService, Policy: governanceService, Notifier: notifier}
	messageService := messaging.New(store.Owner("messaging"), clock, messageDeps)
	// Roster derives its state from other owners and has no store bucket.
	rosterService := roster.New(nil, clock, roster.Deps{
		Sessions: memberService, Roles: governanceService, Load: messageService, Readiness: statusService,
		Standing: memberService, Selections: membershipViews{memberService},
	})
	managerService := manager.New(store.Owner("manager"), clock, manager.Deps{Publisher: messageService, Leads: memberService})
	governanceService.SetIntents(memberService)
	governanceService.SetSessions(membershipViews{memberService})
	governanceService.SetWorkspaceIntents(membershipViews{memberService})
	governanceService.SetAcknowledgements(memberService)
	governanceService.SetNotifier(messageService)
	memberService.SetEffective(governanceService)
	messageService.SetStanding(messageStanding{memberService})
	memberService.SetCredentials(identityService)
	memberService.SetHolds(messageService)
	memberService.SetLeadHook(managerService)
	messageService.SetEligibility(rosterService)
	messageService.SetStallHook(managerService)
	sweeper := manager.NewSweeper(store, managerService, memberService, messageService, manager.Ticker{}, notifier)
	return &components{
		Identity: identityService, Membership: memberService, Messaging: messageService, Manager: managerService,
		Authenticator: identityService.Issuer(), SessionGate: memberService, Notifier: notifier, Sweeper: sweeper,
		Ops: slices.Concat(identityService.Ops(), governanceService.Ops(), memberService.Ops(),
			messageService.Ops(), rosterService.Ops(), managerService.Ops(), statusService.Ops()),
	}
}

type (
	membershipViews struct{ members *membership.Service }
	programViews    struct{ governance *governance.Service }
	messageStanding struct{ members *membership.Service }
)

func (a membershipViews) SessionScope(tx *storage.Tx, id string) (string, string, string, bool, error) {
	return a.members.GovernanceScope(tx, id)
}
func (a membershipViews) Standing(tx *storage.Tx, project string) ([]governance.SessionStanding, error) {
	rows, err := a.members.ProjectStanding(tx, project)
	out := make([]governance.SessionStanding, len(rows))
	for i, row := range rows {
		out[i] = governance.SessionStanding(row)
	}
	return out, err
}
func (a membershipViews) WorkspaceIntent(tx *storage.Tx, project, id string) (governance.WorkspaceIntent, bool, error) {
	base, reference, found, err := a.members.WorkspaceIntent(tx, project, id)
	view := governance.WorkspaceIntent{Base: base, Reference: reference}
	if err != nil {
		return view, found, err
	}
	view.Intent, _, err = a.members.Intent(tx, project, id)
	return view, found, err
}
func (a membershipViews) ApproveWorkspace(tx *storage.Tx, _, id, mapping string) (core.IntentView, error) {
	return a.members.ApproveWorkspace(tx, id, mapping, tx.Now())
}
func (a membershipViews) Waiting(tx *storage.Tx, project string) ([]roster.WaitingSelection, error) {
	rows, err := a.members.Waiting(tx, project)
	out := make([]roster.WaitingSelection, len(rows))
	for i, row := range rows {
		out[i] = roster.WaitingSelection(row)
	}
	return out, err
}
func (a programViews) Program(tx *storage.Tx, id string) (membership.ProgramView, bool, error) {
	view, found, err := a.governance.Program(tx, id)
	return membership.ProgramView{ID: view.ID, Projects: view.Projects, Directives: view.Directives, Digest: view.Digest, Revision: int(view.Revision)}, found, err
}
func (a messageStanding) Standing(tx *storage.Tx, id string) (messaging.SessionStanding, error) {
	current, grants, err := a.members.EffectiveStanding(tx, id)
	return messaging.SessionStanding{Current: current, Grants: grants}, err
}

var (
	_ governance.Acknowledgements = (*membership.Service)(nil)
	_ governance.Notifier         = (*messaging.Service)(nil)
	_ governance.Sessions         = membershipViews{}
	_ governance.WorkspaceIntents = membershipViews{}
	_ membership.Workspaces       = (*governance.Service)(nil)
	_ membership.Programs         = programViews{}
	_ membership.Effective        = (*governance.Service)(nil)
	_ membership.Readiness        = (*status.Service)(nil)
	_ messaging.Standing          = messageStanding{}
	_ roster.Standing             = (*membership.Service)(nil)
	_ roster.Selections           = membershipViews{}
	_ Authenticator               = (*identity.Issuer)(nil)
	_ SessionGate                 = (*membership.Service)(nil)
	_ membership.Credentials      = (*identity.Service)(nil)
	_ membership.Policies         = (*governance.Service)(nil)
	_ membership.Holds            = (*messaging.Service)(nil)
	_ membership.LeadHook         = (*manager.Service)(nil)
	_ membership.Notifications    = (*status.Service)(nil)
	_ identity.Agents             = (*membership.Service)(nil)
	_ governance.Intents          = (*membership.Service)(nil)
	_ messaging.Members           = (*membership.Service)(nil)
	_ messaging.Policy            = (*governance.Service)(nil)
	_ messaging.Eligibility       = (*roster.Service)(nil)
	_ messaging.StallHook         = (*manager.Service)(nil)
	_ roster.Sessions             = (*membership.Service)(nil)
	_ roster.Roles                = (*governance.Service)(nil)
	_ roster.Load                 = (*messaging.Service)(nil)
	_ roster.Readiness            = (*status.Service)(nil)
	_ manager.Publisher           = (*messaging.Service)(nil)
	_ manager.Leads               = (*membership.Service)(nil)
	_ manager.RuleSource          = (*membership.Service)(nil)
	_ manager.RuleSource          = (*messaging.Service)(nil)
	_ manager.Broadcaster         = (*messaging.Notifier)(nil)
	_ requestNotifier             = (*messaging.Notifier)(nil)
)

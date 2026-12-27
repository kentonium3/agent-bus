package api

import (
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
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
	Governance    *governance.Service
	Identity      *identity.Service
	Membership    *membership.Service
	Messaging     *messaging.Service
	Manager       *manager.Service
	Status        *status.Service
	Logger        *platform.Logger
	Authenticator Authenticator
	SessionGate   SessionGate
	Notifier      requestNotifier
	Sweeper       *manager.Sweeper
	Ops           []op.Op
	Hosted        *HostedAdmission
}

// Families supplies the complete product registration set for the controller.
func Families() []storage.Family { return migrate.Families() }

func wire(store *storage.Store, membershipOwner *storage.Owned, clock platform.Clock, origin, hat string, logger *platform.Logger, root string, cfg Config) *components {
	governanceService := governance.New(store.Owner("governance"), clock, governance.Deps{Source: governance.SpecKittyExport{}, Settings: cfg.settings})
	var memberService *membership.Service
	var messageService *messaging.Service
	ready := routes(healthOps())["/v1/health/ready"].Handle
	statusDeps := status.Deps{
		Sessions: func(tx *storage.Tx) (status.SessionCounts, error) {
			summary, err := memberService.Summary(tx)
			return status.SessionCounts(summary), err
		},
		Wake: func(tx *storage.Tx, id string) (core.WakeSession, bool, error) {
			return memberService.Wake(tx, id)
		},
		WakeProject: func(tx *storage.Tx, project string) ([]core.WakeSession, error) {
			return memberService.WakeProject(tx, project)
		},
		ProjectExists: governanceService.Project,
		CurrentLead: func(tx *storage.Tx, id, project string, now time.Time) (bool, error) {
			return memberService.CurrentLead(tx, id, project, now)
		},
		Ended: func(tx *storage.Tx) ([]string, error) { return memberService.EndedSessions(tx) },
		Pending: func(tx *storage.Tx, before time.Time) ([]status.PendingGroup, error) {
			groups, err := messageService.PendingBefore(tx, before)
			pending := make([]status.PendingGroup, len(groups))
			for i, group := range groups {
				pending[i] = status.PendingGroup(group)
			}
			return pending, err
		},
		Migrations: (*storage.Tx).Migrations, Logger: logger, Root: root,
		Snapshot: func(dest string) (status.Snapshot, error) {
			manifest, err := migrate.SnapshotStore(store, dest, cfg.settings.Bytes())
			name, _ := migrate.SnapshotFiles(manifest)
			return status.Snapshot{Manifest: manifest, Name: name, Generation: manifest.Generation}, err
		},
		Server:    status.ServerInfo{Version: "0.0.0-dev", StartedAt: clock.Now(), Ready: true},
		FileBytes: store.FileBytes, ReopenTime: store.ReopenTime,
		Ready: func() error {
			return store.View(func(tx *storage.Tx) error {
				_, err := ready(&op.Call{Tx: tx})
				return err
			})
		},
	}
	if cfg.HostedStatus != nil {
		statusDeps.HostedStatus = func(hat, origin string) (string, string, string) {
			return cfg.HostedStatus(root, hat, origin)
		}
	}
	statusService := status.New(store.Owner("status"), clock, statusDeps)
	memberService = membership.New(membershipOwner, clock, membership.Deps{
		Policies: governanceService, Notifications: statusService, Origin: origin, Hat: hat,
		SeatEvidence: statusService.RecordSeatEvidence, ClearReadiness: statusService.ClearReadiness,
		Workspaces: governanceService, Programs: programViews{governanceService}, Readiness: statusService,
	})
	statusService.SetLaunchReadiness(memberService.ReadinessAllowed, memberService.ApplyLaunchReadiness)
	identityService := identity.New(store.Owner("identity"), clock, identity.Deps{Agents: memberService})
	notifier := &messaging.Notifier{}
	acknowledgementStale := func(tx *storage.Tx, session string) ([]string, error) {
		stale, err := memberService.StaleAcknowledgements(tx, session)
		commands := make([]string, 0, len(stale))
		for _, scope := range stale {
			commands = append(commands, scope.NextStep)
		}
		return commands, err
	}
	messageService = messaging.New(store.Owner("messaging"), clock, messaging.Deps{
		Members: memberService, Policy: governanceService, Notifier: notifier, ProviderProof: cfg.ProviderProof,
		AcknowledgementStale: acknowledgementStale,
	})
	managerService := manager.New(store.Owner("manager"), clock, manager.Deps{Publisher: messageService, Leads: memberService,
		Members: memberService, Policy: governanceService, Work: messageService, Requests: messageService,
		AcknowledgementStale: acknowledgementStale,
		Producers:            func(tx *storage.Tx) (any, error) { return identityService.Producers(tx) }})
	if cfg.settings != nil {
		statusService.SetSettings(settingsStatus(root, cfg.settings, governanceService, managerService))
	}
	// Roster derives its state from other owners and has no store bucket.
	rosterService := roster.New(nil, clock, roster.Deps{
		Sessions: memberService, Roles: governanceService, Load: messageService, Readiness: statusService,
		Holds: memberService, Standing: memberService, Selections: membershipViews{memberService},
		Commitments: managerService,
	})
	governanceService.SetIntents(memberService)
	governanceService.SetSessions(membershipViews{memberService})
	governanceService.SetBases(identityService)
	governanceService.SetWorkspaceIntents(membershipViews{memberService})
	governanceService.SetAcknowledgements(memberService)
	governanceService.SetProgramStanding(membershipViews{memberService})
	governanceService.SetNotifier(messageService)
	memberService.SetEffective(governanceService)
	messageService.SetPrograms(messagePrograms{governanceService, memberService})
	memberService.SetCredentials(identityService)
	memberService.SetHolds(messageService)
	memberService.SetLeadHook(managerService)
	messageService.SetEligibility(rosterService)
	messageService.SetStallHook(managerService)
	messageService.SetCommitments(managerService)
	messageService.SetWaits(managerService)
	sweeper := manager.NewSweeper(store, managerService, memberService, messageService, manager.Ticker{}, notifier)
	sweeper.BeforeWrite = func(tx *storage.Tx) error {
		tx.OnCommitted(func() { logRules(logger, status.ComponentSweeper, tx.Rules()) })
		return statusService.FlushCounters(tx)
	}
	sweeper.Observe = func(at time.Time, _ []string, err error) {
		beat := status.Beat{Component: status.ComponentSweeper, At: at, Interval: manager.SweepInterval, OK: err == nil}
		if err != nil {
			beat.Code = string(contract.CodeInternalError)
		}
		statusService.Beat(beat)
	}
	return wireSeatEntry(&components{
		Governance: governanceService, Identity: identityService, Membership: memberService, Hosted: cfg.Hosted,
		Messaging: messageService, Manager: managerService, Status: statusService, Logger: logger,
		Authenticator: identityService.Issuer(), SessionGate: memberService, Notifier: notifier, Sweeper: sweeper,
		Ops: slices.Concat(identityService.Ops(), governanceService.Ops(), memberService.Ops(),
			messageService.Ops(), rosterService.Ops(), managerService.Ops(), statusService.Ops(),
			[]op.Op{statusService.StatusOp(), statusService.SnapshotOp()}),
	})
}

type (
	membershipViews struct{ members *membership.Service }
	programViews    struct{ governance *governance.Service }
	messagePrograms struct {
		governance *governance.Service
		members    *membership.Service
	}
)

func (a membershipViews) SessionScope(tx *storage.Tx, id string) (string, string, string, string, bool, error) {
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
func (a membershipViews) ProgramHolders(tx *storage.Tx, programID string) ([]governance.ProgramHolder, error) {
	rows, err := a.members.ProgramHolders(tx, programID)
	out := make([]governance.ProgramHolder, len(rows))
	for i, row := range rows {
		out[i] = governance.ProgramHolder(row)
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
	var filter []membership.RoleFilterEntry
	for _, entry := range view.RoleFilter {
		filter = append(filter, membership.RoleFilterEntry(entry))
	}
	return membership.ProgramView{ID: view.ID, Projects: view.Projects, Directives: view.Directives,
		Digest: view.Digest, Revision: int(view.Revision), RoleFilter: filter}, found, err
}
func (a messagePrograms) Program(tx *storage.Tx, id string) (messaging.ProgramPolicy, bool, error) {
	view, found, err := a.governance.Program(tx, id)
	policy := messaging.ProgramPolicy{ID: view.ID, Digest: view.Digest, Projects: view.Projects}
	for _, entry := range view.RoleFilter {
		policy.RoleFilter = append(policy.RoleFilter, messaging.ProgramRoles(entry))
	}
	return policy, found, err
}
func (a messagePrograms) ProgramAcknowledgement(tx *storage.Tx, sessionID, programID string) (string, bool, error) {
	_, digest, ok, err := a.members.Standing(tx, sessionID, "program:"+programID)
	return digest, ok, err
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
	_ messaging.Members           = (*membership.Service)(nil)
	_ roster.Standing             = (*membership.Service)(nil)
	_ roster.Selections           = membershipViews{}
	_ Authenticator               = (*identity.Issuer)(nil)
	_ SessionGate                 = (*membership.Service)(nil)
	_ membership.Credentials      = (*identity.Service)(nil)
	_ membership.Policies         = (*governance.Service)(nil)
	_ membership.ProjectLimits    = (*governance.Service)(nil)
	_ membership.Holds            = (*messaging.Service)(nil)
	_ membership.AssigneeHolds    = (*messaging.Service)(nil)
	_ membership.LeadHook         = (*manager.Service)(nil)
	_ membership.AwayHook         = (*manager.Service)(nil)
	_ membership.RoleCommitments  = (*manager.Service)(nil)
	_ membership.Notifications    = (*status.Service)(nil)
	_ identity.Agents             = (*membership.Service)(nil)
	_ governance.Intents          = (*membership.Service)(nil)
	_ messaging.Members           = (*membership.Service)(nil)
	_ messaging.Policy            = (*governance.Service)(nil)
	_ messaging.Eligibility       = (*roster.Service)(nil)
	_ messaging.StallHook         = (*manager.Service)(nil)
	_ messaging.Commitments       = (*manager.Service)(nil)
	_ messaging.Waits             = (*manager.Service)(nil)
	_ roster.Sessions             = (*membership.Service)(nil)
	_ roster.Roles                = (*governance.Service)(nil)
	_ roster.Load                 = (*messaging.Service)(nil)
	_ roster.Readiness            = (*status.Service)(nil)
	_ manager.Publisher           = (*messaging.Service)(nil)
	_ manager.Requests            = (*messaging.Service)(nil)
	_ manager.WorkPublisher       = (*messaging.Service)(nil)
	_ manager.Leads               = (*membership.Service)(nil)
	_ manager.Members             = (*membership.Service)(nil)
	_ manager.Policy              = (*governance.Service)(nil)
	_ manager.RuleSource          = (*membership.Service)(nil)
	_ manager.RuleSource          = (*messaging.Service)(nil)
	_ manager.Broadcaster         = (*messaging.Notifier)(nil)
	_ requestNotifier             = (*messaging.Notifier)(nil)
)

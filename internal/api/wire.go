package api

import (
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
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
	Governance    *governance.Service
	Membership    *membership.Service
	Messaging     *messaging.Service
	Roster        *roster.Service
	Manager       *manager.Service
	Status        *status.Service
	Logger        *platform.Logger
	Authenticator Authenticator
	SessionGate   SessionGate
	Notifier      requestNotifier
	Sweeper       *manager.Sweeper
	Ops           []op.Op
}

// Families supplies the complete product registration set for the controller.
func Families() []storage.Family { return migrate.Families() }

func wire(store *storage.Store, clock platform.Clock, origin, hat string, logger *platform.Logger, root string) *components {
	governanceService := governance.New(store.Owner("governance"), clock, governance.Deps{Source: governance.SpecKittyExport{}})
	var memberService *membership.Service
	var messageService *messaging.Service
	statusService := status.New(store.Owner("status"), clock, status.Deps{
		Sessions: func(tx *storage.Tx) (status.SessionCounts, error) {
			summary, err := memberService.Summary(tx)
			return status.SessionCounts(summary), err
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
		Server:    status.ServerInfo{Version: "0.0.0-dev", StartedAt: clock.Now(), Ready: true},
		FileBytes: store.FileBytes, ReopenTime: store.ReopenTime,
	})
	memberService = membership.New(store.Owner("membership"), clock, membership.Deps{
		Policies: governanceService, Notifications: statusService, Origin: origin, Hat: hat,
	})
	identityService := wireIdentity(store, clock, memberService)
	notifier := &messaging.Notifier{}
	messageService = messaging.New(store.Owner("messaging"), clock, messaging.Deps{
		Members: memberService, Policy: governanceService, Notifier: notifier,
	})
	// Roster derives its state from other owners and has no store bucket.
	rosterService := roster.New(nil, clock, roster.Deps{
		Sessions: memberService, Roles: governanceService, Load: messageService, Readiness: statusService,
	})
	managerService := manager.New(store.Owner("manager"), clock, manager.Deps{
		Publisher: messageService, Leads: memberService,
	})
	governanceService.SetIntents(memberService)
	memberService.SetCredentials(identityService)
	memberService.SetHolds(messageService)
	memberService.SetLeadHook(managerService)
	messageService.SetEligibility(rosterService)
	messageService.SetStallHook(managerService)
	sweeper := manager.NewSweeper(store, managerService, memberService, messageService, manager.Ticker{}, notifier)
	sweeper.BeforeWrite = statusService.FlushCounters
	return &components{
		Identity: identityService, Governance: governanceService, Membership: memberService,
		Messaging: messageService, Roster: rosterService, Manager: managerService, Status: statusService, Logger: logger,
		Authenticator: identityService.Issuer(), SessionGate: memberService, Notifier: notifier, Sweeper: sweeper,
		Ops: slices.Concat(identityService.Ops(), governanceService.Ops(), memberService.Ops(),
			messageService.Ops(), rosterService.Ops(), managerService.Ops(), statusService.Ops(),
			[]op.Op{statusOp(statusService), snapshotOp(store, root, statusService, logger)}),
	}
}

func wireIdentity(store *storage.Store, clock platform.Clock, agents identity.Agents) *identity.Service {
	return identity.New(store.Owner("identity"), clock, identity.Deps{Agents: agents})
}

var (
	_ Authenticator            = (*identity.Issuer)(nil)
	_ SessionGate              = (*membership.Service)(nil)
	_ membership.Credentials   = (*identity.Service)(nil)
	_ membership.Policies      = (*governance.Service)(nil)
	_ membership.Holds         = (*messaging.Service)(nil)
	_ membership.LeadHook      = (*manager.Service)(nil)
	_ membership.Notifications = (*status.Service)(nil)
	_ identity.Agents          = (*membership.Service)(nil)
	_ governance.Intents       = (*membership.Service)(nil)
	_ messaging.Members        = (*membership.Service)(nil)
	_ messaging.Policy         = (*governance.Service)(nil)
	_ messaging.Eligibility    = (*roster.Service)(nil)
	_ messaging.StallHook      = (*manager.Service)(nil)
	_ roster.Sessions          = (*membership.Service)(nil)
	_ roster.Roles             = (*governance.Service)(nil)
	_ roster.Load              = (*messaging.Service)(nil)
	_ roster.Readiness         = (*status.Service)(nil)
	_ manager.Publisher        = (*messaging.Service)(nil)
	_ manager.Leads            = (*membership.Service)(nil)
	_ manager.RuleSource       = (*membership.Service)(nil)
	_ manager.RuleSource       = (*messaging.Service)(nil)
	_ manager.Broadcaster      = (*messaging.Notifier)(nil)
	_ requestNotifier          = (*messaging.Notifier)(nil)
)

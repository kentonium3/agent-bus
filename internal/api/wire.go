package api

import (
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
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
	ready := routes(healthOps())["/v1/health/ready"].Handle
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
		Snapshot: func(dest string) (status.Snapshot, error) {
			manifest, err := migrate.SnapshotStore(store, dest)
			return status.Snapshot{Manifest: manifest, FormatVersion: manifest.FormatVersion,
				Generation: manifest.Generation, SHA256: manifest.SHA256}, err
		},
		Server:    status.ServerInfo{Version: "0.0.0-dev", StartedAt: clock.Now(), Ready: true},
		FileBytes: store.FileBytes, ReopenTime: store.ReopenTime,
		Ready: func() error {
			return store.View(func(tx *storage.Tx) error {
				_, err := ready(&op.Call{Tx: tx})
				return err
			})
		},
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
	return &components{
		Identity: identityService, Membership: memberService,
		Messaging: messageService, Manager: managerService, Status: statusService, Logger: logger,
		Authenticator: identityService.Issuer(), SessionGate: memberService, Notifier: notifier, Sweeper: sweeper,
		Ops: slices.Concat(identityService.Ops(), governanceService.Ops(), memberService.Ops(),
			messageService.Ops(), rosterService.Ops(), managerService.Ops(), statusService.Ops(),
			[]op.Op{statusService.StatusOp(), statusService.SnapshotOp()}),
	}
}

func wireIdentity(store *storage.Store, clock platform.Clock, agents identity.Agents) *identity.Service {
	return identity.New(store.Owner("identity"), clock, identity.Deps{Agents: agents})
}

package manager

import (
	"context"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Publisher.DeliveryState returns claim_epoch for stalled and claim_epoch + 1
// for pending as the current episode.
type Publisher interface {
	PublishAlert(tx *storage.Tx, project, to string, event core.AlertEvent, at time.Time) (string, error)
	DeliveryState(tx *storage.Tx, deliveryID string) (core.DeliveryState, error)
}

type Leads interface {
	LiveLeadAt(tx *storage.Tx, project string, at time.Time) (string, bool, error)
}

type RuleSource interface {
	Due(tx *storage.Tx, upTo time.Time) ([]core.Due, error)
	Apply(tx *storage.Tx, due core.Due) error
}

// Broadcaster wakes readers after a deadline transaction has committed.
type Broadcaster interface {
	Broadcast()
}

type Scheduler interface {
	Ticks(ctx context.Context) <-chan time.Time
}

type Deps struct {
	Publisher Publisher
	Leads     Leads
}

type Service struct {
	owned *storage.Owned
	clock platform.Clock
	deps  Deps
}

func New(owned *storage.Owned, clock platform.Clock, deps Deps) *Service {
	return &Service{owned: owned, clock: clock, deps: deps}
}
func (s *Service) Ops() []op.Op               { return nil }
func Families() []storage.Family              { return managerFamilies() }
func (s *Service) Families() []storage.Family { return Families() }

const SweepInterval = 250 * time.Millisecond

type Ticker struct{}

var _ Scheduler = Ticker{}

type Sweeper struct {
	store                 *storage.Store
	manager               *Service
	membership, messaging RuleSource
	scheduler             Scheduler
	broadcaster           Broadcaster
	BeforeWrite           func(*storage.Tx) error                       // Called before each sweep update when set.
	Observe               func(at time.Time, rules []string, err error) // Called after each Sweep when set.
}

func NewSweeper(store *storage.Store, manager *Service, membership, messaging RuleSource, scheduler Scheduler, broadcaster Broadcaster) *Sweeper {
	return &Sweeper{store: store, manager: manager, membership: membership, messaging: messaging, scheduler: scheduler, broadcaster: broadcaster}
}

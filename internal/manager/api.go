package manager

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Publisher.DeliveryState returns claim_epoch for stalled and claim_epoch + 1
// for pending as the current episode.
type Publisher interface {
	PublishAlert(tx *storage.Tx, project, to string, event core.AlertEvent, at time.Time) (string, error)
	DeliveryState(tx *storage.Tx, deliveryID string) (core.DeliveryState, error)
	// PublishSignal sends one signal message to several sessions of a project.
	PublishSignal(tx *storage.Tx, project string, recipients []string, event core.AlertEvent, passOn bool) (core.Published, error)
}

// WorkPublisher exposes activity episodes independently of claim epochs.
type WorkPublisher interface {
	Publisher
	// live is the assignee's membership; notBegun is true only while the
	// delivery's not_begun stall is current (an assignee return clears it).
	WorkStallState(tx *storage.Tx, deliveryID string) (episode uint64, live, notBegun bool, err error)
}

func (s *Service) workStallState(tx *storage.Tx, id string, state core.DeliveryState, rule string) (uint64, bool, error) {
	episode, current := state.Episode, true
	if rule == core.RuleDeliveryStalled {
		return episode, current, nil
	}
	if work, ok := s.deps.Publisher.(WorkPublisher); ok {
		seq, live, notBegun, err := work.WorkStallState(tx, id)
		if rule == core.RuleInactive || rule == core.RuleAssigneeGone {
			episode = seq
		}
		if rule == core.RuleNotBegun {
			return episode, notBegun, err
		}
		return episode, live, err
	}
	return episode, current, nil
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

// Members is membership's narrow read surface for commitment authority and owners.
type Members interface {
	Session(tx *storage.Tx, id string) (core.SessionView, bool, error)
	CurrentLead(tx *storage.Tx, sessionID, project string, at time.Time) (bool, error)
	OwnerSession(tx *storage.Tx, project, role, seat string, at time.Time) (session string, live, known bool, err error)
	OwnerAway(tx *storage.Tx, project, role, seat string, at time.Time) (bool, error)
	// RoleHolders lists the role's actual holders, by id: id and seat only.
	RoleHolders(tx *storage.Tx, project, role string, at time.Time) ([]core.SessionView, error)
	// Present lists every session that has not left or retired, away and gone ones included.
	Present(tx *storage.Tx, at time.Time) ([]core.SessionView, error)
	// JoinSeat reports whether seat is only an agent's name (D135), which adds no authority.
	JoinSeat(tx *storage.Tx, seat string) (bool, error)
}

// Policy reads published roles (the limit-1 owner check), project existence,
// the ladder thresholds with their program floors, and who hears a signal
// level (false when the admin has not turned the type on).
type Policy interface {
	SignalPolicy(signalType, level string) (core.SignalPolicy, bool)
	Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error)
	Project(tx *storage.Tx, project string) (bool, error)
	FlooredExpiry(tx *storage.Tx, project string) (core.Expiry, error)
}

// Work reads project-scoped requests for lead absence and declared waits.
type Work interface {
	OpenWork(tx *storage.Tx, project string) (bool, error)
	RequestInProject(tx *storage.Tx, project, request string) (bool, error)
	RequestEnded(tx *storage.Tx, request, session string) (ended bool, view string, err error)
}

// Requests is messaging's side of a request-subject wait.
type Requests interface {
	Holder(tx *storage.Tx, request, session string) (delivery string, leasedOpen bool, err error)
	Leased(tx *storage.Tx, delivery string) (seat, role string, leasedOpen bool, err error)
	Suspend(tx *storage.Tx, delivery string) error
	Resume(tx *storage.Tx, delivery string, from time.Time, met bool) error
	Raise(tx *storage.Tx, delivery string, at time.Time) error
}

type Deps struct {
	Publisher            Publisher
	Leads                Leads
	Members              Members
	Policy               Policy
	Work                 Work
	Requests             Requests
	AcknowledgementStale func(tx *storage.Tx, session string) ([]string, error)
	Producers            func(tx *storage.Tx) (any, error) // identity's producer credentials, for signal.status
	Operator             OperatorChannel                   // Optional; nil is the default no-op.
}

type Service struct {
	owned *storage.Owned
	clock platform.Clock
	deps  Deps
}

func New(owned *storage.Owned, clock platform.Clock, deps Deps) *Service {
	return &Service{owned: owned, clock: clock, deps: deps}
}
func (s *Service) Ops() []op.Op {
	return slices.Concat(s.commitmentOps(), s.lifecycleOps(), s.waitOps(), s.signalOps())
}
func Families() []storage.Family              { return managerFamilies() }
func (s *Service) Families() []storage.Family { return Families() }

// RestoreStalled makes the current episode eligible for delivery to the next lead.
func (s *Service) RestoreStalled(tx *storage.Tx, ref core.DeliveryRef, at time.Time) error {
	const restore = "restore"
	state, err := s.deps.Publisher.DeliveryState(tx, ref.ID)
	if err != nil {
		return err
	}
	key := []any{core.RuleDeliveryStalled, ref.ID, state.Episode}
	raw, exists, err := s.owned.In(tx).Get(alertsFamily, key)
	if err != nil {
		return err
	}
	if !exists {
		return s.stall(tx, ref, core.RuleDeliveryStalled, restore, at)
	}
	var alert alertRecord
	if err := json.Unmarshal(raw, &alert); err != nil {
		return err
	}
	if alert.Rule != core.RuleDeliveryStalled || alert.Subject != ref.ID || alert.Episode != state.Episode {
		return errors.New("alert tuple does not match storage key")
	}
	alert.Message = nil
	alert.RaisedAt = contract.FormatTime(at)
	return s.putAlert(tx, alert, restore)
}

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

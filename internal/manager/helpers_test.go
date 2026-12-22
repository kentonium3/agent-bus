package manager

import (
	"context"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type fakePublisher struct {
	Publisher
	PublishAlertFunc  func(tx *storage.Tx, project, to string, event core.AlertEvent, at time.Time) (string, error)
	DeliveryStateFunc func(tx *storage.Tx, deliveryID string) (core.DeliveryState, error)
}

var _ Publisher = (*fakePublisher)(nil)

func (f *fakePublisher) PublishAlert(tx *storage.Tx, project, to string, event core.AlertEvent, at time.Time) (string, error) {
	if f.PublishAlertFunc != nil {
		return f.PublishAlertFunc(tx, project, to, event, at)
	}
	return f.Publisher.PublishAlert(tx, project, to, event, at)
}
func (f *fakePublisher) DeliveryState(tx *storage.Tx, deliveryID string) (core.DeliveryState, error) {
	if f.DeliveryStateFunc != nil {
		return f.DeliveryStateFunc(tx, deliveryID)
	}
	return f.Publisher.DeliveryState(tx, deliveryID)
}

type fakeLeads struct {
	Leads
	LiveLeadAtFunc func(tx *storage.Tx, project string, at time.Time) (string, bool, error)
}

var _ Leads = (*fakeLeads)(nil)

func (f *fakeLeads) LiveLeadAt(tx *storage.Tx, project string, at time.Time) (string, bool, error) {
	if f.LiveLeadAtFunc != nil {
		return f.LiveLeadAtFunc(tx, project, at)
	}
	return f.Leads.LiveLeadAt(tx, project, at)
}

type fakeRuleSource struct {
	RuleSource
	DueFunc   func(tx *storage.Tx, upTo time.Time) ([]core.Due, error)
	ApplyFunc func(tx *storage.Tx, due core.Due) error
}

var _ RuleSource = (*fakeRuleSource)(nil)

func (f *fakeRuleSource) Due(tx *storage.Tx, upTo time.Time) ([]core.Due, error) {
	if f.DueFunc != nil {
		return f.DueFunc(tx, upTo)
	}
	return f.RuleSource.Due(tx, upTo)
}
func (f *fakeRuleSource) Apply(tx *storage.Tx, due core.Due) error {
	if f.ApplyFunc != nil {
		return f.ApplyFunc(tx, due)
	}
	return f.RuleSource.Apply(tx, due)
}

type fakeBroadcaster struct {
	Broadcaster
	BroadcastFunc func()
}

var _ Broadcaster = (*fakeBroadcaster)(nil)

func (f *fakeBroadcaster) Broadcast() {
	if f.BroadcastFunc != nil {
		f.BroadcastFunc()
		return
	}
	f.Broadcaster.Broadcast()
}

type fakeScheduler struct {
	Scheduler
	TicksFunc func(ctx context.Context) <-chan time.Time
}

var _ Scheduler = (*fakeScheduler)(nil)

func (f *fakeScheduler) Ticks(ctx context.Context) <-chan time.Time {
	if f.TicksFunc != nil {
		return f.TicksFunc(ctx)
	}
	return f.Scheduler.Ticks(ctx)
}

type fakeMembers struct {
	Members
	OwnerSessionFunc func(tx *storage.Tx, project, role, seat string, at time.Time) (string, bool, bool, error)
	OwnerAwayFunc    func(tx *storage.Tx, project, role, seat string, at time.Time) (bool, error)
}

var _ Members = (*fakeMembers)(nil)

func (f *fakeMembers) OwnerSession(tx *storage.Tx, project, role, seat string, at time.Time) (string, bool, bool, error) {
	if f.OwnerSessionFunc != nil {
		return f.OwnerSessionFunc(tx, project, role, seat, at)
	}
	return f.Members.OwnerSession(tx, project, role, seat, at)
}

// A ladder alert reads its recipient's conversation for the read command.
func (f *fakeMembers) Session(tx *storage.Tx, id string) (core.SessionView, bool, error) {
	if f.Members == nil {
		return core.SessionView{}, false, nil
	}
	return f.Members.Session(tx, id)
}

type fakePolicy struct {
	Policy
	ProjectFunc       func(tx *storage.Tx, project string) (bool, error)
	ExpiryFunc        func(tx *storage.Tx, project string) (core.Expiry, bool, error)
	ProgramFloorsFunc func(tx *storage.Tx, project string) (int, int, error)
}

var _ Policy = (*fakePolicy)(nil)

func (f *fakePolicy) Expiry(tx *storage.Tx, project string) (core.Expiry, bool, error) {
	if f.ExpiryFunc != nil {
		return f.ExpiryFunc(tx, project)
	}
	return f.Policy.Expiry(tx, project)
}
func (f *fakePolicy) ProgramFloors(tx *storage.Tx, project string) (int, int, error) {
	if f.ProgramFloorsFunc != nil {
		return f.ProgramFloorsFunc(tx, project)
	}
	return f.Policy.ProgramFloors(tx, project)
}
func (f *fakePolicy) Project(tx *storage.Tx, project string) (bool, error) {
	if f.ProjectFunc != nil {
		return f.ProjectFunc(tx, project)
	}
	return f.Policy.Project(tx, project)
}
func (f *fakeMembers) OwnerAway(tx *storage.Tx, project, role, seat string, at time.Time) (bool, error) {
	if f.OwnerAwayFunc != nil {
		return f.OwnerAwayFunc(tx, project, role, seat, at)
	}
	return f.Members.OwnerAway(tx, project, role, seat, at)
}

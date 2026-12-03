package manager

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func deadlines(entries *[]core.Due, apply func(*storage.Tx, core.Due) error) *fakeRuleSource {
	return &fakeRuleSource{
		DueFunc: func(_ *storage.Tx, upTo time.Time) ([]core.Due, error) {
			var due []core.Due
			for _, entry := range *entries {
				if !entry.Deadline.After(upTo) {
					due = append(due, entry)
				}
			}
			return due, nil
		},
		ApplyFunc: func(tx *storage.Tx, due core.Due) error {
			if err := apply(tx, due); err != nil {
				return err
			}
			*entries = slices.DeleteFunc(*entries, func(entry core.Due) bool { return entry == due })
			return nil
		},
	}
}

func TestSweepOrdersAndRechecksDeadlinesBeforeApply(t *testing.T) {
	later := testTime.Add(time.Second)
	last := later.Add(time.Second)
	members := []core.Due{
		{Deadline: later, Rule: core.RuleIntentDeadline, Subject: "next", Owner: "membership"},
		{Deadline: last, Rule: core.RuleRetirement, Subject: "last", Owner: "membership"},
		{Deadline: testTime, Rule: core.RuleIntentDeadline, Subject: "intent", Owner: "membership"},
		{Deadline: testTime, Rule: core.RuleRetirement, Subject: "retired", Owner: "membership"},
		{Deadline: testTime, Rule: core.RuleSessionLease, Subject: "second", Owner: "membership"},
		{Deadline: testTime, Rule: core.RuleSessionLease, Subject: "first", Owner: "membership"},
	}
	messages := []core.Due{
		{Deadline: testTime, Rule: core.RuleNotBegun, Subject: "removed", Owner: "messaging"},
		{Deadline: testTime, Rule: core.RuleNotBegun, Subject: "stalled", Owner: "messaging"},
	}
	var applied []string
	var failed bool
	failure := errors.New("rule failed")
	publisher := &fakePublisher{DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
		return core.DeliveryState{Episode: 1}, nil
	}}
	leads := &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "", false, nil
	}}
	store, service := managerStore(t, publisher, leads)
	var generations []uint64
	broadcast := &fakeBroadcaster{BroadcastFunc: func() {
		err := store.View(func(tx *storage.Tx) error {
			generations = append(generations, tx.Generation())
			return nil
		})
		if err != nil {
			t.Error(err)
		}
	}}
	memberSource := deadlines(&members, func(tx *storage.Tx, entry core.Due) error {
		if !tx.Now().Equal(service.clock.Now()) {
			t.Errorf("transaction time = %v", tx.Now())
		}
		applied = append(applied, entry.Subject)
		switch entry.Subject {
		case "first":
			messages = slices.DeleteFunc(messages, func(due core.Due) bool { return due.Subject == "removed" })
		case "next":
			if !failed {
				failed = true
				return failure
			}
			return service.Stalled(tx, core.DeliveryRef{ID: delivery}, core.RuleDeliveryStalled, entry.Deadline)
		}
		return nil
	})
	messageSource := deadlines(&messages, func(tx *storage.Tx, entry core.Due) error {
		applied = append(applied, entry.Subject)
		return service.Stalled(tx, core.DeliveryRef{ID: delivery}, core.RuleNotBegun, entry.Deadline)
	})
	ticks := make(chan time.Time, 2)
	ticks <- last
	ticks <- last
	close(ticks)
	scheduler := &fakeScheduler{TicksFunc: func(context.Context) <-chan time.Time { return ticks }}
	sweeper := NewSweeper(store, service, memberSource, messageSource, scheduler, broadcast)
	if err := sweeper.Run(context.Background()); !errors.Is(err, failure) {
		t.Fatalf("Run error = %v", err)
	}
	want := []string{"first", "second", "retired", "stalled", "intent", "next", "next", "last"}
	if !slices.Equal(applied, want) {
		t.Fatalf("applied %v, want %v", applied, want)
	}
	if len(generations) != 3 || generations[1] != generations[0]+1 ||
		generations[2] != generations[1] || len(readAlerts(t, store, service)) != 2 {
		t.Fatalf("committed generations: %v", generations)
	}
}

func TestSweepProcessesRetirementCreatedByEarlierExpiry(t *testing.T) {
	lease := testTime.Add(84 * time.Second)
	retirement := lease.Add(45 * time.Second)
	upTo := testTime.Add(133 * time.Second)
	members := []core.Due{
		{Deadline: lease, Rule: core.RuleSessionLease, Subject: "worker", Owner: "membership"},
		{Deadline: upTo.Add(-2 * time.Second), Rule: core.RuleIntentDeadline, Subject: "intent", Owner: "membership"},
		{Deadline: upTo.Add(time.Second), Rule: core.RuleSessionLease, Subject: "live-worker", Owner: "membership"},
	}
	var observed []string
	memberSource := deadlines(&members, func(_ *storage.Tx, entry core.Due) error {
		observed = append(observed, entry.Rule)
		if entry.Subject == "worker" && entry.Rule == core.RuleSessionLease {
			members = append(members, core.Due{Deadline: retirement, Rule: core.RuleRetirement, Subject: "worker", Owner: "membership"})
		}
		return nil
	})
	store, service := managerStore(t, &fakePublisher{}, &fakeLeads{})
	var noMessages []core.Due
	sweeper := NewSweeper(store, service, memberSource, deadlines(&noMessages, nil), nil,
		&fakeBroadcaster{BroadcastFunc: func() {}})
	if err := sweeper.Sweep(upTo); err != nil {
		t.Fatal(err)
	}
	want := []string{core.RuleSessionLease, core.RuleRetirement, core.RuleIntentDeadline}
	if !slices.Equal(observed, want) {
		t.Fatalf("applied %v, want %v", observed, want)
	}
}

func TestEqualDeadlineLeadAndWorkerExpireBeforePublishing(t *testing.T) {
	for _, lead := range []string{"first", "second"} {
		t.Run(lead, func(t *testing.T) {
			var published []string
			var queries []time.Time
			var leadExpired, workerExpired bool
			publisher := &fakePublisher{
				DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
					return core.DeliveryState{Episode: 1, Project: "example", Consumption: "stalled"}, nil
				},
				PublishAlertFunc: func(_ *storage.Tx, _, to string, _ core.AlertEvent, _ time.Time) (string, error) {
					published = append(published, to)
					return message, nil
				},
			}
			leads := &fakeLeads{LiveLeadAtFunc: func(_ *storage.Tx, _ string, at time.Time) (string, bool, error) {
				queries = append(queries, at)
				if !leadExpired || !workerExpired {
					t.Error("lead resolved before both lease transitions")
				}
				return lead, !leadExpired && testTime.After(at), nil
			}}
			store, service := managerStore(t, publisher, leads)
			members := []core.Due{
				{Deadline: testTime, Rule: core.RuleSessionLease, Subject: "second", Owner: "membership"},
				{Deadline: testTime, Rule: core.RuleSessionLease, Subject: "first", Owner: "membership"},
			}
			var noMessages []core.Due
			memberSource := deadlines(&members, func(tx *storage.Tx, entry core.Due) error {
				if entry.Subject == lead {
					leadExpired = true
					return nil
				}
				workerExpired = true
				return service.Stalled(tx, core.DeliveryRef{ID: delivery, Project: "example"}, core.RuleDeliveryStalled, entry.Deadline)
			})
			sweeper := NewSweeper(store, service, memberSource, deadlines(&noMessages, nil), nil,
				&fakeBroadcaster{BroadcastFunc: func() {}})
			if err := sweeper.Sweep(testTime); err != nil {
				t.Fatal(err)
			}
			records := readAlerts(t, store, service)
			if len(queries) != 1 || !queries[0].Equal(testTime) || len(published) != 0 || len(records) != 1 || records[0].Message != nil {
				t.Fatalf("expired lead publication: queried=%v, published=%v, records=%+v", queries, published, records)
			}
			if err := store.Update(func(tx *storage.Tx) error {
				at := testTime.Add(time.Second)
				tx.SetNow(at)
				return service.LeadArrived(tx, "example", "successor", at)
			}); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(published, []string{"successor"}) {
				t.Fatalf("published to %v", published)
			}
		})
	}
}

func TestNotBegunAcrossSweepsRaisesOneAlertPerEpisode(t *testing.T) {
	var episode uint64
	publisher := &fakePublisher{DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
		return core.DeliveryState{Episode: episode}, nil
	}}
	leads := &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "", false, nil
	}}
	store, service := managerStore(t, publisher, leads)
	var messages, members []core.Due
	source := deadlines(&messages, func(tx *storage.Tx, entry core.Due) error {
		return service.Stalled(tx, core.DeliveryRef{ID: delivery}, entry.Rule, entry.Deadline)
	})
	sweeper := NewSweeper(store, service, deadlines(&members, nil), source, nil, &fakeBroadcaster{BroadcastFunc: func() {}})
	for i, current := range []uint64{1, 1, 2} {
		episode = current
		at := testTime.Add(time.Duration(i) * time.Second)
		messages = []core.Due{{Deadline: at, Rule: core.RuleNotBegun, Subject: delivery, Owner: "messaging"}}
		if err := sweeper.Sweep(at); err != nil {
			t.Fatal(err)
		}
		records := readAlerts(t, store, service)
		if uint64(len(records)) != episode || records[len(records)-1].Episode != episode {
			t.Fatalf("episode %d: records=%+v", episode, records)
		}
		if episode == 2 && records[1].ID != core.RuleNotBegun+"/"+delivery+"/2" {
			t.Errorf("second episode ID = %s", records[1].ID)
		}
	}
}

type samplingClock struct{ sampled chan<- struct{} }

func (c samplingClock) Now() time.Time {
	select {
	case c.sampled <- struct{}{}:
	default:
	}
	return testTime
}

func TestTickerDropsUndeliveredTicksAndClosesOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	samples := make(chan struct{}, 2)
	ticks := tickerTicks(ctx, samplingClock{samples})
	for range 2 {
		select {
		case <-samples:
		case <-time.After(2 * time.Second):
			t.Fatal("ticker stopped sampling without a reader")
		}
	}
	cancel()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-ticks:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("ticker did not close")
		}
	}
}

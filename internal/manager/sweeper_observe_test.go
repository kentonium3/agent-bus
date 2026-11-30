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

func TestSweeperObserveCommittedRulesAndFailure(t *testing.T) {
	second, last := testTime.Add(time.Second), testTime.Add(2*time.Second)
	store, service := managerStore(t, &fakePublisher{}, &fakeLeads{})
	var due []core.Due
	members := deadlines(&due, func(tx *storage.Tx, _ core.Due) error {
		tx.Change(storage.Change{By: "rule", Name: core.RuleSessionLease})
		record := alertRecord{ID: core.RuleNotBegun + "/" + delivery + "/1",
			Rule: core.RuleNotBegun, Subject: delivery, Episode: 1, RaisedAt: "2026-01-01T00:00:00.000Z"}
		return service.owned.In(tx).PutRecord(alertsFamily, record.key(), record)
	})
	var noMessages []core.Due
	ticks := make(chan time.Time, 3)
	for _, at := range []time.Time{testTime, second, last} {
		ticks <- at
	}
	close(ticks)
	s := NewSweeper(store, service, members, deadlines(&noMessages, nil),
		&fakeScheduler{TicksFunc: func(context.Context) <-chan time.Time { return ticks }},
		&fakeBroadcaster{BroadcastFunc: func() {}})
	failure := errors.New("example update failure")
	s.BeforeWrite = func(*storage.Tx) error {
		if len(due) == 1 && due[0].Deadline.Equal(last) {
			return failure
		}
		return nil
	}
	var seen []time.Time
	s.Observe = func(at time.Time, rules []string, err error) {
		seen = append(seen, at)
		switch at {
		case testTime:
			if len(rules) != 0 || err != nil {
				t.Errorf("idle sweep = %v, %v", rules, err)
			}
			due = append(due, core.Due{Deadline: second, Rule: core.RuleSessionLease, Owner: "membership"})
		case second:
			if !slices.Equal(rules, []string{core.RuleSessionLease}) || err != nil {
				t.Errorf("writing sweep = %v, %v", rules, err)
			}
			due = append(due, core.Due{Deadline: last, Rule: core.RuleSessionLease, Owner: "membership"})
		case last:
			if len(rules) != 0 || !errors.Is(err, failure) {
				t.Errorf("failed sweep = %v, %v", rules, err)
			}
		}
	}
	if err := s.Run(context.Background()); !errors.Is(err, failure) {
		t.Fatalf("Run error = %v", err)
	}
	if !slices.Equal(seen, []time.Time{testTime, second, last}) {
		t.Fatalf("observations = %v", seen)
	}
}

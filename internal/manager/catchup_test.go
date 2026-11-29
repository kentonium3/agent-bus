package manager

import (
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestCatchUpPublishesAtEachMissedDeadlineAndSkipsLeases(t *testing.T) {
	second := testTime.Add(time.Second)
	restart := second.Add(time.Minute)
	var order []string
	var queries []time.Time
	publisher := &fakePublisher{
		DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
			return core.DeliveryState{Episode: 1}, nil
		},
		PublishAlertFunc: func(_ *storage.Tx, _, _ string, _ core.AlertEvent, at time.Time) (string, error) {
			if !at.Equal(second) {
				t.Errorf("published at %v, want %v", at, second)
			}
			order = append(order, "publish")
			return message, nil
		},
	}
	leads := &fakeLeads{LiveLeadAtFunc: func(_ *storage.Tx, _ string, at time.Time) (string, bool, error) {
		queries = append(queries, at)
		order = append(order, "lead lookup")
		return "lead", at.After(testTime), nil
	}}
	store, service := managerStore(t, publisher, leads)
	members := []core.Due{{Deadline: testTime, Rule: core.RuleSessionLease, Subject: "lease", Owner: "membership"}}
	messages := []core.Due{{Deadline: testTime, Rule: core.RuleNotBegun, Subject: delivery, Owner: "messaging"}}
	const secondDelivery = "d-00000000000000000000000002"
	messageSource := deadlines(&messages, func(tx *storage.Tx, entry core.Due) error {
		if !tx.Now().Equal(restart) {
			t.Errorf("transaction time = %v", tx.Now())
		}
		order = append(order, entry.Subject)
		if entry.Subject == delivery {
			messages = append(messages, core.Due{Deadline: second, Rule: core.RuleNotBegun, Subject: secondDelivery, Owner: "messaging"})
		}
		return service.Stalled(tx, core.DeliveryRef{ID: entry.Subject}, entry.Rule, entry.Deadline)
	})
	memberSource := deadlines(&members, func(*storage.Tx, core.Due) error {
		t.Error("catch-up applied a session lease")
		return nil
	})
	sweeper := NewSweeper(store, service, memberSource, messageSource, nil, nil)
	for i := range 2 {
		err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(restart)
			before := tx.Generation()
			if err := sweeper.CatchUp(tx, restart); err != nil {
				return err
			}
			if i == 1 && tx.Generation() != before {
				t.Error("catch-up with no eligible deadlines wrote")
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	want := []string{delivery, "lead lookup", secondDelivery, "lead lookup", "publish"}
	records := readAlerts(t, store, service)
	if !slices.Equal(order, want) || len(queries) != 2 || !queries[0].Equal(testTime) || !queries[1].Equal(second) ||
		len(records) != 2 || records[0].Message != nil || records[1].Message == nil {
		t.Fatalf("order=%v, lookups=%v, records=%+v", order, queries, records)
	}
}

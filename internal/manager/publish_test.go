package manager

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestLeadArrivedPublishesOnlyOpenProjectEpisodes(t *testing.T) {
	states := map[string]core.DeliveryState{}
	var delivered []string
	var events []core.AlertEvent
	publisher := &fakePublisher{
		DeliveryStateFunc: func(_ *storage.Tx, id string) (core.DeliveryState, error) { return states[id], nil },
		PublishAlertFunc: func(_ *storage.Tx, project, to string, event core.AlertEvent, at time.Time) (string, error) {
			if project != "example" || to != "successor" || !at.Equal(testTime.Add(time.Second)) {
				t.Errorf("unexpected publication recipient or time: %s %s %v", project, to, at)
			}
			delivered = append(delivered, event.Delivery)
			events = append(events, event)
			return message, nil
		},
	}
	leads := &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "", false, nil
	}}
	store, service := managerStore(t, publisher, leads)
	err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime)
		for i, state := range []core.DeliveryState{
			{Project: "example", Consumption: "stalled", Episode: 1, Request: message},
			{Project: "example", Consumption: "stalled", Episode: 1},
			{Project: "example", Consumption: "begun", Episode: 1},
			{Project: "another", Consumption: "stalled", Episode: 1},
			{Project: "example", Consumption: "pending", Episode: 1},
		} {
			id := fmt.Sprintf("d-%026d", i+1)
			states[id] = state
			rule := core.RuleDeliveryStalled
			if state.Consumption == "pending" {
				rule = core.RuleNotBegun
			}
			if err := service.Stalled(tx, core.DeliveryRef{ID: id, Project: state.Project}, rule, testTime); err != nil {
				return err
			}
		}
		states[fmt.Sprintf("d-%026d", 2)] = core.DeliveryState{Project: "example", Consumption: "stalled", Episode: 2}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(delivered) != 0 {
		t.Fatal("published without a live lead")
	}
	// Reconstruct the service to exercise the persisted alert records.
	service = New(service.owned, service.clock, service.deps)
	for range 2 {
		err := store.Update(func(tx *storage.Tx) error {
			at := testTime.Add(time.Second)
			tx.SetNow(at)
			return service.LeadArrived(tx, "example", "successor", at)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(delivered) != 2 || delivered[0] != delivery || delivered[1] != fmt.Sprintf("d-%026d", 5) ||
		events[0].Request == nil || *events[0].Request != message || events[1].Request != nil {
		t.Fatalf("unexpected published alerts: %+v", events)
	}
}

func TestPublishErrorRollsBackAlert(t *testing.T) {
	failure := errors.New("cannot publish")
	publisher := &fakePublisher{
		DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
			return core.DeliveryState{Episode: 1, Consumption: "stalled", Project: "example"}, nil
		},
		PublishAlertFunc: func(*storage.Tx, string, string, core.AlertEvent, time.Time) (string, error) {
			return "", failure
		},
	}
	leads := &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "lead", true, nil
	}}
	store, service := managerStore(t, publisher, leads)
	err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime)
		return service.Stalled(tx, core.DeliveryRef{ID: delivery, Project: "example"}, core.RuleDeliveryStalled, testTime)
	})
	if !errors.Is(err, failure) || len(readAlerts(t, store, service)) != 0 {
		t.Fatalf("publication failure did not roll back: %v", err)
	}
}

func TestQueuedPublicationRejectsMismatchedAlertTuple(t *testing.T) {
	published := false
	publisher := &fakePublisher{
		DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
			return core.DeliveryState{Episode: 1, Consumption: "stalled"}, nil
		},
		PublishAlertFunc: func(*storage.Tx, string, string, core.AlertEvent, time.Time) (string, error) {
			published = true
			return message, nil
		},
	}
	leads := &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "successor", true, nil
	}}
	store, service := managerStore(t, publisher, leads)
	err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime)
		if err := service.Stalled(tx, core.DeliveryRef{ID: delivery, Project: "example"}, core.RuleDeliveryStalled, testTime); err != nil {
			return err
		}
		wrongEpisode := alertRecord{ID: "example-alert", Rule: core.RuleDeliveryStalled,
			Subject: delivery, Episode: 2, RaisedAt: contract.FormatTime(testTime)}
		tx.Change(storage.Change{By: "rule", Name: core.RuleDeliveryStalled})
		return service.owned.In(tx).PutRecord(alertsFamily, []any{core.RuleDeliveryStalled, delivery, uint64(1)}, wrongEpisode)
	})
	if err == nil || !strings.Contains(err.Error(), "queued alert tuple does not match storage key") ||
		published || len(readAlerts(t, store, service)) != 0 {
		t.Fatalf("mismatched queued alert did not roll back before publication: %v", err)
	}
}

func TestLeadArrivedAndDeferredPublicationDoNotDuplicate(t *testing.T) {
	var published int
	publisher := &fakePublisher{
		DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
			return core.DeliveryState{Episode: 1, Consumption: "stalled", Project: "example"}, nil
		},
		PublishAlertFunc: func(*storage.Tx, string, string, core.AlertEvent, time.Time) (string, error) {
			published++
			return message, nil
		},
	}
	leads := &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "successor", true, nil
	}}
	store, service := managerStore(t, publisher, leads)
	err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime)
		if err := service.Stalled(tx, core.DeliveryRef{ID: delivery, Project: "example"}, core.RuleDeliveryStalled, testTime); err != nil {
			return err
		}
		return service.LeadArrived(tx, "example", "successor", testTime)
	})
	if err != nil || published != 1 {
		t.Fatalf("Update error=%v, published=%d", err, published)
	}
}

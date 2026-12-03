package manager

import (
	"errors"
	"fmt"
	"slices"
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

func TestPublishPendingNilTransaction(t *testing.T) {
	var service Service
	if err := service.PublishPending(nil, testTime); err != nil {
		t.Fatalf("PublishPending(nil) = %v, want nil", err)
	}
}

func TestPendingPublicationTransactionModes(t *testing.T) {
	type publication struct {
		delivery string
		at       time.Time
	}
	first := publication{delivery, testTime}
	later := publication{"d-00000000000000000000000002", testTime.Add(time.Second)}
	next := publication{"d-00000000000000000000000003", testTime.Add(2 * time.Second)}
	rollback := errors.New("rollback alert transaction")
	committing := contract.Refuse(contract.CodeStateConflict).Committing()
	for _, tc := range []struct {
		name      string
		explicit  []publication
		result    error
		published []publication
		persisted int
	}{
		{"explicit with later work unrequested", []publication{first}, nil, []publication{first}, 2},
		{"explicit with later work requested", []publication{first, later}, nil, []publication{first, later}, 2},
		{"ordinary commit", nil, nil, []publication{first, later}, 2},
		{"committing refusal", nil, committing, []publication{first, later}, 2},
		{"rollback", nil, rollback, nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var published []publication
			publisher := &fakePublisher{
				DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
					return core.DeliveryState{Episode: 1, Consumption: "stalled", Project: "example"}, nil
				},
				PublishAlertFunc: func(_ *storage.Tx, _, _ string, event core.AlertEvent, at time.Time) (string, error) {
					published = append(published, publication{event.Delivery, at})
					return message, nil
				},
			}
			leads := &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
				return "lead", true, nil
			}}
			store, service := managerStore(t, publisher, leads)
			enqueue := func(tx *storage.Tx, work publication) error {
				return service.Stalled(tx, core.DeliveryRef{ID: work.delivery, Project: "example"}, core.RuleDeliveryStalled, work.at)
			}
			assertPublished := func(want []publication) {
				t.Helper()
				if !slices.Equal(published, want) {
					t.Fatalf("published %v, want %v", published, want)
				}
			}
			err := store.Update(func(tx *storage.Tx) error {
				tx.SetNow(next.at)
				if len(tc.explicit) != 0 {
					defer beginExplicitPublication(tx)()
				}
				for _, work := range []publication{first, later} {
					if err := enqueue(tx, work); err != nil {
						return err
					}
				}
				assertPublished(nil)
				if len(tc.explicit) != 0 {
					if err := service.PublishPending(tx, first.at.Add(time.Millisecond)); err != nil {
						return err
					}
					assertPublished(nil)
					for i, work := range tc.explicit {
						for range 2 {
							if err := service.PublishPending(tx, work.at); err != nil {
								return err
							}
							assertPublished(tc.explicit[:i+1])
						}
					}
				}
				return tc.result
			})
			if err != tc.result {
				t.Fatalf("update returned %v, want %v", err, tc.result)
			}
			assertPublished(tc.published)
			rows := readAlerts(t, store, service)
			if len(rows) != tc.persisted {
				t.Fatalf("persisted %d alerts, want %d", len(rows), tc.persisted)
			}
			for _, row := range rows {
				wantMessage := slices.ContainsFunc(tc.published, func(work publication) bool {
					return work.delivery == row.Subject
				})
				if (row.Message != nil) != wantMessage || row.Message != nil && *row.Message != message {
					t.Fatalf("unexpected message for %s: %+v", row.Subject, row)
				}
			}

			published = nil
			err = store.Update(func(tx *storage.Tx) error {
				tx.SetNow(next.at)
				if err := service.PublishPending(tx, later.at); err != nil {
					return err
				}
				assertPublished(nil)
				return enqueue(tx, next)
			})
			if err != nil {
				t.Fatal(err)
			}
			assertPublished([]publication{next})
		})
	}
}

package manager

import (
	"errors"
	"fmt"
	"reflect"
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

// workPublisher is the production publisher kind: it tracks work episodes, so
// the queued-alert path runs its delivery checks.
type workPublisher struct{ *fakePublisher }

func (workPublisher) WorkStallState(*storage.Tx, string) (uint64, bool, bool, error) {
	return 0, false, false, errors.New("an away note has no work episode")
}

// Risk (FR-002, NFR-005): an away note raised with no live lead is dropped,
// reads its session subject as a delivery (failing every lead arrival), goes
// to another project's lead, or is published again by a later arrival or a
// restart.
func TestAwayNoteIsRetainedAndPublishedOnce(t *testing.T) {
	type sent struct {
		project, to string
		event       core.AlertEvent
	}
	var published []sent
	publisher := workPublisher{&fakePublisher{
		DeliveryStateFunc: func(_ *storage.Tx, id string) (core.DeliveryState, error) {
			return core.DeliveryState{}, fmt.Errorf("delivery state read for %s", id)
		},
		PublishAlertFunc: func(_ *storage.Tx, project, to string, event core.AlertEvent, _ time.Time) (string, error) {
			published = append(published, sent{project, to, event})
			return message, nil
		},
	}}
	lead := ""
	var asked []time.Time
	leads := &fakeLeads{LiveLeadAtFunc: func(_ *storage.Tx, _ string, at time.Time) (string, bool, error) {
		asked = append(asked, at)
		return lead, lead != "", nil
	}}
	store, service := managerStore(t, publisher, leads)
	arrive := func(project, session string) {
		t.Helper()
		if err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(testTime.Add(2 * time.Hour))
			return service.LeadArrived(tx, project, session, tx.Now())
		}); err != nil {
			t.Fatal(err)
		}
	}
	restart := func() {
		t.Helper()
		if err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(testTime.Add(3 * time.Hour))
			return service.PublishOpenAlerts(tx, tx.Now())
		}); err != nil {
			t.Fatal(err)
		}
	}
	openAwayNote(t, store, service, awayView("example", "worker"), 1, testTime)
	restart()
	arrive("another", "another-lead")
	if len(published) != 0 {
		t.Fatalf("published without a live lead of the project: %+v", published)
	}
	// The worker has returned by now: the note is published all the same.
	arrive("example", "successor")
	at := contract.FormatTime
	want := sent{"example", "successor", core.AlertEvent{Rule: "session_away", Episode: 1, Session: awaySession,
		Away: &core.AwayNote{Project: "example", Role: "worker", Since: at(testTime), HeldUntil: at(testTime.Add(72 * time.Hour))}}}
	if len(published) != 1 || !reflect.DeepEqual(published[0], want) {
		t.Fatalf("published on lead arrival = %+v, want %+v", published, want)
	}
	lead = "successor"
	arrive("example", "successor")
	restart()
	restart()
	if records := readAlerts(t, store, service); len(published) != 1 || len(records) != 1 || records[0].Message == nil || *records[0].Message != message {
		t.Fatalf("published %d times, records %+v", len(published), records)
	}
	// A live lead gets the next episode's note at the lapse's commit, chosen at
	// the lapse time.
	asked = nil
	since := testTime.Add(4 * time.Hour)
	openAwayNote(t, store, service, awayView("example", "worker"), 2, since)
	if len(published) != 2 || published[1].to != "successor" || published[1].event.Episode != 2 || len(asked) != 1 || !asked[0].Equal(since) {
		t.Fatalf("published at commit = %+v, lead asked at %v", published, asked)
	}
}

// Risk (IC-03): a lead that goes away opens a second absence at a restart or
// loses its own note; its return leaves the absence open.
func TestAwayLeadOpensOneAbsenceAndGetsItsOwnNote(t *testing.T) {
	var published []string
	publisher := &fakePublisher{
		DeliveryStateFunc: func(_ *storage.Tx, id string) (core.DeliveryState, error) {
			return core.DeliveryState{}, fmt.Errorf("delivery state read for %s", id)
		},
		PublishAlertFunc: func(_ *storage.Tx, _, to string, event core.AlertEvent, _ time.Time) (string, error) {
			published = append(published, fmt.Sprintf("%s/%d to %s", event.Rule, event.Episode, to))
			return message, nil
		},
	}
	store, service := managerStore(t, publisher, &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "", false, nil // the only lead is the away session
	}})
	absence := func() (a leadAbsence) {
		t.Helper()
		if err := store.View(func(tx *storage.Tx) (err error) {
			a, err = service.absence(tx, "example")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return a
	}
	update := func(at time.Time, fn func(tx *storage.Tx) error) {
		t.Helper()
		if err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(at)
			return fn(tx)
		}); err != nil {
			t.Fatal(err)
		}
	}
	// The lapse, as membership runs it: the note, then the departure. The hold's
	// end reports no departure (membership TestAdvanceAppliesEachTransitionAtItsOwnTime).
	lapse := func(episode uint64, since time.Time) {
		update(since, func(tx *storage.Tx) error {
			if err := service.OpenAwayNote(tx, awayView("example", "lead"), episode, since, since.Add(72*time.Hour)); err != nil {
				return err
			}
			return service.LeadDeparted(tx, "example", since)
		})
	}
	lapse(1, testTime)
	update(testTime.Add(time.Hour), func(tx *storage.Tx) error { return service.PublishOpenAlerts(tx, tx.Now()) }) // a restart while away
	if a := absence(); a.Episode != 1 || a.Since != contract.FormatTime(testTime) || a.Outcome != nil || len(published) != 0 {
		t.Fatalf("absence while the lead is away = %+v, published %v", a, published)
	}
	update(testTime.Add(2*time.Hour), func(tx *storage.Tx) error { return service.LeadArrived(tx, "example", awaySession, tx.Now()) })
	if a := absence(); a.Episode != 1 || a.Outcome == nil || *a.Outcome != "ended" || !slices.Equal(published, []string{"session_away/1 to " + awaySession}) {
		t.Fatalf("absence after the return = %+v, published %v", a, published)
	}
	lapse(2, testTime.Add(3*time.Hour))
	if a := absence(); a.Episode != 2 || a.Outcome != nil {
		t.Fatalf("absence after the second lapse = %+v", a)
	}
}

// Risk (WP10, lead ruling m-z1s48k0yb0k63ukot9cqxvm62g): retained away notes
// reach the arriving lead in random session-id order, so the lead's inbox and
// the vectors that read it change from run to run. They are published by the
// time each session went away, then by session id.
func TestRetainedAwayNotesPublishBySinceThenSession(t *testing.T) {
	var published []string
	publisher := workPublisher{&fakePublisher{
		DeliveryStateFunc: func(_ *storage.Tx, id string) (core.DeliveryState, error) {
			return core.DeliveryState{}, fmt.Errorf("delivery state read for %s", id)
		},
		PublishAlertFunc: func(_ *storage.Tx, _, _ string, event core.AlertEvent, _ time.Time) (string, error) {
			published = append(published, event.Session)
			return message, nil
		},
	}}
	store, service := managerStore(t, publisher, &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "", false, nil
	}})
	// Session ids run opposite to the lapse times, so key order is the reverse
	// of the wanted order; the last two lapse at the same instant.
	const n = 8
	var want []string
	for i := range n {
		id := fmt.Sprintf("s-%026d", n-i)
		since := testTime.Add(time.Duration(min(i, n-2)) * time.Minute)
		view := awayView("example", "worker")
		view.ID = id
		openAwayNote(t, store, service, view, 1, since)
		want = append(want, id)
	}
	want[n-2], want[n-1] = want[n-1], want[n-2] // equal times: the lower session id first
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime.Add(2 * time.Hour))
		return service.LeadArrived(tx, "example", "successor", tx.Now())
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(published, want) {
		t.Fatalf("published order %v, want %v", published, want)
	}
}

// Risk (WP10 round 2, lead ruling m-oxnb97be7bnymzmg9wfr97hwbr): stall and
// commitment alerts waiting for a lead reach it in random record-id order.
// Every waiting alert is sorted once: request rules before commitments, then
// rule, the alert's own time and subject id.
func TestWaitingAlertsPublishInOneFixedOrder(t *testing.T) {
	var published []string
	publisher := &fakePublisher{
		DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
			return core.DeliveryState{Project: "example", Consumption: "stalled", Episode: 1}, nil
		},
		PublishAlertFunc: func(_ *storage.Tx, _, _ string, event core.AlertEvent, _ time.Time) (string, error) {
			published = append(published, event.Delivery+event.Commitment)
			return message, nil
		},
	}
	store, service := managerStore(t, publisher, &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "", false, nil
	}})
	service.deps.Members = &fakeMembers{} // a ladder alert reads its recipient's session for the command (D108)
	// Ids run opposite to the times, so key order is the reverse of the wanted
	// order; in each family the last two share an instant.
	const n = 4
	var stalls, commitments []string
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime)
		for i := range n {
			at := testTime.Add(time.Duration(min(i, n-2)) * time.Minute)
			d, cm := fmt.Sprintf("d-%026d", n-i), fmt.Sprintf("cm-%026d", n-i)
			stalls, commitments = append(stalls, d), append(commitments, cm)
			if err := service.Stalled(tx, core.DeliveryRef{ID: d, Project: "example"}, core.RuleDeliveryStalled, at); err != nil {
				return err
			}
			entered := contract.FormatTime(at)
			r := commitmentRecord{commitmentFields: commitmentFields{Project: "example", Owner: commitmentOwner{Role: "reviewer"},
				Statement: "Example statement.", Tracks: []string{}, CreatedBy: "operator", State: "active",
				Ladder: commitmentLadder{Stage: "quiet", Episode: 1, ClockStart: entered, DueAt: &entered, EnteredAt: &entered,
					LeadAlert: &leadAlert{Rule: core.RuleCommitmentQuiet}}}}
			r.ID = cm
			tx.Change(storage.Change{By: "rule", Name: core.RuleCommitmentQuiet})
			if err := service.owned.In(tx).PutRecord(commitmentsFamily, []any{"example", cm}, r); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	want := append(stalls, commitments...)
	want[n-2], want[n-1], want[2*n-2], want[2*n-1] = want[n-1], want[n-2], want[2*n-1], want[2*n-2] // equal times: the lower id first
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime.Add(time.Hour))
		return service.LeadArrived(tx, "example", "successor", tx.Now())
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(published, want) {
		t.Fatalf("published order %v, want %v", published, want)
	}
}

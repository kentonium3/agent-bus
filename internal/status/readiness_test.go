package status

import (
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestReadinessFreshnessAndNotifications(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("status"), nil, Deps{})
	handler := service.Ops()[0]
	if err := store.View(func(tx *storage.Tx) error {
		notified, err := service.LastNotified(tx, testSession)
		if err != nil {
			return err
		}
		view, err := service.Readiness(tx, testSession, testTime)
		if notified != nil || view != (core.ReadinessView{}) {
			t.Error("new session has observation data")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	received := testTime.Add(time.Minute)
	result, _ := report(t, store, handler, observationBody(1, wakeNotification, "notified", testTime), received)
	if result["readiness"].(*core.ReadinessView) != nil {
		t.Fatal("notification created readiness")
	}
	_, wrote := report(t, store, handler, observationBody(2, wakeNotification, "notified", testTime), received.Add(time.Second))
	if wrote {
		t.Fatal("equal-time notification changed the record")
	}
	report(t, store, handler, observationBody(3, wakeReadiness, "not_ready", testTime), received)
	if err := store.View(func(tx *storage.Tx) error {
		notified, err := service.LastNotified(tx, testSession)
		if err != nil {
			return err
		}
		if notified == nil || !notified.Equal(received) {
			t.Errorf("LastNotified = %v, want received_at %v", notified, received)
		}
		boundary := received.Add(30 * time.Second)
		for _, delta := range []time.Duration{-time.Nanosecond, 0, time.Nanosecond} {
			view, err := service.Readiness(tx, testSession, boundary.Add(delta))
			if err != nil {
				return err
			}
			if view.Value == nil || *view.Value != "not_ready" ||
				view.ObservedAt == nil || *view.ObservedAt != contract.FormatTime(testTime) ||
				view.ReceivedAt == nil || *view.ReceivedAt != contract.FormatTime(received) ||
				view.Fresh != (delta < 0) {
				t.Errorf("freshness delta %v: %+v", delta, view)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestReadinessForLaunchRequiresStoredConfirmation(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("status"), nil, Deps{})
	const (
		current = "l-00000000000000000000000001"
		old     = "l-00000000000000000000000002"
	)
	for _, tc := range []struct {
		value, launch string
		current       bool
	}{
		{"ready", "", false}, // Older format-3 observations are readable.
		{"ready", old, false},
		{"ready", current, true},
		{"not_ready", "", true},
	} {
		if err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(testTime)
			tx.Change(storage.Change{By: "command", Name: observationReport})
			return service.owned.In(tx).PutRecord(observationsFamily, []any{testSession, wakeReadiness}, observationRecord{
				ID: testSession + "/" + wakeReadiness, Source: testSession, ReceivedAt: contract.FormatTime(testTime),
				ContentSHA256: strings.Repeat("a", 64), LaunchID: tc.launch,
				wakeObservation: wakeObservation{ObservationID: "o-00000000000000000000000001",
					Subject: wakeReadiness, Value: tc.value, ObservedAt: contract.FormatTime(testTime), IntervalSeconds: 10},
			})
		}); err != nil {
			t.Fatal(err)
		}
		if err := store.View(func(tx *storage.Tx) error {
			view, err := service.ReadinessForLaunch(tx, testSession, current, testTime)
			if got := view.Fresh && view.Value != nil && *view.Value == tc.value; got != tc.current {
				t.Errorf("readiness %q, launch %q = %+v, want usable=%v", tc.value, tc.launch, view, tc.current)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
}

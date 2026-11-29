package status

import (
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestReadinessFreshnessAndNotifications(t *testing.T) {
	store := tempStore(t, Families(), nil)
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

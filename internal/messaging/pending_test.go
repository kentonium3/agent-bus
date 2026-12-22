package messaging

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestPendingBeforeGroups(t *testing.T) {
	f := newWorkTest(t)
	before := exampleTime.Add(-PendingStallAfter)
	oldest := before.Add(-time.Second)
	working := f.sessions[otherID]
	working.State = "working"
	f.sessions[otherID] = working
	// Risk: an away recipient is nagged as if it were present (D109): like gone, it is not grouped.
	for i, state := range []string{"gone", "left", "retired", "away"} {
		id := exampleID('s', 5+i)
		f.sessions[id] = core.SessionView{ID: id, State: state}
	}
	missing := exampleID('s', 9)
	calls := map[string]int{}
	members := f.service.deps.Members.(*fakeMembers)
	session := members.SessionFunc
	members.SessionFunc = func(tx *storage.Tx, id string) (core.SessionView, bool, error) {
		calls[id]++
		return session(tx, id)
	}

	f.update(func(tx *storage.Tx) error {
		for i, entry := range []struct {
			recipient string
			at        time.Time
			handing   bool
		}{
			{workerID, oldest, true},
			{workerID, before.Add(-time.Millisecond), false},
			{workerID, before, false},
			{workerID, before.Add(time.Second), false},
			{otherID, oldest, false},
			{leadID, before.Add(-time.Millisecond), false},
			{exampleID('s', 5), oldest, false},
			{exampleID('s', 6), oldest, false},
			{exampleID('s', 7), oldest, false},
			{exampleID('s', 8), oldest, false},
			{missing, oldest, false},
			{missing, oldest, false},
		} {
			tx.SetNow(entry.at)
			m := messageRecord{RecordMeta: storage.RecordMeta{ID: exampleID('m', i+1)}, Sequence: uint64(i + 1)}
			ref, err := f.service.createDelivery(tx, m, entry.recipient)
			if err != nil {
				return err
			}
			if entry.handing {
				d := mustLoadWP10Delivery(t, f, tx, ref.ID)
				d.Handover = "handing"
				d.HandoverEpoch = 1
				d.HandoverLease = &handoverLease{Holder: entry.recipient, HandoverEpoch: 1, Deadline: contract.FormatTime(exampleTime)}
				if err := f.service.saveDelivery(tx, &d); err != nil {
					return err
				}
			}
		}
		return nil
	})

	want := []PendingGroup{
		{Session: workerID, Project: exampleProject, Role: "worker", Count: 2, Oldest: oldest},
		{Session: otherID, Project: exampleProject, Role: "worker", Count: 1, Oldest: oldest},
		{Session: leadID, Project: exampleProject, Role: "lead", Count: 1, Oldest: before.Add(-time.Millisecond)},
	}
	f.view(func(tx *storage.Tx) error {
		got, err := f.service.PendingBefore(tx, before)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("PendingBefore = %+v, %v, want %+v", got, err, want)
		}
		if len(calls) != 8 {
			t.Fatalf("looked up %d recipients, want 8", len(calls))
		}
		for _, count := range calls {
			if count != 1 {
				t.Fatalf("recipient looked up %d times, want once", count)
			}
		}
		return nil
	})
}

func TestPendingSinceOmitted(t *testing.T) {
	for _, consumption := range []string{"pending", "withdrawn"} {
		t.Run(consumption, func(t *testing.T) {
			f := newWorkTest(t)
			_, id := f.assign(nil)
			if consumption == "withdrawn" {
				f.update(func(tx *storage.Tx) error {
					tx.SetNow(exampleTime.Add(time.Minute))
					d := mustLoadWP10Delivery(t, f, tx, id)
					d.Consumption = consumption
					return f.service.saveDelivery(tx, &d)
				})
			}
			f.view(func(tx *storage.Tx) error {
				raw, found, err := f.service.owned.In(tx).Get("deliveries", []any{id})
				if err != nil || !found || bytes.Contains(raw, []byte(`"pending_since":`)) {
					t.Errorf("expected %s delivery without pending_since: %s, %v", consumption, raw, err)
				}
				return nil
			})
		})
	}
}

func TestPendingBeforeAgesFromDefer(t *testing.T) {
	f := newWorkTest(t)
	_, id := f.assign(nil)
	f.begin(id)
	deferred := exampleTime.Add(time.Minute)
	f.update(func(tx *storage.Tx) error {
		// Seed D5 directly because this slice has no work.defer handler.
		d := mustLoadWP10Delivery(t, f, tx, id)
		d.enterPending(deferred)
		tx.SetNow(deferred)
		return f.service.saveDelivery(tx, &d)
	})
	assertPendingAge(f, id, deferred, false)
}

func assertPendingAge(f *workTest, id string, want time.Time, populated bool) {
	f.view(func(tx *storage.Tx) error {
		raw, _, err := f.service.owned.In(tx).Get("deliveries", []any{id})
		if err != nil || bytes.Contains(raw, []byte(`"pending_since":`)) != populated ||
			(populated && !bytes.Contains(raw, []byte(`"pending_since":"`+contract.FormatTime(want)+`"`))) {
			f.t.Errorf("pending_since for age %v (populated %t): %s, %v", want, populated, raw, err)
		}
		expected := []PendingGroup{{Session: workerID, Project: exampleProject, Role: "worker", Count: 1, Oldest: want}}
		got, err := f.service.PendingBefore(tx, want.Add(time.Millisecond))
		if err != nil || !slices.Equal(got, expected) {
			f.t.Errorf("pending after %v: %+v, %v", want, got, err)
		}
		return nil
	})
}

func TestPendingSinceHandoverReopen(t *testing.T) {
	f := newWorkTest(t)
	root := t.TempDir()
	use := func(store *storage.Store, err error) {
		if err != nil {
			t.Fatal(err)
		}
		f.store, f.service.owned = store, store.Owner("messaging")
	}
	use(storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, Families(), nil))
	defer func() { _ = f.store.Close() }()
	reopen := func() {
		if err := f.store.Close(); err != nil {
			t.Fatal(err)
		}
		use(storage.Open(root, Families(), storage.Options{}))
	}
	_, id := f.assign(nil)
	legacy := exampleTime.Add(-time.Minute)
	f.update(func(tx *storage.Tx) error {
		tx.SetNow(legacy)
		return f.service.owned.In(tx).PutRecord("deliveries", []any{id}, struct {
			deliveryRecord
			PendingSince string `json:"pending_since,omitempty"`
		}{deliveryRecord: mustLoadWP10Delivery(t, f, tx, id)})
	})
	assertPendingAge(f, id, legacy, false)
	f.update(func(tx *storage.Tx) error {
		d := mustLoadWP10Delivery(t, f, tx, id)
		d.Handover = "handed"
		return f.service.saveDelivery(tx, &d)
	})
	reopen()
	assertPendingAge(f, id, legacy, true)
	f.begin(id)
	f.update(func(tx *storage.Tx) error {
		_, err := f.service.StallHeldBy(tx, workerID, exampleTime)
		return err
	})
	f.messagingTest.ok("message.reconcile", principal(workerID, "reconcile"), reconcileBody(id, "safe_to_retry", data{"kind": "holder_no_effect"}), nil)
	reopen()
	assertPendingAge(f, id, exampleTime, false)
}

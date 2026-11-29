package messaging

import (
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
	for i, state := range []string{"gone", "left", "retired"} {
		id := exampleID('s', 5+i)
		f.sessions[id] = core.SessionView{ID: id, State: state}
	}
	missing := exampleID('s', 8)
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
		if len(calls) != 7 {
			t.Fatalf("looked up %d recipients, want 7", len(calls))
		}
		for _, count := range calls {
			if count != 1 {
				t.Fatalf("recipient looked up %d times, want once", count)
			}
		}
		return nil
	})
}

func TestPendingBeforeAgesFromDefer(t *testing.T) {
	f := newWorkTest(t)
	_, id := f.assign(nil)
	f.begin(id)
	deferred := exampleTime.Add(time.Minute)
	f.update(func(tx *storage.Tx) error {
		// Seed D5 directly because this slice has no work.defer handler.
		d := mustLoadWP10Delivery(t, f, tx, id)
		d.Consumption, d.Claim = "pending", nil
		tx.SetNow(deferred)
		return f.service.saveDelivery(tx, &d)
	})
	f.view(func(tx *storage.Tx) error {
		groups, err := f.service.PendingBefore(tx, deferred)
		if err != nil || groups == nil || len(groups) != 0 {
			t.Fatalf("PendingBefore at defer time = %+v, %v, want empty slice", groups, err)
		}
		groups, err = f.service.PendingBefore(tx, deferred.Add(time.Millisecond))
		want := []PendingGroup{{Session: workerID, Project: exampleProject, Role: "worker", Count: 1, Oldest: deferred}}
		if err != nil || !slices.Equal(groups, want) {
			t.Fatalf("PendingBefore after defer time = %+v, %v, want %+v", groups, err, want)
		}
		return nil
	})
}

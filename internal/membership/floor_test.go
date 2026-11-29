package membership

import (
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestRestartFloorValues(t *testing.T) {
	s, store := sessionStore(t)
	ready := exampleTime.Add(3 * time.Minute)
	floor := ready.Add(90 * time.Second)
	expired := seedSession(t, s, store, 1, "idle", "worker", ready.Add(-time.Second))
	short := seedSession(t, s, store, 2, "working", "worker", ready.Add(time.Second))
	far := seedSession(t, s, store, 3, "idle", "worker", floor.Add(time.Second))
	gone := seedSession(t, s, store, 4, "gone", "worker", ready.Add(-time.Second))
	mustUpdate(t, store, ready, func(tx *storage.Tx) error { return s.RestartFloor(tx, ready.Add(400*time.Microsecond)) })
	mustView(t, store, func(tx *storage.Tx) error {
		var want []core.Due
		for _, test := range []struct {
			id, state string
			deadline  time.Time
			moved     bool
		}{
			{expired, "idle", floor, true},
			{short, "working", floor, true},
			{far, "idle", floor.Add(time.Second), false},
			{gone, "gone", ready.Add(-time.Second), false},
		} {
			r := readSession(t, s, tx, test.id)
			change, revision := "example.command", uint64(1)
			if test.moved {
				change, revision = core.RuleSessionLeaseFloor, 2
			}
			if r.State != test.state || r.LeaseDeadline != contract.FormatTime(test.deadline) ||
				r.LastChange.Name != change || r.Revision != revision {
				t.Fatalf("session %q after floor = %#v", test.id, r)
			}
			if r.live() {
				want = append(want, core.Due{Deadline: test.deadline, Rule: core.RuleSessionLease, Subject: r.ID, Owner: "membership"})
			}
			if r.State == "idle" {
				at, err := s.IdleSince(tx, r.ID)
				if err != nil || at == nil || !at.Equal(exampleTime) {
					t.Fatalf("idle since for %q = %v, %v", r.ID, at, err)
				}
			}
		}
		retirement := ready.Add(-time.Second + 7*24*time.Hour)
		want = append(want, core.Due{Deadline: retirement, Rule: core.RuleRetirement, Subject: gone, Owner: "membership"})
		slices.SortFunc(want, core.CompareDue)
		return checkDue(s, tx, retirement, want...)
	})
}

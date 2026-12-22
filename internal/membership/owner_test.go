package membership

import (
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Risk (FR-008, R-16 item 10): a commitment created for an owner whose holder
// is away starts its clock, or one whose owner is vacant, past its hold or
// covered by a live holder starts paused. The answer is the effective state,
// so a lapse or a hold end the sweeper has not applied yet still counts.
func TestOwnerAwayIsAnActualAwayHolderAndNoLiveOne(t *testing.T) {
	s, store := sessionStore(t)
	s.deps.Policies.(*fakePolicies).RoleFunc = func(*storage.Tx, string, string) (core.RoleEntry, bool, error) {
		return core.RoleEntry{}, true, nil
	}
	lease := exampleTime.Add(10 * time.Second)
	away := seedSession(t, s, store, 1, "away", "lead", lease)
	seedSession(t, s, store, 2, "idle", "worker", lease)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		for id, bound := range map[string]*string{"away-seat": &away, "vacant-seat": nil} {
			if err := s.saveSeat(tx, seatRecord{RecordMeta: storage.RecordMeta{ID: id}, seatConfiguration: seatConfiguration{
				Project: exampleProject, Role: "lead", Machine: "example-machine", Backend: "terminal", Provider: "claude_code"},
				State: map[bool]string{true: "vacant", false: "uncertain"}[bound == nil], BoundSession: bound}); err != nil {
				return err
			}
		}
		return nil
	})
	check := func(name, role, seat string, at time.Time, want bool) {
		t.Helper()
		mustView(t, store, func(tx *storage.Tx) error {
			got, err := s.OwnerAway(tx, exampleProject, role, seat, at)
			if err == nil && got != want {
				t.Errorf("%s: owner away = %t, want %t", name, got, want)
			}
			return err
		})
	}
	check("away holder of the role", "lead", "", lease.Add(time.Second), true)
	check("hold ended, not yet swept", "lead", "", lease.Add(AwayHold), false)
	check("live holder", "worker", "", lease.Add(-time.Second), false)
	check("lease lapsed, not yet swept", "worker", "", lease, true)
	check("no holder", "reviewer", "", lease, false)
	check("seat bound to an away session", "", "away-seat", lease.Add(time.Second), true)
	check("seat with no bound session", "", "vacant-seat", lease.Add(time.Second), false)
	mustView(t, store, func(tx *storage.Tx) error {
		got, err := s.OwnerAway(tx, "other-project", "lead", "", lease.Add(time.Second))
		if err == nil && got {
			t.Error("another project's away holder counted")
		}
		return err
	})
	seedSession(t, s, store, 3, "idle", "lead", lease.Add(time.Hour))
	check("away holder beside a live one", "lead", "", lease.Add(time.Second), false)
}

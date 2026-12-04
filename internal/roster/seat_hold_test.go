package roster

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

type seatHoldRead func(*storage.Tx, string) (string, bool, error)

func (f seatHoldRead) SeatHold(tx *storage.Tx, session string) (string, bool, error) {
	return f(tx, session)
}

func TestSeatAssignmentRechecksHold(t *testing.T) {
	store := storagetest.TempStore(t, nil, nil)
	seat, ready := "example-seat", "ready"
	session := exampleSession(1, "idle")
	session.Seat = &seat
	role := core.RoleEntry{Capacity: 1}
	opts := core.EligibilityOptions{Session: session, AllowNotWakeReady: true}
	var held, unreadable bool
	var assignmentTx *storage.Tx
	service := New(nil, nil, Deps{
		Roles: &fakeRoles{RoleFunc: func(*storage.Tx, string, string) (core.RoleEntry, bool, error) {
			return role, true, nil
		}},
		Load: &fakeLoad{OpenObligationsFunc: func(*storage.Tx, string) (int, error) { return 0, nil }},
		Sessions: &fakeSessions{AgentFunc: func(_ *storage.Tx, id string) (core.AgentView, error) {
			return exampleAgent(id), nil
		}},
		Readiness: &fakeReadiness{ReadinessFunc: func(*storage.Tx, string, time.Time) (core.ReadinessView, error) {
			return core.ReadinessView{Value: &ready, Fresh: true}, nil
		}},
		Standing: effectiveStandingFake(func(*storage.Tx, string) (bool, []string, error) {
			return true, []string{"work"}, nil
		}),
		Holds: seatHoldRead(func(tx *storage.Tx, id string) (string, bool, error) {
			if id != session.ID || assignmentTx != nil && assignmentTx != tx {
				t.Fatal("seat hold lookup used a different session or transaction")
			}
			switch {
			case unreadable:
				return "", false, errors.New("unreadable hold")
			case held:
				return "paused", true, nil
			default:
				return "ready", false, nil
			}
		}),
	})
	if err := store.View(func(tx *storage.Tx) error {
		view, reasons, err := service.evaluate(tx, rosterTime, role, opts)
		if err != nil || len(reasons) != 0 || view.Seat == nil || view.Seat.ID != seat || view.Seat.State != "ready" {
			t.Fatalf("initial roster candidate = %+v, %v, %v", view, reasons, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	assign := func(want []string, wantError bool) {
		t.Helper()
		if err := store.Update(func(tx *storage.Tx) error {
			assignmentTx = tx
			got, err := service.Check(tx, session.Project, session.ID, opts)
			if (err != nil) != wantError || !slices.Equal(got, want) {
				t.Fatalf("assignment = %v, %v, want %v, error=%v", got, err, want, wantError)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	held = true
	assign([]string{"seat_paused"}, false)
	unreadable = true
	assign(nil, true)
	held, unreadable = false, false
	assign(nil, false)
}

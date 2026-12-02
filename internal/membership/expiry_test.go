package membership

import (
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestLeaseAndRetirementTransitionsMatch(t *testing.T) {
	var byRequest, bySweep sessionRecord
	for _, sweep := range []bool{false, true} {
		s, store := sessionStore(t)
		deadline := exampleTime.Add(10 * time.Second)
		id := seedSession(t, s, store, 1, "idle", "worker", deadline.Add(900*time.Microsecond))
		s.deps.Policies.(*fakePolicies).CurrentFunc = func(*storage.Tx, string) (core.PolicyView, bool, error) {
			return core.PolicyView{Expiry: core.Expiry{SessionLeaseSeconds: 10, RetirementSeconds: 20}}, true, nil
		}
		calls := 0
		s.deps.Holds.(*fakeHolds).StallHeldByFunc = func(_ *storage.Tx, got string, at time.Time) ([]contract.Effect, error) {
			calls++
			if got != id || !at.Equal(deadline) {
				t.Fatalf("stall = %q at %v", got, at)
			}
			return nil, nil
		}
		retirement := deadline.Add(20 * time.Second)
		if sweep {
			mustUpdate(t, store, retirement, func(tx *storage.Tx) error {
				if err := s.Apply(tx, core.Due{Deadline: deadline, Rule: core.RuleSessionLease, Subject: id}); err != nil {
					return err
				}
				if err := s.Apply(tx, core.Due{Deadline: retirement, Rule: core.RuleRetirement, Subject: id}); err != nil {
					return err
				}
				other := readSession(t, s, tx, id)
				other.ID = exampleID('s', 2)
				return s.saveSession(tx, &other)
			})
		} else {
			requireRefusal(t, runUpdate(store, retirement, func(tx *storage.Tx) error {
				_, err := s.Authorize(tx, id, retirement)
				return err
			}), contract.CodeNotMember, true)
		}
		mustView(t, store, func(tx *storage.Tx) error {
			r := readSession(t, s, tx, id)
			if r.State != "retired" || r.Presence != "idle" || r.RetireDeadline == nil ||
				*r.RetireDeadline != contract.FormatTime(retirement) || calls != 1 {
				t.Fatalf("terminal session = %#v, stall calls = %d", r, calls)
			}
			if sweep {
				bySweep = r
				if got := readSession(t, s, tx, exampleID('s', 2)).LastChange.Name; got != "example.command" {
					t.Fatalf("later write attributed to %q", got)
				}
			} else {
				byRequest = r
			}
			return checkDue(s, tx, retirement)
		})
	}
	if !reflect.DeepEqual(byRequest, bySweep) {
		t.Fatalf("request transition %#v differs from sweep %#v", byRequest, bySweep)
	}
}

func TestExpiryRejectsInvalidState(t *testing.T) {
	s, store := sessionStore(t)
	g := generation(t, store)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		if _, err := s.endLease(tx, &sessionRecord{State: "gone"}, exampleTime, false); err == nil {
			t.Error("expired a gone session")
		}
		if err := s.retire(tx, &sessionRecord{State: "idle"}, exampleTime); err == nil {
			t.Error("retired an idle session through the retirement rule")
		}
		return nil
	})
	if actual := generation(t, store); actual != g {
		t.Fatalf("generation = %d, want %d", actual, g)
	}
}

func TestSeatStopUsesEffectiveLeaseEnd(t *testing.T) {
	for _, name := range []string{"early", "late"} {
		t.Run(name, func(t *testing.T) {
			s, store := sessionStore(t)
			deadline := exampleTime.Add(time.Minute)
			stoppedAt, ended := deadline.Add(time.Second), deadline
			if name == "early" {
				stoppedAt = deadline.Add(-time.Second)
				ended = stoppedAt
			}
			id := seedSession(t, s, store, 1, "idle", "worker", deadline)
			s.deps.Policies.(*fakePolicies).CurrentFunc = func(*storage.Tx, string) (core.PolicyView, bool, error) {
				return core.PolicyView{Expiry: core.Expiry{RetirementSeconds: 20}}, true, nil
			}
			var stalledAt time.Time
			s.deps.Holds.(*fakeHolds).StallHeldByFunc = func(_ *storage.Tx, got string, at time.Time) ([]contract.Effect, error) {
				if got != id {
					t.Fatalf("stalled session %s, want %s", got, id)
				}
				stalledAt = at
				return nil, nil
			}
			mustUpdate(t, store, stoppedAt, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, id)
				_, err := s.endLease(tx, &r, stoppedAt, true)
				return err
			})
			mustView(t, store, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, id)
				if r.State != "gone" || r.LeaseDeadline != contract.FormatTime(ended) || r.RetireDeadline == nil ||
					*r.RetireDeadline != contract.FormatTime(ended.Add(20*time.Second)) || !stalledAt.Equal(ended) {
					t.Fatalf("want lease end and stall at %s, got %+v, stall at %s", ended, r, stalledAt)
				}
				return nil
			})
		})
	}
}

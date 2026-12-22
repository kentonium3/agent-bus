package membership

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// awayRecorder records every effect a session transition has outside the
// session record, with its effective time. It stands in for manager (the lead
// and away hooks) and messaging (the work holds).
type awayRecorder struct {
	*fakeHolds
	calls []string
}

func (a *awayRecorder) note(name, id string, at time.Time) error {
	a.calls = append(a.calls, fmt.Sprintf("%s %s @%s", name, id, contract.FormatTime(at)))
	return nil
}
func (a *awayRecorder) HoldAway(_ *storage.Tx, id string, at time.Time) error {
	return a.note("hold_away", id, at)
}
func (a *awayRecorder) HoldReturn(_ *storage.Tx, id string, at time.Time) error {
	return a.note("hold_return", id, at)
}
func (a *awayRecorder) NoteAssigneeGone(_ *storage.Tx, id string, at time.Time) error {
	return a.note("assignee_gone", id, at)
}
func (a *awayRecorder) NoteAssigneeReturn(_ *storage.Tx, id string, at time.Time) error {
	return a.note("assignee_return", id, at)
}

type awayLeadHook struct{ *awayRecorder }

func (h awayLeadHook) LeadArrived(_ *storage.Tx, _, id string, at time.Time) error {
	return h.note("lead_arrived", id, at)
}
func (h awayLeadHook) LeadDeparted(_ *storage.Tx, project string, at time.Time) error {
	return h.note("lead_departed", project, at)
}
func (h awayLeadHook) SessionAway(_ *storage.Tx, view core.SessionView, episode uint64, at time.Time) error {
	return h.note(fmt.Sprintf("session_away(%s,%d)", view.State, episode), view.ID, at)
}
func (h awayLeadHook) SessionBack(_ *storage.Tx, view core.SessionView, at time.Time) error {
	return h.note(fmt.Sprintf("session_back(%s)", view.State), view.ID, at)
}

var (
	_ AwayHolds     = (*awayRecorder)(nil)
	_ AssigneeHolds = (*awayRecorder)(nil)
	_ AwayHook      = awayLeadHook{}
)

// awayStore is sessionStore with the recorder wired as holds and lead hook,
// a 10-second lease and a 20-second retirement window.
func awayStore(t *testing.T) (*Service, *storage.Store, *awayRecorder) {
	t.Helper()
	s, store := sessionStore(t)
	rec := &awayRecorder{fakeHolds: s.deps.Holds.(*fakeHolds)}
	rec.StallHeldByFunc = func(_ *storage.Tx, id string, at time.Time) ([]contract.Effect, error) {
		return nil, rec.note("stall", id, at)
	}
	s.deps.Holds, s.deps.LeadHook = rec, awayLeadHook{rec}
	s.deps.Policies.(*fakePolicies).CurrentFunc = func(*storage.Tx, string) (core.PolicyView, bool, error) {
		return core.PolicyView{Expiry: core.Expiry{SessionLeaseSeconds: 10, RetirementSeconds: 20}}, true, nil
	}
	return s, store, rec
}

func wantCalls(t *testing.T, rec *awayRecorder, want ...string) {
	t.Helper()
	if !slices.Equal(rec.calls, want) {
		t.Fatalf("effects = %q, want %q", rec.calls, want)
	}
	rec.calls = nil
}

// lapseToGone applies a session's lapse and the end of its away hold, for
// fixtures that need a gone session (D109: a lapse alone gives away).
func lapseToGone(tx *storage.Tx, s *Service, id string, lease time.Time) error {
	if err := s.Apply(tx, core.Due{Deadline: lease, Rule: core.RuleSessionLease, Subject: id}); err != nil {
		return err
	}
	return s.Apply(tx, core.Due{Deadline: lease.Add(AwayHold), Rule: core.RuleAwayHold, Subject: id})
}

// Risk: the request path and the sweeper judge a deadline differently, date a
// transition from the wrong clock, stall work at the lapse, or apply one twice.
func TestAdvanceAppliesEachTransitionAtItsOwnTime(t *testing.T) {
	var byRequest, bySweep sessionRecord
	for _, sweep := range []bool{false, true} {
		s, store, rec := awayStore(t)
		lease := exampleTime.Add(10 * time.Second)
		held := lease.Add(AwayHold)
		retirement := held.Add(20 * time.Second)
		id := seedSession(t, s, store, 1, "idle", "lead", lease.Add(900*time.Microsecond))
		if sweep {
			mustUpdate(t, store, retirement, func(tx *storage.Tx) error {
				for _, d := range []core.Due{{Deadline: lease, Rule: core.RuleSessionLease}, {Deadline: held, Rule: core.RuleAwayHold},
					{Deadline: retirement, Rule: core.RuleRetirement}} {
					d.Subject = id
					for range 2 { // a replayed entry is stale: no transition runs twice
						if err := s.Apply(tx, d); err != nil {
							return err
						}
					}
				}
				other := readSession(t, s, tx, id)
				other.ID = exampleID('s', 2)
				return s.saveSession(tx, &other)
			})
		} else {
			requireRefusal(t, runUpdate(store, retirement, func(tx *storage.Tx) error {
				_, wrote, err := s.Authorize(tx, id, retirement, Recheck)
				if !wrote {
					t.Error("authorization did not report its transitions")
				}
				return err
			}), contract.CodeNotMember, true)
		}
		at := contract.FormatTime
		// The lapse stalls nothing and reports the lead once; the hold's end has
		// today's gone effects, dated held_until, and does not reopen lead absence.
		wantCalls(t, rec, "hold_away "+id+" @"+at(lease), "session_away(away,1) "+id+" @"+at(lease), "lead_departed example-project @"+at(lease),
			"stall "+id+" @"+at(held), "assignee_gone "+id+" @"+at(held), "session_back(gone) "+id+" @"+at(held))
		mustView(t, store, func(tx *storage.Tx) error {
			r := readSession(t, s, tx, id)
			want := core.SessionRetirement{Cause: "rule", At: at(retirement)}
			if r.State != "retired" || r.AwaySince != nil || r.AwayEpisode != 1 || r.RetireDeadline == nil || *r.RetireDeadline != at(retirement) ||
				r.Retirement == nil || *r.Retirement != want || r.LastChange.Name != core.RuleRetirement || r.Revision != 4 {
				t.Fatalf("terminal session = %#v, retirement %+v", r, r.Retirement)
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

// Risk: a reader that judges a session (a lead's roster, a read-only request)
// writes to it, or misreads its effective state at a boundary.
func TestEffectiveStateWritesNothing(t *testing.T) {
	s, store, rec := awayStore(t)
	lease := exampleTime.Add(time.Minute)
	held := lease.Add(AwayHold)
	id := seedSession(t, s, store, 1, "working", "worker", lease)
	before := generation(t, store)
	mustView(t, store, func(tx *storage.Tx) error {
		for _, test := range []struct {
			now   time.Time
			state string
		}{{lease.Add(-time.Millisecond), "working"}, {lease, "away"}, {held.Add(-time.Millisecond), "away"},
			{held, "gone"}, {held.Add(20 * time.Second), "retired"}} {
			view, found, err := s.EffectiveSession(tx, id, test.now)
			if err != nil || !found || view.State != test.state || (view.Away != nil) != (test.state == "away") ||
				(view.Retirement != nil) != (test.state == "retired") {
				t.Fatalf("effective session at %s = %+v, %t, %v; want %s", test.now, view, found, err, test.state)
			}
			if view.Away != nil && (view.Away.Since != contract.FormatTime(lease) || view.Away.HeldUntil != contract.FormatTime(held)) {
				t.Fatalf("away detail = %+v", view.Away)
			}
		}
		// A read-only admission with a write to make asks for a write transaction.
		if _, _, err := s.Authorize(tx, id, lease, Recheck); !errors.Is(err, ErrAdmissionWrite) {
			t.Fatalf("read-only authorization of a due lapse = %v", err)
		}
		if _, _, err := s.Authorize(tx, id, lease.Add(-time.Second), FirstAdmission); err != nil {
			t.Fatalf("read-only authorization of a live session = %v", err)
		}
		if r := readSession(t, s, tx, id); r.State != "working" || r.AwayEpisode != 0 {
			t.Fatalf("stored session changed: %#v", r)
		}
		return nil
	})
	if generation(t, store) != before || len(rec.calls) != 0 {
		t.Fatalf("check-only advance wrote: generation %d, want %d; effects %q", generation(t, store), before, rec.calls)
	}
}

// Risk: an away session is not returned in place by its next request, a join
// or an internal recheck returns it, or the hold's end is judged inconsistently.
func TestAuthorizeReturnsAwaySessionInPlace(t *testing.T) {
	s, store, rec := awayStore(t)
	lease := exampleTime.Add(time.Minute)
	id := seedSession(t, s, store, 1, "working", "lead", lease)
	at := contract.FormatTime
	for _, kind := range []Admission{Recheck, JoinAdmission} {
		after := lease.Add(12 * time.Second)
		r := requireRefusal(t, runUpdate(store, after, func(tx *storage.Tx) error {
			_, wrote, err := s.Authorize(tx, id, after, kind)
			if wrote != (kind == Recheck) || tx.CurrentChange().Name != "example.command" {
				t.Errorf("kind %d: wrote = %t, change %q", kind, wrote, tx.CurrentChange().Name)
			}
			return err
		}), contract.CodeSessionExpired, true)
		// The join command runs as returned: it names the session's own
		// conversation (agent-bus#258; parsed by cli TestReturnedCommandsParse).
		if r.Header.Get("WWW-Authenticate") != "Bearer" || r.Command != "agent-bus session join --conversation example-conversation" {
			t.Fatalf("refusal = %#v", r)
		}
	}
	wantCalls(t, rec, "hold_away "+id+" @"+at(lease), "session_away(away,1) "+id+" @"+at(lease), "lead_departed example-project @"+at(lease))
	held := lease.Add(AwayHold)
	mustView(t, store, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		if r.State != "away" || r.Presence != "working" || r.LastChange != (storage.Change{By: "rule", Name: core.RuleSessionLease}) {
			t.Fatalf("away session = %#v", r)
		}
		if _, _, err := s.Authorize(tx, id, lease.Add(time.Hour), FirstAdmission); !errors.Is(err, ErrAdmissionWrite) {
			t.Fatalf("read-only first admission of an away session = %v", err)
		}
		requireRefusal(t, func() error { _, _, err := s.Authorize(tx, id, lease.Add(time.Hour), Recheck); return err }(),
			contract.CodeSessionExpired, true)
		return checkDue(s, tx, held, core.Due{Deadline: held, Rule: core.RuleAwayHold, Subject: id, Owner: "membership"})
	})
	back := held.Add(-time.Millisecond)
	mustUpdate(t, store, back, func(tx *storage.Tx) error {
		view, wrote, err := s.Authorize(tx, id, back, FirstAdmission)
		if err != nil {
			return err
		}
		if !wrote || view.ID != id || view.State != "idle" || view.Presence != "idle" || view.Incarnation != 1 || view.Away != nil ||
			view.LeaseDeadline != at(back.Add(10*time.Second)) {
			t.Fatalf("returned view = %+v, wrote %t", view, wrote)
		}
		return nil
	})
	wantCalls(t, rec, "hold_return "+id+" @"+at(back), "session_back(idle) "+id+" @"+at(back), "lead_arrived "+id+" @"+at(back))
	second := back.Add(10 * time.Second)
	mustView(t, store, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		if r.AwaySince != nil || r.AwayEpisode != 1 || r.ReturnedAt == nil || *r.ReturnedAt != at(back) || r.LastChange.Name != "example.command" {
			t.Fatalf("returned session = %#v", r)
		}
		return checkDue(s, tx, second, core.Due{Deadline: second, Rule: core.RuleSessionLease, Subject: id, Owner: "membership"})
	})
	// A call at exactly held_until is not before the hold's end: the gone path.
	end := second.Add(AwayHold)
	requireRefusal(t, runUpdate(store, end, func(tx *storage.Tx) error {
		_, _, err := s.Authorize(tx, id, end, FirstAdmission)
		return err
	}), contract.CodeSessionExpired, true)
	wantCalls(t, rec, "hold_away "+id+" @"+at(second), "session_away(away,2) "+id+" @"+at(second), "lead_departed example-project @"+at(second),
		"stall "+id+" @"+at(end), "assignee_gone "+id+" @"+at(end), "session_back(gone) "+id+" @"+at(end))
	mustView(t, store, func(tx *storage.Tx) error {
		if r := readSession(t, s, tx, id); r.State != "gone" || *r.RetireDeadline != at(end.Add(20*time.Second)) || r.Retirement != nil {
			t.Fatalf("session at the hold's end = %#v", r)
		}
		return nil
	})
}

func TestExpiryRejectsInvalidState(t *testing.T) {
	s, store := sessionStore(t)
	g := generation(t, store)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		lease := contract.FormatTime(exampleTime)
		if _, err := s.gone(tx, &sessionRecord{State: "idle", LeaseDeadline: lease}, exampleTime, false, true); err == nil {
			t.Error("a live session went gone by rule without its hold")
		}
		if _, err := s.gone(tx, &sessionRecord{State: "gone"}, exampleTime, true, true); err == nil {
			t.Error("stopped a gone session")
		}
		if err := s.retire(tx, &sessionRecord{State: "idle"}, exampleTime, true); err == nil {
			t.Error("retired an idle session through the retirement rule")
		}
		return nil
	})
	if actual := generation(t, store); actual != g {
		t.Fatalf("generation = %d, want %d", actual, g)
	}
}

// Risk: a confirmed stop dates the gone effects from the wrong instant: a live
// session ends at the earlier of the stop and its lease, an away session at the
// accepted stop evidence, never the old lease deadline.
// Risk: a confirmed stop judges the stored row. Every transition due by the
// stop evidence applies first, at its own time; the stop then ends only a
// session that is still live or away, dated from the evidence (review r1).
func TestConfirmedStopAdvancesFirst(t *testing.T) {
	deadline := exampleTime.Add(time.Minute)
	held := deadline.Add(AwayHold)
	at := contract.FormatTime
	for _, c := range []struct {
		name, state string
		stopped     time.Time
		ended       time.Time // the gone effects' time
		lease       time.Time
		lapsed      bool // the stop finds a stored live row past its lease
		change      string
	}{
		{"live, before the lease deadline", "idle", deadline.Add(-time.Second), deadline.Add(-time.Second), deadline.Add(-time.Second), false, "example.command"},
		{"stored live, lease lapsed, unswept", "idle", deadline.Add(time.Second), deadline.Add(time.Second), deadline, true, "example.command"},
		{"away, inside the hold", "away", deadline.Add(time.Hour), deadline.Add(time.Hour), deadline, false, "example.command"},
		{"stored away, hold ended, unswept", "away", held.Add(time.Second), held, deadline, false, core.RuleAwayHold},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, store, rec := awayStore(t)
			id := seedSession(t, s, store, 1, c.state, "worker", deadline)
			mustUpdate(t, store, c.stopped, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, id)
				return s.stop(tx, &r, c.stopped)
			})
			var want []string
			if c.lapsed {
				want = append(want, "hold_away "+id+" @"+at(deadline), "session_away(away,1) "+id+" @"+at(deadline))
			}
			want = append(want, "stall "+id+" @"+at(c.ended), "assignee_gone "+id+" @"+at(c.ended))
			if c.state == "away" || c.lapsed {
				want = append(want, "session_back(gone) "+id+" @"+at(c.ended))
			}
			wantCalls(t, rec, want...)
			mustView(t, store, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, id)
				retirement := c.ended.Add(20 * time.Second)
				if r.State != "gone" || r.LeaseDeadline != at(c.lease) || r.RetireDeadline == nil || *r.RetireDeadline != at(retirement) ||
					r.AwaySince != nil || r.LastChange.Name != c.change || (c.lapsed || c.state == "away") != (r.AwayEpisode == 1) {
					t.Fatalf("want lease end %s and retirement from %s, got %+v", c.lease, c.ended, r)
				}
				return checkDue(s, tx, retirement.Add(AwayHold),
					core.Due{Deadline: retirement, Rule: core.RuleRetirement, Subject: id, Owner: "membership"})
			})
		})
	}

	// A stop that arrives after the retirement deadline changes nothing more:
	// the session is retired by rule at its own time.
	s, store, _ := awayStore(t)
	id := seedSession(t, s, store, 1, "away", "worker", deadline)
	late := held.Add(time.Hour)
	mustUpdate(t, store, late, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		return s.stop(tx, &r, late)
	})
	mustView(t, store, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		want := core.SessionRetirement{Cause: "rule", At: at(held.Add(20 * time.Second))}
		if r.State != "retired" || r.Retirement == nil || *r.Retirement != want {
			t.Fatalf("stop after the retirement deadline: %+v, retirement %+v", r, r.Retirement)
		}
		return nil
	})
}

// Risk: the seat release dates the bound session from the stop although its
// hold had already ended, or leaves the seat half released (review r1).
func TestSeatReleaseAfterUnsweptTransitions(t *testing.T) {
	deadline := exampleTime.Add(time.Minute)
	held := deadline.Add(AwayHold)
	at := contract.FormatTime
	for _, c := range []struct {
		name, state string
		stopped     time.Time
		ended       time.Time
		episode     uint64
	}{
		{"stored away, hold ended", "away", held.Add(time.Second), held, 1},
		{"stored live, lease lapsed", "idle", deadline.Add(time.Second), deadline.Add(time.Second), 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, store, _ := joinStore(t)
			s.deps.Holds.(*fakeHolds).StallHeldByFunc = func(*storage.Tx, string, time.Time) ([]contract.Effect, error) { return nil, nil }
			actor := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 1)}
			if _, err := callMembership(t, store, actor, exampleTime, s.configureSeat, map[string]any{
				"seat": "seat-a", "project": exampleProject, "role": "worker", "machine": "example-machine",
				"backend": "terminal", "provider": "claude_code", "workspace": "/example",
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := callMembership(t, store, actor, exampleTime, s.startSeat,
				map[string]any{"seat": "seat-a", "mode": "new", "launch_proof_sha256": strings.Repeat("a", 64)}); err != nil {
				t.Fatal(err)
			}
			id := seedSession(t, s, store, 1, c.state, "worker", deadline)
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, id)
				seat, err := s.seat(tx, "seat-a")
				if err != nil {
					return err
				}
				r.Seat, seat.BoundSession, seat.State = &seat.ID, &id, "ready"
				if err := s.saveSession(tx, &r); err != nil {
					return err
				}
				return s.saveSeat(tx, seat)
			})
			mustUpdate(t, store, c.stopped, func(tx *storage.Tx) error {
				seat, err := s.seat(tx, "seat-a")
				if err != nil {
					return err
				}
				return s.releaseLaunch(&op.Call{Tx: tx, Now: c.stopped, Principal: actor}, &seat, seat.Reservation)
			})
			mustView(t, store, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, id)
				_, window, err := s.expiryFor(tx, exampleProject)
				if err != nil {
					return err
				}
				retirement := at(c.ended.Add(window))
				if r.State != "gone" || r.AwayEpisode != c.episode || r.RetireDeadline == nil || *r.RetireDeadline != retirement {
					t.Fatalf("bound session = %+v, want gone with retirement at %s", r, retirement)
				}
				seat, err := s.seat(tx, "seat-a")
				if err == nil && (seat.State != "vacant" || seat.BoundSession != nil || seat.Reservation != nil) {
					t.Fatalf("seat after the release = %+v", seat)
				}
				return err
			})
		})
	}
}

// awayNoteHook adds the note seam to the lead hook (manager implements it).
type awayNoteHook struct{ awayLeadHook }

func (h awayNoteHook) OpenAwayNote(_ *storage.Tx, view core.SessionView, episode uint64, since, heldUntil time.Time) error {
	return h.note(fmt.Sprintf("away_note(%s,%d,held %s)", view.Role, episode, contract.FormatTime(heldUntil)), view.ID, since)
}

// Risk: a lapse opens no away note, or dates it from the transaction clock
// instead of the lease deadline, so a lazy lapse misreports "went away at".
func TestLapseOpensTheAwayNoteAtTheLeaseDeadline(t *testing.T) {
	s, store, rec := awayStore(t)
	s.deps.LeadHook = awayNoteHook{awayLeadHook{rec}}
	lease := exampleTime.Add(10 * time.Second)
	id := seedSession(t, s, store, 1, "idle", "worker", lease)
	late := lease.Add(time.Hour) // a lazy lapse: the sweep runs long after the deadline
	mustUpdate(t, store, late, func(tx *storage.Tx) error {
		return s.Apply(tx, core.Due{Deadline: lease, Rule: core.RuleSessionLease, Subject: id})
	})
	at := contract.FormatTime
	wantCalls(t, rec, "hold_away "+id+" @"+at(lease), "session_away(away,1) "+id+" @"+at(lease),
		"away_note(worker,1,held "+at(lease.Add(AwayHold))+") "+id+" @"+at(lease))
}

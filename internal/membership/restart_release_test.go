package membership

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// restartFixture is a terminal seat "desk" whose bound session is live with a
// current lease. The recorder stands in for messaging (the work holds) and
// manager (the away hooks): "stall" is the only effect that takes a leased
// delivery from its session, so its absence is the claim hold.
type restartFixture struct {
	*seatGrantFixture
	rec     *awayRecorder
	launch  seatLaunchView
	session string
	stored  time.Time // the session's stored lease deadline
}

func restartStore(t *testing.T) *restartFixture {
	t.Helper()
	f := &restartFixture{seatGrantFixture: seatGrantStore(t)}
	f.configure(map[string]any{"workspace": "/example", "role_approval": true})
	f.launch, _ = f.admit()
	f.session = storedSeat(t, f.s, f.store, "desk")["bound_session"].(string)
	f.rec = &awayRecorder{fakeHolds: f.s.deps.Holds.(*fakeHolds)}
	f.rec.StallHeldByFunc = func(_ *storage.Tx, id string, at time.Time) ([]contract.Effect, error) {
		return nil, f.rec.note("stall", id, at)
	}
	f.s.deps.Holds, f.s.deps.LeadHook = f.rec, awayNoteHook{awayLeadHook{f.rec}}
	mustView(t, f.store, func(tx *storage.Tx) error {
		r := readSession(t, f.s, tx, f.session)
		var err error
		if f.stored, err = contract.ParseTime(r.LeaseDeadline); err != nil || !r.live() || !f.stored.After(f.at.Add(2*time.Second)) {
			t.Fatalf("fixture session = %+v, %v; want live with a lease past the evidence time", r, err)
		}
		return nil
	})
	return f
}

// stop sends session.stop with absent, completed evidence, the given pins and,
// when restart is set, the restart release marker. It returns the evidence time.
func (f *restartFixture) stop(restart bool, with map[string]any) (time.Time, error) {
	f.t.Helper()
	body := map[string]any{"seat": "desk", "launch_id": f.launch.ID, "hold_epoch": 0, "dispatch": "completed", "process": "absent", "bound_session": f.session}
	if restart {
		body["release"] = "restart"
	}
	for k, v := range with {
		body[k] = v
	}
	_, err := f.call(seatOperator, f.s.stopSeat, body)
	return f.at, err
}

// deadlineKeys lists every deadline index key of the session as "rule@time".
func (f *restartFixture) deadlineKeys() []string {
	f.t.Helper()
	var keys []string
	mustView(f.t, f.store, func(tx *storage.Tx) error {
		return f.s.owned.In(tx).Scan("deadlines", nil, func(key []any, _ []byte) error {
			if key[2] == f.session {
				keys = append(keys, fmt.Sprintf("%v@%s", key[1], contract.FormatTime(time.UnixMilli(int64(key[0].(uint64))).UTC())))
			}
			return nil
		})
	})
	return keys
}

func (f *restartFixture) read() (session sessionRecord, seat seatRecord) {
	f.t.Helper()
	mustView(f.t, f.store, func(tx *storage.Tx) error {
		session = readSession(f.t, f.s, tx, f.session)
		var err error
		seat, err = f.s.seat(tx, "desk")
		return err
	})
	return session, seat
}

// wantAway checks the released state: the session away since the given time
// with its seat kept, and the seat vacant on its conversation.
func (f *restartFixture) wantAway(since time.Time) {
	f.t.Helper()
	session, seat := f.read()
	at := contract.FormatTime(since)
	if session.State != "away" || session.AwaySince == nil || *session.AwaySince != at || session.LeaseDeadline != at ||
		session.AwayEpisode != 1 || session.Seat == nil || *session.Seat != "desk" || session.RetireDeadline != nil {
		f.t.Fatalf("session = %+v, want away since %s with its seat kept", session, at)
	}
	if seat.State != "vacant" || seat.BoundSession != nil || seat.Reservation != nil || seat.ConversationRef == nil || *seat.ConversationRef != f.launch.Conversation {
		f.t.Fatalf("seat = %+v, want vacant on conversation %s", seat, f.launch.Conversation)
	}
}

func (f *restartFixture) stalled() bool {
	return slices.ContainsFunc(f.rec.calls, func(c string) bool { return strings.HasPrefix(c, "stall ") })
}

// Risk (AD-3 round 2, finding 1): the lapse deletes a lease key at the
// evidence time while the stored key sits at the later deadline. The stale key
// would later fire a session_lease rule on a session that is not live.
func TestRestartReleaseLeavesNoStaleLeaseKey(t *testing.T) {
	f := restartStore(t)
	if got, want := f.deadlineKeys(), []string{core.RuleSessionLease + "@" + contract.FormatTime(f.stored)}; !slices.Equal(got, want) {
		t.Fatalf("deadline keys before the release = %q, want %q", got, want)
	}
	at, err := f.stop(true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !f.stored.After(at) {
		t.Fatalf("stored deadline %s is not after the evidence time %s", f.stored, at)
	}
	// No session_lease key at all: not at the stored deadline, not at the evidence time.
	if got, want := f.deadlineKeys(), []string{core.RuleAwayHold + "@" + contract.FormatTime(at.Add(AwayHold))}; !slices.Equal(got, want) {
		t.Fatalf("deadline keys after the release = %q, want only %q", got, want)
	}
}

// Risk (AD-3): the release reaches away without mission B's away effects (the
// claim hold, the commitment pause, the lead's away note), or applies one twice.
func TestRestartReleaseAppliesAwayEffectsOnce(t *testing.T) {
	f := restartStore(t)
	at, err := f.stop(true, nil)
	if err != nil {
		t.Fatal(err)
	}
	ts := contract.FormatTime
	wantCalls(t, f.rec, "hold_away "+f.session+" @"+ts(at), "session_away(away,1) "+f.session+" @"+ts(at),
		"away_note(lead,1,held "+ts(at.Add(AwayHold))+") "+f.session+" @"+ts(at), "lead_departed "+exampleProject+" @"+ts(at))
}

// Risk (AD-3): the restart release ends, re-dates or re-announces a session
// that is no longer live. Due transitions apply first, each at its own time.
func TestRestartReleaseLeavesANonLiveSessionAsItIs(t *testing.T) {
	for _, c := range []struct {
		name  string
		after time.Duration // evidence time, after the stored lease deadline
		state string
	}{
		{"lease lapsed: away since the deadline", time.Hour, "away"},
		{"hold ended: gone by rule", AwayHold + time.Hour, "gone"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := restartStore(t)
			f.at = f.stored.Add(c.after)
			if _, err := f.stop(true, nil); err != nil {
				t.Fatal(err)
			}
			session, seat := f.read()
			if c.state == "away" {
				f.wantAway(f.stored)
			} else if session.State != "gone" || seat.State != "vacant" || seat.BoundSession != nil {
				t.Fatalf("session %+v, seat %+v; want gone by rule and a vacant seat", session, seat)
			}
			// Each effect is dated from its own rule deadline, never from the evidence time.
			if i := slices.IndexFunc(f.rec.calls, func(call string) bool { return strings.HasSuffix(call, "@"+contract.FormatTime(f.at)) }); i >= 0 {
				t.Fatalf("effect dated from the evidence time: %q", f.rec.calls[i])
			}
			if n := len(f.rec.calls); c.state == "away" && (n != 4 || f.stalled()) {
				t.Fatalf("effects = %q, want the one lapse", f.rec.calls)
			}
		})
	}
}

// Owner of the WP02 half of the slice-4 seat-entry `entry-restart` cases
// (their vector driver TestSeatRestartUsesMissionB is WP06's).
func TestSeatRestartRelease(t *testing.T) {
	// Risk: the marker is ignored (the session is gone and its work stalls),
	// or it leaks into a stop that does not carry it.
	entryCase(t, "release-to-away", func(t *testing.T) {
		f := restartStore(t)
		at, err := f.stop(true, nil)
		if err != nil {
			t.Fatal(err)
		}
		f.wantAway(at)
		if keys := f.deadlineKeys(); f.stalled() || len(keys) != 1 || !strings.HasPrefix(keys[0], core.RuleAwayHold+"@") {
			t.Fatalf("effects %q, deadline keys %q", f.rec.calls, keys)
		}
		// The same stop without release still makes the session gone.
		plain := restartStore(t)
		if _, err := plain.stop(false, nil); err != nil {
			t.Fatal(err)
		}
		session, seat := plain.read()
		if session.State != "gone" || !plain.stalled() || seat.State != "vacant" {
			t.Fatalf("stop without release: session %+v, seat %+v, effects %q", session, seat, plain.rec.calls)
		}
	})
	// Risk: a provider killed while its session is working under a current
	// lease loses the session and its leased delivery at the restart.
	entryCase(t, "killed-lease-live", func(t *testing.T) {
		f := restartStore(t)
		mustUpdate(t, f.store, f.at, func(tx *storage.Tx) error {
			r := readSession(t, f.s, tx, f.session)
			r.State, r.Presence = "working", "working"
			return f.s.saveSession(tx, &r)
		})
		at, err := f.stop(true, nil)
		if err != nil {
			t.Fatal(err)
		}
		f.wantAway(at) // away, not gone; the seat is vacant and keeps its conversation
		if f.stalled() || !slices.Contains(f.rec.calls, "hold_away "+f.session+" @"+contract.FormatTime(at)) {
			t.Fatalf("the delivery did not stay held by the same session: %q", f.rec.calls)
		}
	})
	// Risk: a restart decided on old pins releases a newer launch's session,
	// or its absent evidence replaces the newer launch's seat observation.
	entryCase(t, "stale-pins", func(t *testing.T) {
		for name, pin := range map[string]map[string]any{
			"launch":        {"launch_id": exampleID('l', 9)},
			"hold epoch":    {"hold_epoch": 1},
			"bound session": {"bound_session": exampleID('s', 9)},
			"no binding":    {"bound_session": nil},
		} {
			f := restartStore(t)
			observed := 0
			f.s.deps.SeatEvidence = func(*storage.Tx, string, core.SeatReport) error { observed++; return nil }
			_, before := f.read()
			_, err := f.stop(true, pin)
			requireRefusal(t, err, contract.CodeStateConflict, true)
			if observed != 0 {
				t.Fatalf("stale %s pin recorded %d seat observation(s), want none", name, observed)
			}
			session, seat := f.read()
			keys := f.deadlineKeys()
			if !session.live() || session.LeaseDeadline != contract.FormatTime(f.stored) || session.AwayEpisode != 0 ||
				seat.State != before.State || seat.BoundSession == nil || *seat.BoundSession != f.session || seat.Reservation == nil ||
				len(f.rec.calls) != 0 || len(keys) != 1 || keys[0] != core.RuleSessionLease+"@"+contract.FormatTime(f.stored) {
				t.Fatalf("stale %s pin changed state: session %+v, seat %+v, effects %q, keys %q", name, session, seat, f.rec.calls, keys)
			}
		}
	})
}

package membership

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const restartFreshConversation = "example-fresh-conversation"

// resume starts the seat in resume mode and redeems the launch with the
// seat's own session: the launch-bound join. It fails unless the start says
// disposition resume and the join keeps the session id, rotates the
// credential once, raises the incarnation by one and binds the seat.
func (f *seatStartFixture) resume(at time.Time) {
	f.t.Helper()
	var before sessionRecord
	mustView(f.t, f.store, func(tx *storage.Tx) error { before = readSession(f.t, f.s, tx, f.session); return nil })
	started, err := f.start("resume", at)
	if err != nil || started.Disposition != "resume" || started.Launch == nil || started.Launch.Mode != "resume" || started.Launch.Conversation != exampleConversation {
		f.t.Fatalf("start resume = %+v, %v; want ok with disposition resume on the recorded conversation", started, err)
	}
	rotated := 0
	f.s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		rotated++
		return exampleID('c', 11), nil
	}
	body := continuityJoin(exampleConversation)
	body["launch_id"], body["launch_proof"] = started.Launch.ID, restartProof
	result, err := callMembership(f.t, f.store, continuityPrincipal(f.base, f.session), at.Add(time.Second), f.s.join, body)
	if err != nil {
		f.t.Fatalf("launch-bound join: %v", err)
	}
	if data := result.Data.(joinData); data.Session == nil || data.Session.ID != f.session {
		f.t.Fatalf("join = %+v; want the seat's session %s", data, f.session)
	}
	mustView(f.t, f.store, func(tx *storage.Tx) error {
		r, seat := readSession(f.t, f.s, tx, f.session), f.seat()
		if !r.live() || r.Incarnation != before.Incarnation+1 || rotated != 1 || seat.BoundSession == nil || *seat.BoundSession != f.session ||
			seat.ConversationRef == nil || *seat.ConversationRef != exampleConversation {
			f.t.Fatalf("resumed session = %+v (%d rotations), seat = %+v; want the same session live at incarnation %d, bound to the seat",
				r, rotated, seat, before.Incarnation+1)
		}
		return nil
	})
}

// fresh follows a fresh decision: the resume is refused not_member with
// disposition fresh and the seat's own start command, the fenced configure
// records a new conversation, and the new start says fresh on it. The old
// identity is never bound, rotated or changed.
func (f *seatStartFixture) fresh(at time.Time) {
	f.t.Helper()
	refuseRotation(f.t, f.s)
	var before sessionRecord
	mustView(f.t, f.store, func(tx *storage.Tx) error { before = readSession(f.t, f.s, tx, f.session); return nil })
	_, err := f.start("resume", at)
	r := requireRefusal(f.t, err, contract.CodeNotMember, true)
	if want := map[string]any{"reason": "session_retired", "disposition": "fresh"}; !reflect.DeepEqual(r.Data, want) || r.Command != restartStartCommand {
		f.t.Fatalf("resume refusal data = %#v, command = %q; want %v and %q", r.Data, r.Command, want, restartStartCommand)
	}
	f.requireVacant()
	body := seatBody(restartSeatID, map[string]any{"role": "worker", "conversation_ref": restartFreshConversation, "expected_conversation": exampleConversation})
	if _, err := callMembership(f.t, f.store, seatOperator, at, f.s.configureSeat, body); err != nil {
		f.t.Fatalf("fenced configure: %v", err)
	}
	started, err := f.start("new", at)
	if err != nil || started.Disposition != "fresh" || started.Launch == nil || started.Launch.Mode != "new" || started.Launch.Conversation != restartFreshConversation {
		f.t.Fatalf("new start after the fresh decision = %+v, %v; want disposition fresh on %s", started, err, restartFreshConversation)
	}
	mustView(f.t, f.store, func(tx *storage.Tx) error {
		// No work transfer and no rebinding: the old identity is as it was.
		old, seat := readSession(f.t, f.s, tx, f.session), f.seat()
		if !reflect.DeepEqual(old, before) || seat.BoundSession != nil || seat.ID != restartSeatID {
			f.t.Fatalf("the fresh start changed or bound the old identity: %+v (was %+v), seat %+v", old, before, seat)
		}
		return nil
	})
}

// rejoin starts the released seat in resume mode and redeems the launch with
// the released session. It returns the session after the join.
func (f *restartFixture) rejoin() sessionRecord {
	f.t.Helper()
	digest := sha256.Sum256([]byte(seatGrantProof))
	result, err := f.call(seatOperator, f.s.startSeat, map[string]any{"seat": "desk", "mode": "resume", "launch_proof_sha256": hex.EncodeToString(digest[:])})
	if err != nil {
		f.t.Fatalf("start resume after the release: %v", err)
	}
	started := result.Data.(seatStartResult)
	if started.Disposition != "resume" || started.Launch == nil || started.Launch.Conversation != f.launch.Conversation || started.Launch.ID == f.launch.ID {
		f.t.Fatalf("start resume = %+v; want disposition resume on %s with a new launch", started, f.launch.Conversation)
	}
	rotated := 0
	f.s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		rotated++
		return exampleID('c', 11), nil
	}
	body := continuityJoin(f.launch.Conversation)
	body["launch_id"], body["launch_proof"] = started.Launch.ID, seatGrantProof
	joined, err := f.call(continuityPrincipal(f.base, f.session), f.s.join, body)
	if err != nil {
		f.t.Fatalf("launch-bound join: %v", err)
	}
	if data := joined.Data.(joinData); data.Session == nil || data.Session.ID != f.session {
		f.t.Fatalf("join = %+v; want the released session %s", data, f.session)
	}
	session, seat := f.read()
	if seat.BoundSession == nil || *seat.BoundSession != f.session || rotated != 1 {
		f.t.Fatalf("seat = %+v (%d rotations); want it bound to %s on a rotated credential", seat, rotated, f.session)
	}
	return session
}

// Risk guarded (C-001, SC-001, SC-002, D121): restart is a second resume
// path. A seat's restart decides who comes back with rules of its own, so it
// disagrees with mission B's resume decision and rejoin: a killed provider
// loses its session or its claimed work, an identity past its window or
// deliberately removed is bound again, a resumable conversation is replaced,
// or a revoked identity is restarted. Every case runs the real service from
// the stop or the stored state through seat.start and the launch-bound join.
//
// Owner of vector entry-restart: one subtest per named case, server side. The
// CLI side of killed-lease-live (the probes and the automatic stop) and of
// past-window (configure, then start --new) is internal/cli's
// TestStartSeatModeDecision.
func TestSeatRestartUsesMissionB(t *testing.T) {
	retired := exampleTime.Add(time.Hour)
	ts := contract.FormatTime

	entryCase(t, "killed-lease-live", func(t *testing.T) {
		f := restartStore(t)
		mustUpdate(t, f.store, f.at, func(tx *storage.Tx) error {
			r := readSession(t, f.s, tx, f.session)
			r.State, r.Presence = "working", "working"
			return f.s.saveSession(tx, &r)
		})
		before, _ := f.read()
		at, err := f.stop(true, nil)
		if err != nil {
			t.Fatalf("stop with release restart: %v", err)
		}
		f.wantAway(at) // away, not gone; the seat is vacant and keeps its conversation
		// The leased delivery is held for the same session, never stalled.
		if f.stalled() || !slices.Contains(f.rec.calls, "hold_away "+f.session+" @"+ts(at)) {
			t.Fatalf("the delivery did not stay held by the same session: %q", f.rec.calls)
		}
		f.rec.calls = nil
		after := f.rejoin()
		if !after.live() || after.Incarnation != before.Incarnation+1 || after.AwaySince != nil {
			t.Fatalf("rejoined session = %+v; want live at incarnation %d", after, before.Incarnation+1)
		}
		// Mission B's ordinary return gives the held work back to that session.
		if f.stalled() || !slices.Contains(f.rec.calls, "hold_return "+f.session+" @"+ts(f.at)) {
			t.Fatalf("the rejoin did not return the held work to the same session: %q", f.rec.calls)
		}
	})

	entryCase(t, "away", func(t *testing.T) {
		f := restartSeat(t, "away", "", retired)
		f.resume(retired.Add(time.Hour))
	})

	entryCase(t, "within-window", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", retired)
		f.resume(retired.Add(6 * 24 * time.Hour))
	})

	entryCase(t, "past-window", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", retired)
		f.fresh(retired.Add(8 * 24 * time.Hour))
	})

	entryCase(t, "removed", func(t *testing.T) {
		f := restartSeat(t, "retired", "deliberate", retired)
		f.fresh(retired.Add(time.Hour))
	})

	entryCase(t, "revoked", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", retired)
		refuseRotation(t, f.s)
		f.revoke(f.base.AgentID)
		_, err := f.start("resume", retired.Add(time.Hour))
		r := requireRefusal(t, err, contract.CodeUnauthenticated, true)
		if want := map[string]any{"disposition": "recover"}; !reflect.DeepEqual(r.Data, want) || r.Command != identityIssueCommand || r.Header.Get("WWW-Authenticate") != "Bearer" {
			t.Fatalf("refusal data = %#v, command = %q, header = %v; want %v and the identity issue command", r.Data, r.Command, r.Header, want)
		}
		f.requireVacant() // no reservation and no new conversation
	})

	entryCase(t, "revoked-replaced", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", retired)
		refuseRotation(t, f.s)
		f.revoke(f.base.AgentID)
		replacement := f.register(2, "example", "claude_code")
		_, err := f.start("resume", retired.Add(time.Hour))
		r := requireRefusal(t, err, contract.CodeNotMember, true)
		want := map[string]any{"reason": "session_retired", "disposition": "fresh", "replacement_agents": []string{replacement}}
		if !reflect.DeepEqual(r.Data, want) || r.Command != restartStartCommand {
			t.Fatalf("refusal data = %#v, command = %q; want %v and the start command", r.Data, r.Command, want)
		}
		f.requireVacant() // the client decides; the server replaces nothing
	})

	entryCase(t, "stale-pins", func(t *testing.T) {
		for name, pin := range map[string]map[string]any{
			"launch":        {"launch_id": exampleID('l', 9)},
			"hold epoch":    {"hold_epoch": 1},
			"bound session": {"bound_session": exampleID('s', 9)},
		} {
			f := restartStore(t)
			_, err := f.stop(true, pin)
			requireRefusal(t, err, contract.CodeStateConflict, true)
			session, seat := f.read()
			if !session.live() || session.LeaseDeadline != ts(f.stored) || seat.BoundSession == nil || *seat.BoundSession != f.session ||
				seat.Reservation == nil || seat.Reservation.ID != f.launch.ID || len(f.rec.calls) != 0 {
				t.Fatalf("a stale %s pin released something: session %+v, seat %+v, effects %q", name, session, seat, f.rec.calls)
			}
		}
	})

	entryCase(t, "fresh-no-overwrite", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", retired)
		at := retired.Add(8 * 24 * time.Hour)
		if _, err := f.start("resume", at); err == nil { // the fresh decision, on conversation C
			t.Fatal("a session past its window resumed")
		}
		const newer = "example-newer-conversation"
		mustUpdate(t, f.store, at, func(tx *storage.Tx) error {
			r, err := f.s.seat(tx, restartSeatID)
			r.ConversationRef = new(newer)
			return cmp.Or(err, f.s.saveSeat(tx, r))
		})
		body := seatBody(restartSeatID, map[string]any{"role": "worker", "conversation_ref": restartFreshConversation, "expected_conversation": exampleConversation})
		_, err := callMembership(t, f.store, seatOperator, at, f.s.configureSeat, body)
		r := requireRefusal(t, err, contract.CodeStateConflict, false)
		if want := map[string]any{"reason": "conversation_changed"}; !reflect.DeepEqual(r.Data, want) || r.Command != restartStartCommand || *f.seat().ConversationRef != newer {
			t.Fatalf("refusal data = %#v, command = %q, seat records %q; want %v and the seat on %s", r.Data, r.Command, *f.seat().ConversationRef, want, newer)
		}
	})

	entryCase(t, "retired-resume-slot-taken", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", retired)
		refuseRotation(t, f.s)
		seedResumeSession(t, f.s, f.store, 2, exampleID('a', 77), "worker", "example-other-conversation", "idle", "", retired.Add(30*24*time.Hour))
		_, err := f.start("resume", retired.Add(time.Hour))
		r := requireRefusal(t, err, contract.CodeNotMember, true)
		if want := map[string]any{"reason": "session_retired"}; !reflect.DeepEqual(r.Data, want) {
			t.Fatalf("refusal data = %#v; want %v with no disposition", r.Data, want)
		}
		f.requireVacant()
		mustView(t, f.store, func(tx *storage.Tx) error {
			if got := readSession(t, f.s, tx, f.session); got.State != "retired" || got.Retirement == nil || got.Retirement.Cause != "rule" || got.Incarnation != 1 {
				t.Fatalf("the refused resume changed the session: %+v", got)
			}
			return nil
		})
	})

	entryCase(t, "release-to-away", func(t *testing.T) {
		f := restartStore(t)
		at, err := f.stop(true, nil)
		if err != nil {
			t.Fatalf("stop with release restart: %v", err)
		}
		f.wantAway(at)
		// No session lease key is left, at the stored deadline or the evidence time.
		if keys, want := f.deadlineKeys(), []string{core.RuleAwayHold + "@" + ts(at.Add(AwayHold))}; f.stalled() || !slices.Equal(keys, want) {
			t.Fatalf("effects %q, deadline keys %q; want the claims held and only %q", f.rec.calls, keys, want)
		}
		plain := restartStore(t)
		if _, err := plain.stop(false, nil); err != nil {
			t.Fatalf("stop without release: %v", err)
		}
		if session, _ := plain.read(); session.State != "gone" || !plain.stalled() {
			t.Fatalf("stop without release: session %+v, effects %q; want gone", session, plain.rec.calls)
		}
	})

	// Risk guarded (S4, D126; review F2, F3, F4): the operator's explicit
	// replacement of an unknown-history conversation replaces one that could
	// still resume or is held live elsewhere, overrides D121's decision for
	// a revoked identity, runs on a held seat, or is open to a session.
	entryCase(t, "unknown-history-fence", func(t *testing.T) {
		at := retired.Add(8 * 24 * time.Hour)
		replace := func(with map[string]any) map[string]any {
			body := seatBody(restartSeatID, map[string]any{"role": "worker", "conversation_ref": restartFreshConversation,
				"expected_conversation": exampleConversation, "replace_unknown_history": true})
			maps.Copy(body, with)
			return body
		}
		unknown := func(t *testing.T) *seatStartFixture {
			f := restartSeat(t, "retired", "", retired)
			f.forgetRetirement()
			return f
		}
		refused := func(t *testing.T, f *seatStartFixture, body map[string]any, reason, command string) {
			t.Helper()
			_, err := callMembership(t, f.store, seatOperator, at, f.s.configureSeat, body)
			r := requireRefusal(t, err, contract.CodeStateConflict, false)
			if want := map[string]any{"reason": reason}; !reflect.DeepEqual(r.Data, want) || r.Command != command {
				t.Fatalf("refusal data = %#v, command = %q; want %v and %q", r.Data, r.Command, want, command)
			}
			f.requireVacant() // the recorded conversation is intact
		}
		t.Run("accepted for the operator", func(t *testing.T) {
			f := unknown(t)
			var before sessionRecord
			mustView(t, f.store, func(tx *storage.Tx) error { before = readSession(t, f.s, tx, f.session); return nil })
			if _, err := callMembership(t, f.store, seatOperator, at, f.s.configureSeat, replace(nil)); err != nil {
				t.Fatalf("replace unknown history: %v", err)
			}
			started, err := f.start("new", at)
			if err != nil || started.Launch == nil || started.Launch.Mode != "new" || started.Launch.Conversation != restartFreshConversation {
				t.Fatalf("new start after the replacement = %+v, %v; want a new launch on %s", started, err, restartFreshConversation)
			}
			mustView(t, f.store, func(tx *storage.Tx) error {
				// The old session stays retired with its records and is never bound.
				if old, seat := readSession(t, f.s, tx, f.session), f.seat(); !reflect.DeepEqual(old, before) || seat.BoundSession != nil {
					t.Fatalf("the replacement changed or bound the old identity: %+v (was %+v), seat %+v", old, before, seat)
				}
				return nil
			})
		})
		t.Run("refused without the member", func(t *testing.T) {
			refused(t, unknown(t), replace(map[string]any{"replace_unknown_history": false}), "not_fresh_eligible", restartStartCommand)
			body := replace(nil)
			delete(body, "replace_unknown_history")
			refused(t, unknown(t), body, "not_fresh_eligible", restartStartCommand)
		})
		t.Run("request_invalid without expected_conversation", func(t *testing.T) {
			f := unknown(t)
			body := replace(nil)
			delete(body, "expected_conversation")
			refusal := seatShapeRefusal(t, f.s, "seat.configure", body)
			if refusal == nil {
				t.Fatal("the member without expected_conversation is accepted")
			}
			if data, _ := refusal.Data.(map[string]string); refusal.Code != contract.CodeRequestInvalid || data["pointer"] != "/replace_unknown_history" || data["reason"] != "not_allowed" {
				t.Fatalf("the member without expected_conversation = %+v", refusal)
			}
			if refusal := seatShapeRefusal(t, f.s, "seat.configure", replace(nil)); refusal != nil {
				t.Fatalf("the member with expected_conversation is refused: %+v", refusal)
			}
		})
		// The branch is exclusive: a recorded cause is D121's to decide, even
		// one that is fresh-eligible there.
		for _, cause := range []string{"rule", "deliberate"} {
			t.Run("refused for a recorded cause, "+cause, func(t *testing.T) {
				refused(t, restartSeat(t, "retired", cause, retired), replace(nil), "not_fresh_eligible", restartStartCommand)
			})
		}
		t.Run("refused for a revoked base", func(t *testing.T) {
			f := unknown(t)
			f.revoke(f.base.AgentID)
			f.register(2, "example", "claude_code") // D121 would say fresh, with this replacement
			refused(t, f, replace(nil), "not_fresh_eligible", restartStartCommand)
		})
		for name, seat := range map[string]*string{"hand-joined": nil, "on another seat": new("other")} {
			t.Run("refused with a live holder "+name, func(t *testing.T) {
				f := unknown(t)
				holder := seedResumeSession(t, f.s, f.store, 2, exampleID('a', 77), "reviewer", exampleConversation, "idle", "", at.Add(time.Hour))
				mustUpdate(t, f.store, exampleTime, func(tx *storage.Tx) error {
					r := readSession(t, f.s, tx, holder)
					r.Seat = seat
					return f.s.saveSession(tx, &r)
				})
				refused(t, f, replace(nil), "not_fresh_eligible", restartStartCommand)
			})
		}
		t.Run("refused for a seat that is not vacant", func(t *testing.T) {
			f := unknown(t)
			f.edit(func(r *seatRecord) { r.State, r.Reservation = "uncertain", questionLaunch(3, at) })
			_, err := callMembership(t, f.store, seatOperator, at, f.s.configureSeat, replace(nil))
			r := requireRefusal(t, err, contract.CodeStateConflict, false)
			if want := map[string]any{"reason": "not_fresh_eligible"}; !reflect.DeepEqual(r.Data, want) || r.Command != restartStartCommand || *f.seat().ConversationRef != exampleConversation {
				t.Fatalf("refusal data = %#v, command = %q; want %v, the start command and the conversation intact", r.Data, r.Command, want)
			}
		})
		t.Run("conversation_changed for a stale expected conversation", func(t *testing.T) {
			f := unknown(t)
			const newer = "example-newer-conversation"
			f.edit(func(r *seatRecord) { r.ConversationRef = new(newer) })
			_, err := callMembership(t, f.store, seatOperator, at, f.s.configureSeat, replace(nil))
			r := requireRefusal(t, err, contract.CodeStateConflict, false)
			if want := map[string]any{"reason": "conversation_changed"}; !reflect.DeepEqual(r.Data, want) || r.Command != restartStartCommand || *f.seat().ConversationRef != newer {
				t.Fatalf("refusal data = %#v, command = %q, seat records %q; want %v and the seat on %s", r.Data, r.Command, *f.seat().ConversationRef, want, newer)
			}
		})
		// Known limit: the contract has no operator_stopped reason for
		// configure, so a hold is state_conflict with the release command.
		t.Run("not_fresh_eligible when held", func(t *testing.T) {
			f := unknown(t)
			f.edit(func(r *seatRecord) { r.Hold, r.HoldEpoch = true, 1 })
			refused(t, f, replace(nil), "not_fresh_eligible", "agent-bus seat pause --seat desk --release")
		})
		t.Run("refused for a session principal", func(t *testing.T) {
			f := unknown(t)
			_, err := callMembership(t, f.store, continuityPrincipal(f.base, f.session), at, f.s.configureSeat, replace(nil))
			if r := requireRefusal(t, err, contract.CodeForbidden, false); !reflect.DeepEqual(r.Data, map[string]string{"capability": "operator"}) {
				t.Fatalf("a session's refusal data = %#v; want capability operator", r.Data)
			}
			f.requireVacant()
		})
	})
}

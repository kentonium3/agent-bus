package membership

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	adoptStartCommand = "agent-bus start --seat desk"
	adoptGuardCommand = adoptStartCommand + " --provider-exited"
)

// adoptRetired is inside the resume window of the fixture's session, which
// the rule retires seven days after adoptGone.
var adoptRetired = adoptGone.Add(8 * 24 * time.Hour)

// start sends seat.start in resume mode for the adopted seat, as the CLI's
// check-only ask or as the reserving request.
func (f *adoptFixture) start(at time.Time, checkOnly bool) (seatStartResult, error) {
	f.t.Helper()
	digest := sha256.Sum256([]byte(restartProof))
	result, err := callMembership(f.t, f.store, seatOperator, at, func(c *op.Call) (contract.Result, error) {
		c.CheckOnly = checkOnly
		return f.s.startSeat(c)
	}, map[string]any{"seat": "desk", "mode": "resume", "launch_proof_sha256": hex.EncodeToString(digest[:])})
	if err != nil {
		return seatStartResult{}, err
	}
	return result.Data.(seatStartResult), nil
}

// guarded requires the source guard from the reserving start and from the
// check-only one: no disposition, nothing reserved, the mark kept.
func (f *adoptFixture) guarded(at time.Time, checkOnly bool) {
	f.t.Helper()
	_, err := f.start(at, checkOnly)
	r := requireRefusal(f.t, err, contract.CodeCouldNotCheck, false)
	seat := readSeat(f.t, f.s, f.store, "desk")
	if want := map[string]any{"reason": "provider_exit_unconfirmed"}; !reflect.DeepEqual(r.Data, want) || r.Command != adoptGuardCommand ||
		seat.State != "vacant" || seat.Reservation != nil || seat.PendingAdoption == nil || seat.PendingAdoption.Credential != "source" || len(f.replaced) != 0 {
		f.t.Fatalf("guard refusal data = %#v, command = %q, seat %+v; want %v, %q and nothing reserved", r.Data, r.Command, seat, want, adoptGuardCommand)
	}
}

// fresh requires the departure answer, not the guard, and then the fenced
// fresh configure, which clears the mark and moves the seat off the departed
// conversation. reason is session_retired for a retired session.
func (f *adoptFixture) fresh(at time.Time, reason string) {
	f.t.Helper()
	_, err := f.start(at, false)
	r := requireRefusal(f.t, err, contract.CodeNotMember, true)
	want := map[string]any{"disposition": "fresh"}
	if reason != "" {
		want["reason"] = reason
	}
	if seat := readSeat(f.t, f.s, f.store, "desk"); !reflect.DeepEqual(r.Data, want) || r.Command != adoptStartCommand || seat.Reservation != nil || seat.PendingAdoption == nil {
		f.t.Fatalf("refusal data = %#v, command = %q, seat %+v; want %v and %q, with the mark kept until the configure", r.Data, r.Command, seat, want, adoptStartCommand)
	}
	body := deskBody("desk", map[string]any{"conversation_ref": restartFreshConversation, "expected_conversation": f.conversation})
	if _, err := callMembership(f.t, f.store, seatOperator, at, f.s.configureSeat, body); err != nil {
		f.t.Fatalf("fenced fresh configure: %v", err)
	}
	if seat := readSeat(f.t, f.s, f.store, "desk"); seat.PendingAdoption != nil || *seat.ConversationRef != restartFreshConversation {
		f.t.Fatalf("after the fresh configure the seat is %+v with mark %+v; want no mark, on %s", seat, seat.PendingAdoption, restartFreshConversation)
	}
}

// rejoinByHand brings the session back live through its ordinary continuity
// join, with whichever profile holds its credential.
func (f *adoptFixture) rejoinByHand(at time.Time) {
	f.t.Helper()
	if _, err := callMembership(f.t, f.store, f.subject, at, f.s.join, continuityJoin(f.conversation)); err != nil {
		f.t.Fatalf("continuity join: %v", err)
	}
}

// resumed marks the seat with the exit proof, starts it in resume mode and
// redeems the launch with the session's own credential: the first
// launch-bound join. It returns the start reply, the join's session id and
// the session as it was before the start. The role's approval is lifted
// first: the grant a resume launch draws from the seat's recorded approval is
// governance's, and TestSeatRoleApprovalGrant owns it.
func (f *adoptFixture) resumed() (started seatStartResult, joined string, before sessionRecord) {
	f.t.Helper()
	f.mark(adoptAway, true)
	policies := f.s.deps.Policies.(*fakePolicies)
	role := policies.RoleFunc
	policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
		entry, ok, err := role(tx, project, name)
		entry.NeedsApproval = false
		return entry, ok, err
	}
	before = f.stored()
	started, err := f.start(adoptAway.Add(time.Second), false)
	if err != nil || started.Launch == nil {
		f.t.Fatalf("start resume = %+v, %v; want a reserved launch", started, err)
	}
	body := continuityJoin(f.conversation)
	body["launch_id"], body["launch_proof"] = started.Launch.ID, restartProof
	result, err := callMembership(f.t, f.store, f.subject, adoptAway.Add(2*time.Second), f.s.join, body)
	if err != nil {
		f.t.Fatalf("launch-bound join: %v", err)
	}
	if data := result.Data.(joinData); data.Session != nil {
		joined = data.Session.ID
	}
	return started, joined, before
}

// Owner of vector adopt-restart (D122, amending D121): each named case of the
// vector is a subtest here, with its risk beside it. Every mark is recorded by
// the real seat.adopt, and every case runs seat.start as the operator sends it.
func TestAdoptedSeatRestart(t *testing.T) {
	// Risk (lead ruling m-ca2lecsvexxvf86hi0odusjpbg, part 1): a marked seat
	// whose hand session left has no way out, because the guard answers before
	// the departure or the left session is never fresh. Both credential states.
	entryCase(t, "marked-left-fresh", func(t *testing.T) {
		for _, exited := range []bool{false, true} {
			f := adoptStore(t)
			f.mark(adoptAway, exited)
			f.rejoinByHand(adoptAway.Add(time.Second))
			if _, err := callMembership(t, f.store, f.subject, adoptAway.Add(2*time.Second), f.s.leave, nil); err != nil || f.stored().State != "left" {
				t.Fatalf("leave: %v; session %s", err, f.stored().State)
			}
			f.fresh(adoptAway.Add(time.Minute), "")
		}
	})
	// Risk (lead ruling m-ca2lecsvexxvf86hi0odusjpbg, part 2): the D122
	// amendment leaks into ordinary seats and changes frozen D121. An unmarked
	// seat whose own session left keeps the plain refusal: no data, no
	// disposition, no command. This passed before this work package.
	entryCase(t, "unmarked-left-not-member", func(t *testing.T) {
		f := restartSeat(t, "left", "", exampleTime.Add(time.Hour))
		refuseRotation(t, f.s)
		_, err := f.start("resume", exampleTime.Add(2*time.Hour))
		if r := requireRefusal(t, err, contract.CodeNotMember, true); r.Data != nil || r.Command != "" {
			t.Fatalf("refusal data = %#v, command = %q; want D121's plain not_member", r.Data, r.Command)
		}
		f.requireVacant()
	})
	// Risk (FR-006): a resume starts a second provider beside a hand provider
	// the bus cannot see, while the hand profile still holds the credential.
	entryCase(t, "source-guard", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, false)
		f.guarded(adoptAway.Add(time.Second), false)
	})
	// Risk (AD-4): the CLI's check-only ask cannot see the guard, so it
	// launches a provider that the reserving start then refuses.
	entryCase(t, "source-guard-check-only", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, false)
		f.guarded(adoptAway.Add(time.Second), true)
	})
	// Risk: a deliberately removed session is held behind the guard, or its
	// mark survives the fresh start.
	entryCase(t, "marked-removed-fresh", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, false)
		at := adoptAway.Add(time.Second)
		mustUpdate(t, f.store, at, func(tx *storage.Tx) error {
			preview, err := f.s.remove(removeCall(tx, f.session, true, ""))
			if err != nil {
				return err
			}
			_, err = f.s.remove(removeCall(tx, f.session, false, preview.Data.(map[string]any)["effects_sha256"].(string)))
			return err
		})
		f.fresh(at.Add(time.Second), "session_retired")
	})
	// Risk: a rule-retired session that can still resume is cut over to fresh
	// without the operator's declaration. Past its window, departure answers.
	entryCase(t, "rule-retired-keeps-guard", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, false)
		f.guarded(adoptRetired, false)
		f.fresh(adoptExpired, "session_retired")
	})
	// Risk (FR-007): adoption loses the identity. A hand-joined session never
	// had a launch, so the seat resumes it without a launch-bound intent.
	entryCase(t, "seat-resumes-same-session", func(t *testing.T) {
		f := adoptStore(t)
		started, joined, before := f.resumed()
		if after := f.stored(); started.Disposition != "resume" || started.Launch.Mode != "resume" || started.Launch.Conversation != f.conversation ||
			joined != f.session || !after.live() || after.Incarnation != before.Incarnation+1 {
			t.Fatalf("start = %+v, joined session %q, session %+v; want disposition resume and session %s live at incarnation %d",
				started, joined, after, f.session, before.Incarnation+1)
		}
	})
	// Risk (FR-004): the mark outlives the seat taking over, so the seat stays
	// pinned and a later restart treats a seat session as a hand session.
	entryCase(t, "first-join-consumes-mark", func(t *testing.T) {
		f := adoptStore(t)
		f.resumed()
		seat, session := readSeat(t, f.s, f.store, "desk"), f.stored()
		view := seatStatusView(t, f.s, f.store, "desk", adoptAway.Add(3*time.Second))
		// One replacement moved the credential; the join rotated it once more.
		if seat.PendingAdoption != nil || seat.BoundSession == nil || *seat.BoundSession != f.session || session.Seat == nil || *session.Seat != "desk" ||
			view["adoption"] != nil || view["bound_session"] != f.session || len(f.replaced) != 2 {
			t.Fatalf("after the first launch-bound join: seat %+v with mark %+v, session seat %v, view adoption %v, %d replacements",
				seat, seat.PendingAdoption, session.Seat, view["adoption"], len(f.replaced))
		}
	})
}

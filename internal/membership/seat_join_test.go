package membership

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Risk guarded (FR-002, AD-6, D121): a seat brings back a session that is
// another seat's, or one on a conversation the seat no longer records, and
// leaks or rebinds an identity that is not its own. Selecting in any state
// must not widen whose session is selected.
func TestResumeSeatNeverSelectsAnotherSeatsSession(t *testing.T) {
	retired := exampleTime.Add(time.Hour)
	for _, c := range []struct {
		name   string
		change func(r *sessionRecord)
	}{
		{"another seat's session", func(r *sessionRecord) { r.Seat = new("other-seat") }},
		{"a session bound to no seat", func(r *sessionRecord) { r.Seat = nil }},
		{"a session on another conversation", func(r *sessionRecord) { r.ConversationRef = "example-other-conversation" }},
	} {
		for _, state := range []string{"idle", "gone", "retired"} {
			t.Run(c.name+", "+state, func(t *testing.T) {
				f := restartSeat(t, state, "rule", retired)
				mustUpdate(t, f.store, exampleTime, func(tx *storage.Tx) error {
					r := readSession(t, f.s, tx, f.session)
					c.change(&r)
					return f.s.saveSession(tx, &r)
				})
				_, err := f.start("resume", retired.Add(2*time.Hour))
				if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Command != "" {
					t.Fatalf("refusal = %#v; want the plain continuity refusal", r)
				}
				f.requireVacant()
			})
		}
	}
}

// Risk guarded (research R-2, AD-6; entry-restart within-window): a session
// the rule retired six days ago gets state_conflict from its seat instead of
// resuming, or the launch-bound join skips the session-principal check and
// binds the seat to another caller. The join keeps the session id, rotates
// the credential and raises the incarnation by one.
func TestSeatResumeJoinWithinWindow(t *testing.T) {
	retired := exampleTime.Add(time.Hour)
	f := restartSeat(t, "retired", "rule", retired)
	at := retired.Add(6 * 24 * time.Hour)
	started, err := f.start("resume", at)
	if err != nil || started.Disposition != "resume" {
		t.Fatalf("start resume = %+v, %v", started, err)
	}
	body := continuityJoin(exampleConversation)
	body["launch_id"], body["launch_proof"] = started.Launch.ID, restartProof
	// Another session of the agent is not the seat's session.
	other := seedResumeSession(t, f.s, f.store, 2, f.base.AgentID, "reviewer", "example-other-conversation", "gone", "", at)
	if _, err := callMembership(t, f.store, continuityPrincipal(f.base, other), at.Add(time.Second), f.s.join, body); err == nil {
		t.Fatal("another session redeemed the seat's resume launch")
	}
	rotated := 0
	f.s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		rotated++
		return exampleID('c', 11), nil
	}
	result, err := callMembership(t, f.store, continuityPrincipal(f.base, f.session), at.Add(time.Second), f.s.join, body)
	if err != nil {
		t.Fatalf("launch-bound join: %v", err)
	}
	if data := result.Data.(joinData); data.Session == nil || data.Session.ID != f.session {
		t.Fatalf("join = %+v; want the seat's session", data)
	}
	mustView(t, f.store, func(tx *storage.Tx) error {
		r, seat := readSession(t, f.s, tx, f.session), f.seat()
		if r.State != "idle" || r.Incarnation != 2 || rotated != 1 || seat.BoundSession == nil || *seat.BoundSession != f.session {
			t.Fatalf("resumed session = %+v, seat = %+v", r, seat)
		}
		return nil
	})
}

// Risk guarded (lead ruling m-zqoavf4yt2egbj510yn8m8dcv0, AD-5): attach
// reconnects on the verified-binding hint only, so an away session whose
// launch-bound join names its own current binding gets a plain state_conflict
// and its reconnect after a lease lapse stops. The hint is the one a gone or
// retired session gets. A stale launch or a wrong proof stays unhinted, and a
// refused join changes nothing.
func TestLaunchReconnectHintForAwaySession(t *testing.T) {
	lapsed := exampleTime.Add(time.Hour)
	f := restartSeat(t, "idle", "", lapsed)
	refuseRotation(t, f.s)
	launch := seatLaunch{seatLaunchView: seatLaunchView{ID: exampleID('l', 1), Conversation: exampleConversation, Mode: "new",
		ReservedAt: contract.FormatTime(exampleTime), Deadline: contract.FormatTime(exampleTime), Dispatch: "completed", Process: "alive"},
		Launcher: seatOperator.CredentialID, Proof: fmt.Sprintf("%x", sha256.Sum256([]byte(restartProof)))}
	mustUpdate(t, f.store, exampleTime, func(tx *storage.Tx) error {
		r, err := f.s.seat(tx, restartSeatID)
		r.State, r.BoundSession, r.Reservation = "ready", &f.session, &launch
		return cmp.Or(err, f.s.saveSeat(tx, r))
	})
	before := f.seat()
	join := func(id, proof string) *contract.Refusal {
		t.Helper()
		body := continuityJoin(exampleConversation)
		body["launch_id"], body["launch_proof"] = id, proof
		_, err := callMembership(t, f.store, continuityPrincipal(f.base, f.session), lapsed.Add(time.Hour), f.s.join, body)
		return requireRefusal(t, err, contract.CodeStateConflict, false)
	}
	if r := join(launch.ID, restartProof); !reflect.DeepEqual(r.Data, map[string]any{"launch": launch.seatLaunchView}) || r.Command != "" {
		t.Fatalf("away session on its current binding: data = %#v, command = %q; want the reconnect hint", r.Data, r.Command)
	}
	if r := join(exampleID('l', 9), restartProof); r.Data != nil {
		t.Fatalf("a stale launch was hinted: %#v", r.Data)
	}
	if r := join(launch.ID, strings.Repeat("B", 43)); r.Data != nil {
		t.Fatalf("a wrong proof was hinted: %#v", r.Data)
	}
	mustView(t, f.store, func(tx *storage.Tx) error {
		if r := readSession(t, f.s, tx, f.session); r.State != "idle" || r.Incarnation != 1 || !reflect.DeepEqual(f.seat(), before) {
			t.Fatalf("a refused join changed the session or the seat: %+v, %+v", r, f.seat())
		}
		return nil
	})
}

// Risk guarded (Codex WP03 round 1 finding 2): a resume launch is redeemed by
// a session that is not the seat's, on the same conversation and agent, and
// the seat's session is evaluated for it: the resume decision's refusal tells
// that caller the other session's retirement or holder state. The caller is
// checked against the seat's session first and gets a plain state_conflict.
func TestSeatResumeJoinRefusesAnotherSessionBeforeTheDecision(t *testing.T) {
	gone := exampleTime.Add(time.Hour)
	f := restartSeat(t, "gone", "", gone)
	refuseRotation(t, f.s)
	started, err := f.start("resume", gone.Add(time.Hour))
	if err != nil {
		t.Fatalf("start resume: %v", err)
	}
	// Twenty days on the seat's session is retired past its window, so the
	// resume decision refuses it. Another session of the agent, gone on the
	// same conversation in another role, presents the launch.
	at := gone.Add(20 * 24 * time.Hour)
	other := seedResumeSession(t, f.s, f.store, 2, f.base.AgentID, "reviewer", exampleConversation, "gone", "", at)
	body := continuityJoin(exampleConversation)
	body["launch_id"], body["launch_proof"] = started.Launch.ID, restartProof
	_, err = callMembership(t, f.store, continuityPrincipal(f.base, other), at.Add(time.Second), f.s.join, body)
	if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Data != nil || r.Command != "" {
		t.Fatalf("another session's refusal = %#v; want the plain state_conflict", r)
	}
	mustView(t, f.store, func(tx *storage.Tx) error {
		if r := readSession(t, f.s, tx, f.session); r.State != "gone" || r.Incarnation != 1 {
			t.Fatalf("the refused join changed the seat's session: %+v", r)
		}
		return nil
	})
}

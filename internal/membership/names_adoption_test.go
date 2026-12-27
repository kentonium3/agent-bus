package membership

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const exampleDesk = "example-desk"

func adoptionCall(t *testing.T, s *Service, store *storage.Store, at time.Time, conversation string, with map[string]any) (map[string]any, error) {
	t.Helper()
	body := map[string]any{"schema_version": 1, "seat": exampleDesk, "project": exampleProject, "role": "worker", "machine": "example-m",
		"backend": "attended", "provider": "claude_code", "workspace": "/example", "conversation_ref": conversation}
	for member, value := range with {
		body[member] = value
	}
	result, err := callMembership(t, store, admissionOperator, at, s.configureSeat, body)
	if err != nil {
		return nil, err
	}
	return seatData(t, result), nil
}

func adoptedStart(t *testing.T, s *Service, store *storage.Store, at time.Time, mode string) error {
	t.Helper()
	_, err := callMembership(t, store, admissionOperator, at, s.startSeat, map[string]any{"schema_version": 1, "seat": exampleDesk, "mode": mode,
		"launch_proof_sha256": strings.Repeat("a", 64)})
	return err
}

func refusedNaming(t *testing.T, err error, seat string) {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeStateConflict || !reflect.DeepEqual(refusal.Data, map[string]string{"seat": seat}) {
		t.Fatalf("configure = %v, want state_conflict naming %s", err, seat)
	}
}

// Risk (D110, C-3, WP05 review round 4, lead ruling
// m-3ypuseukfz2y2x9dgvt562zvg8): every join now has a join seat that records
// its conversation, so the attended adoption of a joined conversation is
// refused for every conversation, or a start of the adopted seat runs a second
// provider while the first is live. Owner of vectors entry-live-new and
// entry-live-adoption, step 0.
func TestAttendedAdoptionOfNamedConversation(t *testing.T) {
	s, store, base := namesStore(t, 2, "claude_code")
	name := exampleName + "1"
	view := named(t, s, store, base, 1, name)
	at := after(5)
	// Only attended adoption leaves the join seat out.
	_, err := adoptionCall(t, s, store, at, view.ConversationRef, map[string]any{"backend": "terminal"})
	refusedNaming(t, err, name)
	// A session seated on another conversation's join seat is not eligible.
	other := named(t, s, store, base, 3, exampleName+"2")
	seated := func(seat string) {
		t.Helper()
		mustUpdate(t, store, at, func(tx *storage.Tx) error {
			session := readSession(t, s, tx, view.ID)
			session.Seat = &seat
			return s.saveSession(tx, &session)
		})
	}
	seated(*other.Seat)
	if _, err := adoptionCall(t, s, store, at, view.ConversationRef, nil); err == nil {
		t.Fatalf("a session seated on %s, another conversation's join seat, was adopted", *other.Seat)
	}
	seated(name)
	adopted, err := adoptionCall(t, s, store, at, view.ConversationRef, nil)
	if err != nil || adopted["session_state"] != "idle" || adopted["phase"] != "requested" || adopted["bound_session"] != nil ||
		adopted["conversation_ref"] != view.ConversationRef {
		t.Fatalf("adopting a named live conversation = %v, %v; want the vacant seat showing the idle session", adopted, err)
	}
	for _, mode := range []string{"new", "resume"} {
		if refusal := requireRefusal(t, adoptedStart(t, s, store, at, mode), contract.CodeSessionLive, false); refusal.Command != "agent-bus start --seat "+exampleDesk {
			t.Fatalf("%s on a live adopted session: %+v", mode, refusal)
		}
	}
	wantSeat(t, s, store, name, "ready", &view.ID)
	wantSeat(t, s, store, exampleDesk, "vacant", nil)
}

// Risk (C-3, lead ruling m-3ypuseukfz2y2x9dgvt562zvg8): the adoption leaves
// out more than the adopted session's own join seat, so a conversation that
// another join seat records is taken by two seats.
func TestAdoptionRefusesAnotherJoinSeat(t *testing.T) {
	s, store, base := namesStore(t, 2, "claude_code")
	first := exampleName + "1"
	view := named(t, s, store, base, 1, first)
	// A second agent joins from the same conversation reference and has its
	// own join seat, which is not the adopted session's.
	other := namedAgent(t, s, store, 22, "example-n", "claude_code")
	joined, err := callMembership(t, store, other, after(3), s.join, map[string]any{"schema_version": 1,
		"conversation_ref": view.ConversationRef, "bearer_sha256": hashOf(3), "project": exampleProject, "role": "worker", "workspace_ref": "example-workspace"})
	if err != nil {
		t.Fatal(err)
	}
	minted, err := acknowledgeAt(t, s, store, other, joined, 4)
	if err != nil {
		t.Fatal(err)
	}
	second := minted.Data.(map[string]any)["session"].(core.SessionView)
	if second.Seat == nil || *second.Seat == first || second.ConversationRef != view.ConversationRef {
		t.Fatalf("the second agent's session = %+v, want its own join seat on %s", second, view.ConversationRef)
	}
	_, err = adoptionCall(t, s, store, after(5), view.ConversationRef, nil)
	refusedNaming(t, err, first)
	if stored := readSeat(t, s, store, exampleDesk); stored.ID != "" {
		t.Fatalf("a refused adoption wrote the seat: %+v", stored)
	}
}

// Risk (D135, lead rulings m-3ypuseukfz2y2x9dgvt562zvg8, condition 3, and
// m-4ut3fxwxycg5s3kx2kxblitu08): after adoption a start of the adopted seat
// reserves it or rebinds the old join seat, the conversation's own return
// loses its name, or a conversation that left can never join again because
// the adopted seat records it. No start binds an adopted seat, as before S3;
// a fresh join after leaving has no seat and no name, as before S3.
func TestAdoptedSeatNeverTakesTheJoinSeat(t *testing.T) {
	s, store, base := namesStore(t, 2, "claude_code")
	name := exampleName + "1"
	view := named(t, s, store, base, 1, name)
	if _, err := adoptionCall(t, s, store, after(3), view.ConversationRef, nil); err != nil {
		t.Fatal(err)
	}
	at := goneAt(t, s, store, view.ID).Add(time.Second)
	for _, mode := range []string{"new", "resume"} {
		requireRefusal(t, adoptedStart(t, s, store, at, mode), contract.CodeStateConflict, false)
		wantSeat(t, s, store, name, "vacant", nil)
		wantSeat(t, s, store, exampleDesk, "vacant", nil)
	}
	// The conversation's own return gets its own join seat back.
	back := comeBack(t, s, store, base, view, at)
	if back.ID != view.ID || back.Seat == nil || *back.Seat != name {
		t.Fatalf("continuity session = %+v, want %s named %s", back, view.ID, name)
	}
	wantSeat(t, s, store, name, "ready", &view.ID)
	wantSeat(t, s, store, exampleDesk, "vacant", nil)

	// It leaves, which retires its name, and joins again fresh.
	left := at.Add(time.Second)
	if _, err := callMembership(t, store, continuityPrincipal(base, view.ID), left, s.leave, map[string]any{"schema_version": 1}); err != nil {
		t.Fatal(err)
	}
	joined, err := callMembership(t, store, base, left.Add(time.Second), s.join, map[string]any{"schema_version": 1,
		"conversation_ref": view.ConversationRef, "bearer_sha256": hashOf(7), "project": exampleProject, "role": "worker", "workspace_ref": "example-workspace"})
	if err != nil {
		t.Fatal(err)
	}
	minted, err := callMembership(t, store, base, left.Add(2*time.Second), s.acknowledge, ackRequest(joined.Data.(joinData).Intent.ID))
	if err != nil {
		t.Fatalf("the fresh join of an adopted conversation: %v", err)
	}
	fresh := minted.Data.(map[string]any)["session"].(core.SessionView)
	if fresh.ID == view.ID || fresh.Seat != nil || isJoinSeat(t, s, store, exampleName+"2") || readSeat(t, s, store, exampleName+"2").ID != "" {
		t.Fatalf("the fresh session = %+v, want a new session with no seat and no join seat minted", fresh)
	}
	wantSeat(t, s, store, name, "retired", nil)
	wantSeat(t, s, store, exampleDesk, "vacant", nil)
	// A join seat's view carries its own session alone, never the new one.
	if shown := seatStatusView(t, s, store, name, left.Add(3*time.Second)); shown["session_state"] != "left" {
		t.Fatalf("the retired join seat shows session_state %v, want its own session's, left", shown["session_state"])
	}
}

// Risk (FR-006, FR-015, lead ruling m-4ut3fxwxycg5s3kx2kxblitu08): a
// conversation an operator's seat records joins with no name, and a join with
// no join seat gets past the role limit or the project's seat maximum, or
// holds a place that nothing counts.
func TestUnnamedJoinCountsTowardLimits(t *testing.T) {
	for _, row := range []struct {
		name          string
		role, maximum int
		want          map[string]any
	}{
		{"role full", 1, 0, full(1, 1)},
		{"project full", 2, 1, projectFull(1, 1)},
	} {
		t.Run(row.name, func(t *testing.T) {
			recorded := func(t *testing.T) (*Service, *storage.Store, op.Principal, contract.Result) {
				t.Helper()
				s, store, base := namesStore(t, row.role, "claude_code")
				if row.maximum != 0 {
					s.deps.Policies = limitedPolicies{s.deps.Policies.(*fakePolicies), map[string]int{exampleProject: row.maximum}}
				}
				const conversation = "example-conv-desk"
				if _, err := adoptionCall(t, s, store, after(0), conversation, nil); err != nil {
					t.Fatal(err)
				}
				joined, err := callMembership(t, store, base, after(1), s.join, map[string]any{"schema_version": 1, "conversation_ref": conversation,
					"bearer_sha256": hashOf(1), "project": exampleProject, "role": "worker", "workspace_ref": "example-workspace"})
				if err != nil {
					t.Fatal(err)
				}
				return s, store, base, joined
			}
			// The place is taken before it acknowledges: it is refused.
			s, store, base, joined := recorded(t)
			named(t, s, store, base, 2, exampleName+"1")
			_, err := acknowledgeAt(t, s, store, base, joined, 4)
			requireComparison(t, err, contract.CodeChoiceRequired, true, row.want)

			// It acknowledges first: it has no name, and it holds the place.
			s, store, base, joined = recorded(t)
			minted, err := acknowledgeAt(t, s, store, base, joined, 2)
			if err != nil {
				t.Fatal(err)
			}
			if view := minted.Data.(map[string]any)["session"].(core.SessionView); view.Seat != nil {
				t.Fatalf("the session of a recorded conversation is named %s", *view.Seat)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				room, err := s.roleOccupancy(tx, core.IntentScope{Project: exampleProject, Role: "worker"}, "", after(3))
				if err != nil || room.open() || room.Holders != 1 || !reflect.DeepEqual(room.data(), row.want) {
					t.Fatalf("occupancy after the unnamed join = %+v (%v), want one holder and %v", room, err, row.want)
				}
				return nil
			})
		})
	}
}

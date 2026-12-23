package membership

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Risk guarded (AD-4, AD-10, FR-013): a new start mints over a recorded
// conversation, replaces one that has joined, or starts a second provider on
// an adopted conversation whose first provider is still live. The duplicate,
// reservation and race cases are in TestSeatConfigureEntry.
func TestConversationUniqueAtConfigureAndReserve(t *testing.T) {
	s, store, _ := seatEntryStore(t)
	start := func(seat, mode string, at time.Time) (seatLaunchView, error) {
		result, err := callMembership(t, store, seatOperator, at, s.startSeat, map[string]any{"seat": seat, "mode": mode, "launch_proof_sha256": strings.Repeat("a", 64)})
		if err != nil {
			return seatLaunchView{}, err
		}
		return *result.Data.(seatStartResult).Launch, nil
	}
	// A new start uses the recorded conversation while it has never joined.
	configureSeatOK(t, s, store, seatBody("desk", map[string]any{"role": "reviewer", "workspace": "/example", "conversation_ref": "conversation-c"}), contract.CodeOK)
	if launch, err := start("desk", "new", exampleTime); err != nil || launch.Conversation != "conversation-c" {
		t.Fatalf("new start = %+v, %v", launch, err)
	}

	// An unseated session already holds conversation-d with a current lease.
	live := validSessionRecord(exampleID('s', 4), exampleTime)
	live.ConversationRef = "conversation-d"
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSession(tx, &live) })
	adopt := map[string]any{"role": "worker", "workspace": "/example", "conversation_ref": "conversation-d"}
	// Only an attended seat adopts it; the seat stays requested and shows the session.
	refuseMembership(t, store, seatOperator, s.configureSeat, seatBody("terminal", adopt), contract.CodeStateConflict, "", false)
	adopt["backend"] = "attended"
	if view := configureSeatOK(t, s, store, seatBody("adopted", adopt), contract.CodeOK); view["session_state"] != "idle" || view["phase"] != "requested" || view["bound_session"] != nil {
		t.Fatalf("adopted seat = %v", view)
	}
	// While that provider is live no start reserves the seat.
	for _, mode := range []string{"resume", "new"} {
		_, err := start("adopted", mode, exampleTime)
		if refusal := requireRefusal(t, err, contract.CodeSessionLive, false); refusal.Command != "agent-bus start --seat adopted" {
			t.Fatalf("%s on a live adopted session: %+v", mode, refusal)
		}
	}
	// Once its lease has lapsed the session is away, not live, and it is still never replaced.
	lapsed := exampleTime.Add(2 * time.Minute)
	if view := seatStatusView(t, s, store, "adopted", lapsed); view["session_state"] != "away" {
		t.Fatalf("lapsed session_state = %v", view["session_state"])
	}
	_, err := start("adopted", "new", lapsed)
	if refusal := requireRefusal(t, err, contract.CodeStateConflict, false); refusal.Command != "agent-bus start --seat adopted" {
		t.Fatalf("new on a joined conversation: %+v", refusal)
	}
	if stored := storedSeat(t, s, store, "adopted"); stored["conversation_ref"] != "conversation-d" || stored["reservation"] != nil {
		t.Fatalf("a refused start changed the seat: %v", stored)
	}

	// Codex WP05 round 1 finding 4: a vacant seat whose conversation joined
	// in one project is moved to another. The conversation has still joined,
	// so the move is refused (agent-bus#225 post-merge F12: an accepted move
	// left a seat no start could use), and --new still reserves nothing.
	configureSeatOK(t, s, store, seatBody("moved", map[string]any{"role": "worker", "workspace": "/example", "conversation_ref": "conversation-e"}), contract.CodeOK)
	moved := validSessionRecord(exampleID('s', 5), exampleTime)
	moved.ConversationRef, moved.Seat = "conversation-e", new("moved")
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSession(tx, &moved) })
	refuseMembership(t, store, seatOperator, s.configureSeat, seatBody("moved", map[string]any{"project": "other-project", "role": "worker", "workspace": "/example"}), contract.CodeStateConflict, "", false)
	_, err = start("moved", "new", lapsed)
	requireRefusal(t, err, contract.CodeStateConflict, false)
	if stored := storedSeat(t, s, store, "moved"); stored["reservation"] != nil || stored["project"] != exampleProject {
		t.Fatalf("a joined conversation was moved or reserved: %v", stored)
	}

	// A retirement's cause decides whether a start may replace the conversation.
	// The operator reads it on the seat; a project member with roster does not.
	live.State, live.Retirement = "retired", &core.SessionRetirement{Cause: "rule", At: contract.FormatTime(lapsed)}
	mustUpdate(t, store, lapsed, func(tx *storage.Tx) error { return s.saveSession(tx, &live) })
	if view := seatStatusView(t, s, store, "adopted", lapsed); view["session_state"] != "retired" ||
		!reflect.DeepEqual(view["session_retirement"], map[string]any{"cause": "rule", "at": contract.FormatTime(lapsed)}) {
		t.Fatalf("the operator's view = %v", view)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		member := op.Principal{Kind: op.Session, SessionID: live.ID, Grants: []string{"roster"}}
		result, err := s.seatStatus(&op.Call{Tx: tx, Now: lapsed, Principal: member, Query: map[string]string{"seat": "adopted"}})
		if err != nil {
			return err
		}
		if view := seatData(t, result); view["session_state"] != "retired" || view["session_retirement"] != nil {
			t.Fatalf("a member's view = %v", view)
		}
		return nil
	})
}

// Risk guarded (Codex WP05 round 2): the history a seat discloses is scoped
// to its project and role and is the newest session, and the same lookup
// decided who may record or start a conversation. A seat in another project
// then claims a joined conversation and blocks its attended adoption, and a
// newer gone session hides an older provider that is still live.
func TestConversationHistoryIsConversationWide(t *testing.T) {
	s, store, _ := seatEntryStore(t)
	// An unseated session in the example project holds conversation-f.
	held := validSessionRecord(exampleID('s', 6), exampleTime)
	held.ConversationRef = "conversation-f"
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSession(tx, &held) })
	claim := map[string]any{"project": "other-project", "role": "worker", "workspace": "/example", "conversation_ref": "conversation-f"}
	for _, backend := range []string{"terminal", "attended"} {
		claim["backend"] = backend
		refuseMembership(t, store, seatOperator, s.configureSeat, seatBody("claimant", claim), contract.CodeStateConflict, "", false)
		if stored := storedSeat(t, s, store, "claimant"); stored != nil {
			t.Fatalf("another project's %s seat recorded a joined conversation: %v", backend, stored)
		}
	}
	// Its own project's attended adoption is not blocked by the refused claims.
	claim["project"] = exampleProject
	if view := configureSeatOK(t, s, store, seatBody("adopter", claim), contract.CodeOK); view["conversation_ref"] != "conversation-f" || view["session_state"] != "idle" {
		t.Fatalf("attended adoption = %v", view)
	}

	// Two sessions hold conversation-g: an older one in another role, still
	// live, and a newer one on the seat that has gone.
	configureSeatOK(t, s, store, seatBody("masked", map[string]any{"role": "worker", "workspace": "/example", "conversation_ref": "conversation-g"}), contract.CodeOK)
	later := exampleTime.Add(30 * time.Second)
	older := validSessionRecord(exampleID('s', 7), later)
	older.ConversationRef, older.Agent, older.Role = "conversation-g", exampleID('a', 2), "reviewer"
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSession(tx, &older) })
	newer := validSessionRecord(exampleID('s', 8), exampleTime)
	newer.ConversationRef, newer.State, newer.Seat = "conversation-g", "gone", new("masked")
	newer.RetireDeadline = new(contract.FormatTime(exampleTime.Add(time.Hour)))
	mustUpdate(t, store, later, func(tx *storage.Tx) error { return s.saveSession(tx, &newer) })
	if view := seatStatusView(t, s, store, "masked", later); view["session_state"] != "gone" {
		t.Fatalf("the seat shows %v, want its newest session", view["session_state"])
	}
	for _, mode := range []string{"resume", "new"} {
		_, err := callMembership(t, store, seatOperator, later, s.startSeat, map[string]any{"seat": "masked", "mode": mode, "launch_proof_sha256": strings.Repeat("a", 64)})
		requireRefusal(t, err, contract.CodeSessionLive, false)
	}
	if stored := storedSeat(t, s, store, "masked"); stored["reservation"] != nil {
		t.Fatalf("a start reserved a conversation with a live session: %v", stored)
	}
}

// Risk guarded (agent-bus#225 post-merge F12): a stopped seat keeps the
// conversation that joined under its old role, a role change is accepted, and
// then neither a new start nor a resume can ever start the seat.
func TestSeatRoleChangeKeepsJoinedConversationRefused(t *testing.T) {
	s, store, _ := seatEntryStore(t)
	configureSeatOK(t, s, store, seatBody("desk", map[string]any{"role": "worker", "workspace": "/example", "conversation_ref": "conversation-r"}), contract.CodeOK)
	// The seat joined under worker and its session has stopped: the seat is vacant.
	stopped := validSessionRecord(exampleID('s', 9), exampleTime.Add(-time.Hour))
	stopped.ConversationRef, stopped.Seat = "conversation-r", new("desk")
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSession(tx, &stopped) })
	before := storedSeat(t, s, store, "desk")
	refuseMembership(t, store, seatOperator, s.configureSeat, seatBody("desk", map[string]any{"role": "reviewer", "workspace": "/example"}), contract.CodeStateConflict, "", false)
	if after := storedSeat(t, s, store, "desk"); !reflect.DeepEqual(after, before) || after["role"] != "worker" {
		t.Fatalf("a refused role change wrote the seat: %v, was %v", after, before)
	}
	// The same role keeps its conversation, and a role change that clears it is accepted.
	configureSeatOK(t, s, store, seatBody("desk", map[string]any{"role": "worker", "workspace": "/example", "autostart": true}), contract.CodeOK)
	if view := configureSeatOK(t, s, store, seatBody("desk", map[string]any{"role": "reviewer", "workspace": "/example", "conversation_ref": nil}), contract.CodeOK); view["conversation_ref"] != nil {
		t.Fatalf("cleared conversation = %v", view)
	}
}

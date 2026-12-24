package cli

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// detachedChild stands in for the tmux child and records what it was given.
func detachedChild(t *testing.T) *[]launcher.ChildInput {
	t.Helper()
	var dispatched []launcher.ChildInput
	previous := invokeSeatChild
	invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
		if mode == "--dispatch" {
			dispatched = append(dispatched, input)
			return launcher.ChildResult{Dispatch: "completed"}
		}
		return launcher.ChildResult{Endpoint: "fake-terminal", Process: launcher.Alive}
	}
	t.Cleanup(func() { invokeSeatChild = previous })
	return &dispatched
}

// Risk guarded (quickstart 22): manual start and autostart must reach the same
// mode from the same facts, and must never release or replace a launch on
// unknown evidence. The server half of these rows is WP05's and mission B's.
func TestStartSeatModeDecision(t *testing.T) {
	launch := &seatLaunch{ID: seatBusLaunch}
	for _, row := range []struct {
		name     string
		view     seatView
		dispatch string
		process  launcher.Observation
		want     startDecision
	}{
		{"held in any state", seatView{Hold: true, State: "starting", Launch: launch}, "completed", launcher.Absent, startDecision{startLeave, "held"}},
		{"vacant, never joined", seatView{State: "vacant", Session: neverJoined}, "unknown", launcher.Unknown, startDecision{startNew, "never_joined"}},
		{"vacant, history unknown", seatView{State: "vacant"}, "unknown", launcher.Unknown, startDecision{startLeave, "evidence_unknown"}},
		{"vacant, live adopted session", seatView{State: "vacant", Session: "working"}, "unknown", launcher.Unknown, startDecision{startLeave, "process_alive"}},
		{"vacant, away session", seatView{State: "vacant", Session: "away"}, "unknown", launcher.Unknown, startDecision{startResume, "session_resumable"}},
		{"vacant, rule-retired session", seatView{State: "vacant", Session: "retired"}, "unknown", launcher.Unknown, startDecision{startResume, "session_resumable"}},
		{"process alive", seatView{State: "ready", Launch: launch}, "completed", launcher.Alive, startDecision{startLeave, "process_alive"}},
		{"process alive, bound working session", seatView{State: "ready", Launch: launch, Session: "working", Bound: "s-1"}, "completed", launcher.Alive, startDecision{startLeave, "process_alive"}},
		{"completed and absent", seatView{State: "uncertain", Launch: launch}, "completed", launcher.Absent, startDecision{startStop, "completed_dispatch_absent"}},
		{"outstanding dispatch", seatView{State: "starting", Launch: launch}, "unknown", launcher.Absent, startDecision{startLeave, "evidence_unknown"}},
		{"unknown process", seatView{State: "ready", Launch: launch, Session: "idle"}, "completed", launcher.Unknown, startDecision{startLeave, "evidence_unknown"}},
	} {
		if got := decideStart(row.view, row.dispatch, row.process, false); got != row.want {
			t.Errorf("%s: decision = %+v, want %+v", row.name, got, row.want)
		}
	}
	// Risk guarded (round 7; D121): this is the decision autostart shares (its
	// caller is WP08's, so the rows run here directly). A killed provider whose
	// lease is still live must not strand its seat: an absent probe releases a
	// bound idle or working session too (AD-2). A bound session whose state the
	// server does not serve is still left alone; another boot still releases it.
	stop, leave := startDecision{startStop, "completed_dispatch_absent"}, startDecision{startLeave, "evidence_unknown"}
	for _, row := range []struct {
		session  sessionState
		bound    string
		rebooted bool
		want     startDecision
	}{
		{"working", "s-1", false, stop}, {"idle", "s-1", false, stop}, {"", "s-1", false, leave},
		{"away", "s-1", false, stop}, {"gone", "s-1", false, stop}, {"", "", false, stop}, {neverJoined, "", false, stop},
		{"working", "s-1", true, stop}, {"", "s-1", true, stop},
	} {
		view := seatView{State: "ready", Launch: launch, Session: row.session, Bound: row.bound}
		if got := decideStart(view, "completed", launcher.Absent, row.rebooted); got != row.want {
			t.Errorf("session %q, bound %q, rebooted %v: decision = %+v, want %+v", row.session, row.bound, row.rebooted, got, row.want)
		}
	}
	t.Run("recorded", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		dispatched := detachedChild(t)
		bus.run("start", "--seat", "desk", "--json")
		if len(bus.starts) == 0 || bus.starts[0]["mode"] != "new" || len(*dispatched) != 1 ||
			(*dispatched)[0].Conversation != "recorded-conversation" || (*dispatched)[0].Mode != "new" {
			t.Fatalf("starts = %v, dispatched = %+v", bus.starts, *dispatched)
		}
	})
	t.Run("joined-new", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"] = "away"
		exit, stdout := bus.run("start", "--seat", "desk", "--new", "--json")
		if exit != 2 || len(bus.starts) != 0 || !strings.Contains(stdout, `"code":"state_conflict"`) ||
			!strings.Contains(stdout, `"command":"agent-bus start --seat desk"`) || bus.view["conversation_ref"] != "recorded-conversation" {
			t.Fatalf("exit %d, starts %d, output %s", exit, len(bus.starts), stdout)
		}
	})
	// Risk guarded (round 5): the server answers a hosted start by its
	// admission before it checks the conversation, so a backend that is closed
	// says so. The client must not answer for it: --new on a joined hosted seat
	// reaches the server and reports the server's refusal.
	t.Run("joined-new-hosted", func(t *testing.T) {
		bus := newSeatBus(t, "hosted")
		bus.view["session_state"] = "gone"
		bus.refuseStart = func(map[string]any) []byte {
			return contract.RefusalEnvelope("seat.start", contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": "desk"}))
		}
		exit, stdout := bus.run("start", "--seat", "desk", "--new", "--json")
		if exit != 3 || len(bus.starts) != 1 || bus.starts[0]["mode"] != "new" || !strings.Contains(stdout, `"code":"could_not_check"`) {
			t.Fatalf("exit %d, starts %v, output %s", exit, bus.starts, stdout)
		}
	})
	t.Run("resume", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"] = "away"
		dispatched := detachedChild(t)
		bus.run("start", "--seat", "desk", "--json")
		if len(bus.starts) == 0 || bus.starts[0]["mode"] != "resume" || len(bus.configures) != 0 ||
			len(*dispatched) != 1 || (*dispatched)[0].Mode != "resume" || (*dispatched)[0].Conversation != "recorded-conversation" {
			t.Fatalf("starts = %v, dispatched = %+v", bus.starts, *dispatched)
		}
	})
	// Risk guarded (D121, AD-6): the server alone decides whether a refused
	// resume starts fresh. The CLI follows seat.start's disposition and computes
	// no window: each view below serves a retirement that the deleted client
	// rule would not have started fresh from (inside seven days, deliberate, or
	// none). The replacement names the conversation it was decided on, so the
	// server can refuse to overwrite a newer one.
	retired, left := joinRefusals(t)
	recent := contract.FormatTime(time.Now().UTC().Add(-time.Hour))
	for name, row := range map[string]struct {
		retirement any
		data       map[string]any
	}{
		"expired":           {map[string]any{"cause": "rule", "at": recent}, map[string]any{"disposition": "fresh", "reason": "session_retired"}},
		"removed-confirmed": {map[string]any{"cause": "deliberate", "at": recent}, map[string]any{"disposition": "fresh", "reason": "session_retired"}},
		"re-registered":     {nil, map[string]any{"disposition": "fresh"}}, // A revoked base that a new agent replaced.
	} {
		t.Run(name, func(t *testing.T) {
			bus := newSeatBus(t, "terminal")
			bus.view["session_state"], bus.view["session_retirement"] = "retired", row.retirement
			bus.refuseStart, bus.replayStart = disposed(contract.CodeNotMember, row.data, "agent-bus start --seat desk"), true
			dispatched := detachedChild(t)
			_, stdout := bus.run("start", "--seat", "desk", "--json")
			fresh, _ := bus.view["conversation_ref"].(string)
			if len(bus.starts) < 2 || bus.starts[0]["mode"] != "resume" || bus.starts[1]["mode"] != "new" || len(bus.configures) != 1 ||
				bus.configures[0]["seat"] != "desk" || bus.configures[0]["expected_conversation"] != "recorded-conversation" ||
				fresh == "" || fresh == "recorded-conversation" || bus.configures[0]["conversation_ref"] != fresh ||
				len(*dispatched) != 1 || (*dispatched)[0].Conversation != fresh || (*dispatched)[0].Mode != "new" ||
				!strings.Contains(bus.stderr.String(), "could not resume") || !strings.Contains(stdout, `"identity_resumed":false`) {
				t.Fatalf("starts = %v, configures = %v, dispatched = %+v, output %s, stderr = %s", bus.starts, bus.configures, *dispatched, stdout, bus.stderr.String())
			}
		})
	}
	// Risk guarded (D121, lead ruling for WP05): a removed session must never be
	// re-enrolled on a guess. B's refusal with no disposition, on a vacant seat
	// whose view serves a retired session and no retirement, is unknown history:
	// the operator is sent to the seat's questions, and nothing is recorded or
	// dispatched.
	t.Run("removed-unknown-history", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"] = "retired"
		bus.refuseStart = retired
		dispatched := detachedChild(t)
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if exit != 2 || len(bus.starts) != 1 || len(bus.configures) != 0 || len(*dispatched) != 0 || bus.view["conversation_ref"] != "recorded-conversation" ||
			!strings.Contains(stdout, `"code":"state_conflict"`) || !strings.Contains(stdout, `"command":"agent-bus seat questions --seat desk"`) {
			t.Fatalf("exit %d, starts %v, configures %v, output %s", exit, bus.starts, bus.configures, stdout)
		}
	})
	// Risk guarded (plan round 2, finding 3): the same refusal with a rule
	// retirement served is a place taken, which B refuses inside the window.
	// Turning it into fresh would discard a resumable conversation, so B's own
	// answer and next step reach the operator, whatever the retirement's age:
	// with no disposition the CLI computes nothing.
	for name, age := range map[string]time.Duration{"slot-taken-in-window": time.Hour, "slot-taken-old-retirement": 30 * 24 * time.Hour} {
		t.Run(name, func(t *testing.T) {
			bus := newSeatBus(t, "terminal")
			at := contract.FormatTime(time.Now().UTC().Add(-age))
			bus.view["session_state"], bus.view["session_retirement"] = "retired", map[string]any{"cause": "rule", "at": at}
			bus.refuseStart = retired
			dispatched := detachedChild(t)
			_, stdout := bus.run("start", "--seat", "desk", "--json")
			// B's own next step, as its frozen refusal gives it.
			var refusal struct {
				Next struct{ Command string } `json:"next_step"`
			}
			if json.Unmarshal(retired(map[string]any{"mode": "resume"}), &refusal) != nil || !strings.HasPrefix(refusal.Next.Command, "agent-bus enroll advance ") {
				t.Fatalf("B's refusal names no next step: %+v", refusal)
			}
			if len(bus.configures) != 0 || len(*dispatched) != 0 || bus.view["conversation_ref"] != "recorded-conversation" || !strings.Contains(stdout, `"code":"not_member"`) ||
				!strings.Contains(stdout, `"reason":"session_retired"`) || !strings.Contains(stdout, `"command":"`+refusal.Next.Command+`"`) {
				t.Fatalf("configures %v, output %s", bus.configures, stdout)
			}
		})
	}
	// Risk guarded (D121, AD-7): a revoked base with no replacement cannot be
	// started at all. The operator gets the recovery command, and nothing is
	// recorded, reserved again or dispatched.
	t.Run("recover", func(t *testing.T) {
		const issue = "agent-bus identity issue --max-registrations 1 --expires-in-seconds 3600 --secret-out <FILE>"
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"] = "away"
		bus.refuseStart = disposed(contract.CodeUnauthenticated, map[string]any{"disposition": "recover"}, issue)
		dispatched := detachedChild(t)
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if exit == 0 || len(bus.starts) != 1 || len(bus.configures) != 0 || len(*dispatched) != 0 || bus.view["conversation_ref"] != "recorded-conversation" ||
			!strings.Contains(stdout, `"code":"unauthenticated"`) || !strings.Contains(stdout, `"disposition":"recover"`) ||
			!strings.Contains(stdout, `agent-bus identity issue --max-registrations 1`) ||
			!strings.Contains(bus.stderr.String(), "agent-bus identity register --registration-secret-file <FILE> --provider claude_code --model <MODEL>") || !strings.Contains(bus.stderr.String(), "the profile it launches from (this account on ") {
			t.Fatalf("exit %d, starts %v, configures %v, output %s, stderr %s", exit, bus.starts, bus.configures, stdout, bus.stderr.String())
		}
	})
	// Risk guarded (post-merge review, finding 1; D121): the server answers
	// fresh for a revoked base because some unrevoked agent is registered for
	// the seat's machine and provider. If the launch account's base is not
	// that agent, a fresh start replaces the conversation, launches on the
	// revoked base, cannot enrol, and the next start offers no recovery.
	for name, held := range map[string]bool{
		"revoked base with an unrelated agent on the same machine and provider gives recover, not fresh": false,
		"revoked base replaced in the launch account starts fresh":                                       true,
	} {
		t.Run(name, func(t *testing.T) {
			const named = "a-00000000000000000000000002"
			bus := newSeatBus(t, "terminal")
			bus.view["session_state"], bus.view["session_retirement"] = "retired", nil
			bus.refuseStart, bus.replayStart = disposed(contract.CodeNotMember, map[string]any{"disposition": "fresh", "replacement_agents": []string{named}}, "agent-bus start --seat desk"), true
			dispatched := detachedChild(t)
			inner, checked := invokeSeatChild, 0
			invokeSeatChild = func(child launcher.Child, ctx context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
				if mode == "--check" && len(input.Agents) != 0 {
					if checked++; !slices.Equal(input.Agents, []string{named}) || input.Mode != "new" || input.Seat != "desk" {
						t.Errorf("identity check input = %+v", input)
					}
					if !held { // The launch account's base is for another agent, or it has none.
						return launcher.ChildResult{Failure: "identity"}
					}
				}
				return inner(child, ctx, mode, input)
			}
			t.Cleanup(func() { invokeSeatChild = inner })
			exit, stdout := bus.run("start", "--seat", "desk", "--json")
			if held {
				if exit != 0 || checked != 1 || len(bus.configures) != 1 || len(*dispatched) != 1 || !strings.Contains(stdout, `"identity_resumed":false`) {
					t.Fatalf("exit %d, checks %d, configures %v, dispatched %+v, output %s", exit, checked, bus.configures, *dispatched, stdout)
				}
				return
			}
			// The JSON output escapes the <FILE> and <MODEL> placeholders.
			const register, provider = "agent-bus identity register --registration-secret-file ", " --provider claude_code --model "
			if exit != 2 || checked != 1 || len(bus.starts) != 1 || len(bus.configures) != 0 || len(*dispatched) != 0 || bus.view["conversation_ref"] != "recorded-conversation" ||
				!strings.Contains(stdout, `"code":"unauthenticated"`) || !strings.Contains(stdout, `"disposition":"recover"`) || !strings.Contains(stdout, register) || !strings.Contains(stdout, provider) ||
				!strings.Contains(bus.stderr.String(), "agent-bus identity issue --max-registrations 1") || !strings.Contains(bus.stderr.String(), "the profile it launches from") {
				t.Fatalf("exit %d, checks %d, starts %v, configures %v, dispatched %+v, output %s, stderr %s", exit, checked, bus.starts, bus.configures, *dispatched, stdout, bus.stderr.String())
			}
		})
	}
	// Codex WP05 round 2 finding 6: the seat moved from the attempted
	// conversation to another expired one before the refusal was handled. No
	// resume of that one was attempted, so it is not replaced. (A change the
	// client cannot see is the server's to refuse, by expected_conversation.)
	t.Run("moved-to-another-conversation", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"], bus.view["session_retirement"] = "retired", map[string]any{"cause": "rule", "at": "2026-01-01T00:00:00.000Z"}
		bus.refuseStart = disposed(contract.CodeNotMember, map[string]any{"disposition": "fresh", "reason": "session_retired"}, "agent-bus start --seat desk")
		bus.onStatus = func() {
			if len(bus.starts) == 1 { // Every read after the refusal agrees on the other conversation.
				bus.view["conversation_ref"], bus.view["session_retirement"] = "other-conversation", map[string]any{"cause": "rule", "at": "2026-01-02T00:00:00.000Z"}
			}
		}
		detachedChild(t)
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if exit != 2 || len(bus.configures) != 0 || len(bus.starts) != 1 || bus.view["conversation_ref"] != "other-conversation" || !strings.Contains(stdout, `"code":"state_conflict"`) {
			t.Fatalf("exit %d, configures %v, starts %v, output %s", exit, bus.configures, bus.starts, stdout)
		}
	})
	// Risk guarded (round 5, F5): only B's session_retired answer is a
	// retirement. A session that left is not_member too, and its own answer and
	// next step must reach the operator unchanged.
	t.Run("left", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"] = "left"
		bus.refuseStart = left
		dispatched := detachedChild(t)
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if exit != 2 || len(bus.starts) != 1 || len(*dispatched) != 0 || !strings.Contains(stdout, `"code":"not_member"`) ||
			!strings.Contains(stdout, `"command":null`) || strings.Contains(stdout, "seat questions") {
			t.Fatalf("exit %d, starts %v, output %s", exit, bus.starts, stdout)
		}
	})
	// Risk guarded (round 5, F1): a server before format 6 serves no session
	// history, so a released, previously joined seat looks like a new one. An
	// implicit start must not choose "new" from that silence: the server would
	// replace the joined conversation. The view is the status body this server
	// serves today (frozen vector start-no-multiplexer, step 4).
	t.Run("history-unknown", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.view = map[string]any{"id": "desk", "project": "project", "role": "worker", "machine": "example", "backend": "terminal",
			"provider": "claude_code", "workspace": t.TempDir(), "state": "vacant", "hold": false, "hold_epoch": 0,
			"reservation": nil, "bound_session": nil, "readiness": nil}
		dispatched := detachedChild(t)
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if exit != 2 || len(bus.starts) != 0 || len(*dispatched) != 0 || len(localEffects(bus.fixture.local)) != 0 ||
			!strings.Contains(stdout, `"code":"choice_required"`) || !strings.Contains(stdout, `"command":"agent-bus start --seat desk --resume"`) ||
			!strings.Contains(stdout, `"command":"agent-bus start --seat desk --new"`) || !strings.Contains(stdout, "does not say whether it has joined before") {
			t.Fatalf("exit %d, starts %v, output %s, stderr %s", exit, bus.starts, stdout, bus.stderr.String())
		}
		// The operator's own mode is an answer, and still reaches the server.
		bus.run("start", "--seat", "desk", "--resume", "--json")
		if len(bus.starts) == 0 || bus.starts[0]["mode"] != "resume" {
			t.Fatalf("explicit resume: starts = %v", bus.starts)
		}
	})
	// Risk guarded (lead ruling, 2026-12-22, m-yqiipxlhdx20lrcjo37b47t4uf): no
	// backend is exempt. A hosted seat whose history is unknown must not default
	// an implicit start to new either.
	t.Run("history-unknown-hosted", func(t *testing.T) {
		bus := newSeatBus(t, "hosted")
		delete(bus.view, "session_state")
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if exit != 2 || len(bus.starts) != 0 || !strings.Contains(stdout, `"code":"choice_required"`) ||
			!strings.Contains(stdout, `"command":"agent-bus start --seat desk --resume"`) {
			t.Fatalf("exit %d, starts %v, output %s", exit, bus.starts, stdout)
		}
	})
	// Risk guarded (round 6): the history question is for a vacant, unheld seat
	// only. A held seat has a known answer, and neither mode would satisfy it:
	// the operator must get operator_stopped and its release command.
	t.Run("history-unknown-held", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		delete(bus.view, "session_state")
		bus.view["hold"] = true
		bus.refuseStart = func(map[string]any) []byte {
			return contract.RefusalEnvelope("seat.start", contract.Refuse(contract.CodeOperatorStopped).WithData(map[string]string{"seat": "desk"}).
				WithCommand("agent-bus seat pause --seat desk --release"))
		}
		dispatched := detachedChild(t)
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if len(bus.starts) != 1 || len(*dispatched) != 0 || !strings.Contains(stdout, `"code":"operator_stopped"`) ||
			!strings.Contains(stdout, `"command":"agent-bus seat pause --seat desk --release"`) || strings.Contains(stdout, "choice_required") {
			t.Fatalf("exit %d, starts %v, output %s", exit, bus.starts, stdout)
		}
	})
	// Risk guarded (round 5, F6): a vacant seat whose session is live was
	// adopted from a provider that still runs elsewhere. Starting it would run a
	// second provider on one identity, so it is refused with the frozen
	// session_live answer until that session is away; then the same seat resumes.
	t.Run("live-adoption", func(t *testing.T) {
		for _, live := range []string{"idle", "working"} {
			bus := newSeatBus(t, "terminal")
			bus.view["session_state"] = live
			dispatched := detachedChild(t)
			exit, stdout := bus.run("start", "--seat", "desk", "--json")
			if exit != 2 || len(bus.starts) != 0 || len(localEffects(bus.fixture.local)) != 0 || !strings.Contains(stdout, `"code":"session_live"`) ||
				!strings.Contains(stdout, `"command":"agent-bus start --seat desk"`) {
				t.Fatalf("%s: exit %d, starts %v, output %s", live, exit, bus.starts, stdout)
			}
			bus.view["session_state"] = "away"
			bus.run("start", "--seat", "desk", "--json")
			if len(bus.starts) == 0 || bus.starts[0]["mode"] != "resume" || len(*dispatched) != 1 {
				t.Fatalf("%s then away: starts = %v, dispatched = %+v", live, bus.starts, *dispatched)
			}
		}
	})
	// The server refuses the same way for an explicit resume, which keeps the
	// server's own answer on a detached seat. The CLI must show that answer.
	t.Run("live-adoption-relayed", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"] = "idle"
		bus.refuseStart = func(map[string]any) []byte {
			return contract.RefusalEnvelope("seat.start", contract.Refuse(contract.CodeSessionLive).WithCommand("agent-bus start --seat desk"))
		}
		detachedChild(t)
		exit, stdout := bus.run("start", "--seat", "desk", "--resume", "--json")
		if exit != 2 || len(bus.starts) != 1 || !strings.Contains(stdout, `"code":"session_live"`) || !strings.Contains(stdout, "Close the provider") {
			t.Fatalf("exit %d, starts %v, output %s", exit, bus.starts, stdout)
		}
	})
	// Risk guarded (D126, Q5; S4): an operator's typed "start --seat S --new" is
	// the only thing that may replace a conversation whose session ended for no
	// recorded cause. If a seat the menu picked, the fresh start's own new
	// start or a replayed attempt took the same path, a conversation would be
	// replaced that no operator named. If the replacement were sent before the
	// machine, hold and prerequisite checks, a start that then fails would
	// leave the seat with its old conversation gone and nothing running.
	t.Run("unknown-history-new", func(t *testing.T) {
		const typed = "agent-bus start --seat desk --new"
		questions := func(bus *seatBus) string {
			_, stdout := bus.run("seat", "questions", "--seat", "desk", "--json")
			return stdout
		}
		// untouched fails unless nothing was replaced, reserved or dispatched.
		untouched := func(t *testing.T, bus *seatBus, dispatched *[]launcher.ChildInput, stdout string) {
			t.Helper()
			if len(bus.configures) != 0 || len(bus.starts) != 0 || len(*dispatched) != 0 || bus.view["conversation_ref"] != "recorded-conversation" ||
				len(localEffects(bus.fixture.local)) != 0 {
				t.Fatalf("configures %v, starts %v, dispatched %+v, conversation %v, local %v, output %s, stderr %s", bus.configures, bus.starts,
					*dispatched, bus.view["conversation_ref"], localEffects(bus.fixture.local), stdout, bus.stderr.String())
			}
		}
		t.Run("typed", func(t *testing.T) {
			bus := unknownHistoryBus(t, nil)
			bus.replayStart = true
			dispatched := detachedChild(t)
			if asked := questions(bus); !strings.Contains(asked, `"kind":"session_lost"`) || !strings.Contains(asked, `"command":"`+typed+`"`) {
				t.Fatalf("the seat's question does not offer the typed command: %s", asked)
			}
			exit, stdout := bus.run("start", "--seat", "desk", "--new", "--json")
			fresh, _ := bus.view["conversation_ref"].(string)
			if exit != 0 || len(bus.configures) != 1 || bus.configures[0]["replace_unknown_history"] != true || bus.configures[0]["seat"] != "desk" ||
				bus.configures[0]["expected_conversation"] != "recorded-conversation" || fresh == "" || fresh == "recorded-conversation" ||
				bus.configures[0]["conversation_ref"] != fresh || len(bus.starts) == 0 || bus.starts[0]["mode"] != "new" ||
				len(*dispatched) != 1 || (*dispatched)[0].Conversation != fresh || (*dispatched)[0].Mode != "new" || !strings.Contains(stdout, `"identity_resumed":false`) ||
				!strings.Contains(bus.stderr.String(), "is replaced") || !strings.Contains(bus.stderr.String(), "not resumed") {
				t.Fatalf("exit %d, configures %v, starts %v, dispatched %+v, output %s, stderr %s", exit, bus.configures, bus.starts, *dispatched, stdout, bus.stderr.String())
			}
			// Once the seat has enrolled, it has no question left.
			if asked := questions(bus); !strings.Contains(asked, `"questions":[]`) {
				t.Fatalf("questions after the start: %s", asked)
			}
			// No saved attempt keeps the capture, and a replay replaces nothing:
			// the seat looks as it did, and the attempt is sent again.
			var ref string
			entries, _ := os.ReadDir(filepath.Join(bus.fixture.local.stateDir, "attempts"))
			for _, entry := range entries {
				raw, _ := os.ReadFile(filepath.Join(bus.fixture.local.stateDir, "attempts", entry.Name()))
				if strings.Contains(string(raw), "explicit") {
					t.Fatalf("attempt %s keeps the typed choice: %s", entry.Name(), raw)
				}
				if name := strings.TrimSuffix(entry.Name(), ".json"); strings.Contains(string(raw), `"seat.start"`) {
					ref = name
				}
			}
			if ref == "" {
				t.Fatalf("the start left no attempt to replay: %v", entries)
			}
			bus.view["state"], bus.view["reservation"], bus.view["session_state"] = "vacant", nil, "retired"
			bus.run("start", "--attempt", ref, "--json")
			if len(bus.configures) != 1 || bus.view["conversation_ref"] != fresh {
				t.Fatalf("a replayed attempt replaced the conversation: configures %v", bus.configures)
			}
		})
		// The menu picks the seat: the operator typed --new but named no seat.
		t.Run("menu-selected", func(t *testing.T) {
			bus := unknownHistoryBus(t, nil)
			dispatched := detachedChild(t)
			exit, stdout := bus.run("start", "--project", "project", "--role", "worker", "--new", "--json")
			if untouched(t, bus, dispatched, stdout); exit != 2 || !strings.Contains(stdout, `"code":"state_conflict"`) ||
				!strings.Contains(stdout, `"command":"agent-bus start --seat desk"`) {
				t.Fatalf("exit %d, output %s", exit, stdout)
			}
		})
		// The fresh start's own new start (D121) names no operator choice, even
		// when the seat it reads again looks like unknown history.
		t.Run("internal-new", func(t *testing.T) {
			bus := unknownHistoryBus(t, nil)
			bus.refuseStart = disposed(contract.CodeNotMember, map[string]any{"disposition": "fresh"}, "agent-bus start --seat desk")
			bus.onStatus = func() {
				if len(bus.configures) == 1 {
					bus.view["session_state"] = "retired"
				}
			}
			dispatched := detachedChild(t)
			exit, stdout := bus.run("start", "--seat", "desk", "--json")
			_, replaced := bus.configures[0]["replace_unknown_history"]
			if exit != 2 || len(bus.configures) != 1 || replaced || len(bus.starts) != 1 || len(*dispatched) != 0 || !strings.Contains(stdout, `"code":"state_conflict"`) {
				t.Fatalf("exit %d, configures %v, starts %v, output %s", exit, bus.configures, bus.starts, stdout)
			}
		})
		for name, row := range map[string]struct {
			arrange       func(*seatBus)
			code, command string
			stderr        string
		}{
			"off-machine": {func(bus *seatBus) { bus.view["machine"] = "node" }, "insecure_endpoint", "null", "seat desk runs on node"},
			"held":        {func(bus *seatBus) { bus.view["hold"] = true }, "operator_stopped", `"agent-bus seat pause --seat desk --release"`, ""},
			// A recorded cause is D121's to settle: --new on a joined conversation is refused as before.
			"recorded-cause": {func(bus *seatBus) {
				bus.view["session_retirement"] = map[string]any{"cause": "rule", "at": "2026-01-01T00:00:00.000Z"}
			}, "state_conflict", `"agent-bus start --seat desk"`, ""},
		} {
			t.Run(name, func(t *testing.T) {
				bus := unknownHistoryBus(t, nil)
				row.arrange(bus)
				dispatched := detachedChild(t)
				exit, stdout := bus.run("start", "--seat", "desk", "--new", "--json")
				if untouched(t, bus, dispatched, stdout); exit == 0 || !strings.Contains(stdout, `"code":"`+row.code+`"`) ||
					!strings.Contains(stdout, `"command":`+row.command) || !strings.Contains(bus.stderr.String(), row.stderr) {
					t.Fatalf("exit %d, output %s, stderr %s", exit, stdout, bus.stderr.String())
				}
			})
		}
		// The launch child's --check fails: the provider could not start here.
		t.Run("prerequisite", func(t *testing.T) {
			bus := unknownHistoryBus(t, nil)
			dispatched := detachedChild(t)
			inner, checked := invokeSeatChild, 0
			invokeSeatChild = func(child launcher.Child, ctx context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
				if mode != "--check" {
					return inner(child, ctx, mode, input)
				}
				if checked++; input.Seat != "desk" || input.Mode != "new" || input.Machine != "example" {
					t.Errorf("check input = %+v", input)
				}
				return launcher.ChildResult{Failure: "prerequisite", Program: "terminal"}
			}
			t.Cleanup(func() { invokeSeatChild = inner })
			exit, stdout := bus.run("start", "--seat", "desk", "--new", "--json")
			if untouched(t, bus, dispatched, stdout); exit == 0 || checked != 1 || !strings.Contains(stdout, `"code":"prerequisite_missing"`) || !strings.Contains(stdout, `"program":"terminal"`) {
				t.Fatalf("exit %d, checks %d, output %s", exit, checked, stdout)
			}
		})
		// Risk guarded (Codex WP04 review, F1): the replacement commits before
		// the start, and the server can still refuse the start (a full role, or
		// one that needs approval). The operator must be told the conversation
		// is already replaced and what to run, and that plain start must not
		// meet the unknown-history refusal again: that would be a dead end.
		t.Run("refused-after-replacement", func(t *testing.T) {
			bus := unknownHistoryBus(t, nil)
			full := true
			bus.refuseStart = func(map[string]any) []byte {
				if !full {
					return nil
				}
				return contract.RefusalEnvelope("seat.start", startChoices("desk", choice("Start the seat once the role has room", "agent-bus start --seat desk"), seatChoice{2, "Wait", nil, "agent"}))
			}
			dispatched := detachedChild(t)
			exit, stdout := bus.run("start", "--seat", "desk", "--new", "--json")
			fresh, _ := bus.view["conversation_ref"].(string)
			said := bus.stderr.String()
			if exit == 0 || !strings.Contains(stdout, `"code":"choice_required"`) || !strings.Contains(stdout, "once the role has room") ||
				!strings.Contains(said, "was already replaced by a fresh one") || !strings.Contains(said, `"agent-bus start --seat desk"`) ||
				len(bus.configures) != 1 || fresh == "" || fresh == "recorded-conversation" || len(*dispatched) != 0 {
				t.Fatalf("exit %d, configures %v, dispatched %+v, output %s, stderr %s", exit, bus.configures, *dispatched, stdout, said)
			}
			// Room again: the plain start runs the fresh conversation, with no new replacement.
			full, bus.replayStart = false, true
			exit, stdout = bus.run("start", "--seat", "desk", "--json")
			if last := bus.starts[len(bus.starts)-1]; exit != 0 || last["mode"] != "new" || len(bus.configures) != 1 || len(*dispatched) != 1 ||
				(*dispatched)[0].Conversation != fresh || strings.Contains(stdout, "state_conflict") || strings.Contains(stdout, "seat questions") {
				t.Fatalf("plain start after the replacement: exit %d, starts %v, configures %v, dispatched %+v, output %s", exit, bus.starts, bus.configures, *dispatched, stdout)
			}
		})
		// Risk guarded (Codex post-merge review, F4): once the provider is
		// dispatched, a start that ends at the join deadline must not tell the
		// operator it was not started, or send them to a plain start in place
		// of the reply's own next step. The consent outcome carries no attempt
		// to retry, so there only the recorded dispatch holds the sentence back.
		for name, consent := range map[string]bool{"busy-after-dispatch": false, "consent-after-dispatch": true} {
			t.Run(name, func(t *testing.T) {
				bus := unknownHistoryBus(t, nil)
				bus.joinWithin = -2 * time.Minute
				bus.refuseStart = func(map[string]any) []byte {
					if len(bus.starts) == 1 {
						return nil
					}
					refusal := contract.Refuse(contract.CodeBusy).WithData(map[string]any{"seat": "desk", "launch": bus.view["reservation"], "own_reservation": true})
					refusal.RetryAfter = 1
					return contract.RefusalEnvelope("seat.start", refusal)
				}
				// The provider runs in its terminal and has not joined: it waits at its consent prompt.
				bus.onAlive = func() {
					if consent {
						bus.view["reservation"].(map[string]any)["dispatch"] = "completed"
					}
				}
				dispatched := detachedChild(t)
				exit, stdout := bus.run("start", "--seat", "desk", "--new", "--json")
				said := bus.stderr.String()
				want, retry := `"code":"busy"`, true
				if consent {
					want, retry = "consent prompt in the launched terminal", false
				}
				if exit == 0 || len(bus.configures) != 1 || len(*dispatched) != 1 || !strings.Contains(stdout, want) || strings.Contains(stdout, "agent-bus start --attempt ") != retry ||
					consent && (!strings.Contains(stdout, `"code":"choice_required"`) || !strings.Contains(stdout, "launch-child --attach desk "+seatBusLaunch)) ||
					!strings.Contains(said, "is replaced by a fresh one") || strings.Contains(said, "was not started") || strings.Contains(said, `run "agent-bus start --seat desk"`) {
					t.Fatalf("exit %d, configures %v, dispatched %+v, output %s, stderr %s", exit, bus.configures, *dispatched, stdout, said)
				}
			})
		}
		// Risk guarded (Codex WP04 review, F2): the replacement and its start
		// are two writes, and a supplied retry key could cover neither. It is
		// refused, before anything is replaced, and not silently dropped.
		t.Run("retry-key-file", func(t *testing.T) {
			bus := unknownHistoryBus(t, nil)
			dispatched := detachedChild(t)
			key := filepath.Join(t.TempDir(), "key")
			if err := os.WriteFile(key, []byte(strings.Repeat("k", 43)+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			exit, stdout := bus.run("start", "--seat", "desk", "--new", "--retry-key-file", key, "--json")
			if untouched(t, bus, dispatched, stdout); exit != contract.ExitCode(contract.CodeUsageInvalid) || !strings.Contains(stdout, `"code":"usage_invalid"`) ||
				!strings.Contains(stdout, `"command":"agent-bus start --seat desk --new"`) {
				t.Fatalf("exit %d, output %s", exit, stdout)
			}
		})
		// Risk guarded (Codex post-merge review, F1; S4): the replacement is
		// saved as a durable attempt before it is sent. If the command stops
		// between the two, a replay of that record would do the first
		// replacement with no typed "start --seat S --new" behind it.
		t.Run("interrupted-replacement", func(t *testing.T) {
			bus := unknownHistoryBus(t, nil)
			dispatched := detachedChild(t)
			func() {
				defer func() {
					crashPoint = nil
					if r := recover(); r != "interrupted" {
						t.Fatalf("the start did not stop at the recorded replacement: %v", r)
					}
				}()
				crashPoint = func(step string) {
					if step == "recorded" {
						panic("interrupted")
					}
				}
				bus.run("start", "--seat", "desk", "--new", "--json")
			}()
			a := wpSingleAttempt(t, bus.fixture.local)
			if a.Operation != "seat.configure" || !strings.Contains(string(a.Intent.Body), `"replace_unknown_history":true`) {
				t.Fatalf("the interrupted start left %s %s; want the recorded replacement", a.Operation, a.Intent.Body)
			}
			unsent := func(route, stdout string) {
				t.Helper()
				if len(bus.configures) != 0 || len(bus.starts) != 0 || len(*dispatched) != 0 || bus.view["conversation_ref"] != "recorded-conversation" {
					t.Fatalf("%s sent the saved replacement: configures %v, starts %v, dispatched %+v, conversation %v, output %s", route, bus.configures,
						bus.starts, *dispatched, bus.view["conversation_ref"], stdout)
				}
			}
			exit, stdout := bus.run("seat", "configure", "--attempt", a.Ref, "--json")
			if unsent("seat configure --attempt", stdout); exit != contract.ExitCode(contract.CodeUsageInvalid) || !strings.Contains(stdout, `"code":"usage_invalid"`) ||
				!strings.Contains(stdout, `"command":"`+typed+`"`) {
				t.Fatalf("seat configure --attempt: exit %d, output %s; want usage_invalid naming the typed start", exit, stdout)
			}
			exit, stdout = bus.run("start", "--attempt", a.Ref, "--json")
			if unsent("start --attempt", stdout); exit == 0 {
				t.Fatalf("start --attempt on the saved replacement: exit %d, output %s", exit, stdout)
			}
			reply, err := NewClient(bus.fixture.local, nil).ReplayAttempt(context.Background(), a.Ref)
			if unsent("ReplayAttempt", string(reply.Raw)); err == nil {
				t.Fatalf("ReplayAttempt on the saved replacement = %+v; want a refusal", reply)
			}
		})
		// The server's fence refuses (a revoked base is D121's): its answer and
		// next step reach the operator, and nothing is started.
		t.Run("server-refusal", func(t *testing.T) {
			refusal := contract.RefusalEnvelope("seat.configure", contract.Refuse(contract.CodeStateConflict).
				WithData(map[string]string{"reason": "not_fresh_eligible"}).WithCommand("agent-bus start --seat desk"))
			bus := unknownHistoryBus(t, refusal)
			dispatched := detachedChild(t)
			exit, stdout := bus.run("start", "--seat", "desk", "--new", "--json")
			if untouched(t, bus, dispatched, stdout); exit != 2 || !strings.Contains(stdout, `"operation":"seat.start"`) || !strings.Contains(stdout, `"code":"state_conflict"`) ||
				!strings.Contains(stdout, `"reason":"not_fresh_eligible"`) || !strings.Contains(stdout, `"command":"agent-bus start --seat desk"`) {
				t.Fatalf("exit %d, output %s", exit, stdout)
			}
		})
	})
}

// unknownHistoryBus is a seat bus whose vacant terminal seat has a session
// retired for no recorded cause (D126). It also answers the status menu with
// that one seat, and the seat's questions as the server derives them. A
// refusal, when given, answers every seat.configure, which is then not applied.
func unknownHistoryBus(t *testing.T, refusal []byte) *seatBus {
	t.Helper()
	bus := newSeatBus(t, "terminal")
	bus.view["session_state"] = "retired"
	bus.fixture = wpFake(t, func(req *http.Request) (int, []byte) {
		switch {
		case req.URL.Path == "/v1/seat/questions":
			bus.mu.Lock()
			defer bus.mu.Unlock()
			asked := []map[string]any{}
			if bus.view["state"] == "vacant" && bus.view["session_state"] == "retired" && bus.view["session_retirement"] == nil {
				asked = append(asked, listQuestion("desk", "desk:s-00000000000000000000000001"))
			}
			return 200, wpOK("seat.questions", map[string]any{"questions": asked})
		case req.URL.Path == "/v1/seat/status" && req.URL.Query().Get("menu") == "true":
			bus.mu.Lock()
			defer bus.mu.Unlock()
			return 200, wpOK("seat.status", map[string]any{"fallback": false, "choices": []map[string]any{{"number": 1, "seat": bus.view}}})
		case req.URL.Path == "/v1/seat/configure" && refusal != nil:
			return 409, refusal
		}
		return bus.serve(req)
	})
	readDial = writeDial // newSeatBus restores the original.
	return bus
}

// disposed is seat.start's refusal of a resume with the given code, data and
// next command (D121). Any other mode is served.
func disposed(code contract.Code, data map[string]any, command string) func(map[string]any) []byte {
	return func(body map[string]any) []byte {
		if body["mode"] != "resume" {
			return nil
		}
		return contract.RefusalEnvelope("seat.start", contract.Refuse(code).WithData(data).WithCommand(command))
	}
}

// joinRefusals reads mission B's own frozen answers to a session join that
// cannot resume (A-6), so these tests cannot drift from what B emits. B emits
// them at session.join; a seat start relays them under its own operation.
func joinRefusals(t *testing.T) (retired, left func(map[string]any) []byte) {
	t.Helper()
	raw, err := os.ReadFile("../../docs/design/slice-1-contracts/vectors/join.json")
	if err != nil {
		t.Fatal(err)
	}
	var found map[string]any
	var find func(any)
	find = func(value any) {
		switch value := value.(type) {
		case map[string]any:
			if data, _ := value["data"].(map[string]any); value["operation"] == "session.join" && value["code"] == "not_member" && data["reason"] == "session_retired" {
				found = value
			}
			for _, member := range value {
				find(member)
			}
		case []any:
			for _, member := range value {
				find(member)
			}
		}
	}
	var suite any
	if json.Unmarshal(raw, &suite) != nil {
		t.Fatal("B's join vectors do not parse")
	}
	find(suite)
	if found == nil {
		t.Fatal("B's join vectors hold no session_retired refusal")
	}
	retired = func(body map[string]any) []byte {
		if body["mode"] != "resume" {
			return nil
		}
		relayed := maps.Clone(found)
		relayed["operation"] = "seat.start"
		return jsonValue(relayed)
	}
	// A session that left is not_member too, with no reason and no command
	// (B's frozen hc-bearer-kind-left and dep-leave).
	left = func(map[string]any) []byte { return wpRefused("seat.start", contract.CodeNotMember) }
	return retired, left
}

// Risk guarded (quickstart 5): the detached path must still dispatch the
// seat's recorded conversation through the Child protocol, and its journal
// must carry the boot so a reboot proves the provider gone without tmux.
// The boot is compared as the product compares it: a wall-clock id (Windows)
// drifts by a second between reads, so only an exact id must match (#403).
func TestTerminalRecordedConversation(t *testing.T) {
	bus := newSeatBus(t, "terminal")
	dispatched := detachedChild(t)
	bus.run("start", "--seat", "desk", "--new", "--json")
	client := NewClient(bus.fixture.local, nil)
	path := filepath.Join(bus.fixture.local.stateDir, "launches", seatBusLaunch+".journal")
	journal, err := readDispatchJournal(path, seatBusLaunch)
	if err != nil || len(*dispatched) != 1 || (*dispatched)[0].Conversation != "recorded-conversation" ||
		journal.End == nil || journal.BootID == "" || launcher.Rebooted(journal.BootID) || journal.PID != 0 {
		t.Fatalf("dispatched = %+v, journal = %+v, %v", *dispatched, journal, err)
	}
	view := seatView{ID: "desk", Backend: "terminal", State: "ready", Launch: &seatLaunch{ID: seatBusLaunch}}
	if _, process, _, _ := client.startEvidence(context.Background(), launcher.Child{}, view, "", ProvisioningTuple{}); process != launcher.Alive {
		t.Fatalf("same-boot probe = %s", process)
	}
	journal.BootID = "00000000-0000-0000-0000-000000000000"
	if !launcher.Rebooted(journal.BootID) {
		return // This system's boot id follows the wall clock, so the terminal still decides.
	}
	seedLaunchJournal(t, client, journal)
	previous := invokeSeatChild
	invokeSeatChild = func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
		t.Fatal("a journal from another boot still asked the terminal")
		return launcher.ChildResult{}
	}
	defer func() { invokeSeatChild = previous }()
	if _, process, rebooted, _ := client.startEvidence(context.Background(), launcher.Child{}, view, "", ProvisioningTuple{}); process != launcher.Absent || !rebooted {
		t.Fatalf("probe after a reboot = %s", process)
	}
}

// Risk guarded (round 7; D121, AD-2): a provider killed while its lease is
// live must restart with one command, and the release must not end its
// session. Two absent probes on a completed dispatch release the launch even
// for a bound idle or working session, and start's own stop says
// release "restart", so the server leaves that session away with its claims.
// A bound session whose state the server does not serve is still left alone,
// and the operator is sent to the seat status (KL-1 stays as accepted).
func TestStartKeepsLiveSessionOnAbsentProbe(t *testing.T) {
	const bound = "s-00000000000000000000000001"
	// absentSeat is a terminal seat whose completed launch now probes absent.
	absentSeat := func(t *testing.T, state string) (*seatBus, *[]launcher.ChildInput) {
		bus := newSeatBus(t, "terminal")
		dispatched := detachedChild(t)
		bus.run("start", "--seat", "desk", "--new", "--json")
		if len(*dispatched) != 1 {
			t.Fatalf("the first start dispatched %d times", len(*dispatched))
		}
		bus.reserve(state)
		inner := invokeSeatChild
		invokeSeatChild = func(child launcher.Child, ctx context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
			if mode == "--probe" || mode == "--stop" { // The socket file is gone.
				return launcher.ChildResult{Process: launcher.Absent}
			}
			return inner(child, ctx, mode, input)
		}
		t.Cleanup(func() { invokeSeatChild = inner })
		return bus, dispatched
	}
	refused := func(t *testing.T, bus *seatBus, dispatched *[]launcher.ChildInput, state string) {
		t.Helper()
		started := len(bus.starts)
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if exit == 0 || len(bus.stops) != 0 || len(bus.starts) != started || len(*dispatched) != 1 || bus.view["reservation"] == nil || bus.view["state"] != state ||
			!strings.Contains(stdout, `"code":"could_not_check"`) || !strings.Contains(stdout, `"command":"agent-bus session stop --seat desk --launch `+seatBusLaunch+` --epoch 2"`) ||
			!strings.Contains(bus.stderr.String(), "is the provider still running") {
			t.Fatalf("exit %d, stops %v, starts %d (was %d), dispatched %d, seat %v, output %s, stderr %s", exit, bus.stops, len(bus.starts), started, len(*dispatched), bus.view["state"], stdout, bus.stderr.String())
		}
	}
	for _, session := range []string{"working", "idle"} {
		t.Run(session, func(t *testing.T) {
			bus, dispatched := absentSeat(t, "ready")
			bus.view["session_state"], bus.view["bound_session"] = session, bound
			bus.onStop = func() { bus.view["session_state"], bus.view["bound_session"] = "away", nil } // The restart release.
			started := len(bus.starts)
			exit, stdout := bus.run("start", "--seat", "desk", "--json")
			if len(bus.stops) != 1 || bus.stops[0]["process"] != "absent" || bus.stops[0]["dispatch"] != "completed" || bus.stops[0]["release"] != "restart" ||
				bus.stops[0]["bound_session"] != bound || bus.stops[0]["launch_id"] != seatBusLaunch ||
				len(bus.starts) == started || bus.starts[started]["mode"] != "resume" || len(*dispatched) != 1 {
				t.Fatalf("exit %d, stops %v, starts %v (were %d), dispatched %d, output %s", exit, bus.stops, bus.starts, started, len(*dispatched), stdout)
			}
		})
	}
	// Risk guarded (D121, analysis U1): only start's own stop is a restart
	// release. An operator's explicit stop must keep ending the session, so it
	// never carries the member.
	t.Run("explicit stop sends no release", func(t *testing.T) {
		bus, _ := absentSeat(t, "ready")
		bus.run("session", "stop", "--seat", "desk", "--launch", seatBusLaunch, "--epoch", "2", "--json")
		if _, named := bus.stops[0]["release"]; len(bus.stops) != 1 || named {
			t.Fatalf("stops %v", bus.stops)
		}
	})
	// This lane's server serves no session state. That is not "not live".
	t.Run("unknown", func(t *testing.T) {
		bus, dispatched := absentSeat(t, "ready")
		delete(bus.view, "session_state")
		bus.view["bound_session"] = bound
		refused(t, bus, dispatched, "ready")
	})
	// The controls: the round-3 release still happens, and the start goes on.
	// "gone" is what the server serves for a ready seat whose lease has lapsed
	// (lead ruling, 2026-12-22, m-w0j6s0gvzpqstegtox7la5g0l0): the start releases
	// it without the operator running seat status. The stop is unwitnessed, so
	// it names the binding it was decided on, a session or none, and the server
	// refuses it if that has changed (m-sctk3mp9fdeabejfta9ahz7120).
	for name, mode := range map[string]string{"away": "resume", "gone": "resume", "unbound": "new"} {
		t.Run(name, func(t *testing.T) {
			bus, _ := absentSeat(t, "ready")
			var decided any
			if name != "unbound" {
				bus.view["session_state"], bus.view["bound_session"] = name, bound
				decided = bound
			}
			started := len(bus.starts)
			exit, stdout := bus.run("start", "--seat", "desk", "--json")
			if len(bus.stops) != 1 || bus.stops[0]["process"] != "absent" || bus.stops[0]["release"] != "restart" || len(bus.starts) == started || bus.starts[started]["mode"] != mode {
				t.Fatalf("exit %d, stops %v, starts %v (were %d), output %s", exit, bus.stops, bus.starts, started, stdout)
			}
			if expected, named := bus.stops[0]["bound_session"]; !named || expected != decided {
				t.Fatalf("the stop names binding %v (named %t), decided on %v", expected, named, decided)
			}
		})
	}
	// Codex WP05 round 1 finding 2: the provider binds after the decision read
	// the seat, and may become reachable again. Start's automatic release must
	// not end it before the server refuses the stop on the changed binding.
	for name, reachable := range map[string]bool{"bound and reachable": true, "bound, socket gone": false} {
		t.Run(name, func(t *testing.T) {
			bus, _ := absentSeat(t, "ready")
			const late = "s-00000000000000000000000002"
			probes, terminated := 0, 0
			inner := invokeSeatChild
			invokeSeatChild = func(child launcher.Child, ctx context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
				switch mode {
				case "--probe":
					if probes++; probes == 1 { // The decision's probe; the provider binds meanwhile.
						bus.view["bound_session"], bus.view["session_state"] = late, "idle"
					} else if reachable {
						return launcher.ChildResult{Process: launcher.Alive}
					}
					return launcher.ChildResult{Process: launcher.Absent}
				case "--stop":
					terminated++
					return launcher.ChildResult{Process: launcher.Absent}
				}
				return inner(child, ctx, mode, input)
			}
			exit, stdout := bus.run("start", "--seat", "desk", "--json")
			if terminated != 0 || len(bus.stops) != 0 || bus.view["bound_session"] != late || bus.view["reservation"] == nil {
				t.Fatalf("exit %d, provider terminated %d times, stops %v, seat %v, output %s", exit, terminated, bus.stops, bus.view, stdout)
			}
		})
	}
	// Codex WP05 round 2 finding 2: start is interrupted just after its
	// automatic stop first became durable, and the provider binds before the
	// attempt is retried. The retry must not terminate it: the evidence was
	// start's own probe, and the server refuses the stop on the changed binding.
	t.Run("recovered after binding", func(t *testing.T) {
		bus, _ := absentSeat(t, "ready")
		// The attempt this stop writes: the one file that was not there before.
		known := map[string]bool{}
		written := func() (ref string) {
			entries, _ := os.ReadDir(filepath.Join(bus.fixture.local.stateDir, "attempts"))
			for _, entry := range entries {
				if name := entry.Name(); !known[name] && strings.HasSuffix(name, ".json") {
					ref = strings.TrimSuffix(name, ".json")
				}
			}
			return ref
		}
		entries, _ := os.ReadDir(filepath.Join(bus.fixture.local.stateDir, "attempts"))
		for _, entry := range entries {
			known[entry.Name()] = true
		}
		interrupt := func() {
			if written() != "" {
				panic("interrupted")
			}
		}
		crashPoint = func(string) { interrupt() }
		t.Cleanup(func() { crashPoint = nil })
		func() {
			defer func() { _ = recover() }()
			stop := writeCommand{Request: Request{Operation: "session.stop"}, Stderr: io.Discard,
				Options: map[string]string{"seat": "desk", "launch": seatBusLaunch, "epoch": "2", boundOption: "", absentOption: "true"}}
			_, _ = NewClient(bus.fixture.local, interruptingClock(interrupt)).seatWrite(t.Context(), stop)
		}()
		crashPoint = nil
		ref := written()
		if ref == "" || len(bus.stops) != 0 {
			t.Fatalf("attempt %q, stops %v", ref, bus.stops)
		}
		const late = "s-00000000000000000000000002"
		bus.view["bound_session"], bus.view["session_state"] = late, "idle"
		terminated := 0
		inner := invokeSeatChild
		invokeSeatChild = func(child launcher.Child, ctx context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
			if mode == "--stop" {
				terminated++
			}
			return inner(child, ctx, mode, input)
		}
		exit, stdout := bus.run("session", "stop", "--attempt", ref, "--json")
		if terminated != 0 || len(bus.stops) != 0 || bus.view["bound_session"] != late || bus.view["reservation"] == nil || !strings.Contains(stdout, `"code":"state_conflict"`) {
			t.Fatalf("exit %d, provider terminated %d times, stops %v, seat %v, output %s", exit, terminated, bus.stops, bus.view, stdout)
		}
	})
	// Another boot is proof whatever the session reads: a vanished socket file
	// cannot change the boot id, so a real reboot still releases at once.
	t.Run("rebooted", func(t *testing.T) {
		const anotherBoot = "00000000-0000-0000-0000-000000000000"
		if !launcher.Rebooted(anotherBoot) {
			t.Skip("this system's boot id follows the wall clock")
		}
		for _, session := range []string{"working", ""} {
			bus, _ := absentSeat(t, "ready")
			bus.view["session_state"], bus.view["bound_session"] = session, bound
			if session == "" {
				delete(bus.view, "session_state")
			}
			client := NewClient(bus.fixture.local, nil)
			journal, err := readDispatchJournal(filepath.Join(bus.fixture.local.stateDir, "launches", seatBusLaunch+".journal"), seatBusLaunch)
			if err != nil {
				t.Fatal(err)
			}
			journal.BootID = anotherBoot
			seedLaunchJournal(t, client, journal)
			bus.run("start", "--seat", "desk", "--json")
			if len(bus.stops) != 1 || bus.stops[0]["process"] != "absent" || bus.view["reservation"] != nil && bus.view["state"] == "ready" {
				t.Fatalf("session %q: stops %v, seat %v", session, bus.stops, bus.view["state"])
			}
		}
	})
}

// Risk guarded (round 5, F8): a completed terminal journal must name its boot,
// or a reboot can never prove its provider gone. Where the boot cannot be
// read, the start refuses before it reserves, proves or journals anything.
func TestTerminalStartNeedsBootIdentity(t *testing.T) {
	bus := newSeatBus(t, "terminal")
	dispatched := detachedChild(t)
	previous := bootID
	bootID = func() string { return "" }
	t.Cleanup(func() { bootID = previous })
	exit, stdout := bus.run("start", "--seat", "desk", "--new", "--json")
	if exit == 0 || len(bus.starts) != 0 || len(*dispatched) != 0 || len(localEffects(bus.fixture.local)) != 0 ||
		!strings.Contains(stdout, `"code":"could_not_check"`) || !strings.Contains(stdout, `"command":"agent-bus seat status --seat desk"`) {
		t.Fatalf("exit %d, starts %v, dispatched %d, local %v, output %s", exit, bus.starts, len(*dispatched), localEffects(bus.fixture.local), stdout)
	}
	// Round 6: a failed launch check is the more useful answer, so it comes first.
	invokeSeatChild = func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
		return launcher.ChildResult{}
	}
	if _, stdout := bus.run("start", "--seat", "desk", "--new", "--json"); len(bus.starts) != 0 || strings.Contains(stdout, "could_not_check") {
		t.Fatalf("a failed launch check was hidden by the boot refusal: starts %v, output %s", bus.starts, stdout)
	}
}

// interruptingClock panics on the first clock read after the condition holds,
// standing in for a process that dies there.
type interruptingClock func()

func (interrupt interruptingClock) Now() time.Time {
	interrupt()
	return time.Now()
}

// Codex WP05 round 3 follow-up (lead ruling m-bukrjl1vv20fw94qvv3ldxq762): a
// same-key retry replays the first conversation's session_retired refusal
// after the seat has moved to a replacement. The retry is settled against the
// identity saved with the attempt, never the one it has just read, so the
// replacement is kept. An attempt that saved no identity refuses the same way.
func TestSameKeyRetryKeepsReplacement(t *testing.T) {
	retired, _ := joinRefusals(t)
	for _, name := range []string{"saved-identity", "no-saved-identity"} {
		t.Run(name, func(t *testing.T) {
			bus := newSeatBus(t, "terminal")
			bus.view["session_state"] = "retired"
			bus.view["session_retirement"] = map[string]any{"cause": "rule", "at": contract.FormatTime(time.Now().UTC().Add(-time.Hour))}
			bus.refuseStart = retired
			detachedChild(t)
			key := filepath.Join(t.TempDir(), "key")
			// The key is read as an owner-only file, which a mode alone does not make on Windows.
			file, err := platform.CreateOwnerOnly(key)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := file.WriteString("example-same-key-retry"); err != nil {
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			args := []string{"start", "--seat", "desk", "--json", "--retry-key-file", key}
			// Inside its window the first try relays B's refusal and replaces nothing.
			_, stdout := bus.run(args...)
			saved, _ := filepath.Glob(filepath.Join(bus.fixture.local.stateDir, "attempts", "*.json"))
			if !strings.Contains(stdout, `"reason":"session_retired"`) || len(bus.configures) != 0 || len(saved) != 1 {
				t.Fatalf("first try: configures %v, attempts %v, output %s", bus.configures, saved, stdout)
			}
			if name == "no-saved-identity" {
				var record, local map[string]json.RawMessage
				raw, _ := os.ReadFile(saved[0])
				if json.Unmarshal(raw, &record) != nil || json.Unmarshal(record["local"], &local) != nil || local["decided_identity"] == nil {
					t.Fatalf("the attempt saved no decided identity: %s", raw)
				}
				delete(local, "decided_identity")
				record["local"] = jsonValue(local)
				if err := os.WriteFile(saved[0], jsonValue(record), 0600); err != nil {
					t.Fatal(err)
				}
			}
			// The seat moves to a replacement whose own retirement is past the window.
			bus.view["conversation_ref"], bus.view["session_retirement"] = "replacement-conversation", map[string]any{"cause": "rule", "at": "2026-01-01T00:00:00.000Z"}
			exit, stdout := bus.run(args...)
			if exit != 2 || len(bus.configures) != 0 || bus.view["conversation_ref"] != "replacement-conversation" ||
				!strings.Contains(stdout, `"code":"state_conflict"`) || !strings.Contains(stdout, `"command":"agent-bus start --seat desk"`) {
				t.Fatalf("exit %d, starts %v, configures %v, conversation %v, output %s", exit, bus.starts, bus.configures, bus.view["conversation_ref"], stdout)
			}
		})
	}
}

// Risk guarded (agent-bus#225 post-merge F13): a start on a terminal seat
// whose provider is running answers already_running with no command, so the
// operator is told the terminal exists and not how to reach it.
func TestAlreadyRunningTerminalSeatNamesAttach(t *testing.T) {
	bus := newSeatBus(t, "terminal")
	detachedChild(t)
	bus.run("start", "--seat", "desk", "--new", "--json")
	bus.reserve("ready")
	started := len(bus.starts)
	exit, stdout := bus.run("start", "--seat", "desk", "--json")
	var reply struct {
		Data struct {
			Outcome string
			Reach   map[string]any
		}
	}
	if err := json.Unmarshal([]byte(stdout), &reply); err != nil {
		t.Fatalf("output %s: %v", stdout, err)
	}
	command, _ := reply.Data.Reach["command"].(string)
	if exit != 0 || reply.Data.Outcome != "already_running" || !strings.Contains(command, "launch-child --attach desk "+seatBusLaunch+" fake-terminal") ||
		reply.Data.Reach["runs_on"] != "example" || len(bus.starts) != started || len(bus.stops) != 0 {
		t.Fatalf("exit %d, starts %d (was %d), stops %d, output %s; want already_running with the attach command", exit, len(bus.starts), started, len(bus.stops), stdout)
	}
	// The command is the frozen seat_command form of reach.
	f, err := os.Open(filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas", "common.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	common, err := jsonschema.UnmarshalJSON(f)
	compiler := jsonschema.NewCompiler()
	if err == nil {
		err = compiler.AddResource("urn:agent-bus:contract:common:1", common)
	}
	if err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile("urn:agent-bus:contract:common:1#/$defs/seat_view/properties/reach")
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(map[string]any(reply.Data.Reach)); err != nil {
		t.Fatalf("reach %v: %v", reply.Data.Reach, err)
	}
}

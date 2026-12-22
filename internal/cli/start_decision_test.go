package cli

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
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
		{"vacant, never joined", seatView{State: "vacant"}, "unknown", launcher.Unknown, startDecision{startNew, "never_joined"}},
		{"vacant, away session", seatView{State: "vacant", Session: "away"}, "unknown", launcher.Unknown, startDecision{startResume, "session_resumable"}},
		{"vacant, rule-retired session", seatView{State: "vacant", Session: "retired"}, "unknown", launcher.Unknown, startDecision{startResume, "session_resumable"}},
		{"process alive", seatView{State: "ready", Launch: launch}, "completed", launcher.Alive, startDecision{startLeave, "process_alive"}},
		{"completed and absent", seatView{State: "uncertain", Launch: launch}, "completed", launcher.Absent, startDecision{startStop, "completed_dispatch_absent"}},
		{"outstanding dispatch", seatView{State: "starting", Launch: launch}, "unknown", launcher.Absent, startDecision{startLeave, "evidence_unknown"}},
		{"unknown process", seatView{State: "ready", Launch: launch, Session: "idle"}, "completed", launcher.Unknown, startDecision{startLeave, "evidence_unknown"}},
	} {
		if got := decideStart(row.view, row.dispatch, row.process); got != row.want {
			t.Errorf("%s: decision = %+v, want %+v", row.name, got, row.want)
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
	// Mission B refuses every session that cannot resume in the same words
	// (A-6): a deliberate removal, a taken place and a session past its
	// window. A removed session must never be re-enrolled, so each is left
	// alone with the questions command. "expired" switches to the fresh start
	// when the seat view serves the retirement cause (resumeStartsFresh).
	for _, name := range []string{"removed", "expired"} {
		t.Run(name, func(t *testing.T) {
			bus := newSeatBus(t, "terminal")
			bus.view["session_state"] = "retired"
			bus.refuseStart = refuseResume
			dispatched := detachedChild(t)
			exit, stdout := bus.run("start", "--seat", "desk", "--json")
			if exit != 2 || len(bus.starts) != 1 || len(bus.configures) != 0 || len(*dispatched) != 0 || bus.view["conversation_ref"] != "recorded-conversation" ||
				!strings.Contains(stdout, `"code":"state_conflict"`) || !strings.Contains(stdout, `"command":"agent-bus seat questions --seat desk"`) {
				t.Fatalf("exit %d, starts %v, configures %v, output %s", exit, bus.starts, bus.configures, stdout)
			}
		})
	}
	// The fresh-start effect itself, kept ready behind its one decision point.
	t.Run("fresh-effect", func(t *testing.T) {
		previous := resumeStartsFresh
		resumeStartsFresh = func(Reply) bool { return true }
		t.Cleanup(func() { resumeStartsFresh = previous })
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"] = "retired"
		bus.refuseStart = refuseResume
		dispatched := detachedChild(t)
		bus.run("start", "--seat", "desk", "--json")
		fresh, _ := bus.view["conversation_ref"].(string)
		if len(bus.starts) < 2 || bus.starts[0]["mode"] != "resume" || bus.starts[1]["mode"] != "new" || len(bus.configures) != 1 ||
			bus.configures[0]["seat"] != "desk" || fresh == "" || fresh == "recorded-conversation" ||
			len(*dispatched) != 1 || (*dispatched)[0].Conversation != fresh || !strings.Contains(bus.stderr.String(), "could not resume") {
			t.Fatalf("starts = %v, configures = %v, dispatched = %+v, stderr = %s", bus.starts, bus.configures, *dispatched, bus.stderr.String())
		}
	})
}

// refuseResume is mission B's documented reply for a session that cannot
// resume (A-6), as the start relays it.
func refuseResume(body map[string]any) []byte {
	if body["mode"] != "resume" {
		return nil
	}
	return contract.RefusalEnvelope("seat.start", contract.Refuse(contract.CodeNotMember).WithData(map[string]string{"reason": "session_retired"}).
		WithCommand("agent-bus enroll advance --conversation recorded-conversation --project project --role worker"))
}

// Risk guarded (quickstart 5): the detached path must still dispatch the
// seat's recorded conversation through the Child protocol, and its journal
// must carry the boot so a reboot proves the provider gone without tmux.
func TestTerminalRecordedConversation(t *testing.T) {
	bus := newSeatBus(t, "terminal")
	dispatched := detachedChild(t)
	bus.run("start", "--seat", "desk", "--new", "--json")
	client := NewClient(bus.fixture.local, nil)
	path := filepath.Join(bus.fixture.local.stateDir, "launches", seatBusLaunch+".journal")
	journal, err := readDispatchJournal(path, seatBusLaunch)
	if err != nil || len(*dispatched) != 1 || (*dispatched)[0].Conversation != "recorded-conversation" ||
		journal.End == nil || journal.BootID == "" || journal.BootID != launcher.BootID() || journal.PID != 0 {
		t.Fatalf("dispatched = %+v, journal = %+v, %v", *dispatched, journal, err)
	}
	view := seatView{ID: "desk", Backend: "terminal", State: "ready", Launch: &seatLaunch{ID: seatBusLaunch}}
	if _, process := client.startEvidence(context.Background(), launcher.Child{}, view, "", ProvisioningTuple{}); process != launcher.Alive {
		t.Fatalf("same-boot probe = %s", process)
	}
	if !launcher.Rebooted("another-boot") {
		return // This system's boot id follows the wall clock, so the terminal still decides.
	}
	journal.BootID = "00000000-0000-0000-0000-000000000000"
	seedLaunchJournal(t, client, journal)
	previous := invokeSeatChild
	invokeSeatChild = func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
		t.Fatal("a journal from another boot still asked the terminal")
		return launcher.ChildResult{}
	}
	defer func() { invokeSeatChild = previous }()
	if _, process := client.startEvidence(context.Background(), launcher.Child{}, view, "", ProvisioningTuple{}); process != launcher.Absent {
		t.Fatalf("probe after a reboot = %s", process)
	}
}

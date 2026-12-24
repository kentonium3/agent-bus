package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

// The launch a seat holds before the run, so the run's own launch is another.
const autostartPrior = "l-00000000000000000000000009"

// autostartBus is a marked terminal seat on this machine. The run's log goes
// to the bus's stderr, and any sleep fails the test unless it is substituted.
func autostartBus(t *testing.T) (*seatBus, *[]launcher.ChildInput) {
	t.Helper()
	bus := newSeatBus(t, "terminal")
	bus.view["autostart"] = true
	sleep, log := autostartSleep, autostartLog
	autostartSleep = func(_ context.Context, d time.Duration) time.Duration {
		t.Error("the run slept with the bus reachable")
		return d
	}
	autostartLog = &bus.stderr
	t.Cleanup(func() { autostartSleep, autostartLog = sleep, log })
	return bus, detachedChild(t)
}

// autostart runs the command as the unit does and returns its per-seat list.
func (bus *seatBus) autostart() (int, []autostartResult, string) {
	var out bytes.Buffer
	bus.stderr.Reset()
	exit := MainWithHandlers([]string{"autostart", "run", "--json"}, nil, &out, &bus.stderr, Handlers{"autostart.run": autostartRun})
	var reply struct {
		Data struct{ Seats []autostartResult }
	}
	_ = json.Unmarshal(out.Bytes(), &reply)
	return exit, reply.Data.Seats, out.String()
}

// held gives the seat a completed launch from before the run, journalled on
// this boot or another, and makes the terminal answer every probe as given.
func (bus *seatBus) held(state string, rebooted bool, probe launcher.Observation) {
	bus.t.Helper()
	boot := launcher.BootID()
	if other := "00000000-0000-0000-0000-000000000000"; rebooted && launcher.Rebooted(other) {
		boot, probe = other, launcher.Alive // Only the boot proves the provider gone.
	}
	bus.view["state"], bus.view["reservation"] = state, map[string]any{"launch_id": autostartPrior, "conversation_ref": "recorded-conversation",
		"mode": "new", "join_deadline": contract.FormatTime(time.Now().UTC().Add(time.Minute)), "dispatch": "completed"}
	seedLaunchJournal(bus.t, NewClient(bus.fixture.local, nil), launchJournal{Version: 1, ID: autostartPrior, Attempt: "0123456789abcdef", Epoch: 2,
		End: &dispatchEnd{"completed", contract.FormatTime(time.Now().UTC())}, Target: &launchTarget{Endpoint: "fake-terminal"}, BootID: boot})
	inner := invokeSeatChild
	invokeSeatChild = func(child launcher.Child, ctx context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
		if mode == "--probe" && input.ID == autostartPrior {
			return launcher.ChildResult{Process: probe}
		}
		if mode == "--stop" {
			bus.t.Error("the run terminated a provider")
		}
		return inner(child, ctx, mode, input)
	}
	bus.t.Cleanup(func() { invokeSeatChild = inner })
}

// Risk guarded (quickstart 6; FR-005 to FR-007, NFR-001): at boot nobody is
// watching, so each frozen row must give its own action and reason through the
// start chain manual start uses, without a second provider, a stop of a live
// one, a wait for readiness, or a conversation replaced after a removal. The
// subcases named in the entry-autostart-run vector are selected by its harness.
func TestAutostartReconcileTable(t *testing.T) {
	const bound = "s-00000000000000000000000001"
	one := func(action, reason string, resumed bool) []autostartResult {
		return []autostartResult{{"desk", action, reason, resumed}}
	}
	// check runs the pass once and compares the list and what reached the bus and the terminal.
	check := func(t *testing.T, bus *seatBus, dispatched *[]launcher.ChildInput, want []autostartResult, starts, stops, dispatches int) {
		t.Helper()
		exit, seats, stdout := bus.autostart()
		if exit != 0 || !reflect.DeepEqual(seats, want) || len(bus.starts) != starts || len(bus.stops) != stops || len(*dispatched) != dispatches {
			t.Fatalf("exit %d, seats %+v (want %+v), starts %v (want %d), stops %v (want %d), dispatched %d (want %d), output %s, log %s",
				exit, seats, want, bus.starts, starts, bus.stops, stops, len(*dispatched), dispatches, stdout, bus.stderr.String())
		}
	}
	t.Run("held", func(t *testing.T) {
		for _, state := range []string{"starting", "uncertain"} {
			bus, dispatched := autostartBus(t)
			bus.held(state, false, launcher.Absent)
			bus.view["hold"] = true
			check(t, bus, dispatched, one("leave", "held", false), 0, 0, 0)
		}
	})
	t.Run("new", func(t *testing.T) {
		bus, dispatched := autostartBus(t)
		// Another machine's marked seat and this machine's unmarked seat are never read or started.
		bus.menu = []map[string]any{{"id": "far", "machine": "elsewhere", "state": "vacant", "hold_epoch": 0, "autostart": true},
			{"id": "plain", "machine": "example", "state": "vacant", "hold_epoch": 0, "autostart": false}}
		// One start request and no more: a wait for readiness would send it again.
		check(t, bus, dispatched, one("new", "never_joined", false), 1, 0, 1)
		if got := (*dispatched)[0]; bus.starts[0]["mode"] != "new" || got.Conversation != "recorded-conversation" || got.Seat != "desk" {
			t.Fatalf("starts %v, dispatched %+v", bus.starts, got)
		}
		bus.view["autostart"] = false
		if exit, _, stdout := bus.autostart(); exit != 0 || !strings.Contains(stdout, `"data":{"seats":[]}`) || len(bus.starts) != 1 {
			t.Fatalf("no marked seat: exit %d, output %s", exit, stdout)
		}
	})
	t.Run("resume", func(t *testing.T) {
		for _, session := range []string{"away", "gone"} {
			bus, dispatched := autostartBus(t)
			bus.view["session_state"] = session
			check(t, bus, dispatched, one("resume", "session_resumable", true), 1, 0, 1)
			if got := (*dispatched)[0]; bus.starts[0]["mode"] != "resume" || got.Mode != "resume" || got.Conversation != "recorded-conversation" || len(bus.configures) != 0 {
				t.Fatalf("%s: starts %v, dispatched %+v, configures %v", session, bus.starts, got, bus.configures)
			}
		}
	})
	fresh := disposed(contract.CodeNotMember, map[string]any{"disposition": "fresh", "reason": "session_retired"}, "agent-bus start --seat desk")
	t.Run("expired", func(t *testing.T) {
		bus, dispatched := autostartBus(t)
		bus.view["session_state"], bus.view["session_retirement"] = "retired", map[string]any{"cause": "rule", "at": "2026-01-01T00:00:00.000Z"}
		bus.refuseStart = fresh
		check(t, bus, dispatched, one("new", "resume_window_expired", false), 2, 0, 1)
		replaced, _ := bus.view["conversation_ref"].(string)
		if got := (*dispatched)[0]; len(bus.configures) != 1 || bus.configures[0]["expected_conversation"] != "recorded-conversation" ||
			replaced == "" || replaced == "recorded-conversation" || got.Conversation != replaced || got.Mode != "new" {
			t.Fatalf("configures %v, dispatched %+v", bus.configures, got)
		}
	})
	t.Run("alive", func(t *testing.T) {
		bus, dispatched := autostartBus(t)
		bus.held("ready", false, launcher.Alive)
		for range 2 {
			check(t, bus, dispatched, one("leave", "process_alive", false), 0, 0, 0)
		}
	})
	// released is a seat whose completed launch is proven gone: the pinned stop
	// is a restart release, the seat is read again and the vacant rule applies.
	released := func(t *testing.T, rebooted bool, session any, want []autostartResult, mode string) {
		bus, dispatched := autostartBus(t)
		bus.held("ready", rebooted, launcher.Absent)
		var decided any
		if session != nil { // A current lease does not block the stop.
			bus.view["session_state"], bus.view["bound_session"], decided = session, bound, bound
			bus.onStop = func() { bus.view["session_state"], bus.view["bound_session"] = "away", nil }
		}
		check(t, bus, dispatched, want, 1, 1, 1)
		stop, got := bus.stops[0], (*dispatched)[0]
		if stop["launch_id"] != autostartPrior || stop["hold_epoch"] != float64(2) || stop["process"] != "absent" || stop["dispatch"] != "completed" ||
			stop["release"] != "restart" || stop["bound_session"] != decided || bus.starts[0]["mode"] != mode || got.Mode != mode ||
			got.Conversation != "recorded-conversation" || got.ID != seatBusLaunch {
			t.Fatalf("stop %v, starts %v, dispatched %+v", stop, bus.starts, got)
		}
	}
	t.Run("reboot-new", func(t *testing.T) {
		released(t, true, nil, one("new", "completed_dispatch_absent", false), "new")
	})
	t.Run("reboot-resume", func(t *testing.T) {
		released(t, true, "idle", one("resume", "completed_dispatch_absent", true), "resume")
	})
	t.Run("same-boot", func(t *testing.T) {
		released(t, false, nil, one("new", "completed_dispatch_absent", false), "new")
	})
	t.Run("unknown", func(t *testing.T) {
		for name, arrange := range map[string]func(*seatBus, string){
			"missing journal": func(_ *seatBus, path string) { _ = os.Remove(path) },
			"corrupt journal": func(_ *seatBus, path string) { _ = os.WriteFile(path, []byte("{"), 0600) },
			"denied probe":    func(*seatBus, string) {},
			"outstanding dispatch": func(bus *seatBus, _ string) {
				seedLaunchJournal(t, NewClient(bus.fixture.local, nil), launchJournal{Version: 1, ID: autostartPrior, Attempt: "0123456789abcdef", Epoch: 2})
			},
		} {
			bus, dispatched := autostartBus(t)
			bus.held("starting", false, launcher.Unknown)
			if name != "denied probe" { // Only the journal could say the dispatch completed.
				bus.view["reservation"].(map[string]any)["dispatch"] = "outstanding"
			}
			arrange(bus, filepath.Join(bus.fixture.local.stateDir, "launches", autostartPrior+".journal"))
			check(t, bus, dispatched, one("leave", "evidence_unknown", false), 0, 0, 0)
			if bus.view["reservation"] == nil {
				t.Fatalf("%s: the launch was released", name)
			}
		}
	})
	// A deliberate removal, and a revoked base that another agent replaced.
	removals := map[string]any{"removed": map[string]any{"cause": "deliberate", "at": "2026-12-01T00:00:00.000Z"}, "revoked": nil}
	t.Run("removed", func(t *testing.T) {
		for name, retirement := range removals {
			bus, dispatched := autostartBus(t)
			bus.view["session_state"], bus.view["session_retirement"] = "retired", retirement
			bus.refuseStart = fresh
			check(t, bus, dispatched, one("leave", "session_removed_or_revoked", false), 1, 0, 0)
			if len(bus.configures) != 0 || bus.view["conversation_ref"] != "recorded-conversation" || bus.view["reservation"] != nil {
				t.Fatalf("%s: configures %v, seat %v", name, bus.configures, bus.view)
			}
		}
	})
	// Risk guarded (ruling 1): a rule retirement whose base was revoked and
	// replaced by another agent is a revocation, so autostart leaves it.
	t.Run("rule retirement with a replaced base", func(t *testing.T) {
		bus, dispatched := autostartBus(t)
		bus.view["session_state"], bus.view["session_retirement"] = "retired", map[string]any{"cause": "rule", "at": "2026-01-01T00:00:00.000Z"}
		bus.refuseStart = disposed(contract.CodeNotMember, map[string]any{"disposition": "fresh", "reason": "session_retired", "replacement_agents": []any{"a-other"}}, "agent-bus start --seat desk")
		check(t, bus, dispatched, one("leave", "session_removed_or_revoked", false), 1, 0, 0)
		if len(bus.configures) != 0 {
			t.Fatalf("configures %v", bus.configures)
		}
	})
	t.Run("endpoint", testAutostartEndpointWait)
	// Risk guarded (T010, C-002): the two autostart options must not leak into
	// manual start, which still starts fresh after a confirmed removal and still
	// waits for readiness (its poll is the third start request).
	t.Run("manual start unchanged", func(t *testing.T) {
		bus, dispatched := autostartBus(t)
		bus.view["session_state"], bus.view["session_retirement"] = "retired", removals["removed"]
		bus.refuseStart, bus.replayStart = fresh, true
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if exit != 0 || len(bus.configures) != 1 || len(*dispatched) != 1 || len(bus.starts) < 3 || !strings.Contains(stdout, `"identity_resumed":false`) {
			t.Fatalf("exit %d, configures %v, dispatched %d, starts %v, output %s", exit, bus.configures, len(*dispatched), bus.starts, stdout)
		}
	})
	// Risk guarded (FR-007): one seat's refusal must not stop the pass. The
	// first seat cannot be read; it is left, logged, and the next still starts.
	t.Run("refused seat does not stop the next", func(t *testing.T) {
		bus, dispatched := autostartBus(t)
		bus.menu = []map[string]any{{"id": "lost", "machine": "example", "state": "vacant", "hold_epoch": 0, "autostart": true}}
		want := []autostartResult{{"lost", "leave", "evidence_unknown", false}, {"desk", "new", "never_joined", false}}
		check(t, bus, dispatched, want, 1, 0, 1)
		if log := bus.stderr.String(); !strings.Contains(log, "seat lost was not started (response_invalid)") {
			t.Fatalf("log %s", log)
		}
	})
}

// Risk guarded (FR-005, FR-008, NFR-005): the unit starts with the network, so
// the bus may come up late. The run must wait for it at five-second steps,
// then dispatch once and return before readiness; and it must give up after
// five minutes with bus_unreachable, having checked nothing. No test sleeps:
// the injected sleeper counts the steps. The entry-autostart-run vector names
// this check as its endpoint case, so the table runs it too.
func TestAutostartEndpointWait(t *testing.T) { testAutostartEndpointWait(t) }

func testAutostartEndpointWait(t *testing.T) {
	for name, down := range map[string]int{"late": 2, "never": 1 << 30} {
		bus, dispatched := autostartBus(t)
		steps, dial := 0, readDial
		autostartSleep = func(_ context.Context, d time.Duration) time.Duration {
			if steps++; d != 5*time.Second {
				t.Errorf("step of %s", d)
			}
			return d
		}
		readDial = func(ctx context.Context, to target) (net.Conn, error) {
			if steps < down {
				return nil, errors.New("connection refused")
			}
			return dial(ctx, to)
		}
		t.Cleanup(func() { readDial = dial })
		exit, seats, stdout := bus.autostart()
		if name == "late" {
			if exit != 0 || steps != 2 || len(bus.starts) != 1 || len(*dispatched) != 1 || !reflect.DeepEqual(seats, []autostartResult{{"desk", "new", "never_joined", false}}) {
				t.Fatalf("late: exit %d, steps %d, starts %v, dispatched %d, output %s", exit, steps, bus.starts, len(*dispatched), stdout)
			}
			continue
		}
		if exit != 3 || steps != 60 || len(bus.starts) != 0 || len(*dispatched) != 0 || !strings.Contains(stdout, `"code":"bus_unreachable"`) ||
			!strings.Contains(stdout, `"message":"The bus could not be reached; nothing was checked."`) || !strings.Contains(stdout, `"data":null`) {
			t.Fatalf("never: exit %d, steps %d, starts %v, output %s", exit, steps, bus.starts, stdout)
		}
	}
}

// Risk guarded (FR-005, NFR-005; post-merge review finding 1): the limit
// bounds each call, not only the steps between calls. An endpoint that
// accepts and then stalls must not hold the run past five minutes: the call
// made with the window spent ends at once, as bus_unreachable.
func TestAutostartEndpointStallIsBounded(t *testing.T) {
	bus, _ := autostartBus(t)
	steps, dial := 0, readDial
	autostartSleep = func(_ context.Context, d time.Duration) time.Duration { steps++; return d }
	readDial = func(ctx context.Context, _ target) (net.Conn, error) {
		if steps < 60 {
			return nil, errors.New("connection refused")
		}
		<-ctx.Done() // a stalled endpoint answers nothing
		return nil, ctx.Err()
	}
	t.Cleanup(func() { readDial = dial })
	began := time.Now()
	exit, _, stdout := bus.autostart()
	if elapsed := time.Since(began); exit != 3 || steps != 60 || elapsed > 5*time.Second || !strings.Contains(stdout, `"code":"bus_unreachable"`) {
		t.Fatalf("exit %d, steps %d, elapsed %s, output %s", exit, steps, elapsed, stdout)
	}
}

// Risk guarded (D125): the entry-autostart-refusals vector runs under
// non-default homes and so ignores data.profile and the next command. Under
// the default profile the frozen refusal must still carry a null profile and
// the bare command, or an operator would be sent to a profile that isn't theirs.
func TestAutostartRunCredentialMissingDefaultProfile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	var out bytes.Buffer
	exit := MainWithHandlers([]string{"autostart", "run", "--json"}, nil, &out, &out, Handlers{"autostart.run": autostartRun})
	if exit != 2 || !strings.Contains(out.String(), `"code":"credential_missing"`) || !strings.Contains(out.String(), `"data":{"profile":null}`) ||
		!strings.Contains(out.String(), `"command":"agent-bus autostart run"`) {
		t.Fatalf("exit %d: %s", exit, &out)
	}
}

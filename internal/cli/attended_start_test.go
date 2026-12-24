package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// seatBus is a scripted bus for one seat. It applies the seat transitions the
// server owns, so these tests prove the client side only (WP05 owns the rest).
type seatBus struct {
	t                      *testing.T
	view                   map[string]any
	starts, stops, reports []map[string]any
	configures             []map[string]any
	refuseStart            func(body map[string]any) []byte
	loseStart              bool             // Reserve, then drop the reply to the first start.
	dropStart              bool             // Drop the reply to the next start.
	busyOther              bool             // Answer a start as busy with another starter's reservation.
	replayStart            bool             // Answer the waiter's poll of a ready launch with its replayed receipt.
	joinWithin             time.Duration    // Added to the minute a new launch has to join; negative for one already late.
	onAlive                func()           // Runs when the bus learns the provider is alive.
	onStop                 func()           // Runs after a stop releases the seat.
	onStatus               func()           // Runs before each status read is answered.
	checks                 int              // Check-only starts that found the seat vacant.
	menu                   []map[string]any // Other seats the operator's menu lists, before this one.
	exec                   string           // The candidate executable run in place of Main, if any.
	mu                     sync.Mutex
	fixture                tlsFixture
	stderr                 bytes.Buffer
}

const seatBusLaunch = "l-00000000000000000000000001"

func newSeatBus(t *testing.T, backend string) *seatBus {
	t.Helper()
	bus := &seatBus{t: t}
	bus.view = map[string]any{"id": "desk", "project": "project", "role": "worker", "machine": "example", "backend": backend,
		"provider": "claude_code", "workspace": t.TempDir(), "state": "vacant", "hold": false, "hold_epoch": 2,
		"reservation": nil, "bound_session": nil, "session_state": nil, "conversation_ref": "recorded-conversation"}
	bus.fixture = wpFake(t, bus.serve)
	previous := readDial
	readDial = writeDial
	t.Cleanup(func() { readDial = previous })
	return bus
}

func (bus *seatBus) serve(req *http.Request) (int, []byte) {
	var body map[string]any
	if raw, _ := io.ReadAll(req.Body); len(raw) != 0 && json.Unmarshal(raw, &body) != nil {
		bus.t.Fatalf("request body: %s", raw)
	}
	bus.mu.Lock()
	defer bus.mu.Unlock()
	switch req.URL.Path {
	case "/v1/seat/status":
		if bus.onStatus != nil {
			bus.onStatus()
		}
		if req.URL.Query().Get("menu") == "true" {
			var choices []map[string]any
			for _, seat := range append(append([]map[string]any{}, bus.menu...), bus.view) {
				choices = append(choices, map[string]any{"number": len(choices) + 1, "seat": seat})
			}
			return 200, wpOK("seat.status", map[string]any{"fallback": true, "choices": choices})
		}
		return 200, wpOK("seat.status", map[string]any{"seat": bus.view})
	case "/v1/seat/start":
		bus.starts = append(bus.starts, body)
		if bus.refuseStart != nil {
			if refusal := bus.refuseStart(body); refusal != nil {
				return 409, refusal
			}
		}
		if bus.dropStart {
			bus.dropStart = false
			return 0, nil
		}
		if epoch, pinned := body["hold_epoch"]; pinned && body["launch_id"] == nil && epoch != float64(bus.view["hold_epoch"].(int)) {
			// Stands in for the server's check of an expected epoch (WP05, T025).
			return 409, wpRefused("seat.start", contract.CodeStateConflict)
		}
		if bus.busyOther {
			other := map[string]any{"launch_id": "l-00000000000000000000000007", "conversation_ref": "another-conversation", "mode": "new",
				"join_deadline": contract.FormatTime(time.Now().UTC().Add(time.Minute)), "dispatch": "outstanding"}
			refusal := contract.Refuse(contract.CodeBusy).WithData(map[string]any{"seat": "desk", "launch": other, "own_reservation": false})
			refusal.RetryAfter = 1
			return 409, contract.RefusalEnvelope("seat.start", refusal)
		}
		if bus.loseStart && len(bus.starts) > 1 { // The retry finds its own outstanding reservation.
			refusal := contract.Refuse(contract.CodeBusy).WithData(map[string]any{"seat": "desk", "launch": bus.view["reservation"], "own_reservation": true})
			refusal.RetryAfter = 1
			return 409, contract.RefusalEnvelope("seat.start", refusal)
		}
		if bus.replayStart && bus.view["state"] == "ready" {
			receipt := maps.Clone(bus.view)
			receipt["state"] = "starting"
			return 200, contract.Envelope("seat.start", contract.Result{Code: contract.CodeOK, Replayed: true,
				Data: map[string]any{"seat": receipt, "launch": bus.view["reservation"], "current": nil, "disposition": "fresh"}})
		}
		if len(bus.starts) > 1 && bus.view["state"] != "vacant" { // The receipt of a launch that has moved on.
			return 409, wpRefused("seat.start", contract.CodeStateConflict)
		}
		if req.Header.Get(contract.SeatStartCheckOnlyHeader) == "true" && bus.view["state"] == "vacant" {
			// The server replays or checks a check-only start. It never reserves for one.
			bus.checks++
			return 409, contract.RefusalEnvelope("seat.start", startChoices("desk", choice("Retry the start to check launch prerequisites", "agent-bus start --seat desk --new"), seatChoice{2, "Wait", nil, "agent"}))
		}
		launch := map[string]any{"launch_id": seatBusLaunch, "conversation_ref": bus.view["conversation_ref"], "mode": body["mode"],
			"join_deadline": contract.FormatTime(time.Now().UTC().Add(time.Minute + bus.joinWithin)), "dispatch": "outstanding"}
		bus.view["state"], bus.view["reservation"] = "starting", launch
		if bus.loseStart {
			return 0, nil
		}
		return 200, wpOK("seat.start", map[string]any{"seat": bus.view, "launch": launch, "current": nil})
	case "/v1/seat/report":
		bus.reports = append(bus.reports, body)
		if body["dispatch"] == "completed" && body["process"] == "alive" {
			bus.view["state"] = "ready" // Stands in for the proof-bound join and readiness.
			if bus.onAlive != nil {
				bus.onAlive()
			}
		}
		return 200, wpOK("seat.report", map[string]any{"seat": bus.view})
	case "/v1/session/stop":
		launch, _ := bus.view["reservation"].(map[string]any)
		if launch["launch_id"] != body["launch_id"] { // The pins name a launch that is gone.
			return 409, wpRefused("session.stop", contract.CodeStateConflict)
		}
		if bound, named := body["bound_session"]; named && bound != bus.view["bound_session"] { // The server's binding fence (WP05).
			return 409, wpRefused("session.stop", contract.CodeStateConflict)
		}
		bus.stops = append(bus.stops, body)
		bus.view["state"], bus.view["reservation"] = "vacant", nil
		if bus.onStop != nil {
			bus.onStop()
		}
		return 200, wpOK("session.stop", map[string]any{"seat": bus.view, "launch": launch, "current": nil})
	case "/v1/seat/configure":
		bus.configures = append(bus.configures, body)
		bus.view["conversation_ref"], bus.view["session_state"] = body["conversation_ref"], nil
		return 200, wpOK("seat.configure", map[string]any{"seat": bus.view})
	}
	bus.t.Fatalf("unexpected request %s", req.URL.Path)
	return 0, nil
}

func (bus *seatBus) run(args ...string) (int, string) {
	var out bytes.Buffer
	bus.stderr.Reset()
	if bus.exec != "" {
		// A separate program: its input is the null device and its output a pipe.
		cmd := exec.Command(bus.exec, args...)
		cmd.Stdout, cmd.Stderr = &out, &bus.stderr
		if err := cmd.Run(); err != nil && cmd.ProcessState == nil {
			bus.t.Fatalf("the candidate did not run: %v", err)
		}
		return cmd.ProcessState.ExitCode(), out.String()
	}
	exit := Main(args, nil, &out, &bus.stderr)
	return exit, out.String()
}

// candidate makes run use the executable a vector gate supplies for a seat
// entry check, so a candidate without the behaviour fails its own check. The
// bus then listens on a real socket, which another program can reach. In an
// ordinary test run there is no candidate: it reports false and Main runs.
func (bus *seatBus) candidate() bool {
	bus.exec = os.Getenv("AGENT_BUS_SEAT_CANDIDATE")
	if bus.exec == "" {
		return false
	}
	bus.fixture = startTLSFixture(bus.t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		status, body := bus.serve(req)
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	// Starting another program must not race the fixture's one-second limit.
	bus.fixture.config.ResponseTimeoutSeconds = 30
	if err := bus.fixture.local.WriteConfig(bus.fixture.config, bus.fixture.ca); err != nil {
		bus.t.Fatal(err)
	}
	return true
}

// reserve marks the seat as holding the fixture launch in the given state.
func (bus *seatBus) reserve(state string) {
	bus.view["state"], bus.view["reservation"] = state, map[string]any{"launch_id": seatBusLaunch, "conversation_ref": "recorded-conversation",
		"mode": "new", "join_deadline": contract.FormatTime(time.Now().UTC().Add(time.Minute)), "dispatch": "completed"}
}

// attendedProvider installs a shell-script provider and the handles an
// attended start sees. "terminal" stands in for a real terminal, which the
// launcher's own test proves with a pseudo-terminal; "null" and "file" are
// real redirects and go through the real terminal test.
func attendedProvider(t *testing.T, bus *seatBus, handles string) string {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the fake provider is a Unix shell script")
	}
	out := t.TempDir()
	script := filepath.Join(out, "provider")
	body := "#!/bin/sh\nenv > " + out + "/env\nprintf '%s\\n' \"$@\" > " + out + "/args\ncat > " + out + "/stdin\n"
	if err := os.WriteFile(script, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	cfg := bus.fixture.config
	cfg.ProviderProgram = script
	if err := bus.fixture.local.WriteConfig(cfg, bus.fixture.ca); err != nil {
		t.Fatal(err)
	}
	if err := bus.fixture.local.updateBearers(func(st *bearerStore) error {
		st.Base = &baseEntry{wpBase, wpAgent, strings.Repeat("B", 43)}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	redirected, err := os.Create(filepath.Join(out, "redirected"))
	if err != nil {
		t.Fatal(err)
	}
	previous, previousCheck := attendedHandles, interactive
	attendedHandles = func() (*os.File, *os.File, *os.File) {
		if handles == "file" {
			return null, redirected, null
		}
		return null, null, null
	}
	if handles == "terminal" {
		interactive = func(...*os.File) bool { return true }
	}
	t.Cleanup(func() { attendedHandles, interactive = previous, previousCheck; null.Close(); redirected.Close() })
	return out
}

// seatProfile is the base-only profile an attended start gives the desk
// seat's provider (#328). It is derived here, not through the code under test.
func (bus *seatBus) seatProfile() *Local {
	cfg := bus.fixture.config
	dir := launcher.TerminalProfileDir(filepath.Join(bus.fixture.local.configDir, "attended"), cfg.Origin, cfg.Hat,
		launcher.SeatTitle("project", "worker", "example", "desk"))
	return NewLocal(dir, dir)
}

// seedSeatSession gives the seat profile the base bearer and one session of
// the seat's conversation, as a provider that joined would have left it.
func (bus *seatBus) seedSeatSession(t *testing.T) {
	t.Helper()
	operator, err := bus.fixture.local.loadBearers()
	if err != nil {
		t.Fatal(err)
	}
	profile := bus.seatProfile()
	if err := os.MkdirAll(profile.configDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := profile.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256, st.Base = operator.Origin, operator.Hat, operator.TrustRootSHA256, operator.Base
		st.Sessions = []sessionEntry{{"recorded-conversation", "s-" + strings.Repeat("1", 26), "project", "worker", strings.Repeat("S", 43), "desk"}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// localEffects lists what a start left behind, in the operator's profile and
// in any attended seat profile under it.
func localEffects(local *Local) (found []string) {
	seats, _ := filepath.Glob(filepath.Join(local.configDir, "attended", "*", "agent-bus", "launches"))
	for _, dir := range append([]string{filepath.Join(local.stateDir, "attempts"), filepath.Join(local.stateDir, "start-proofs"),
		filepath.Join(local.stateDir, "launches"), filepath.Join(local.configDir, "launches")}, seats...) {
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			found = append(found, filepath.Join(dir, entry.Name()))
		}
	}
	return found
}

func noDetachedChild(t *testing.T) {
	previous := invokeSeatChild
	invokeSeatChild = func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
		t.Error("an attended start used the detached child protocol")
		return launcher.ChildResult{}
	}
	t.Cleanup(func() { invokeSeatChild = previous })
}

func (bus *seatBus) journal() (launchJournal, error) {
	return readDispatchJournal(filepath.Join(bus.fixture.local.stateDir, "launches", seatBusLaunch+".journal"), seatBusLaunch)
}

// Risk guarded (quickstart 4): an attended start must reserve once, hand the
// provider the terminal with no control data, record the provider's own
// identity, and release the seat through the pinned stop when it exits.
func TestAttendedSeatLifecycle(t *testing.T) {
	bus := newSeatBus(t, "attended")
	out := attendedProvider(t, bus, "terminal")
	noDetachedChild(t)
	// The exit is witnessed, so the stop must not depend on any probe.
	previous := probeProvider
	probeProvider = func(launcher.ProcessIdentity) launcher.Observation { return launcher.Unknown }
	exit, stdout := bus.run("start", "--seat", "desk")
	probeProvider = previous
	journal, journalErr := bus.journal()

	t.Run("foreground", func(t *testing.T) {
		args, _ := os.ReadFile(filepath.Join(out, "args"))
		config := filepath.Join(bus.seatProfile().configDir, "launches", seatBusLaunch, "mcp.json")
		if len(bus.starts) != 1 || bus.starts[0]["mode"] != "new" ||
			!strings.HasPrefix(string(args), "--session-id\nrecorded-conversation\n--strict-mcp-config\n--mcp-config\n"+config+"\n") {
			t.Fatalf("starts = %v, provider args = %q", bus.starts, args)
		}
		if stdin, err := os.ReadFile(filepath.Join(out, "stdin")); err != nil || len(stdin) != 0 {
			t.Fatalf("the provider read launcher control data: %q, %v", stdin, err)
		}
		proof, err := bus.seatProfile().launchProof(seatBusLaunch)
		if err != nil || sha256Hex(proof) != bus.starts[0]["launch_proof_sha256"] {
			t.Fatalf("the attach proof does not match the reservation: %v", err)
		}
		mcp, _ := os.ReadFile(config)
		if !strings.Contains(string(mcp), `"--launch-id","`+seatBusLaunch+`","--conversation","recorded-conversation"`) {
			t.Fatalf("mcp config = %s", mcp)
		}
		if len(bus.reports) != 1 || bus.reports[0]["dispatch"] != "completed" || bus.reports[0]["process"] != "alive" {
			t.Fatalf("reports = %v", bus.reports)
		}
		if journalErr != nil || !journal.Target.attended() || journal.End == nil || journal.End.Outcome != "completed" ||
			journal.PID <= 0 || journal.PID == os.Getpid() || journal.ProcessStart == "" || journal.BootID != launcher.BootID() {
			t.Fatalf("journal = %+v, %v", journal, journalErr)
		}
		if !strings.Contains(bus.stderr.String(), "Confirm the dev-channels prompt") {
			t.Fatalf("no reservation line before handover: %q", bus.stderr.String())
		}
	})
	t.Run("exit", func(t *testing.T) {
		if len(bus.stops) != 1 || bus.stops[0]["launch_id"] != seatBusLaunch || bus.stops[0]["hold_epoch"] != float64(2) ||
			bus.stops[0]["dispatch"] != "completed" || bus.stops[0]["process"] != "absent" {
			t.Fatalf("stops = %v", bus.stops)
		}
		// The launcher saw the exit, so the stop names no expected binding. It
		// proves the witness with the launch proof the seat was reserved with.
		proof, _ := bus.stops[0]["launch_proof"].(string)
		if _, named := bus.stops[0]["bound_session"]; named || sha256Hex([]byte(proof)) != bus.starts[0]["launch_proof_sha256"] {
			t.Fatalf("the witnessed stop names a binding or no proof: %v", bus.stops[0])
		}
		// C-3: plain output after the provider exits is exactly one result line.
		if exit != 0 || bus.view["state"] != "vacant" || stdout != "ok: The operation completed.\n" {
			t.Fatalf("exit %d, seat %v, output %q", exit, bus.view["state"], stdout)
		}
	})
	t.Run("alive", testProviderOutlivesLauncher)
}

// The provider keeps running while other commands look at the seat. Its
// evidence is the journal the real start published, not a seeded one: a
// second start (plain, or an explicit resume) must find it alive and leave it,
// and a pinned stop from elsewhere must end exactly that process. The first
// start then finds its launch already released and touches nothing.
func testProviderOutlivesLauncher(t *testing.T) {
	bus := newSeatBus(t, "attended")
	out := attendedProvider(t, bus, "terminal")
	noDetachedChild(t)
	// The provider runs until the test releases it, so teardown never has to
	// signal a pid, and it always waits for the start that owns the fixture.
	release := filepath.Join(out, "release")
	script := "#!/bin/sh\nwhile [ ! -e " + release + " ]; do sleep 0.1; done\n"
	if err := os.WriteFile(filepath.Join(out, "provider"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	alive, done := make(chan struct{}), make(chan int, 1)
	bus.onAlive = func() { close(alive) }
	go func() {
		var stdout, stderr bytes.Buffer
		done <- Main([]string{"start", "--seat", "desk"}, nil, &stdout, &stderr)
	}()
	finished := sync.OnceValue(func() int {
		select {
		case exit := <-done:
			return exit
		case <-time.After(30 * time.Second):
			t.Error("the start never saw its provider exit")
			return -1
		}
	})
	t.Cleanup(func() { _ = os.WriteFile(release, nil, 0600); finished() })
	select {
	case <-alive:
	case <-time.After(30 * time.Second):
		t.Fatal("the provider never reported alive")
	}
	for _, args := range [][]string{{"start", "--seat", "desk"}, {"start", "--seat", "desk", "--resume"}} {
		exit, stdout := bus.run(args...)
		if exit != 0 || len(bus.starts) != 1 || len(bus.stops) != 0 || !strings.Contains(stdout, `"outcome": "already_running"`) ||
			!strings.Contains(stdout, "terminal on example") {
			t.Fatalf("%v: exit %d, starts %d, stops %d, output %s", args, exit, len(bus.starts), len(bus.stops), stdout)
		}
	}
	if runtime.GOOS != "linux" {
		return // Without a stable process handle a stop signals nothing; the cleanup releases the provider.
	}
	// Another operator stops the launch, and a replacement takes the seat at once.
	bus.onStop = func() {
		bus.view["state"], bus.view["reservation"] = "ready", map[string]any{"launch_id": "l-00000000000000000000000002", "conversation_ref": "recorded-conversation",
			"mode": "new", "join_deadline": contract.FormatTime(time.Now().UTC().Add(time.Minute)), "dispatch": "completed"}
	}
	exit, stdout := bus.run("session", "stop", "--seat", "desk", "--launch", seatBusLaunch, "--epoch", "2", "--json")
	if exit != 0 || len(bus.stops) != 1 || bus.stops[0]["process"] != "absent" {
		t.Fatalf("exit %d, stops %v, output %s", exit, bus.stops, stdout)
	}
	if exit := finished(); exit != 0 || len(bus.stops) != 1 || bus.view["state"] != "ready" {
		t.Fatalf("the first start did not reconcile its released launch: exit %d, stops %v, seat %v", exit, bus.stops, bus.view)
	}
}

// A provider left running by a dead launcher: a completed attended journal
// that names a live process this test started itself.
func survivingProvider(t *testing.T, bus *seatBus) launchJournal {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the surviving provider is a Unix process")
	}
	cmd := exec.Command("sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	identity, err := launcher.IdentifyProcess(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	bus.reserve("ready")
	journal := launchJournal{Version: 1, ID: seatBusLaunch, Attempt: evidenceAttempt, Epoch: 2, Target: &launchTarget{Backend: "attended"},
		End: &dispatchEnd{"completed", contract.FormatTime(time.Now().UTC())}, PID: identity.PID, ProcessStart: identity.Start, BootID: identity.Boot}
	seedLaunchJournal(t, NewClient(bus.fixture.local, nil), journal)
	return journal
}

// Risk guarded (quickstart 24): evidence must follow the provider's own
// identity. A reused pid or a reboot proves absence and releases the launch;
// a denied probe proves nothing and must leave the reservation alone, for a
// plain start and for an explicit resume alike.
func TestProviderIdentitySurvivesLauncher(t *testing.T) {
	// probe is the public probe: a status read of an uncertain seat reports what
	// it observed of the provider. Under a vector gate the candidate runs it.
	probe := func(t *testing.T, bus *seatBus, want string) {
		t.Helper()
		bus.view["state"] = "uncertain"
		_, stdout := bus.run("seat", "status", "--seat", "desk", "--json")
		if len(bus.reports) != 1 || bus.reports[0]["dispatch"] != "completed" || bus.reports[0]["process"] != want || len(bus.stops) != 0 {
			t.Fatalf("probe reported %v (want process %s), stops %v, output %s, stderr %s", bus.reports, want, bus.stops, stdout, bus.stderr.String())
		}
		bus.view["state"], bus.reports, bus.exec = "ready", nil, ""
	}
	absent := func(change func(*launchJournal)) func(*testing.T) {
		return func(t *testing.T) {
			bus := newSeatBus(t, "attended")
			bus.candidate()
			journal := survivingProvider(t, bus)
			change(&journal)
			client := NewClient(bus.fixture.local, nil)
			seedLaunchJournal(t, client, journal)
			probe(t, bus, "absent")
			var view seatView
			_ = json.Unmarshal(jsonValue(bus.view), &view)
			dispatch, process, rebooted, _ := client.startEvidence(context.Background(), launcher.Child{}, view, "", ProvisioningTuple{})
			if decision := decideStart(view, dispatch, process, rebooted); process != launcher.Absent || decision.Reason != "completed_dispatch_absent" {
				t.Fatalf("evidence = %s %s, decision %+v", dispatch, process, decision)
			}
		}
	}
	t.Run("reused-pid", absent(func(journal *launchJournal) { journal.ProcessStart += "0" }))
	// Never skipped: Linux and macOS both name the boot exactly, and the vector
	// driver rejects a skipped named case.
	t.Run("reboot", absent(func(journal *launchJournal) { journal.BootID = "00000000-0000-0000-0000-000000000000" }))
	t.Run("unknown", func(t *testing.T) {
		bus := newSeatBus(t, "attended")
		bus.candidate()
		attendedProvider(t, bus, "terminal")
		survivingProvider(t, bus)
		// The matching journal reads as the live provider, and nothing is
		// released. No fixture can deny a probe to another program, and a start
		// needs a terminal, so the denial below runs in this process.
		probe(t, bus, "alive")
		previous := probeProvider
		probeProvider = func(launcher.ProcessIdentity) launcher.Observation { return launcher.Unknown }
		t.Cleanup(func() { probeProvider = previous })
		for _, args := range [][]string{{"start", "--seat", "desk"}, {"start", "--seat", "desk", "--resume"}} {
			exit, stdout := bus.run(args...)
			pinned := "agent-bus session stop --seat desk --launch " + seatBusLaunch + " --epoch 2"
			if exit == 0 || len(bus.starts)+len(bus.stops) != 0 || bus.view["state"] != "ready" || !strings.Contains(stdout, "could_not_check") ||
				!strings.Contains(stdout, pinned) || !strings.Contains(bus.stderr.String(), "look at the terminal") {
				t.Fatalf("%v: exit %d, starts %d, stops %d, output %s, stderr %s", args, exit, len(bus.starts), len(bus.stops), stdout, bus.stderr.String())
			}
			if effects := localEffects(bus.fixture.local); len(effects) != 2 { // The seeded journal and its lock.
				t.Fatalf("%v wrote local state: %v", args, effects)
			}
		}
	})
}

// oldFormatBoot is the boot id a build before round 5 journalled on macOS: the
// boot time in seconds, where the current id is the kernel's boot session id.
const oldFormatBoot = "1766400000"

// Risk guarded (round 6, blocker): after an upgrade, a journal from the older
// build names the same boot in the old format. Read as another boot it would
// call a live provider absent, release its launch with no signal and let a
// resume start a second provider. It must instead leave everything in place.
func TestOldFormatBootKeepsLiveProvider(t *testing.T) {
	t.Run("attended", func(t *testing.T) {
		bus := newSeatBus(t, "attended")
		out := attendedProvider(t, bus, "terminal")
		journal := survivingProvider(t, bus)
		journal.BootID = oldFormatBoot
		seedLaunchJournal(t, NewClient(bus.fixture.local, nil), journal)
		bus.view["state"] = "uncertain"
		bus.run("seat", "status", "--seat", "desk", "--json")
		if len(bus.reports) != 1 || bus.reports[0]["process"] == "absent" || len(bus.stops) != 0 {
			t.Errorf("status reported %v, stops %v", bus.reports, bus.stops)
		}
		bus.view["state"], bus.view["session_state"] = "ready", "working"
		for _, args := range [][]string{{"start", "--seat", "desk", "--resume"}, {"start", "--seat", "desk"}} {
			exit, stdout := bus.run(args...)
			_, ran := os.Stat(filepath.Join(out, "args"))
			if len(bus.stops) != 0 || len(bus.starts) != 0 || bus.view["reservation"] == nil || ran == nil {
				t.Fatalf("%v: exit %d, stops %v, starts %v, second provider ran %v, output %s", args, exit, bus.stops, bus.starts, ran == nil, stdout)
			}
		}
	})
	t.Run("terminal", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		detachedChild(t)
		bus.run("start", "--seat", "desk", "--new", "--json")
		client := NewClient(bus.fixture.local, nil)
		journal, err := readDispatchJournal(filepath.Join(bus.fixture.local.stateDir, "launches", seatBusLaunch+".journal"), seatBusLaunch)
		if err != nil || len(bus.starts) == 0 {
			t.Fatalf("the first start left no journal: %v, starts %v", err, bus.starts)
		}
		journal.BootID = oldFormatBoot
		seedLaunchJournal(t, client, journal)
		bus.reserve("ready")
		bus.view["session_state"] = "working"
		probes, started, inner := 0, len(bus.starts), invokeSeatChild
		invokeSeatChild = func(child launcher.Child, ctx context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
			if mode == "--probe" {
				probes++
			}
			return inner(child, ctx, mode, input)
		}
		t.Cleanup(func() { invokeSeatChild = inner })
		exit, stdout := bus.run("start", "--seat", "desk")
		if probes == 0 || len(bus.stops) != 0 || len(bus.starts) != started || bus.view["reservation"] == nil {
			t.Fatalf("exit %d, terminal probes %d, stops %v, starts %d (was %d), output %s", exit, probes, bus.stops, len(bus.starts), started, stdout)
		}
	})
}

// Risk guarded: the stderr route is for the terminal_required preflight alone.
// Every other reply, refusals included, must stay on stdout where callers read it.
func TestOnlyTerminalRequiredUsesStderr(t *testing.T) {
	bus := newSeatBus(t, "attended")
	attendedProvider(t, bus, "terminal")
	bus.view["session_state"] = "away"
	if exit, stdout := bus.run("start", "--seat", "desk", "--new"); exit != 2 || !strings.Contains(stdout, "state_conflict") || bus.stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, stdout, bus.stderr.String())
	}
	bus = newSeatBus(t, "attended")
	attendedProvider(t, bus, "file")
	if exit, stdout := bus.run("seat", "list", "--seat", "desk"); exit != 2 || !strings.Contains(stdout, "usage_invalid") || bus.stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, stdout, bus.stderr.String())
	}
}

// Risk guarded (quickstart 24): an attended start that cannot own a terminal,
// or that runs on a machine the seat is not assigned to, must refuse before
// anything is reserved or written. The null device is a redirect, not a terminal.
func TestAttendedPreflightNoReservation(t *testing.T) {
	for name, tc := range map[string]struct {
		args            []string
		handles, stream string
		want            []string
	}{
		"json":       {[]string{"start", "--seat", "desk", "--json"}, "terminal", "stdout", []string{`"code":"usage_invalid"`, "agent-bus start --seat desk"}},
		"redirected": {[]string{"start", "--seat", "desk"}, "file", "stderr", []string{"agent-bus: unsupported:", "terminal_required", "agent-bus start --seat desk"}},
		"null":       {[]string{"start", "--seat", "desk"}, "null", "stderr", []string{"agent-bus: unsupported:", "terminal_required"}},
		"machine":    {[]string{"start", "--seat", "desk", "--resume"}, "terminal", "stdout", []string{"insecure_endpoint"}},
	} {
		t.Run(name, func(t *testing.T) {
			bus := newSeatBus(t, "attended")
			if tc.handles != "terminal" {
				// A real redirect needs no stand-in terminal, so under a vector
				// gate the candidate itself is started with redirected handles.
				bus.candidate()
			}
			attendedProvider(t, bus, tc.handles)
			if name == "machine" {
				bus.view["machine"] = "elsewhere"
			}
			exit, stdout := bus.run(tc.args...)
			if name == "machine" && !strings.Contains(bus.stderr.String(), "seat desk runs on elsewhere; start it there.") {
				t.Fatalf("stderr %q", bus.stderr.String())
			}
			text := stdout
			if tc.stream == "stderr" { // Reported before any protocol output: stderr only.
				text = bus.stderr.String()
				if stdout != "" {
					t.Fatalf("stdout %q", stdout)
				}
			}
			for _, want := range tc.want {
				if exit != 2 || !strings.Contains(text, want) {
					t.Fatalf("exit %d, no %q in %s", exit, want, text)
				}
			}
			if effects := localEffects(bus.fixture.local); len(bus.starts)+len(bus.reports)+len(bus.stops) != 0 || len(effects) != 0 {
				t.Fatalf("refusal reserved or wrote: %d posts, %v", len(bus.starts)+len(bus.reports)+len(bus.stops), effects)
			}
		})
	}
}

// Risk guarded: a lost reply to the reserving start must stay recoverable with
// the catalogued retry command, which has no --seat. The retry must use the
// saved seat, and must need the terminal as the first try did.
func TestAttendedRetryAfterLostReservation(t *testing.T) {
	bus, out, retry := lostReservation(t)
	interactive = launcher.Interactive // The retry is now redirected to the null device.
	if exit, stdout := bus.run(append(retry, "--json")...); exit != 2 || !strings.Contains(stdout, `"code":"usage_invalid"`) || len(bus.starts) != 1 {
		t.Fatalf("json retry: exit %d, starts %d, output %s", exit, len(bus.starts), stdout)
	}
	if exit, stdout := bus.run(retry...); exit != 2 || stdout != "" || !strings.Contains(bus.stderr.String(), "terminal_required") || len(bus.starts) != 1 {
		t.Fatalf("redirected retry: exit %d, starts %d, output %s", exit, len(bus.starts), stdout)
	}
	interactive = func(...*os.File) bool { return true }
	exit, stdout := bus.run(retry...)
	args, _ := os.ReadFile(filepath.Join(out, "args"))
	if exit != 0 || stdout != "ok: The operation completed.\n" || len(bus.starts) != 2 || !strings.HasPrefix(string(args), "--session-id\nrecorded-conversation\n") ||
		len(bus.stops) != 1 || bus.stops[0]["seat"] != "desk" || bus.stops[0]["process"] != "absent" {
		t.Fatalf("retry: exit %d, starts %d, stops %v, args %q, output %s", exit, len(bus.starts), bus.stops, args, stdout)
	}
}

// lostReservation reserves an attended seat, drops the reply, and returns the
// catalogued retry command.
func lostReservation(t *testing.T) (*seatBus, string, []string) {
	t.Helper()
	bus := newSeatBus(t, "attended")
	out := attendedProvider(t, bus, "terminal")
	noDetachedChild(t)
	bus.loseStart = true
	exit, stdout := bus.run("start", "--seat", "desk")
	at := strings.Index(stdout, "agent-bus start --attempt ")
	if exit == 0 || at < 0 || len(bus.starts) != 1 || len(bus.reports) != 0 {
		t.Fatalf("exit %d, starts %d, output %s", exit, len(bus.starts), stdout)
	}
	return bus, out, strings.Fields(stdout[at:])[1:4]
}

// Risk guarded (R2-1): a retry that can still dispatch must not run the
// provider on a machine the seat is not assigned to, even when the first try
// passed that check before the reply was lost.
func TestAttendedRetryChecksMachine(t *testing.T) {
	bus, out, retry := lostReservation(t)
	bus.view["machine"] = "elsewhere"
	exit, stdout := bus.run(retry...)
	if _, err := os.Stat(filepath.Join(out, "args")); exit != 2 || err == nil || len(bus.starts) != 1 || len(bus.reports) != 0 ||
		!strings.Contains(stdout, "insecure_endpoint") || !strings.Contains(bus.stderr.String(), "seat desk runs on elsewhere") {
		t.Fatalf("exit %d, starts %d, reports %v, provider ran %v, output %s", exit, len(bus.starts), bus.reports, err == nil, stdout)
	}
}

// Risk guarded (R2-2): a retry that never reached the bus must leave the
// attempt as it was, or a later --json retry would skip the preflight and
// spawn. A settled attempt replays its receipt and can never spawn.
func TestAttendedRetryKeepsAttemptWhenUnsent(t *testing.T) {
	bus, out, retry := lostReservation(t)
	ref := retry[2]
	before, err := bus.fixture.local.readAttempt(ref)
	if err != nil {
		t.Fatal(err)
	}
	online := writeDial
	writeDial = func(context.Context, target) (net.Conn, error) { return nil, errors.New("offline") }
	exit, _ := bus.run(retry...)
	writeDial = online
	after, err := bus.fixture.local.readAttempt(ref)
	if exit == 0 || err != nil || after.State != before.State || len(bus.starts) != 1 {
		t.Fatalf("offline retry: exit %d, attempt state %q (was %q), starts %d, %v", exit, after.State, before.State, len(bus.starts), err)
	}
	spawned := func() bool { _, err := os.Stat(filepath.Join(out, "args")); return err == nil }
	if exit, stdout := bus.run(append(retry, "--json")...); exit != 2 || !strings.Contains(stdout, `"code":"usage_invalid"`) || spawned() || len(bus.starts) != 1 {
		t.Fatalf("json retry: exit %d, starts %d, spawned %v, output %s", exit, len(bus.starts), spawned(), stdout)
	}
	if err := NewClient(bus.fixture.local, nil).record(&after, "settled"); err != nil {
		t.Fatal(err)
	}
	// A receipt-only replay never changes the settled record, whether the bus
	// answers busy with this attempt's reservation or another starter's, or the
	// reply is lost. Otherwise a later interactive retry would find a live
	// attempt and dispatch, or reserve again once the seat is vacant.
	for _, reply := range []string{"owned", "lost", "other"} {
		bus.dropStart, bus.busyOther = reply == "lost", reply == "other"
		bus.run(append(retry, "--json")...)
		if replayed, err := bus.fixture.local.readAttempt(ref); err != nil || replayed.State != "settled" || spawned() {
			t.Fatalf("replay (%s reply) left attempt state %q, spawned %v, %v", reply, replayed.State, spawned(), err)
		}
	}
	bus.run(retry...)
	if spawned() || len(bus.reports) != 0 {
		t.Fatalf("a settled attempt dispatched: spawned %v, reports %v", spawned(), bus.reports)
	}
	// The other starter is gone and the seat is vacant: the retry must not reserve it.
	bus.busyOther, bus.loseStart = false, false
	bus.view["state"], bus.view["reservation"] = "vacant", nil
	bus.run(retry...)
	if spawned() || len(bus.reports) != 0 {
		t.Fatalf("a settled attempt dispatched: spawned %v, reports %v", spawned(), bus.reports)
	}
}

// Risk guarded (round 5, F2): an attended attempt that really dispatched keeps
// its dispatch marker when it settles. A later retry of it must still be a
// receipt-only replay. Otherwise a lost reply rewrites the settled record, and
// a caller whose receipt is gone (another operator, or an expired receipt)
// reserves the vacant seat again and then starts no provider for it.
func TestSettledAttendedAttemptOnlyReplays(t *testing.T) {
	bus := newSeatBus(t, "attended")
	out := attendedProvider(t, bus, "terminal")
	noDetachedChild(t)
	if exit, stdout := bus.run("start", "--seat", "desk"); exit != 0 {
		t.Fatalf("start: exit %d, output %s", exit, stdout)
	}
	// The start left its own attempt beside the witnessed stop's.
	var ref string
	var settled attemptRecord
	entries, _ := os.ReadDir(filepath.Join(bus.fixture.local.stateDir, "attempts"))
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), ".json")
		if a, err := bus.fixture.local.readAttempt(name); err == nil && a.Operation == "seat.start" {
			ref, settled = name, a
		}
	}
	if settled.State != "settled" || settled.Dispatch == nil || settled.Dispatch.State != "dispatched" || bus.view["state"] != "vacant" {
		t.Fatalf("the first start did not dispatch and settle: %+v", settled)
	}
	if err := os.Remove(filepath.Join(out, "args")); err != nil {
		t.Fatal(err)
	}
	for _, reply := range []string{"lost", "missing receipt"} {
		bus.dropStart = reply == "lost"
		bus.run("start", "--attempt", ref)
		after, err := bus.fixture.local.readAttempt(ref)
		_, spawned := os.Stat(filepath.Join(out, "args"))
		if err != nil || after.State != "settled" || spawned == nil || bus.view["state"] != "vacant" || len(bus.reports) != 1 || len(bus.stops) != 1 {
			t.Fatalf("%s reply: attempt state %q, spawned %v, seat %v, reports %d, stops %d, %v",
				reply, after.State, spawned == nil, bus.view["state"], len(bus.reports), len(bus.stops), err)
		}
	}
	if bus.checks != 1 { // The lost reply was dropped first; the other reached the check-only answer.
		t.Fatalf("check-only starts = %d", bus.checks)
	}
	// Round 6: a proof that cannot be read says nothing about the target, and
	// must not reopen the settled record when the reply is lost as well.
	client := NewClient(bus.fixture.local, nil)
	proofFile, err := bus.fixture.local.stateFile("start-proofs", ref, ".proof", false)
	proof, readErr := os.ReadFile(proofFile)
	if err != nil || readErr != nil || platform.WriteAtomic(proofFile, []byte("unreadable"), 0600) != nil {
		t.Fatal(err, readErr)
	}
	bus.dropStart = true
	bus.run("start", "--attempt", ref)
	if after, err := bus.fixture.local.readAttempt(ref); err != nil || after.State != "settled" || bus.view["state"] != "vacant" {
		t.Fatalf("lost reply with an unreadable proof: attempt state %q, seat %v, %v", after.State, bus.view["state"], err)
	}
	if err := platform.WriteAtomic(proofFile, proof, 0600); err != nil {
		t.Fatal(err)
	}
	// Round 6: an attempt that dispatched but never settled (its witnessed stop
	// failed, or its launcher died) has launched once. A retry must not reserve
	// the seat again: nothing would be launched into that reservation.
	bus.dropStart = false
	if err := client.record(&settled, "sent"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		bus.run("start", "--attempt", ref)
		after, err := bus.fixture.local.readAttempt(ref)
		_, spawned := os.Stat(filepath.Join(out, "args"))
		if err != nil || after.State != "sent" || spawned == nil || bus.view["state"] != "vacant" || bus.view["reservation"] != nil {
			t.Fatalf("dispatched, never settled: attempt state %q, spawned %v, seat %v, starts %d, %v", after.State, spawned == nil, bus.view["state"], len(bus.starts), err)
		}
	}
}

// Risk guarded (R2-3): the completed journal is the only durable name for the
// provider, so it must use the write that fails when durability is unconfirmed.
func TestAttendedJournalWriteIsStrict(t *testing.T) {
	if reflect.ValueOf(writeAttendedJournal).Pointer() != reflect.ValueOf(platform.WriteAtomicStrict).Pointer() {
		t.Fatal("the attended journal is not written with platform.WriteAtomicStrict")
	}
}

// Risk guarded (R2-4): --new on a joined conversation is the frozen
// state_conflict whatever the launch evidence says. It must not report
// already_running for a live provider or stop an absent one first.
func TestAttendedNewOnJoinedSeatRefuses(t *testing.T) {
	for name, change := range map[string]func(*launchJournal){
		"live":   func(*launchJournal) {},
		"absent": func(journal *launchJournal) { journal.ProcessStart += "0" },
	} {
		t.Run(name, func(t *testing.T) {
			bus := newSeatBus(t, "attended")
			attendedProvider(t, bus, "terminal")
			journal := survivingProvider(t, bus)
			change(&journal)
			seedLaunchJournal(t, NewClient(bus.fixture.local, nil), journal)
			bus.view["session_state"] = "idle"
			exit, stdout := bus.run("start", "--seat", "desk", "--new")
			if exit != 2 || !strings.Contains(stdout, "state_conflict") || !strings.Contains(stdout, "agent-bus start --seat desk") ||
				len(bus.starts)+len(bus.stops) != 0 || bus.view["state"] != "ready" {
				t.Fatalf("exit %d, starts %d, stops %v, output %s", exit, len(bus.starts), bus.stops, stdout)
			}
		})
	}
}

// Risk guarded: nothing may be reported as completed or alive unless a durable
// journal names the provider, and a failure after the reservation must keep
// its own refusal instead of reading as a missing provider.
func TestAttendedStartWithoutDurableEvidence(t *testing.T) {
	abandoned := func(t *testing.T, bus *seatBus, exit int, stdout string) {
		t.Helper()
		journal, err := bus.journal()
		if exit == 0 || len(bus.reports) != 1 || bus.reports[0]["dispatch"] != "abandoned" || bus.reports[0]["process"] != "absent" ||
			err != nil || journal.End == nil || journal.End.Outcome != "abandoned" || journal.PID != 0 || strings.Contains(stdout, "prerequisite_missing") {
			t.Fatalf("exit %d, reports %v, journal %+v (%v), output %s", exit, bus.reports, journal, err, stdout)
		}
	}
	t.Run("journal", func(t *testing.T) {
		bus := newSeatBus(t, "attended")
		out := attendedProvider(t, bus, "terminal")
		if err := os.WriteFile(filepath.Join(out, "provider"), []byte("#!/bin/sh\nexec sleep 60\n"), 0700); err != nil {
			t.Fatal(err)
		}
		previous := writeAttendedJournal
		t.Cleanup(func() { writeAttendedJournal = previous })
		writeAttendedJournal = func(string, []byte, os.FileMode) error { // The completed write fails; the abandoned one works.
			writeAttendedJournal = previous
			return contract.Refuse(contract.CodeUnsafeLocation)
		}
		started := time.Now()
		exit, stdout := bus.run("start", "--seat", "desk")
		abandoned(t, bus, exit, stdout)
		if !strings.Contains(stdout, "unsafe_location") || time.Since(started) > 30*time.Second {
			t.Fatalf("the unrecorded provider was left running, or its refusal was lost: %s", stdout)
		}
	})
	t.Run("material", func(t *testing.T) {
		bus := newSeatBus(t, "attended")
		out := attendedProvider(t, bus, "terminal")
		// A file where the seat profile's launch material directory belongs.
		profile := bus.seatProfile().configDir
		if err := os.MkdirAll(profile, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(profile, "launches"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		exit, stdout := bus.run("start", "--seat", "desk")
		abandoned(t, bus, exit, stdout)
		if _, err := os.Stat(filepath.Join(out, "args")); err == nil {
			t.Fatal("the provider ran without its launch material")
		}
	})
}

// Risk guarded (C-4): a stop or resume read from an old question must not
// touch a newer launch, and the current pins must still work.
func TestSeatLaunchPins(t *testing.T) {
	const older = "l-00000000000000000000000009"
	t.Run("stale-launch", func(t *testing.T) {
		bus := newSeatBus(t, "attended")
		bus.reserve("ready")
		exit, stdout := bus.run("session", "stop", "--seat", "desk", "--launch", older, "--epoch", "2", "--json")
		if exit != 2 || len(bus.stops) != 0 || !strings.Contains(stdout, `"code":"state_conflict"`) || !strings.Contains(stdout, "agent-bus seat status --seat desk") {
			t.Fatalf("exit %d, stops %d, output %s", exit, len(bus.stops), stdout)
		}
	})
	// A stop pinned to a launch that is already gone is stale, not merely absent.
	t.Run("vacant", func(t *testing.T) {
		bus := newSeatBus(t, "attended")
		exit, stdout := bus.run("session", "stop", "--seat", "desk", "--launch", older, "--epoch", "2", "--json")
		if exit != 2 || len(bus.stops) != 0 || !strings.Contains(stdout, `"code":"state_conflict"`) || !strings.Contains(stdout, "agent-bus seat status --seat desk") {
			t.Fatalf("exit %d, stops %d, output %s", exit, len(bus.stops), stdout)
		}
	})
	t.Run("stale-epoch", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.reserve("uncertain")
		exit, stdout := bus.run("start", "--seat", "desk", "--resume", "--launch", seatBusLaunch, "--epoch", "1", "--json")
		if exit != 2 || len(bus.starts) != 0 || len(localEffects(bus.fixture.local)) != 0 || !strings.Contains(stdout, `"code":"state_conflict"`) {
			t.Fatalf("exit %d, starts %d, output %s", exit, len(bus.starts), stdout)
		}
	})
	// The pins must reach the server on every backend, the hosted one included.
	t.Run("hosted-body", func(t *testing.T) {
		bus := newSeatBus(t, "hosted")
		bus.reserve("uncertain")
		bus.run("start", "--seat", "desk", "--resume", "--launch", seatBusLaunch, "--epoch", "2", "--json")
		if len(bus.starts) == 0 || bus.starts[0]["launch_id"] != seatBusLaunch || bus.starts[0]["hold_epoch"] != float64(2) {
			t.Fatalf("starts = %v", bus.starts)
		}
	})
	// Risk guarded (round 5, F7): a pinned resume whose launch has completed and
	// whose provider is gone releases that launch itself. Its pins then name the
	// launch it just released, so the restart must go on, but only onto the seat
	// it left vacant: a launch that took the seat in between is not ours.
	for name, replaced := range map[string]bool{"released-resume": false, "released-then-replaced": true} {
		t.Run(name, func(t *testing.T) {
			bus := newSeatBus(t, "attended")
			out := attendedProvider(t, bus, "terminal")
			noDetachedChild(t)
			bus.seedSeatSession(t) // The resume finds its session in the seat profile.
			bus.reserve("uncertain")
			bus.view["session_state"] = "away"
			bus.view["reservation"].(map[string]any)["launch_id"] = older
			seedLaunchJournal(t, NewClient(bus.fixture.local, nil), launchJournal{Version: 1, ID: older, Attempt: evidenceAttempt, Epoch: 2,
				Target: &launchTarget{Backend: "attended"}, End: &dispatchEnd{"completed", contract.FormatTime(time.Now().UTC())},
				PID: 1, ProcessStart: "never", BootID: launcher.BootID()})
			const replacement = "l-00000000000000000000000002"
			if replaced {
				bus.onStop = func() {
					bus.onStop = nil
					bus.reserve("ready")
					bus.view["reservation"].(map[string]any)["launch_id"] = replacement
				}
			}
			exit, stdout := bus.run("start", "--seat", "desk", "--resume", "--launch", older, "--epoch", "2")
			_, ran := os.Stat(filepath.Join(out, "args"))
			if len(bus.stops) == 0 || bus.stops[0]["launch_id"] != older || bus.stops[0]["process"] != "absent" {
				t.Fatalf("the completed launch was not released: stops %v, output %s", bus.stops, stdout)
			}
			if replaced {
				launch, _ := bus.view["reservation"].(map[string]any)
				if exit != 2 || len(bus.starts) != 0 || len(bus.stops) != 1 || ran == nil || launch["launch_id"] != replacement ||
					!strings.Contains(stdout, "state_conflict") || !strings.Contains(stdout, "agent-bus seat status --seat desk") {
					t.Fatalf("exit %d, starts %v, stops %v, provider ran %v, seat %v, output %s", exit, bus.starts, bus.stops, ran == nil, bus.view, stdout)
				}
				return
			}
			// The release is carried into the restart; the stale pin is not sent on.
			if exit != 0 || len(bus.starts) != 1 || bus.starts[0]["mode"] != "resume" || bus.starts[0]["launch_id"] != nil || bus.starts[0]["hold_epoch"] != float64(2) || ran != nil ||
				len(bus.stops) != 2 || bus.stops[1]["launch_id"] != seatBusLaunch {
				t.Fatalf("exit %d, starts %v, stops %v, provider ran %v, output %s", exit, bus.starts, bus.stops, ran == nil, stdout)
			}
		})
	}
	// Risk guarded (round 6): the restart after this command's own release must
	// still be fenced once the seat has been reread. A concurrent release of a
	// hold moves the epoch and leaves the seat vacant, and an unfenced
	// reservation would then be accepted and never launched.
	t.Run("released-then-epoch-moved", func(t *testing.T) {
		bus := newSeatBus(t, "attended")
		out := attendedProvider(t, bus, "terminal")
		noDetachedChild(t)
		bus.seedSeatSession(t)
		bus.reserve("uncertain")
		bus.view["session_state"] = "away"
		bus.view["reservation"].(map[string]any)["launch_id"] = older
		seedLaunchJournal(t, NewClient(bus.fixture.local, nil), launchJournal{Version: 1, ID: older, Attempt: evidenceAttempt, Epoch: 2,
			Target: &launchTarget{Backend: "attended"}, End: &dispatchEnd{"completed", contract.FormatTime(time.Now().UTC())},
			PID: 1, ProcessStart: "never", BootID: launcher.BootID()})
		bus.refuseStart = func(map[string]any) []byte { // Between the reread and the reservation.
			bus.view["hold_epoch"] = 3
			return nil
		}
		exit, stdout := bus.run("start", "--seat", "desk", "--resume", "--launch", older, "--epoch", "2")
		_, ran := os.Stat(filepath.Join(out, "args"))
		if exit != 2 || len(bus.stops) != 1 || len(bus.starts) == 0 || bus.view["reservation"] != nil || bus.view["state"] != "vacant" || ran == nil ||
			!strings.Contains(stdout, "state_conflict") {
			t.Fatalf("exit %d, starts %v, stops %v, provider ran %v, seat %v, output %s", exit, bus.starts, bus.stops, ran == nil, bus.view, stdout)
		}
	})
	t.Run("current", func(t *testing.T) {
		bus := newSeatBus(t, "attended")
		bus.reserve("ready")
		seedLaunchJournal(t, NewClient(bus.fixture.local, nil), launchJournal{Version: 1, ID: seatBusLaunch, Attempt: evidenceAttempt, Epoch: 2,
			Target: &launchTarget{Backend: "attended"}, End: &dispatchEnd{"completed", contract.FormatTime(time.Now().UTC())},
			PID: 1, ProcessStart: "never", BootID: launcher.BootID()})
		exit, stdout := bus.run("session", "stop", "--seat", "desk", "--launch", seatBusLaunch, "--epoch", "2", "--json")
		if exit != 0 || len(bus.stops) != 1 || bus.stops[0]["launch_id"] != seatBusLaunch || bus.stops[0]["process"] != "absent" || bus.view["state"] != "vacant" {
			t.Fatalf("exit %d, stops %v, output %s", exit, bus.stops, stdout)
		}
	})
}

// providerEnvironment reads the environment the fake provider recorded.
func providerEnvironment(t *testing.T, out string) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(out, "env"))
	if err != nil {
		t.Fatalf("the provider recorded no environment: %v", err)
	}
	env := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if name, value, ok := strings.Cut(line, "="); ok {
			env[name] = append(env[name], value)
		}
	}
	return env
}

// Risk guarded (#328, SP-328): an attended start must hand the provider a
// base-only profile, never the operator's. The provider's environment, its
// arguments and its MCP config must name that profile and nothing of the
// operator's bearer store or launch material. Every other tool in the seat
// must still resolve its config as it does in the operator's own shell.
func TestAttendedSeatProfile(t *testing.T) {
	for _, xdg := range []string{"set", "unset"} {
		t.Run("xdg-"+xdg, func(t *testing.T) {
			bus := newSeatBus(t, "attended")
			if xdg == "unset" {
				// The operator's profile is found through HOME alone.
				home := os.Getenv("HOME")
				for variable, to := range map[string]string{"XDG_CONFIG_HOME": filepath.Join(home, ".config"), "XDG_STATE_HOME": filepath.Join(home, ".local", "state")} {
					if err := os.MkdirAll(filepath.Dir(to), 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.Rename(os.Getenv(variable), to); err != nil && !errors.Is(err, os.ErrNotExist) {
						t.Fatal(err)
					}
					os.Unsetenv(variable) // The fixture's Setenv restores it.
				}
				local, err := DefaultLocal()
				if err != nil {
					t.Fatal(err)
				}
				bus.fixture.local = local
			}
			out := attendedProvider(t, bus, "terminal")
			noDetachedChild(t)
			operator := bus.fixture.local
			// Inherited variables that carry the operator bearer or name its store.
			t.Setenv("DUMMY_OPERATOR_TOKEN", "Bearer example-operator")
			t.Setenv("DUMMY_OPERATOR_STORE", "file:"+operator.bearerFile())
			// Stale material for this launch id, left in the operator's profile.
			stale := launchMaterial(operator, seatBusLaunch)
			if err := os.MkdirAll(stale, 0700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"proof", "mcp.json"} {
				if err := os.WriteFile(filepath.Join(stale, name), []byte("stale-operator-material"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if exit, stdout := bus.run("start", "--seat", "desk"); exit != 0 {
				t.Fatalf("start: exit %d, output %s, stderr %s", exit, stdout, bus.stderr.String())
			}
			profile := bus.seatProfile()
			env := providerEnvironment(t, out)
			if got := env["AGENT_BUS_CLIENT_DIR"]; len(got) != 1 || got[0] != profile.configDir {
				t.Errorf("AGENT_BUS_CLIENT_DIR = %q, want only %q", got, profile.configDir)
			}
			for _, variable := range []string{"XDG_CONFIG_HOME", "XDG_STATE_HOME", "HOME"} {
				own, set := os.LookupEnv(variable)
				if got := env[variable]; set != (len(got) == 1) || set && got[0] != own || xdg == "unset" && variable != "HOME" && set {
					t.Errorf("%s = %q in the seat, launcher has %q (set %v)", variable, got, own, set)
				}
			}
			seated, err := profile.loadBearers()
			store, _ := operator.loadBearers()
			raw, _ := os.ReadFile(profile.bearerFile())
			if err != nil || seated.Base == nil || *seated.Base != *store.Base || seated.Operator != nil || seated.tuple() != store.tuple() ||
				store.Operator == nil || strings.Contains(string(raw), store.Operator.Bearer) {
				t.Errorf("seat profile bearers = %s, %v", raw, err)
			}
			config := filepath.Join(profile.configDir, "launches", seatBusLaunch, "mcp.json")
			args, _ := os.ReadFile(filepath.Join(out, "args"))
			if !strings.Contains(string(args), "\n--mcp-config\n"+config+"\n") {
				t.Errorf("provider args = %q, want the MCP config %s", args, config)
			}
			mcp, _ := os.ReadFile(config)
			var document struct {
				Servers map[string]struct{ Env map[string]string } `json:"mcpServers"`
			}
			if err := json.Unmarshal(mcp, &document); err != nil || !reflect.DeepEqual(document.Servers["agent-bus"].Env, map[string]string{"AGENT_BUS_CLIENT_DIR": profile.configDir}) {
				t.Errorf("mcp config env = %v (%v) in %s", document.Servers["agent-bus"].Env, err, mcp)
			}
			handed, _ := os.ReadFile(filepath.Join(out, "env"))
			for _, named := range []string{operator.bearerFile(), filepath.Join(operator.configDir, "launches"), "stale-operator-material",
				store.Operator.Bearer, "DUMMY_OPERATOR_TOKEN", "DUMMY_OPERATOR_STORE"} {
				if strings.Contains(string(handed), named) || strings.Contains(string(args), named) || strings.Contains(string(mcp), named) {
					t.Errorf("the provider was handed %s", named)
				}
			}
			// A client run with the seat's environment resolves the profile, so
			// the attach reads the proof this launch was reserved with.
			t.Setenv("AGENT_BUS_CLIENT_DIR", strings.Join(env["AGENT_BUS_CLIENT_DIR"], ""))
			resolved, err := DefaultLocal()
			if err != nil || resolved.configDir != profile.configDir || resolved.stateDir != profile.configDir {
				t.Fatalf("the seat's client resolves %+v, %v", resolved, err)
			}
			if proof, err := resolved.launchProof(seatBusLaunch); err != nil || sha256Hex(proof) != bus.starts[0]["launch_proof_sha256"] {
				t.Errorf("the seat's attach proof does not match the reservation: %v", err)
			}
		})
	}
}

// Risk guarded (#328): a relative profile variable must refuse as an unsafe
// config location. It must not fall back to the operator's profile.
func TestRelativeClientDirRefused(t *testing.T) {
	localFixture(t)
	for _, value := range []string{filepath.Join("relative", "profile"), ""} {
		t.Setenv("AGENT_BUS_CLIENT_DIR", value)
		local, err := DefaultLocal()
		refusal, _ := errors.AsType[*contract.Refusal](err)
		if refusal == nil || refusal.Code != contract.CodeUnsafeLocation || !reflect.DeepEqual(refusal.Data, map[string]string{"role": "config"}) {
			t.Errorf("%q: local %+v, refusal %+v, %v", value, local, refusal, err)
		}
	}
}

// Risk guarded (#328): a resume must give the provider the same seat profile,
// with the session the seat's earlier provider left in it. A session with no
// recorded seat still resumes; only another seat's session is refused.
func TestAttendedResumeUsesProfile(t *testing.T) {
	for _, seat := range []string{"desk", ""} {
		t.Run("seat-"+seat, func(t *testing.T) { attendedResume(t, seat) })
	}
}

func attendedResume(t *testing.T, seat string) {
	bus := newSeatBus(t, "attended")
	out := attendedProvider(t, bus, "terminal")
	noDetachedChild(t)
	bus.view["session_state"] = "away"
	bus.seedSeatSession(t)
	profile := bus.seatProfile()
	if err := profile.updateBearers(func(st *bearerStore) error { st.Sessions[0].Seat = seat; return nil }); err != nil {
		t.Fatal(err)
	}
	exit, stdout := bus.run("start", "--seat", "desk", "--resume")
	if exit != 0 || len(bus.starts) != 1 || bus.starts[0]["mode"] != "resume" {
		t.Fatalf("exit %d, starts %v, output %s, stderr %s", exit, bus.starts, stdout, bus.stderr.String())
	}
	args, _ := os.ReadFile(filepath.Join(out, "args"))
	config := filepath.Join(profile.configDir, "launches", seatBusLaunch, "mcp.json")
	if got := providerEnvironment(t, out)["AGENT_BUS_CLIENT_DIR"]; len(got) != 1 || got[0] != profile.configDir ||
		!strings.HasPrefix(string(args), "--resume\nrecorded-conversation\n--strict-mcp-config\n--mcp-config\n"+config+"\n") {
		t.Fatalf("AGENT_BUS_CLIENT_DIR = %q, args = %q", got, args)
	}
	seated, err := profile.loadBearers()
	if err != nil || seated.Operator != nil || len(seated.Sessions) != 1 || seated.Sessions[0].ConversationRef != "recorded-conversation" {
		t.Fatalf("seat profile after the resume = %+v, %v", seated, err)
	}
}

// Risk guarded (#328, B1 and B2): a seat profile that holds an operator
// bearer, a resume whose session the profile does not hold, and an operator
// store with no base bearer must each refuse before anything is reserved,
// written or started.
func TestAttendedProfilePreflight(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"operator-bearer": {[]string{"start", "--seat", "desk"}, "insecure_endpoint"},
		"resume-session":  {[]string{"start", "--seat", "desk", "--resume"}, "state_conflict"},
		"no-base":         {[]string{"start", "--seat", "desk"}, "credential_missing"},
		"resume-seat":     {[]string{"start", "--seat", "desk", "--resume"}, "state_conflict"},
	} {
		t.Run(name, func(t *testing.T) {
			bus := newSeatBus(t, "attended")
			out := attendedProvider(t, bus, "terminal")
			noDetachedChild(t)
			bus.view["session_state"] = "away"
			profile := bus.seatProfile()
			switch name {
			case "operator-bearer":
				bus.seedSeatSession(t)
				if err := profile.updateBearers(func(st *bearerStore) error {
					st.Operator = &operatorEntry{Bearer: strings.Repeat("O", 43)}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			case "resume-session":
				// A session of another conversation is not this seat's session.
				bus.seedSeatSession(t)
				if err := profile.updateBearers(func(st *bearerStore) error {
					st.Sessions[0].ConversationRef = "another-conversation"
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			case "resume-seat":
				// The right conversation, recorded for another seat.
				bus.seedSeatSession(t)
				if err := profile.updateBearers(func(st *bearerStore) error {
					st.Sessions[0].Seat = "another-desk"
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			case "no-base":
				if err := bus.fixture.local.updateBearers(func(st *bearerStore) error { st.Base = nil; return nil }); err != nil {
					t.Fatal(err)
				}
			}
			exit, stdout := bus.run(tc.args...)
			if exit != 2 || !strings.Contains(stdout, tc.want) {
				t.Errorf("exit %d, no %q in %s", exit, tc.want, stdout)
			}
			if effects := localEffects(bus.fixture.local); len(bus.starts)+len(bus.reports)+len(bus.stops) != 0 || len(effects) != 0 {
				t.Errorf("refusal reserved or wrote: %d posts, %v", len(bus.starts)+len(bus.reports)+len(bus.stops), effects)
			}
			if _, err := os.Stat(filepath.Join(out, "args")); err == nil {
				t.Error("the provider was started")
			}
		})
	}
}

// Risk guarded (#328): a launcher that itself runs with AGENT_BUS_CLIENT_DIR
// set must not pass its own value on. The provider sees exactly one entry,
// and it names the seat profile.
func TestAttendedSeatReplacesInheritedClientDir(t *testing.T) {
	bus := newSeatBus(t, "attended")
	out := attendedProvider(t, bus, "terminal")
	noDetachedChild(t)
	// The launcher's own profile is one directory for config and state.
	own := bus.fixture.local.configDir
	t.Setenv("AGENT_BUS_CLIENT_DIR", own)
	bus.fixture.local = NewLocal(own, own)
	if exit, stdout := bus.run("start", "--seat", "desk"); exit != 0 {
		t.Fatalf("start: exit %d, output %s, stderr %s", exit, stdout, bus.stderr.String())
	}
	profile := bus.seatProfile().configDir
	raw, _ := os.ReadFile(filepath.Join(out, "env"))
	if got := providerEnvironment(t, out)["AGENT_BUS_CLIENT_DIR"]; len(got) != 1 || got[0] != profile || profile == own ||
		strings.Contains(string(raw), "AGENT_BUS_CLIENT_DIR="+own+"\n") {
		t.Fatalf("AGENT_BUS_CLIENT_DIR = %q, want only %q", got, profile)
	}
}

// Risk guarded (#328 review): a fresh start must not leave another seat's
// session in the profile it hands the provider.
func TestAttendedFreshStartDropsForeignSeatSession(t *testing.T) {
	bus := newSeatBus(t, "attended")
	attendedProvider(t, bus, "terminal")
	noDetachedChild(t)
	bus.seedSeatSession(t)
	profile := bus.seatProfile()
	if err := profile.updateBearers(func(st *bearerStore) error {
		foreign := st.Sessions[0]
		foreign.ConversationRef, foreign.Seat = "another-conversation", "another-desk"
		st.Sessions = append(st.Sessions, foreign)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if exit, stdout := bus.run("start", "--seat", "desk"); exit != 0 {
		t.Fatalf("start: exit %d, output %s", exit, stdout)
	}
	seated, err := profile.loadBearers()
	if err != nil || len(seated.Sessions) != 1 || seated.Sessions[0].Seat != "desk" {
		t.Fatalf("seat profile sessions after a fresh start = %+v, %v", seated.Sessions, err)
	}
}

// Risk guarded (#328 review): a relative operator config directory must not
// give the provider a relative profile, which the seat's client refuses and
// which the provider would read from its workspace instead.
func TestAttendedProfileIsAbsolute(t *testing.T) {
	bus := newSeatBus(t, "attended")
	out := attendedProvider(t, bus, "terminal")
	noDetachedChild(t)
	root := filepath.Dir(os.Getenv("XDG_CONFIG_HOME"))
	t.Chdir(root)
	t.Setenv("XDG_CONFIG_HOME", "xdg-config")
	local, err := DefaultLocal()
	if err != nil || filepath.IsAbs(local.configDir) {
		t.Fatalf("fixture: %+v, %v", local, err)
	}
	if exit, stdout := bus.run("start", "--seat", "desk"); exit != 0 {
		t.Fatalf("start: exit %d, output %s, stderr %s", exit, stdout, bus.stderr.String())
	}
	args, _ := os.ReadFile(filepath.Join(out, "args"))
	fields := strings.Split(string(args), "\n")
	got := providerEnvironment(t, out)["AGENT_BUS_CLIENT_DIR"]
	if len(got) != 1 || !filepath.IsAbs(got[0]) || !strings.HasSuffix(got[0], strings.TrimPrefix(bus.seatProfile().configDir, root)) ||
		len(fields) < 5 || fields[4] != filepath.Join(got[0], "launches", seatBusLaunch, "mcp.json") {
		t.Fatalf("AGENT_BUS_CLIENT_DIR = %q, args = %q", got, args)
	}
}

// Risk guarded (#328 review): a variable that names the operator's bearer
// store in another spelling must still be kept from the attended provider.
func TestNamesPathSpellings(t *testing.T) {
	for _, tc := range []struct {
		name, value, path string
		windows, want     bool
	}{
		{"whole", "/srv/x/profile/store.json", "/srv/x/profile/store.json", false, true},
		{"inside", "file:/srv/x/profile/store.json;ro", "/srv/x/profile/store.json", false, true},
		{"unix case differs", "/srv/x/profile/STORE.json", "/srv/x/profile/store.json", false, false},
		{"forward slashes", "C:/Users/x/profile/store.json", `C:\Users\x\profile\store.json`, true, true},
		{"letter case", `--store=c:\users\X\Profile\Store.JSON`, `C:\Users\x\profile\store.json`, true, true},
		{"another file", `C:\Users\x\profile\client.json`, `C:\Users\x\profile\store.json`, true, false},
	} {
		if got := namesPath(tc.value, tc.path, tc.windows); got != tc.want {
			t.Errorf("%s: namesPath(%q, %q) = %v, want %v", tc.name, tc.value, tc.path, got, tc.want)
		}
	}
}

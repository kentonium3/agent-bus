package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// attachBus is a list bus with one occupied detached seat on this machine.
// The launch account's switch program is a script that stands in for the
// launch child, so no test ever runs tmux or the test binary itself. The
// invoking terminal is three files.
type attachBus struct {
	*listBus
	seat                          map[string]any
	dir, lock                     string
	terminalIn, terminalOut, errs string
}

const attachTyped = "typed in the operator's terminal\n"

func newAttachBus(t *testing.T, script string) *attachBus {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the launch child runs on Linux and macOS")
	}
	seat := listSeat("desk", "ready", "enrolled", "terminal", "idle", listCommand("agent-bus seat attach --seat desk"), 0)
	seat["machine"] = "example" // this CLI's machine
	seat["reservation"] = map[string]any{"launch_id": seatBusLaunch, "conversation_ref": "conversation-desk", "mode": "new", "dispatch": "completed", "process": "alive",
		"reserved_at": "2026-01-01T00:00:00.000Z", "join_deadline": "2026-01-01T00:00:30.000Z"}
	bus := &attachBus{listBus: newListBus(t, seat), seat: seat, dir: t.TempDir()}
	bus.terminalIn, bus.terminalOut, bus.errs = filepath.Join(bus.dir, "in"), filepath.Join(bus.dir, "out"), filepath.Join(bus.dir, "err")
	if err := os.WriteFile(bus.terminalIn, []byte(attachTyped), 0600); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(bus.dir, "switch")
	if err := os.WriteFile(program, []byte("#!/bin/sh\ncd "+bus.dir+"\nprintf '%s\\n' \"$@\" > argv\n"+script), 0700); err != nil {
		t.Fatal(err)
	}
	cfg, err := bus.local.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.ReadFile(cfg.TrustRootFile)
	if err != nil {
		t.Fatal(err)
	}
	account := "example-account"
	cfg.LaunchAccount, cfg.AccountSwitchProgram = &account, program
	if err := bus.local.WriteConfig(cfg, root); err != nil {
		t.Fatal(err)
	}
	bus.journal(map[string]string{"account": account, "switch_program": program, "endpoint": "example-endpoint"})
	if bus.lock, err = bus.local.stateFile("launches", seatBusLaunch, ".lock", true); err != nil {
		t.Fatal(err)
	}
	previous := attendedHandles
	attendedHandles = func() (*os.File, *os.File, *os.File) {
		in, err := os.Open(bus.terminalIn)
		if err != nil {
			t.Fatal(err)
		}
		out, _ := os.OpenFile(bus.terminalOut, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		errs, _ := os.OpenFile(bus.errs, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		t.Cleanup(func() { in.Close(); out.Close(); errs.Close() })
		return in, out, errs
	}
	t.Cleanup(func() { attendedHandles = previous })
	return bus
}

// journal writes the launch journal with the given target, or with none.
func (bus *attachBus) journal(target any) {
	bus.t.Helper()
	path, err := bus.local.stateFile("launches", seatBusLaunch, ".journal", true)
	if err != nil {
		bus.t.Fatal(err)
	}
	journal := map[string]any{"schema_version": 1, "launch_id": seatBusLaunch, "attempt": "exampleattempt", "hold_epoch": 2, "boot_id": "example-boot",
		"dispatch_end": map[string]string{"outcome": "completed", "observed_at": contract.FormatTime(time.Now().UTC())}}
	if target != nil {
		journal["target"] = target
	}
	if err := platform.WriteAtomic(path, jsonValue(journal), 0600); err != nil {
		bus.t.Fatal(err)
	}
}

func (bus *attachBus) read(name string) string {
	raw, _ := os.ReadFile(filepath.Join(bus.dir, name))
	return string(raw)
}

// Risk guarded (FR-008, NFR-004, C-005, D126; S3): seat attach must open the
// seat's existing terminal target and nothing else. A wrong argv attaches to
// another target. Input written by the CLI would be typed into the agent's
// session. A journal lock held through the attach would block start and stop
// for as long as the operator stays in the terminal. A write to the bus or
// the journal would change the launch the operator only meant to look at.
func TestSeatAttach(t *testing.T) {
	t.Run("attaches with the terminal's own streams", func(t *testing.T) {
		// The child copies its input, says it started, and waits to be let go.
		bus := newAttachBus(t, "cat > stdin\nprintf 'child output' \nprintf 'child error' >&2\n: > started\n"+
			"i=0\nwhile [ ! -e go ] && [ $i -lt 200 ]; do sleep 0.05; i=$((i+1)); done\n")
		journal, err := bus.listBus.local.stateFile("launches", seatBusLaunch, ".journal", true)
		if err != nil {
			t.Fatal(err)
		}
		before, _ := os.ReadFile(journal)
		type result struct {
			exit   int
			stdout string
		}
		done := make(chan result, 1)
		go func() {
			exit, stdout := bus.run("seat", "attach", "--seat", "desk")
			done <- result{exit, stdout}
		}()
		started := false
		for range 200 { // Ten seconds at most.
			if _, err := os.Stat(filepath.Join(bus.dir, "started")); err == nil {
				started = true
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		// While the child runs, a start or stop can take the launch's lock.
		release, lockErr := platform.LockWithin(bus.lock, false, 0)
		if lockErr == nil {
			_ = release()
		}
		if err := os.WriteFile(filepath.Join(bus.dir, "go"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		var got result
		select {
		case got = <-done:
		case <-time.After(20 * time.Second):
			t.Fatal("seat attach did not return")
		}
		if !started || lockErr != nil {
			t.Fatalf("started = %v; the journal lock while the child ran: %v", started, lockErr)
		}
		given := strings.Split(strings.TrimSuffix(bus.read("argv"), "\n"), "\n")
		at := slices.Index(given, "launch-child")
		if at < 3 || !slices.Equal(given[:at-1], []string{"-u", "example-account", "--"}) ||
			!slices.Equal(given[at:], []string{"launch-child", "--attach", "desk", seatBusLaunch, "example-endpoint"}) {
			t.Errorf("the child was given %q", given)
		}
		// The child read the terminal's bytes and nothing the CLI added.
		if stdin := bus.read("stdin"); stdin != attachTyped {
			t.Errorf("the child read %q from its input, want only the terminal's %q", stdin, attachTyped)
		}
		if bus.read("out") != "child output" || bus.read("err") != "child error" {
			t.Errorf("the terminal shows %q and %q", bus.read("out"), bus.read("err"))
		}
		after, _ := os.ReadFile(journal)
		if got.exit != 0 || bus.writes != 0 || string(before) != string(after) || !strings.Contains(got.stdout, "desk") || !strings.Contains(got.stdout, "example") {
			t.Errorf("exit %d, %d writes, journal changed = %v, output %q", got.exit, bus.writes, string(before) != string(after), got.stdout)
		}
		if seat := bus.seat; seat["hold_epoch"] != 2 || seat["reservation"].(map[string]any)["launch_id"] != seatBusLaunch {
			t.Errorf("the seat's launch or epoch changed: %v", seat)
		}
	})

	// Every refusal: nothing is attached and nothing is written.
	const start, status = "agent-bus start --seat desk", "agent-bus seat status --seat desk"
	for name, row := range map[string]struct {
		arrange func(*attachBus)
		args    []string
		code    contract.Code
		command string
		stderr  string
	}{
		"hosted":   {func(bus *attachBus) { bus.seat["backend"] = "hosted" }, nil, contract.CodeUnsupported, "", ""},
		"attended": {func(bus *attachBus) { bus.seat["backend"] = "attended" }, nil, contract.CodeUnsupported, "", ""},
		"off-machine": {func(bus *attachBus) { bus.seat["machine"] = "node" }, nil, contract.CodeStateConflict,
			"agent-bus seat attach --seat desk", "seat desk runs on node"},
		"vacant":         {func(bus *attachBus) { bus.seat["state"] = "vacant" }, nil, contract.CodeStateConflict, start, ""},
		"no reservation": {func(bus *attachBus) { bus.seat["reservation"] = nil }, nil, contract.CodeStateConflict, start, ""},
		"no target":      {func(bus *attachBus) { bus.journal(nil) }, nil, contract.CodeStateConflict, status, ""},
		"attended target": {func(bus *attachBus) { bus.journal(map[string]string{"backend": "attended"}) }, nil,
			contract.CodeStateConflict, status, ""},
		"no journal": {func(bus *attachBus) {
			path, _ := bus.local.stateFile("launches", seatBusLaunch, ".journal", true)
			_ = os.Remove(path)
		}, nil, contract.CodeStateConflict, status, ""},
		"json": {func(*attachBus) {}, []string{"--json"}, contract.CodeUsageInvalid, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			bus := newAttachBus(t, "")
			row.arrange(bus)
			exit, stdout := bus.run(append([]string{"seat", "attach", "--seat", "desk"}, row.args...)...)
			if exit != contract.ExitCode(row.code) || !strings.Contains(stdout, string(row.code)) || !strings.Contains(stdout, row.command) ||
				!strings.Contains(bus.read("err"), row.stderr) || bus.read("argv") != "" || bus.writes != 0 {
				t.Fatalf("exit %d, %d writes, child given %q, output %q, stderr %q", exit, bus.writes, bus.read("argv"), stdout, bus.read("err"))
			}
		})
	}
	// A target that is gone: the child refuses, and the seat is started again.
	t.Run("failed attach", func(t *testing.T) {
		bus := newAttachBus(t, "exit 1\n")
		exit, stdout := bus.run("seat", "attach", "--seat", "desk")
		if exit != contract.ExitCode(contract.CodeStateConflict) || !strings.Contains(stdout, start) || bus.read("argv") == "" || bus.writes != 0 {
			t.Fatalf("exit %d, %d writes, output %q", exit, bus.writes, stdout)
		}
	})
}

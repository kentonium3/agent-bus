//go:build !windows

package e2e

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/fakeprovider"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// survivalSeats are two marked seats and one unmarked seat.
var survivalSeats = []string{"marked-one", "marked-two", "unmarked"}

type survival struct {
	*rehearsal
	env        []string // The operator profile, plus what a service manager call needs.
	workspaces map[string]string
}

func (s *survival) run(t *testing.T, code contract.Code, args ...string) envelope {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.operator.bin, append(args, "--json")...)
	cmd.Env = s.env
	raw, _ := cmd.Output()
	if cmd.ProcessState == nil {
		t.Fatalf("%s %s did not complete", args[0], args[1])
	}
	return checkReply(t, "autostart survival", args[0]+"."+args[1], args, raw, cmd.ProcessState.ExitCode(), contract.ExitCode(code), code)
}

// launches returns the provider processes the seat has had, oldest first.
func (s *survival) launches(t *testing.T, seat string) []int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(s.workspaces[seat], "provider.pids"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal("could not read the provider record")
	}
	var pids []int
	for _, field := range strings.Fields(string(raw)) {
		pid, err := strconv.Atoi(field)
		if err != nil {
			t.Fatal("the provider record is not a list of processes")
		}
		pids = append(pids, pid)
	}
	return pids
}

// requireOne fails unless each marked seat has had exactly one provider, which
// still runs, and the unmarked seat has had none and holds no launch.
func (s *survival) requireOne(t *testing.T, when string) {
	t.Helper()
	for _, seat := range survivalSeats[:2] {
		pids := s.launches(t, seat)
		if len(pids) != 1 || syscall.Kill(pids[0], 0) != nil {
			t.Fatalf("%s: seat %s has %d provider launches, or its provider no longer runs", when, seat, len(pids))
		}
	}
	var status struct {
		Seat struct {
			State       string
			Reservation any
		}
	}
	decodeData(t, s.run(t, contract.CodeOK, "seat", "status", "--seat", survivalSeats[2]), &status)
	if len(s.launches(t, survivalSeats[2])) != 0 || status.Seat.State != "vacant" || status.Seat.Reservation != nil {
		t.Fatalf("%s: the unmarked seat was touched", when)
	}
	t.Logf("observed %s: two marked seats with one running provider each; the unmarked seat untouched", when)
}

// managerCall runs one service manager command of the test's own account.
func managerCall(t *testing.T, name string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %s failed: %s", name, args[0], out)
	}
}

// TestAutostartNativeSurvival is the native evidence for NFR-001 to NFR-003.
// Risk: a seat that autostart launched dies with the one-shot unit, on its
// stop or on disable; a second run starts a duplicate; or a run touches a seat
// that was never marked. Unit goldens cannot show any of these.
//
// With AGENT_BUS_SERVICE_SMOKE=1 on a CI runner it registers the real user
// unit and lets the service manager run it. With
// AGENT_BUS_AUTOSTART_SURVIVAL=direct it calls no service manager: it runs the
// unit's command itself, in a scratch home with a private tmux socket.
func TestAutostartNativeSurvival(t *testing.T) {
	native := os.Getenv("AGENT_BUS_AUTOSTART_SURVIVAL") != "direct"
	if native {
		serviceSmokeEnv(t)
	}
	tmux := os.Getenv("AGENT_BUS_NATIVE_TMUX")
	if !filepath.IsAbs(tmux) {
		t.Fatal("AGENT_BUS_NATIVE_TMUX must name the native tmux executable")
	}
	bin, moduleRoot := buildBinarySuffixed(t)
	s := &survival{rehearsal: setupRehearsal(t, bin, moduleRoot, 4, 4), workspaces: map[string]string{}}
	home := s.operator.home
	// The unit keeps the account's own home; only the direct run has a scratch
	// one. That scratch home is short: the seat's terminal socket lives at
	// <home>/.ab-tmux/bus, and a home under the test's temp folder passes the
	// Unix socket path limit on macOS, where every seat is then left.
	seatHome := shortHome(t)
	if native {
		var err error
		if seatHome, err = os.UserHomeDir(); err != nil {
			t.Fatal("no home directory")
		}
	}
	s.env = []string{"HOME=" + seatHome, "XDG_CONFIG_HOME=" + filepath.Join(home, "config"), "XDG_STATE_HOME=" + filepath.Join(home, "state")}
	for _, key := range []string{"PATH", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS", "TMPDIR"} {
		if value, ok := os.LookupEnv(key); ok {
			s.env = append(s.env, key+"="+value)
		}
	}
	// The launcher runs programs only from directories no other account can write.
	programs := physicalTempDir(t)
	if os.Chmod(home, 0700) != nil {
		t.Fatal("could not close the scratch home")
	}
	script := func(name, body string) string {
		path := filepath.Join(programs, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
			t.Fatal("could not write a fixture program")
		}
		return path
	}
	terminal := script("tmux", "unset TMUX TMUX_PANE\nexport TMUX_TMPDIR="+launcher.ShellCommand(home)+"\nexec "+launcher.ShellCommand(tmux)+` "$@"`)
	provider := script("stub-provider", `case "$1 $2" in
"--version ") printf 'Claude 1.0.0\n'; exit;;
"auth status") printf '{"loggedIn":true}\n'; exit;;
esac
printf '%s' `+launcher.ShellCommand(fakeprovider.ConsentScreen)+`; read -r _; printf '\033[2J\033[H'
echo $$ >> provider.pids
exec /bin/sleep 900`)
	t.Cleanup(func() {
		for _, seat := range survivalSeats {
			for _, pid := range s.launches(t, seat) {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		_ = exec.Command(terminal, "-S", filepath.Join(launcher.PrivateTerminalDir(seatHome), "bus"), "kill-server").Run()
	})
	s.run(t, contract.CodeOK, registrationArgs(s.issue(t, 1))...)
	s.run(t, contract.CodeOK, "install", "configure", "--origin", origin, "--hat", s.hat, "--machine", "example-operator",
		"--trust-root-file", s.trust, "--connect", s.listen, "--operator-bearer-file", s.bearer,
		"--terminal-program", terminal, "--provider-program", provider)
	for i, seat := range survivalSeats {
		s.workspaces[seat] = filepath.Join(home, seat)
		if err := os.Mkdir(s.workspaces[seat], 0700); err != nil {
			t.Fatal("could not create a workspace")
		}
		s.run(t, contract.CodeOK, "seat", "add", "--project", project, "--role", "worker", "--seat", seat, "--workspace", s.workspaces[seat])
		if i < 2 {
			s.run(t, contract.CodeOK, "seat", "configure", "--seat", seat, "--project", project, "--role", "worker",
				"--machine", "example-operator", "--backend", "terminal", "--provider", "claude_code", "--autostart")
		}
	}

	type result struct{ Seat, Action string }
	var ran struct{ Seats []result }
	rerun := func(when, action string) {
		t.Helper()
		decodeData(t, s.run(t, contract.CodeOK, "autostart", "run"), &ran)
		want := []result{{survivalSeats[0], action}, {survivalSeats[1], action}}
		if len(ran.Seats) != 2 || ran.Seats[0] != want[0] || ran.Seats[1] != want[1] {
			t.Fatalf("%s: autostart run answered %+v, want %+v", when, ran.Seats, want)
		}
		s.requireOne(t, when)
	}
	if !native {
		rerun("after the first run", "new")
		rerun("after a second run", "leave")
		return
	}

	// The unit name is guarded: only a marked scratch install root may use a test prefix.
	install := filepath.Join(physicalTempDir(t), "install")
	var nonce [4]byte
	rand.Read(nonce[:])
	prefix := fmt.Sprintf("agent-bus-test-%x-", nonce)
	s.env = append(s.env, smokePrefixVar+"="+prefix)
	exe := filepath.Join(install, "current", "agent-bus")
	raw, err := os.ReadFile(bin)
	if err != nil || platform.CreateOwnerOnlyDir(install) != nil || os.Mkdir(filepath.Dir(exe), 0700) != nil || os.WriteFile(exe, raw, 0700) != nil ||
		os.WriteFile(filepath.Join(install, ".agent-bus-test-allocation"), []byte(prefix), 0600) != nil {
		t.Fatal("could not prepare the scratch install root")
	}
	var enabled struct{ Unit struct{ Unit, File string } }
	t.Cleanup(func() {
		cmd := exec.Command(bin, "autostart", "disable", "--install-root", install, "--json")
		cmd.Env = s.env
		_ = cmd.Run()
	})
	decodeData(t, s.run(t, contract.CodeOK, "autostart", "enable", "--install-root", install), &enabled)
	unit, uid := enabled.Unit.Unit, strconv.Itoa(os.Getuid())
	if len(s.launches(t, survivalSeats[0]))+len(s.launches(t, survivalSeats[1])) != 0 {
		t.Fatal("enable started a seat")
	}

	// Boot or login: restart the user manager, or load the agent.
	if runtime.GOOS == "linux" {
		managerCall(t, "sudo", "systemctl", "restart", "user@"+uid+".service")
	} else {
		managerCall(t, "/bin/launchctl", "bootstrap", "gui/"+uid, enabled.Unit.File)
	}
	for deadline := time.Now().Add(5 * time.Minute); len(s.launches(t, survivalSeats[0])) == 0 || len(s.launches(t, survivalSeats[1])) == 0; time.Sleep(time.Second) {
		if time.Now().After(deadline) {
			t.Fatal("the unit did not launch both marked seats within five minutes")
		}
	}
	s.requireOne(t, "after the service manager ran the unit")

	if runtime.GOOS == "linux" {
		managerCall(t, "systemctl", "--user", "stop", unit+".service")
	} else {
		managerCall(t, "/bin/launchctl", "bootout", "gui/"+uid+"/"+unit)
	}
	s.requireOne(t, "after the unit was stopped")
	s.run(t, contract.CodeOK, "autostart", "disable", "--install-root", install)
	s.requireOne(t, "after autostart was disabled")
	rerun("after a second run", "leave")
}

// shortHome is a private, resolved home short enough for a terminal socket.
func shortHome(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "ab")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if dir, err = filepath.EvalSymlinks(dir); err != nil || os.Chmod(dir, 0700) != nil {
		t.Fatal("no short home")
	}
	return dir
}

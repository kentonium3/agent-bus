package e2e

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Risk: a refusal for the settings file or the store format names a repair
// that the real binary does not accept, or that does not clear the refusal, so
// the administrator is left with a bus that will not start. Each refusal's
// command is run exactly as printed, and the refused command then succeeds.
// The package and vector tests own each refusal's content; this test owns only
// that the printed repair works end to end.
func TestSettingsRefusalsNameRepairsThatClearThem(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the real controller lifecycle test requires Linux and SIGTERM")
	}
	bin, moduleRoot := buildBinary(t)
	admin := actor{bin, t.TempDir()}
	root, listen := filepath.Join(physicalTempDir(t), "bus"), freeLoopbackAddress(t)
	runOK(t, admin, "configure controller", "controller", "configure", "--root", root,
		"--hat", "example", "--origin", origin, "--listen", listen)
	path, trust := adminsettings.Path(root), filepath.Join(root, "trust-root.crt")
	valid, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("configure wrote no settings file")
	}
	check := []string{"controller", "settings", "check", "--root", root}
	// repair runs args, expects the refusal, runs the command it names and
	// then expects args to succeed. edit is the manual part of the repair.
	repair := func(step, operation string, code contract.Code, want string, edit func(), args ...string) {
		t.Helper()
		command := settingsReply(t, admin, step, operation, 2, code, args...)
		if command != want {
			t.Fatalf("%s: the refusal names %q, want %q", step, command, want)
		}
		if edit != nil {
			edit()
		}
		fields := strings.Fields(command)
		if fields[0] != "agent-bus" {
			if out, err := exec.Command(fields[0], fields[1:]...).CombinedOutput(); err != nil {
				t.Fatalf("%s: %s: %v %s", step, command, err, out)
			}
		} else if fields[1] == "controller" && fields[2] == "settings" {
			settingsReply(t, admin, step+": repair", "controller.settings."+fields[3], 0, contract.CodeOK, fields[1:]...)
		} else {
			runOK(t, admin, step+": repair", fields[1:]...)
		}
	}
	started := func() {
		t.Helper()
		server := startController(t, admin, root)
		server.readyAt(t, trust, listen)
		server.stop(t, root)
	}

	// A missing file: the start names the init command.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	repair("missing file", "controller.run", contract.CodeAdminSettingsMissing, "agent-bus controller settings init --root "+root, nil,
		"controller", "run", "--root", root)
	started()

	// A value out of bounds: the check names itself, to run after the edit.
	broken := strings.Replace(string(valid), `"session_lease_seconds": 90`, `"session_lease_seconds": 0`, 1)
	if broken == string(valid) || adminsettings.Replace(root, []byte(broken)) != nil {
		t.Fatal("the fixture edit changed nothing")
	}
	repair("invalid value", "controller.settings.check", contract.CodeAdminSettingsInvalid, "agent-bus controller settings check --root "+root,
		func() {
			if err := adminsettings.Replace(root, valid); err != nil {
				t.Fatal(err)
			}
		}, check...)

	// A file that others can read: the check names the chmod.
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	repair("unsafe mode", "controller.settings.check", contract.CodeAdminSettingsInvalid, "chmod 600 "+path, nil, check...)
	settingsReply(t, admin, "check after chmod", "controller.settings.check", 0, contract.CodeOK, check...)

	// A store from before the cutover: the start names the migration, which
	// writes the file the next start needs.
	old, err := os.ReadFile(filepath.Join(moduleRoot, "internal", "storage", "migrate", "testdata", "format6", "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(filepath.Join(root, "store.db"), old, 0600); err != nil {
		t.Fatal(err)
	}
	repair("old store", "controller.run", contract.CodeMigrationRequired, "agent-bus controller migrate --root "+root, nil,
		"controller", "run", "--root", root)
	started()
}

// settingsReply runs one command, checks its envelope and returns the command
// its next step names. A refused controller run also writes a log line first.
func settingsReply(t *testing.T, a actor, step, operation string, exit int, code contract.Code, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := a.command(ctx, args...)
	out, err := cmd.Output()
	if err != nil && cmd.ProcessState == nil {
		t.Fatalf("%s %q: process could not start", step, args)
	}
	if lines := strings.Split(strings.TrimSpace(string(out)), "\n"); len(lines) > 1 {
		out = []byte(lines[len(lines)-1])
	}
	checkReply(t, step, operation, args, out, cmd.ProcessState.ExitCode(), exit, code)
	var reply struct {
		NextStep *struct{ Command string } `json:"next_step"`
	}
	if json.Unmarshal(out, &reply) != nil || reply.NextStep == nil {
		return ""
	}
	return reply.NextStep.Command
}

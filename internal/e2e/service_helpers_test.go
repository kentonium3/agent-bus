package e2e

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const smokePrefixVar = "AGENT_BUS_TEST_UNIT_PREFIX"

func serviceSmokeOptIn(t *testing.T) {
	t.Helper()
	if os.Getenv("AGENT_BUS_SERVICE_SMOKE") != "1" || os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("service smoke runs only in CI")
	}
}

func serviceSmokeEnv(t *testing.T) service.Manager {
	t.Helper()
	serviceSmokeOptIn(t)
	timeout := 20 * time.Second
	if runtime.GOOS == "windows" {
		timeout = platform.PowerShellTimeout + 2*time.Second
	}
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	if runtime.GOOS == "darwin" {
		cmd := exec.CommandContext(ctx, "/bin/launchctl", "print", fmt.Sprintf("gui/%d", os.Getuid()))
		if err := cmd.Run(); err != nil {
			var exit *exec.ExitError
			// launchctl reports a missing domain with POSIX ESRCH or its
			// own domain-not-found status. Other probe failures fail CI.
			if ctx.Err() == nil && errors.As(err, &exit) && (exit.ExitCode() == 3 || exit.ExitCode() == 113) {
				t.Skipf("capability_absent: gui_domain (%s)", t.Name())
			}
			t.Fatal("could not probe the launchd GUI domain")
		}
	}
	manager, err := service.ForOS(runtime.GOOS, nil)
	if err != nil {
		t.Fatal("service manager prerequisite failed")
	}
	if err := manager.Available(ctx); err != nil {
		var refusal *contract.Refusal
		if errors.As(err, &refusal) {
			if data, ok := refusal.Data.(map[string]any); ok && refusal.Code == contract.CodeServiceUnavailable {
				t.Fatalf("service manager prerequisite failed: powershell.exe exit %d (%s)", data["exit_code"], data["detail"])
			}
		}
		t.Fatal("service manager prerequisite failed")
	}
	return manager
}

type smokeAllocation struct {
	installRehearsal
	manager service.Manager
	env     []string
	unit    string
	prefix  string
}

func newSmokeAllocation(t *testing.T, manager service.Manager, suffix string) *smokeAllocation {
	t.Helper()
	serviceSmokeOptIn(t)
	if os.Getenv("AGENT_BUS_FORMAT2_BIN") == "" || os.Getenv("AGENT_BUS_FORMAT3_BIN") == "" {
		t.Fatal("service rehearsal binaries are missing")
	}
	_, head, _ := installRehearsalBinaries(t)
	base := physicalTempDir(t)
	bus, install := filepath.Join(base, "bus"+suffix), filepath.Join(base, "install"+suffix)
	home, listen := physicalTempDir(t), freeLoopbackAddress(t)
	var nonce [4]byte
	rand.Read(nonce[:])
	prefix := fmt.Sprintf("agent-bus-test-%x-", nonce)
	t.Setenv(smokePrefixVar, prefix)
	env := []string{
		smokePrefixVar + "=" + prefix, "HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, "config"),
		"XDG_STATE_HOME=" + filepath.Join(home, "state"),
	}
	if runtime.GOOS == "windows" {
		env = append(os.Environ(), env...)
	} else {
		for _, key := range []string{"PATH", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS", "TMPDIR", "TMP", "TEMP"} {
			if value, ok := os.LookupEnv(key); ok {
				env = append(env, key+"="+value)
			}
		}
	}
	a := &smokeAllocation{
		installRehearsal: installRehearsal{
			rehearsal: &rehearsal{root: bus, listen: listen},
			rootDir:   install,
			head:      head,
		},
		manager: manager, env: env, prefix: prefix,
	}
	// Configure must see an empty bus root. Mark it before any service action.
	a.run(t, head, contract.CodeOK, "controller", "configure", "--root", bus,
		"--hat", hat, "--origin", origin, "--listen", listen)
	if platform.CreateOwnerOnlyDir(install) != nil {
		t.Fatal("could not allocate the install root")
	}
	for _, root := range []string{bus, install} {
		file, err := platform.CreateOwnerOnly(filepath.Join(root, ".agent-bus-test-allocation"))
		if err != nil {
			t.Fatal("could not create the allocation marker")
		}
		_, err = io.WriteString(file, prefix)
		if errors.Join(err, file.Close()) != nil {
			t.Fatal("could not write the allocation marker")
		}
	}
	a.unit, _ = service.UnitName(prefix, platform.ToContractPath(bus))
	a.requireAllocation(t)
	t.Cleanup(func() { a.remove(t) })
	a.apply(t, "0.4.0", false, contract.CodeOK)
	return a
}

func (a *smokeAllocation) requireAllocation(t *testing.T) {
	t.Helper()
	name, err := service.ResolveUnitName(a.rootDir, a.root)
	if !service.ValidTestPrefix(a.prefix) || !slices.Contains(a.env, smokePrefixVar+"="+a.prefix) ||
		err != nil || name != a.unit || os.Getenv(smokePrefixVar) != a.prefix {
		t.Fatal("service allocation failed its ownership check")
	}
}

func (a *smokeAllocation) remove(t *testing.T) {
	t.Helper()
	a.requireAllocation(t)
	timeout := 45 * time.Second
	if runtime.GOOS == "windows" {
		timeout = 4 * (platform.PowerShellTimeout + 2*time.Second)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	status, err := a.manager.Active(ctx, a.unit)
	if err != nil {
		t.Error("could not inspect allocated unit in cleanup")
	}
	if err != nil || status.State != service.Absent {
		if a.manager.Stop(ctx, a.unit) != nil {
			t.Error("could not stop allocated unit in cleanup")
		}
	}
	// Only Task Scheduler uses the file argument.
	file := filepath.Join(a.rootDir, "units", a.unit+".xml")
	if a.manager.Remove(ctx, a.unit, file) != nil {
		t.Error("could not remove allocated unit")
	}
	if status, err := a.manager.Active(ctx, a.unit); err != nil || status.State != service.Absent {
		t.Error("allocated unit is not absent after cleanup")
	}
}

func (a *smokeAllocation) command(ctx context.Context, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env, cmd.Stderr, cmd.WaitDelay = a.env, io.Discard, 2*time.Second
	return cmd
}

func (a *smokeAllocation) run(t *testing.T, bin string, code contract.Code, args ...string) envelope {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	cmd := a.command(ctx, bin, append(args, "--json")...)
	raw, err := cmd.Output()
	var exit *exec.ExitError
	if cmd.ProcessState == nil || err != nil && !errors.As(err, &exit) {
		t.Fatalf("%s.%s did not complete", args[0], args[1])
	}
	return checkReply(t, "service rehearsal", args[0]+"."+args[1], nil, raw,
		cmd.ProcessState.ExitCode(), contract.ExitCode(code), code)
}

func (a *smokeAllocation) control(t *testing.T, verb string, code contract.Code) envelope {
	t.Helper()
	a.requireAllocation(t)
	return a.run(t, a.head, code, "controller", verb, "--root", a.root,
		"--install-root", a.rootDir, "--wait-seconds", "30")
}

func (a *smokeAllocation) stop(t *testing.T) {
	t.Helper()
	var data struct{ Stop string }
	decodeData(t, a.control(t, "stop", contract.CodeOK), &data)
	if data.Stop != "graceful" {
		t.Fatal("controller did not stop gracefully")
	}
}

func (a *smokeAllocation) lock(t *testing.T) func() {
	t.Helper()
	unlock, err := storage.LockRoot(a.root)
	if err != nil {
		t.Fatal("store lock is not free")
	}
	return func() {
		t.Helper()
		if unlock() != nil {
			t.Error("could not release the store lock")
		}
	}
}

func (a *smokeAllocation) apply(t *testing.T, version string, scoped bool, code contract.Code) (envelope, string) {
	t.Helper()
	a.requireAllocation(t)
	release := a.release(t, version, storage.CurrentFormat, a.head)
	flags := []string{"--install-root", a.rootDir, "--source", release.dir, "--sha256", release.pin}
	if scoped {
		flags = append(flags, "--root", a.root)
	}
	var data struct {
		Plan struct {
			Digest     string
			Controller *struct{ Unit string }
			Store      *struct{ Generation uint64 }
		}
	}
	decodeData(t, a.run(t, a.head, contract.CodeOK, append([]string{"install", "plan"}, flags...)...), &data)
	digest := data.Plan.Digest
	if !digestPattern.MatchString(digest) || scoped != (data.Plan.Store != nil) {
		t.Fatal("install plan did not match the requested scope")
	}
	approval := digest
	if data.Plan.Controller != nil {
		if !scoped || data.Plan.Controller.Unit != a.unit {
			t.Fatal("install plan referred to an unexpected unit")
		}
		approval += ":" + strconv.FormatUint(data.Plan.Store.Generation, 10)
	}
	args := append([]string{"install", "apply"}, flags...)
	reply := a.run(t, a.head, code, append(args, "--approve", approval, "--yes")...)
	a.assertPointer(t, release, a.head)
	return reply, digest
}

type smokeJournal struct {
	installJournal
	Resume struct{ Executable, Command string }
	Steps  []struct {
		Name string
		At   time.Time
		Code contract.Code
	}
}

func (a *smokeAllocation) journal(t *testing.T, digest string, code contract.Code) smokeJournal {
	t.Helper()
	dir := filepath.Join(a.rootDir, "journal")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal("could not read the service rehearsal journals")
	}
	var found []smokeJournal
	for _, entry := range entries {
		var j smokeJournal
		if json.Unmarshal(readRehearsalFile(t, filepath.Join(dir, entry.Name())), &j) != nil {
			t.Fatal("could not decode the service rehearsal journal")
		}
		if j.Approval.Digest == digest {
			found = append(found, j)
		}
	}
	if len(found) != 1 || found[0].Operation != "install.apply" || found[0].State != "closed" || found[0].Result != code {
		t.Fatal("expected one closed journal for the approved apply")
	}
	return found[0]
}

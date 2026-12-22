package run

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func installTestExecutor(t *testing.T) *executor {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	x := workspaceExecutor(t, dir)
	x.cli = fakeCLI
	x.vars.seed(nil)
	x.vars.currentFormat = json.Number("3")
	return x
}

func installTestBinding(t *testing.T, x *executor, name string) any {
	t.Helper()
	value, err := x.vars.Lookup(name)
	if err != nil {
		t.Fatal(err)
	}
	return value.V
}

func installTestJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func installTestStep(t *testing.T, action string, args any) string {
	t.Helper()
	return string(installTestJSON(t, map[string]any{
		"harness": map[string]any{"action": action, "args": args},
	}))
}

func fixtureFile(t *testing.T, dir string) []byte {
	t.Helper()
	data, err := os.ReadFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestInstallReleaseFixture(t *testing.T) {
	x := installTestExecutor(t)
	secondary := filepath.Join(t.TempDir(), releaseExecutable())
	if err := os.WriteFile(secondary, []byte("secondary fixture"), 0700); err != nil {
		t.Fatal(err)
	}
	x.historical = map[string]func() (string, error){format2Selector: func() (string, error) { return secondary, nil }}
	for _, tc := range []struct {
		name, kind, source, overrides string
		format                        int
		corrupt, other                bool
	}{
		{"clean", "primary", fakeCLI, "", 3, false, false},
		{"corrupt", "primary", fakeCLI, `,"alter_artefact":true`, 3, true, false},
		{"secondary", "secondary", secondary, "", 2, false, false},
		{"override", "primary", fakeCLI, `,"store_format":4,"other_platform":true`, 4, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			step := fmt.Sprintf(`{"harness":{"action":"release_fixture","args":{"into":%q,"binary":%q,"version":"1.2.3"%s}}}`, tc.name, tc.kind, tc.overrides)
			if err := runSlice5Step(t, x, step); err != nil {
				t.Fatal(err)
			}
			dir := installTestBinding(t, x, tc.name+".dir").(string)
			raw := fixtureFile(t, filepath.Join(dir, "release.json"))
			digest := fmt.Sprintf("%x", sha256.Sum256(raw))
			if installTestBinding(t, x, tc.name+".manifest_sha256") != digest ||
				installTestBinding(t, x, tc.name+".release_id") != "1.2.3-"+digest[:12] {
				t.Fatal("release bindings do not identify the manifest")
			}
			var manifest struct {
				SchemaVersion int               `json:"schema_version"`
				Version       string            `json:"version"`
				StoreFormat   int               `json:"store_format"`
				Artefacts     []fixtureArtefact `json:"artefacts"`
			}
			if err := json.Unmarshal(raw, &manifest); err != nil {
				t.Fatal(err)
			}
			if manifest.SchemaVersion != 1 || manifest.Version != "1.2.3" ||
				manifest.StoreFormat != tc.format || len(manifest.Artefacts) != 1 {
				t.Fatalf("unexpected release manifest: %+v", manifest)
			}
			artefact := manifest.Artefacts[0]
			source := fixtureFile(t, tc.source)
			staged := fixtureFile(t, filepath.Join(dir, releaseExecutable()))
			if artefact.OS != runtime.GOOS || (artefact.Arch != runtime.GOARCH) != tc.other ||
				artefact.File != releaseExecutable() || artefact.Size != int64(len(source)) ||
				len(staged) != len(source) || artefact.SHA256 != fmt.Sprintf("%x", sha256.Sum256(source)) ||
				(sha256.Sum256(staged) != sha256.Sum256(source)) != tc.corrupt {
				t.Fatalf("unexpected artefact: %+v", artefact)
			}
		})
	}
	clean := installTestBinding(t, x, "clean.dir").(string)
	if sha256.Sum256(fixtureFile(t, filepath.Join(clean, releaseExecutable()))) != sha256.Sum256(fixtureFile(t, fakeCLI)) {
		t.Fatal("corrupt fixture replaced the clean release")
	}
}

func TestInstallInspect(t *testing.T) {
	x := installTestExecutor(t)
	const release = "1.2.3-fixture"
	base := filepath.Join(x.tmp, "install root")
	target := filepath.Join("releases", release)
	for _, dir := range []string{filepath.Join(base, "journal"), filepath.Join(base, target), filepath.Join(x.tmp, "evidence", "empty")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	check := func(operation, into string, expect any) error {
		t.Helper()
		step := installTestStep(t, "install_inspect", map[string]any{
			"install_root": base, "operation_id": operation, "into": into, "expect": expect,
			"files": map[string]string{"tree": "evidence", "missing": "missing"},
		})
		return runSlice5Step(t, x, step)
	}
	if err := check("", "absent", map[string]any{"pointer": nil, "record": nil, "journal": nil}); err != nil {
		t.Fatal(err)
	}
	t.Run("installed", func(t *testing.T) {
		if err := os.Symlink(target, filepath.Join(base, "current")); err != nil {
			if runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(1314)) {
				t.Skip("directory symlink privilege is unavailable")
			}
			t.Fatal(err)
		}
		write := func(path, data string) {
			t.Helper()
			if err := x.workspace.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		write("install root/install-pointer.json", `{"current":{"release_id":"1.2.3-fixture","version":"1.2.3"}}`)
		write("evidence/receipt", "fixture")
		write("install root/journal/open.json", `{"state":"open","steps":[{"name":"switched"},{"name":"verified"},{"name":"migrating"}]}`)
		write("install root/journal/other.json", `{"state":"closed"}`)
		if err := check("", "", map[string]any{
			"pointer": target, "pointer_release_id": release,
			"record":  map[string]any{"current": map[string]any{"release_id": release}},
			"journal": map[string]any{"state": "open", "steps_in_order": []string{"switched", "migrating"}},
			"files": map[string]any{"missing": nil, "tree": map[string]any{
				"empty": nil, "receipt": fmt.Sprintf("%x", sha256.Sum256([]byte("fixture"))),
			}},
		}); err != nil {
			t.Fatal(err)
		}
		if err := check("", "before", nil); err == nil {
			t.Fatal("inspection accepted a null expectation")
		}
		if err := check("", "before", map[string]any{}); err != nil {
			t.Fatal(err)
		}
		previous := installTestBinding(t, x, "before").(map[string]any)
		expect := map[string]any{"same_as": previous, "journal": map[string]any{"state": "closed"}}
		if err := check("other", "", expect); err != nil {
			t.Fatal(err)
		}
		if err := check("open", "", map[string]any{"journal": map[string]any{"steps_in_order": []string{"migrating", "switched"}}}); err == nil {
			t.Fatal("inspection accepted journal steps in the wrong order")
		}
		write("evidence/receipt", "changed")
		if err := check("other", "", expect); err == nil {
			t.Fatal("inspection accepted changed file evidence")
		}
	})
}

func TestInstallStoreStamp(t *testing.T) {
	x := installTestExecutor(t)
	root := filepath.Join(x.tmp, "bus")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	seedTestStore(t, root, "storage", "meta", storedRecord{
		key: []any{"meta"}, raw: []byte(`{"format_version":2,"generation":9007199254740993}`),
	})
	file := filepath.Join(root, "store.db")
	before := sha256.Sum256(fixtureFile(t, file))
	const step = `{"harness":{"action":"store_stamp","args":{"root":"bus","into":"stamp","expect":{"format":2,"generation":9007199254740993}}}}`
	if err := runSlice5Step(t, x, step); err != nil {
		t.Fatal(err)
	}
	if installTestBinding(t, x, "stamp.format") != json.Number("2") ||
		installTestBinding(t, x, "stamp.generation") != json.Number("9007199254740993") ||
		sha256.Sum256(fixtureFile(t, file)) != before {
		t.Fatal("store stamp changed store bytes or returned the wrong stamp")
	}
	if err := runSlice5Step(t, x, strings.Replace(step, `"format":2`, `"format":3`, 1)); err == nil {
		t.Fatal("store stamp accepted the wrong format")
	}
	x.server = &serverProcess{done: make(chan struct{})}
	if err := runSlice5Step(t, x, step); err == nil || !strings.Contains(err.Error(), "server is running") {
		t.Fatalf("store stamp did not refuse a running server: %v", err)
	}
}

func stagedInstallHelper(t *testing.T, x *executor, kind string, stage bool) string {
	t.Helper()
	args := json.RawMessage(fmt.Sprintf(`{"into":"helper","binary":%q}`, kind))
	if err := runSlice5Step(t, x, installTestStep(t, "release_fixture", args)); err != nil {
		t.Fatal(err)
	}
	source := installTestBinding(t, x, "helper.dir").(string)
	dir := filepath.Join(x.tmp, "install root", "releases", filepath.Base(source))
	if stage {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if _, _, err := copyReleaseArtefact(filepath.Join(source, releaseExecutable()), filepath.Join(dir, releaseExecutable())); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestInstallWrapperRelease(t *testing.T) {
	x := installTestExecutor(t)
	path := pointAtInstallHelper(t, stagedInstallHelper(t, x, "wrapper", true))
	cmd := exec.CommandContext(t.Context(), path, "exit", "17")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 17 || !strings.Contains(string(out), "example-exit") {
		t.Fatalf("wrapper did not forward the real command and exit status: %v, %q", err, out)
	}
	out, err = exec.CommandContext(t.Context(), path, "controller", "migrate", "--journal").CombinedOutput()
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(out), "strict-open probe refused") {
		t.Fatalf("wrapper did not refuse the strict-open probe: %v, %q", err, out)
	}
}

// The test executable can stand in for the installer or the forwarded CLI.
// The parent test owns the helper separately so it can wait on that exact PID.
func init() {
	if len(os.Args) >= 4 && os.Args[1] == "controller" && os.Args[2] == "migrate" &&
		os.Args[3] == "--wp06-test-forward" {
		fmt.Println("forwarded")
		os.Exit(17)
	}
	if len(os.Args) != 7 || os.Args[1] != "install" || os.Args[3] != "--wp06-test-installer" {
		return
	}
	if err := os.WriteFile(os.Args[4], []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
		os.Exit(2)
	}
	<-time.After(30 * time.Second)
	os.Exit(3)
}

func useInstallTestCLI(t *testing.T, x *executor) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	x.cli = executable
}

func assertInstallStallForward(t *testing.T, bin string, args []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 17 || string(out) != "forwarded\n" {
		t.Fatalf("stall release did not forward: %v, %q", err, out)
	}
}

func TestInstallStallOneShot(t *testing.T) {
	x := installTestExecutor(t)
	useInstallTestCLI(t, x)
	dir := stagedInstallHelper(t, x, "stall", true)
	path := filepath.Join(dir, releaseExecutable())
	migrate := []string{"controller", "migrate", "--wp06-test-forward"}
	probe := append(append([]string(nil), migrate...), "--plan")
	assertInstallStallForward(t, path, migrate)
	for _, tc := range []struct {
		mode             string
		matching, bypass []string
	}{
		{"migrate", migrate, probe},
		{"probe", probe, migrate},
		{"binary_probe", []string{"--help"}, []string{"controller", "migrate", "--help"}},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			x, dir := x, dir
			assertForward := assertInstallStallForward
			if tc.mode == "binary_probe" {
				// The migration test stub does not implement top-level CLI help.
				x = installTestExecutor(t)
				x.cli = filepath.Join(t.TempDir(), releaseExecutable())
				build := exec.CommandContext(t.Context(), "go", "build", "-o", x.cli,
					"github.com/kentonium3/agent-bus/cmd/agent-bus")
				build.Env = append(build.Environ(), "GOTOOLCHAIN=go1.27.4")
				if err := build.Run(); err != nil {
					t.Fatalf("build CLI for binary probe: %v", err)
				}
				dir = stagedInstallHelper(t, x, "stall", true)
				assertForward = func(t *testing.T, bin string, args []string) {
					t.Helper()
					ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
					defer cancel()
					out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
					command := "<command>"
					if len(args) > 1 {
						command = strings.Join(args[:len(args)-1], " ")
					}
					if err != nil || !strings.HasPrefix(string(out), "Usage: agent-bus "+command+" [options]\n") {
						t.Fatalf("stall release did not forward CLI help: %v, %q", err, out)
					}
				}
			}
			path := filepath.Join(dir, releaseExecutable())
			relative, err := x.workspacePath(dir)
			if err != nil {
				t.Fatal(err)
			}
			// An invalid address exercises the arm without opening a socket.
			disarm, err := armReleaseStall(x.workspace, relative, tc.mode, "invalid")
			if err != nil {
				t.Fatal(err)
			}
			defer disarm()
			assertForward(t, path, tc.bypass)
			out, err := exec.CommandContext(t.Context(), path, tc.matching...).CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(out), "stall release barrier failed") {
				t.Fatalf("selected command did not claim the arm: %v, %q", err, out)
			}
			source := installTestBinding(t, x, "helper.dir").(string)
			if _, err := os.Stat(filepath.Join(source, "stall.arm")); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("stall arm was not consumed: %v", err)
			}
			assertForward(t, path, tc.matching)
		})
	}
}

func TestInstallStallKeepsRollbackArmOutsideRelease(t *testing.T) {
	x := installTestExecutor(t)
	dir := filepath.Join("install root", "releases", "release")
	source := filepath.Join(releaseFixtureDir, filepath.Base(dir))
	for _, path := range []string{dir, source} {
		if err := x.workspace.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := x.workspace.WriteFile(filepath.Join(dir, "stall.arm"), []byte("armed"), 0600); err != nil {
		t.Fatal(err)
	}
	disarm, err := armReleaseStall(x.workspace, dir, "probe", "invalid")
	if err != nil {
		t.Fatal(err)
	}
	defer disarm()
	entries, err := fs.ReadDir(x.workspace.FS(), filepath.ToSlash(dir))
	if err != nil || len(entries) != 0 {
		t.Fatalf("arming polluted the previous release: %v, %v", entries, err)
	}
	if mode, err := x.workspace.ReadFile(filepath.Join(source, "stall.arm")); err != nil || string(mode) != "probe" {
		t.Fatalf("source fixture was not armed for the rollback probe: %q, %v", mode, err)
	}
}

func TestInstallStallChecksApplyMarkersInFixture(t *testing.T) {
	x := installTestExecutor(t)
	dir := filepath.Join("install root", "releases", "release")
	source := filepath.Join(releaseFixtureDir, filepath.Base(dir))
	if err := x.workspace.MkdirAll(source, 0700); err != nil {
		t.Fatal(err)
	}
	if err := x.workspace.WriteFile(filepath.Join(source, "stall.pid"), []byte("123"), 0600); err != nil {
		t.Fatal(err)
	}
	disarm, err := armReleaseStall(x.workspace, dir, "migrate", "invalid")
	if err == nil {
		disarm()
		t.Fatal("arming accepted an existing fixture marker")
	}
}

func TestInstallRunUntilMarker(t *testing.T) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		var socket *os.SyscallError
		if errors.As(err, &socket) && (socket.Syscall == "socket" || socket.Syscall == "bind") &&
			(errors.Is(socket, syscall.EPERM) || errors.Is(socket, syscall.EACCES) ||
				(runtime.GOOS == "windows" && errors.Is(socket, syscall.Errno(10013)))) {
			t.Skipf("loopback socket permission denied: %v", err)
		}
		t.Fatal(err)
	}
	listener.Close()

	for _, operation := range []string{"apply", "rollback"} {
		t.Run(operation, func(t *testing.T) {
			testInstallMarker(t, operation)
		})
	}
}

func testInstallMarker(t *testing.T, operation string) {
	t.Helper()
	x := installTestExecutor(t)
	useInstallTestCLI(t, x)
	dir := stagedInstallHelper(t, x, "stall", operation == "rollback")
	source := installTestBinding(t, x, "helper.dir").(string)
	flags := []string{"controller", "migrate", "--wp06-test-forward"}
	if operation == "rollback" {
		flags = append(flags, "--journal")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	done := make(chan struct{})
	var actionErr error
	installerPID := filepath.Join(x.tmp, "installer.pid")
	marker := filepath.Join(dir, "stall.pid")
	args := map[string]any{
		"actor": "operator", "argv": []string{"agent-bus", "install", operation, "--wp06-test-installer", installerPID, "--install-root", filepath.Dir(filepath.Dir(dir))},
		"marker": marker, "into": "stall",
	}
	step := testSteps(t, "["+installTestStep(t, "run_until_marker", args)+"]")[0]
	go func() {
		actionErr = x.runStep(ctx, step, step.Raw, "/steps/0")
		close(done)
	}()
	defer func() {
		cancel()
		<-done
	}()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	var installer *os.Process
	for installer == nil {
		raw, err := os.ReadFile(installerPID)
		if err == nil {
			pid, err := strconv.Atoi(string(raw))
			if err == nil {
				installer, err = os.FindProcess(pid)
				if err != nil {
					t.Fatal(err)
				}
				break
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			t.Fatal("installer did not publish its PID")
		case <-done:
			t.Fatalf("marker action ended before the installer started: %v", actionErr)
		case <-tick.C:
		}
	}
	defer installer.Release()
	if operation == "apply" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if _, _, err := copyReleaseArtefact(filepath.Join(source, releaseExecutable()), filepath.Join(dir, releaseExecutable())); err != nil {
			t.Fatal(err)
		}
	}
	path := pointAtInstallHelper(t, dir)
	// An armed invocation for the other phase must still forward.
	otherFlags := []string{"controller", "migrate", "--wp06-test-forward"}
	if operation == "apply" {
		otherFlags = append(otherFlags, "--plan")
	}
	assertInstallStallForward(t, path, otherFlags)
	helper := exec.CommandContext(ctx, path, flags...)
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = helper.Process.Kill()
		_ = helper.Wait()
	}()
	<-done
	if actionErr != nil {
		t.Fatal(actionErr)
	}
	var exit *exec.ExitError
	if err := helper.Wait(); !errors.As(err, &exit) {
		t.Fatalf("helper was not terminated at the barrier: %v", err)
	}
	if runtime.GOOS == "windows" {
		if exit.ExitCode() != 1 {
			t.Fatalf("unexpected helper termination: %v", exit)
		}
	} else if status, ok := exit.Sys().(syscall.WaitStatus); !ok || status.Signal() != syscall.SIGKILL {
		t.Fatalf("helper did not die from SIGKILL: %v", exit)
	}
	fixtureMarker := filepath.Join(source, "stall.pid")
	if installTestBinding(t, x, "stall.pid") != json.Number(strconv.Itoa(helper.Process.Pid)) ||
		installTestBinding(t, x, "stall.marker") != fixtureMarker ||
		strings.TrimSpace(string(fixtureFile(t, fixtureMarker))) != strconv.Itoa(helper.Process.Pid) {
		t.Fatal("marker action did not report the terminated helper PID")
	}
	for _, name := range []string{"stall.arm", "stall.addr", "stall.pid", "stall.ready"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("stall left %s in the installed release: %v", name, err)
		}
	}
	if installer.Pid == helper.Process.Pid {
		t.Fatal("installer and helper must be separate processes")
	}
	if runtime.GOOS == "windows" {
		exited := make(chan error, 1)
		go func() {
			_, err := installer.Wait()
			exited <- err
		}()
		select {
		case err := <-exited:
			if err != nil {
				t.Fatal(err)
			}
		case <-ctx.Done():
			t.Fatal("installer PID survived the marker action")
		}
	} else {
		if err := installer.Signal(syscall.Signal(0)); !errors.Is(err, os.ErrProcessDone) && !errors.Is(err, syscall.ESRCH) {
			t.Fatalf("installer PID was not reaped: %v", err)
		}
	}
	assertInstallStallForward(t, path, flags)
}

func pointAtInstallHelper(t *testing.T, release string) string {
	t.Helper()
	root := filepath.Dir(filepath.Dir(release))
	if err := platform.SwapPointer(root, "current", filepath.Join("releases", filepath.Base(release))); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(root, "current", releaseExecutable())
}

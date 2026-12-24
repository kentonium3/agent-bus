package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
	"golang.org/x/sys/windows"
)

func TestInstallACLWindows(t *testing.T) {
	a := newSmokeAllocation(t, serviceSmokeEnv(t), "")
	auditWindowsApply(t, a)
	release := filepath.Join("releases", filepath.Base(a.pointer(t)))
	digest := fileHash(t, a.head)
	retained := filepath.Join("installer", fmt.Sprintf("%x", digest[:6]), installBinaryName())
	auditInstall := func(stage string, more ...string) {
		t.Helper()
		auditWindowsTree(t, stage, "install", a.rootDir, "current",
			append([]string{".agent-bus-test-allocation", "install.lock", "install-pointer.json", "current",
				"journal", "installer", release, filepath.Join(release, "release.json"),
				filepath.Join(release, installBinaryName())}, more...)...)
	}
	auditBus := func(stage string, more ...string) {
		t.Helper()
		auditWindowsTree(t, stage, "bus", a.root, "",
			append([]string{".agent-bus-test-allocation", platform.StoreLockFile, "store.db",
				"endpoint.json", "trust-root.crt", "tls-server.crt", "tls-server.private", "operator.bearer"}, more...)...)
	}
	auditInstall("install", retained)
	auditBus("controller configure")
	requireACLJournal(t, a.rootDir, "install.apply", "")

	provider := os.Getenv("AGENT_BUS_ACL_PROVIDER_BIN")
	if !filepath.IsAbs(provider) {
		t.Fatal("the Windows ACL rehearsal requires the CI provider fixture")
	}
	wakeDir := filepath.Join(filepath.Dir(a.rootDir), "wake")
	wake := filepath.Join(wakeDir, "private", "wake.json")
	a.run(t, a.head, contract.CodeOK, "install", "configure",
		"--origin", origin, "--hat", hat, "--machine", "example-operator",
		"--trust-root-file", filepath.Join(a.root, "trust-root.crt"),
		"--operator-bearer-file", filepath.Join(a.root, "operator.bearer"), "--connect", a.listen,
		"--provider-program", provider, "--wake-config", wake)
	var configDir string
	for _, entry := range a.env {
		if home, found := strings.CutPrefix(entry, "XDG_CONFIG_HOME="); found {
			configDir = filepath.Join(home, "agent-bus")
		}
	}
	if configDir == "" {
		t.Fatal("the ACL rehearsal did not allocate a client config directory")
	}
	auditConfig := func(stage string) {
		t.Helper()
		auditWindowsTree(t, stage, "client", filepath.Dir(configDir), "", "agent-bus",
			filepath.Join("agent-bus", "client.json"), filepath.Join("agent-bus", "bearers.json"),
			filepath.Join("agent-bus", "bearers.json.lock"))
		auditWindowsTree(t, stage, "wake", wakeDir, "", "private", filepath.Join("private", "wake.json"))
	}
	auditConfig("install configure")
	auditWakeRefusals(t, a, wake)

	scope := []string{"--install-root", a.rootDir, "--root", a.root}
	a.requireAllocation(t)
	a.run(t, a.head, contract.CodeOK, "install", "register", "--install-root", a.rootDir, "--root", a.root)
	record := filepath.Join("units", a.unit+".json")
	task := filepath.Join("units", a.unit+".xml")
	auditWindowsTree(t, "register", "install", a.rootDir, "current", record)
	a.control(t, "start", contract.CodeOK)
	a.requireReady(t)
	auditWindowsTree(t, "start", "install", a.rootDir, "current", record, task)
	auditBus("start", "controller.run")
	a.countWrongMethod(t)
	if a.counter(t, "codes.method_not_allowed") != 1 {
		t.Fatal("the provisioned operator could not verify the counted request")
	}
	auditWindowsStop(t, a)
	auditBus("graceful stop", installCarryFile)
	requireACLAbsent(t, a.root, "controller.run", "controller.stop")

	auditFailedRelease(t, a)
	repairWindowsACL(t, a, configDir)
	auditInstall("repair")
	auditConfig("repair")

	keep := []string{"store.db", "operator.bearer", "endpoint.json"}
	expected := make(map[string][32]byte, len(keep))
	for _, name := range keep {
		expected[name] = fileHash(t, filepath.Join(a.root, name))
	}
	remove := append([]string{"install", "remove"}, scope...)
	var preview struct {
		Plan struct{ Digest string }
	}
	decodeData(t, a.run(t, a.head, contract.CodeOK, remove...), &preview)
	if !digestPattern.MatchString(preview.Plan.Digest) {
		t.Fatal("expected the scoped removal approval")
	}
	var result struct {
		OperationID string `json:"operation_id"`
	}
	decodeData(t, a.run(t, a.head, contract.CodeOK, append(remove, "--approve", preview.Plan.Digest, "--yes")...), &result)
	if result.OperationID == "" {
		t.Fatal("scoped removal did not return its journal ID")
	}
	requireACLAbsent(t, a.rootDir, record, task)
	ctx, cancel := context.WithTimeout(t.Context(), platform.PowerShellTimeout+2*time.Second)
	defer cancel()
	if status, err := a.manager.Active(ctx, a.unit); err != nil || status.State != service.Absent {
		t.Fatal("scoped removal did not remove the allocated task")
	}
	auditInstall("scoped remove", retained)
	auditBus("scoped remove", installCarryFile)
	auditConfig("scoped remove")
	requireACLJournal(t, a.rootDir, "install.remove", result.OperationID)
	for _, name := range keep {
		if fileHash(t, filepath.Join(a.root, name)) != expected[name] {
			t.Fatalf("scoped removal changed bus/%s", name)
		}
	}
}

func auditWindowsApply(t *testing.T, a *smokeAllocation) {
	t.Helper()
	installer := os.Getenv("AGENT_BUS_ACL_INSTALLER_BIN")
	if !filepath.IsAbs(installer) {
		t.Fatal("the Windows ACL rehearsal requires the CI installer fixture")
	}
	root := filepath.Join(physicalTempDir(t), "install")
	r := installRehearsal{rootDir: root}
	release := r.release(t, "0.4.0", storage.CurrentFormat, a.head)
	args := approvedACLApply(t, a, root, release)
	interrupt := func(point string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
		defer cancel()
		cmd := a.command(ctx, installer, append(args, "--json")...)
		cmd.Env = append(cmd.Env, "AGENT_BUS_TEST_APPLY_CHECKPOINT="+point)
		// The checkpoint exits without unwinding the publication cleanup.
		if err := cmd.Run(); err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 42 {
			t.Fatalf("%s: apply did not exit at the checkpoint", point)
		}
	}

	interrupt("before publish installer")
	copyStage := requireACLTemp(t, root, "installer", ".copy-")
	auditWindowsTree(t, "installer publication", "install", root, "current",
		"installer", copyStage, filepath.Join(copyStage, installBinaryName()))
	if err := os.RemoveAll(filepath.Join(root, copyStage)); err != nil {
		t.Fatal("could not clear the interrupted installer copy fixture")
	}

	interrupt("before publish release")
	releaseStage := requireACLTemp(t, root, "releases", ".staging-")
	id := strings.TrimPrefix(filepath.Base(releaseStage), ".staging-")
	journal := filepath.Join("journal", id+".json")
	digest := fileHash(t, installer)
	retained := filepath.Join("installer", fmt.Sprintf("%x", digest[:6]), installBinaryName())
	auditWindowsTree(t, "interrupted apply", "install", root, "current",
		"install.lock", "installer", filepath.Dir(retained), retained, "journal", journal, "releases",
		releaseStage, filepath.Join(releaseStage, "release.json"), filepath.Join(releaseStage, installBinaryName()))
	var open installJournal
	if json.Unmarshal(readRehearsalFile(t, filepath.Join(root, journal)), &open) != nil ||
		open.Operation != "install.apply" || open.State != "open" {
		t.Fatal("interrupted apply did not leave an open journal")
	}
	requireACLAbsent(t, root, "current", filepath.Join("releases", release.id))

	a.run(t, filepath.Join(root, retained), contract.CodeOK, args...)
	published := filepath.Join("releases", release.id)
	auditWindowsTree(t, "resumed apply", "install", root, "current",
		"install.lock", "current", "install-pointer.json", "installer", filepath.Dir(retained), retained, "journal", journal,
		"releases", published, filepath.Join(published, "release.json"), filepath.Join(published, installBinaryName()))
	requireACLAbsent(t, root, releaseStage)
	requireACLJournal(t, root, "install.apply", id)
	r.assertPointer(t, release, a.head)
}

func requireACLTemp(t *testing.T, root, parent, prefix string) string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(root, parent, prefix+"*"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("%s publication: found %d temporary entries, want 1", parent, len(paths))
	}
	info, err := os.Lstat(paths[0])
	if err != nil || !info.IsDir() {
		t.Fatalf("%s publication: expected a temporary directory", parent)
	}
	return filepath.Join(parent, filepath.Base(paths[0]))
}

// Audit stable relative names and compare the junction's own DACL without following it.
func auditWindowsTree(t *testing.T, stage, label, root, junction string, required ...string) {
	t.Helper()
	seen := make(map[string]int)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		check := platform.CheckOwnerOnly
		if rel == junction {
			check = platform.CheckPointerOwnerOnly
		}
		entryLabel := windowsACLPathLabel(rel)
		if check(path) != nil {
			t.Fatalf("%s: owner-only DACL check failed for %s/%s", stage, label, entryLabel)
		}
		seen[rel]++
		t.Logf("ACL %s: %s/%s", stage, label, entryLabel)
		if rel == junction && entry.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatalf("%s: could not enumerate %s ACL paths", stage, label)
	}
	for _, name := range required {
		if seen[name] != 1 {
			t.Fatalf("%s: checked %s/%s %d times, want 1", stage, label, windowsACLPathLabel(name), seen[name])
		}
	}
}

// Keep discovered names out of test output, including unexpected walk entries.
func windowsACLPathLabel(name string) string {
	name = filepath.ToSlash(name)
	switch name {
	case ".", ".agent-bus-test-allocation", "install.lock", "install-pointer.json", "current",
		"journal", "installer", "releases", "units", platform.StoreLockFile, "store.db",
		"endpoint.json", "trust-root.crt", "tls-server.crt", "tls-server.private", "operator.bearer",
		"agent-bus", "agent-bus/client.json", "agent-bus/bearers.json", "agent-bus/bearers.json.lock",
		"private", "private/wake.json", "controller.run", "controller.stop", installCarryFile,
		"release.json", "agent-bus.exe":
		return name
	}

	parent, entry, _ := strings.Cut(name, "/")
	switch parent {
	case "units":
		switch filepath.Ext(entry) {
		case ".json":
			return "units/<allocated-unit>.json"
		case ".xml":
			return "units/<allocated-unit>.xml"
		}
	case "journal":
		return "journal/<operation>.json"
	case "installer":
		if strings.HasPrefix(entry, ".copy-") {
			return "installer/<copy>"
		}
		return "installer/<retained>"
	case "releases":
		if strings.HasPrefix(entry, ".staging-") {
			return "releases/<staging>"
		}
		return "releases/<release>"
	}
	return "<entry>"
}

func requireACLJournal(t *testing.T, root, operation, id string) {
	t.Helper()
	dir := filepath.Join(root, "journal")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal("could not list ACL rehearsal journals")
	}
	for _, entry := range entries {
		if id != "" && entry.Name() != id+".json" {
			continue
		}
		var journal installJournal
		raw := readRehearsalFile(t, filepath.Join(dir, entry.Name()))
		if json.Unmarshal(raw, &journal) == nil && journal.Operation == operation &&
			journal.State == "closed" && journal.Result == contract.CodeOK {
			return
		}
	}
	t.Fatalf("expected a closed %s journal", operation)
}

func requireACLAbsent(t *testing.T, root string, names ...string) {
	t.Helper()
	for _, name := range names {
		if _, err := os.Lstat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be absent", windowsACLPathLabel(name))
		}
	}
}

// auditWindowsStop checks the owner-only DACL of a published controller.stop.
// The controller claims the request by renaming it within one 500 ms poll, so
// the published name can live for less than a millisecond. Not seeing it is
// not a DACL result: the controller is started again and the stop repeated.
// A check that ran and failed is never retried.
func auditWindowsStop(t *testing.T, a *smokeAllocation) {
	t.Helper()
	for attempt := 1; attempt <= 3; attempt++ {
		if attempt > 1 {
			a.control(t, "start", contract.CodeOK)
			a.requireReady(t)
		}
		err := sampleWindowsStop(t, a, attempt == 1) // TEMP #189 forced miss on attempt 1 only
		if err == nil {
			t.Log("ACL graceful stop: bus/controller.stop")
			return
		}
		if !os.IsNotExist(err) {
			t.Fatalf("graceful stop: the published controller.stop failed the owner-only check (%s)",
				windowsStopFailure(err))
		}
		t.Logf("graceful stop: controller.stop was claimed before it was sampled (attempt %d)", attempt)
	}
	t.Fatal("graceful stop: could not observe the published controller.stop")
}

// sampleWindowsStop runs one graceful stop and checks controller.stop while
// it is published. It returns a not-exist error when the file was never seen.
// The check opens the file for READ_CONTROL and FILE_READ_ATTRIBUTES only.
// Windows leaves those rights out of its sharing checks, so the sampler can
// neither block the publishing rename or the controller's claim nor be
// refused because of them. That makes it safe to sample with no pause.
func sampleWindowsStop(t *testing.T, a *smokeAllocation, forceMiss bool) error {
	t.Helper()
	stop := filepath.Join(a.root, "controller.stop")
	done, checked := make(chan struct{}), make(chan error, 1)
	go func() {
		if forceMiss { // TEMP #189 forced miss: look only after the stop has finished
			<-done
		}
		for {
			err := platform.CheckOwnerOnly(stop)
			if !os.IsNotExist(err) {
				checked <- err
				return
			}
			select {
			case <-done:
				checked <- os.ErrNotExist
				return
			default:
			}
		}
	}()
	func() {
		defer close(done)
		a.stop(t)
	}()
	return <-checked
}

// windowsStopFailure names the failed step and the error class, never the
// path. The step is "open" when the file could not be opened and "check
// owner-only access" when it was opened and its owner, type or DACL is wrong.
func windowsStopFailure(err error) string {
	op, class := "unknown step", "other error"
	var failed *os.PathError
	if errors.As(err, &failed) {
		op = failed.Op
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		class = fmt.Sprintf("errno %d", uintptr(errno))
	} else if errors.Is(err, fs.ErrPermission) {
		class = "permission"
	}
	return op + ": " + class
}

func approvedACLApply(t *testing.T, a *smokeAllocation, root string, release rehearsalRelease) []string {
	t.Helper()
	flags := []string{"--install-root", root, "--source", release.dir, "--sha256", release.pin}
	var preview struct {
		Plan struct{ Digest string }
	}
	decodeData(t, a.run(t, a.head, contract.CodeOK, append([]string{"install", "plan"}, flags...)...), &preview)
	if !digestPattern.MatchString(preview.Plan.Digest) {
		t.Fatal("expected approval for the ACL release fixture")
	}
	args := append([]string{"install", "apply"}, flags...)
	return append(args, "--approve", preview.Plan.Digest, "--yes")
}

func auditFailedRelease(t *testing.T, a *smokeAllocation) {
	t.Helper()
	release := a.release(t, "0.5.0", storage.CurrentFormat, a.head)
	args := approvedACLApply(t, a, a.rootDir, release)
	artifact := filepath.Join(release.dir, installBinaryName())
	raw := readRehearsalFile(t, artifact)
	raw[0] ^= 1
	if err := os.WriteFile(artifact, raw, 0700); err != nil {
		t.Fatal("could not damage the ACL release fixture")
	}
	a.run(t, a.head, contract.CodeStagingFailed, args...)

	releases := filepath.Join(a.rootDir, "releases")
	failed, err := filepath.Glob(filepath.Join(releases, ".failed-*"))
	if err != nil || len(failed) != 1 {
		t.Fatal("expected one quarantined release")
	}
	auditWindowsTree(t, "quarantined stage", "failed release", failed[0], "", "release.json", installBinaryName())
}

func repairWindowsACL(t *testing.T, a *smokeAllocation, config string) {
	t.Helper()
	for _, path := range []string{a.rootDir, config, filepath.Join(config, "bearers.json")} {
		widenWindowsDACL(t, path)
		if platform.CheckOwnerOnly(path) == nil {
			t.Fatal("the widened DACL passed the owner-only check")
		}
	}
	a.run(t, a.head, contract.CodeOK, "install", "repair", "--install-root", a.rootDir)
	target := filepath.Join(a.rootDir, "unexpected-junction")
	if err := platform.SwapPointer(a.rootDir, filepath.Base(target), filepath.Join("releases", filepath.Base(a.pointer(t)))); err != nil {
		t.Fatal("could not create the unexpected junction control")
	}
	defer os.Remove(target)
	if platform.CheckOwnerOnly(target) == nil {
		t.Fatal("ordinary owner-only checking accepted a junction")
	}
	a.run(t, a.head, contract.CodeProtectedPathUnsafe, "install", "repair", "--install-root", a.rootDir)
}

func widenWindowsDACL(t *testing.T, path string) {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal("could not read fixture owner")
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		t.Fatal("fixture has no usable owner")
	}
	loose, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + owner.String() + ")(A;;FR;;;WD)")
	if err != nil {
		t.Fatal("could not build loose DACL")
	}
	dacl, _, err := loose.DACL()
	if err != nil {
		t.Fatal("could not read loose DACL")
	}
	if windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil) != nil {
		t.Fatal("could not widen the fixture DACL")
	}
}

// E1 owns the Windows wake boundary: unsafe paths and busy must never mutate it.
func auditWakeRefusals(t *testing.T, a *smokeAllocation, protected string) {
	t.Helper()
	original := readRehearsalFile(t, protected)
	for _, command := range []string{"configure", "print"} {
		for _, risk := range []string{"protected-file-accepted", "permissive-file-refused", "reparse-file-refused", "permissive-parent-refused", "junction-parent-refused", "busy-replacement-unchanged"} {
			t.Run(command+"/"+risk, func(t *testing.T) {
				root := physicalTempDir(t)
				parent := filepath.Join(root, "private")
				if err := platform.CreateOwnerOnlyDir(parent); err != nil {
					t.Fatal("could not create private wake parent")
				}
				wake := filepath.Join(parent, "wake.json")
				raw := original
				if risk == "busy-replacement-unchanged" {
					var cfg struct {
						Servers map[string]map[string]any `json:"mcpServers"`
					}
					if json.Unmarshal(raw, &cfg) != nil {
						t.Fatal("could not decode wake fixture")
					}
					cfg.Servers["agent-bus"]["command"] = filepath.Join(parent, "other-bus.exe")
					var err error
					raw, err = json.Marshal(cfg)
					if err != nil {
						t.Fatal("could not encode replacement fixture")
					}
				}
				if command == "print" {
					// launch print never uses the current directory; give it a recorded workspace (D101).
					var cfg map[string]any
					if json.Unmarshal(raw, &cfg) != nil {
						t.Fatal("could not decode wake fixture")
					}
					cfg["workspace"] = root
					var err error
					if raw, err = json.Marshal(cfg); err != nil {
						t.Fatal("could not encode workspace fixture")
					}
				}
				if err := platform.WriteAtomic(wake, raw, 0600); err != nil {
					t.Fatal("could not write protected wake fixture")
				}
				code, refusedPath := contract.CodeUnsafeLocation, wake
				switch risk {
				case "protected-file-accepted":
					code = contract.CodeUnchanged
				case "permissive-file-refused":
					widenWindowsDACL(t, wake)
				case "reparse-file-refused":
					if os.Remove(wake) != nil || platform.SwapPointer(parent, "wake.json", ".") != nil {
						t.Fatal("could not create wake reparse fixture")
					}
					defer os.Remove(wake)
				case "permissive-parent-refused":
					widenWindowsDACL(t, parent)
					refusedPath = parent
				case "junction-parent-refused":
					if os.Rename(parent, filepath.Join(root, "target")) != nil || platform.SwapPointer(root, "private", "target") != nil {
						t.Fatal("could not create wake parent junction")
					}
					defer os.Remove(parent)
					refusedPath = parent
				case "busy-replacement-unchanged":
					code = contract.CodeBusy
					path, err := windows.UTF16PtrFromString(wake)
					if err != nil {
						t.Fatal("could not encode locked wake path")
					}
					handle, err := windows.CreateFile(path, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
					if err != nil {
						t.Fatal("could not hold wake without share-delete")
					}
					defer windows.CloseHandle(handle)
				}
				args := []string{"launch", "print", "--wake-config", wake}
				if command == "configure" {
					args = []string{"install", "configure", "--wake-config", wake,
						"--origin", origin, "--hat", hat, "--machine", "example-operator",
						"--trust-root-file", filepath.Join(a.root, "trust-root.crt"), "--connect", a.listen}
				}
				ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
				defer cancel()
				cmd := a.command(ctx, a.head, append(args, "--json")...)
				out, _ := cmd.Output()
				if cmd.ProcessState == nil {
					t.Fatal("wake command did not complete")
				}
				reply := checkReply(t, "wake ACL", args[0]+"."+args[1], nil, out, cmd.ProcessState.ExitCode(), contract.ExitCode(code), code)
				if code == contract.CodeUnsafeLocation {
					var data struct{ Role, Path string }
					decodeData(t, reply, &data)
					if data.Role != "wake_config" || data.Path != platform.ToContractPath(refusedPath) {
						t.Fatal("unsafe wake refusal did not name the refused path")
					}
				}
				if code == contract.CodeBusy {
					var retry struct {
						Seconds int `json:"retry_after_seconds"`
					}
					if json.Unmarshal(out, &retry) != nil || retry.Seconds != 1 {
						t.Fatal("busy wake refusal has no bounded retry")
					}
					if !bytes.Equal(readRehearsalFile(t, wake), raw) {
						t.Fatal("busy wake replacement changed the destination")
					}
				}
			})
		}
	}
}

package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

func TestInstallStatusLinger(t *testing.T) {
	root := tempInstallRoot(t)
	options, _ := rollbackApplyOptions(t, root, "", "1.0.0", 3)
	prior := readStatusLinger
	t.Cleanup(func() { readStatusLinger = prior })
	for _, pending := range []bool{false, true} {
		if pending {
			crash := errors.New("after approval")
			useApplyCheckpoint(t, func(point string) error {
				if point == "after approved" {
					return crash
				}
				return nil
			})
			_, err := applyRelease(t.Context(), options, nil)
			if !errors.Is(err, crash) {
				t.Fatalf("did not leave an open operation: %v", err)
			}
		}
		for _, tc := range []struct {
			info *service.LingerInfo
			err  error
		}{
			{info: &service.LingerInfo{Enabled: true, Command: "loginctl enable-linger example"}},
			{info: &service.LingerInfo{Enabled: false, Command: "loginctl enable-linger example"}},
			{err: os.ErrNotExist},
		} {
			calls := 0
			readStatusLinger = func() (*service.LingerInfo, error) {
				calls++
				return tc.info, tc.err
			}
			result, err := installStatus(t.Context(), options, nil)
			data := result.Data
			if pending {
				data = assertReleaseRefusal(t, err, contract.CodeUpdateIncomplete).Data
			} else {
				maintenanceOK(t, err)
				if result.Code != contract.CodeOK {
					t.Fatalf("status result = %s", result.Code)
				}
			}
			raw, err := json.Marshal(data)
			maintenanceOK(t, err)
			var fields map[string]json.RawMessage
			maintenanceOK(t, json.Unmarshal(raw, &fields))
			if runtime.GOOS != "linux" || tc.info == nil {
				if _, present := fields["linger"]; present || runtime.GOOS != "linux" && calls != 0 {
					t.Fatal("status exposed linger without a verified Linux account")
				}
				continue
			}
			var got service.LingerInfo
			maintenanceOK(t, json.Unmarshal(fields["linger"], &got))
			if got != *tc.info || calls != 1 {
				t.Fatal("status did not report linger")
			}
		}
	}
}

// The retained copy of this executable re-enters the real command parser and
// handlers without test flags. Only the release's health probe is a fixture.
func TestMain(m *testing.M) {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--interrupt-install-after-pointer" {
		applyCheckpoint = func(point string) error {
			if point == "after pointer" {
				os.Exit(42)
			}
			return nil
		}
		args = args[1:]
	}
	if len(args) > 0 && args[0] == "install" {
		runInstallChild = applyFixtureChild
		os.Exit(cli.MainWithHandlers(args, os.Stdin, os.Stdout, os.Stderr, Handlers()))
	}
	os.Exit(m.Run())
}

func TestStatusResumesThroughRetainedInstallerWithCurrentRemoved(t *testing.T) {
	root, err := normalizedInstallRoot(filepath.Join(t.TempDir(), "install root"))
	maintenanceOK(t, err)
	options, plan := rollbackApplyOptions(t, root, "", "1.0.0", 3)
	executable, err := os.Executable()
	maintenanceOK(t, err)
	args, err := applyArgs(root, options)
	maintenanceOK(t, err)
	initial := exec.CommandContext(t.Context(), executable,
		append([]string{"--interrupt-install-after-pointer"}, args...)...)
	output, err := initial.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 42 {
		t.Fatalf("apply did not stop after publishing current: %v\n%s", err, output)
	}
	assertApplyPointer(t, root, plan.Release.ID)
	dir, err := platform.OpenPublicationDir(root)
	maintenanceOK(t, err)
	defer dir.Close()
	maintenanceOK(t, dir.RemoveDurably(currentPointer))
	assertApplyPointer(t, root, "")

	entry, err := findOpenJournal(root)
	maintenanceOK(t, err)
	if entry == nil {
		t.Fatal("missing interrupted apply journal")
	}
	retained, err := platform.FromContractPath(entry.Resume.Executable)
	maintenanceOK(t, err)
	if filepath.Dir(filepath.Dir(retained)) != filepath.Join(root, "installer") {
		t.Fatalf("resume executable is outside the retained installer directory: %s", retained)
	}
	working := t.TempDir()
	for _, action := range []string{"status", "verify"} {
		cmd := exec.CommandContext(t.Context(), retained, "install", action, "--install-root", root, "--json")
		cmd.Dir = working
		output, err := cmd.CombinedOutput()
		if !errors.As(err, &exit) || exit.ExitCode() != 3 {
			t.Fatalf("%s did not report interruption: %v\n%s", action, err, output)
		}
		var reply struct {
			Code contract.Code
			Data struct {
				Resume      resumeCommand
				OperationID string `json:"operation_id"`
			}
		}
		maintenanceOK(t, json.Unmarshal(output, &reply))
		if reply.Code != contract.CodeUpdateIncomplete || reply.Data.OperationID != entry.OperationID ||
			!reflect.DeepEqual(reply.Data.Resume, entry.Resume) {
			t.Fatalf("%s returned wrong recovery data: %s", action, output)
		}
		if action == "status" {
			args = []string{"sh", "-c", reply.Data.Resume.Command}
			if runtime.GOOS == "windows" {
				args = []string{"powershell", "-NoProfile", "-Command", reply.Data.Resume.Command}
			}
		}
	}
	assertApplyPointer(t, root, "")
	resume := exec.CommandContext(t.Context(), args[0], args[1:]...)
	resume.Dir = working
	output, err = resume.CombinedOutput()
	if err != nil {
		t.Fatalf("status command did not resume: %v\n%s", err, output)
	}
	assertApplyPointer(t, root, plan.Release.ID)
	closed, err := readJournal(root, entry.OperationID)
	maintenanceOK(t, err)
	if closed.State != "closed" || closed.Result == nil || *closed.Result != contract.CodeOK {
		t.Fatalf("resume did not finish the original operation: %+v", closed)
	}
}

func TestRemoveStatusResumesScopedRemoval(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("systemd adapter runner fixture")
	}
	priorLinger := readStatusLinger
	readStatusLinger = func() (*service.LingerInfo, error) { return nil, nil }
	t.Cleanup(func() { readStatusLinger = priorLinger })
	root, bus, other := tempInstallRoot(t), applyStore(t, 3), applyStore(t, 3)
	t.Setenv("AGENT_BUS_TEST_UNIT_PREFIX", serviceTestPrefix)
	writeRemoveFixture(t, filepath.Join(root, ".agent-bus-test-allocation"), serviceTestPrefix)
	unit, err := controllerUnit(root, bus)
	maintenanceOK(t, err)
	config := t.TempDir()
	file := filepath.Join(config, "systemd", "user", unit.Name+".service")
	content, err := service.Render(runtime.GOOS, unit)
	maintenanceOK(t, err)
	writeRemoveFixture(t, file, string(content))
	record := service.Record{SchemaVersion: 1, Unit: unit.Name, Manager: "systemd",
		File: file, Exec: unit.Exe, ContentSHA256: releaseDigest(content),
		InstallRoot: platform.ToContractPath(root), BusRoot: platform.ToContractPath(bus), RegisteredAt: "2026-12-02T12:00:00.000Z"}
	maintenanceOK(t, service.WriteRecord(root, record))
	otherUnit, err := controllerUnit(root, other)
	maintenanceOK(t, err)
	otherRecord := record
	otherRecord.Manager, otherRecord.Unit, otherRecord.BusRoot = service.NoManager, otherUnit.Name, platform.ToContractPath(other)
	otherRecord.File, otherRecord.ContentSHA256 = "", ""
	maintenanceOK(t, service.WriteRecord(root, otherRecord))
	for _, path := range []string{bus, other} {
		raw, err := marshalEndpoint(endpoint{SchemaVersion: 1, Hat: "example", Origin: "https://bus.example.test",
			Listen: "localhost:12345", TrustRoot: filepath.Join(path, "ca.crt"),
			Certificate: filepath.Join(path, "server.crt"), PrivateKey: filepath.Join(path, "server.key")})
		maintenanceOK(t, err)
		writeRemoveFixture(t, filepath.Join(path, "endpoint.json"), string(raw))
		writeRemoveFixture(t, filepath.Join(path, operatorBearer), "operator bearer")
		writeRemoveFixture(t, filepath.Join(path, "server.key"), "private key")
		writeRemoveFixture(t, filepath.Join(path, "snapshots", "retained"), "snapshot")
	}
	configDir := filepath.Join(t.TempDir(), "client")
	local := cli.NewLocal(configDir, t.TempDir())
	writeRemoveFixture(t, local.ConfigFile(), "client config")
	before := map[string]string{}
	for _, base := range []string{bus, other, configDir} {
		maintenanceOK(t, filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			raw, err := os.ReadFile(path)
			before[path] = string(raw)
			return err
		}))
	}

	// Simulate the manager without starting a process.
	present, owned := true, true
	state := service.Inactive
	mutations := 0
	useControllerRunner(t, func(_ context.Context, _ string, args, _ []string) ([]byte, int, error) {
		switch args[1] {
		case "show-environment":
			return []byte("XDG_CONFIG_HOME=" + config), 0, nil
		case "show":
			if !present {
				return []byte("LoadState=not-found"), 1, nil
			}
			if strings.HasPrefix(args[3], "ExecStart,") {
				exe := unit.Exe
				if !owned {
					exe += ".foreign"
				}
				return fmt.Appendf(nil, "FragmentPath=%s\nExecStart={ path=%s ; argv[]=%q \"controller\" \"run\" \"--root\" %q ; }\n",
					file, exe, exe, bus), 0, nil
			}
			return fmt.Appendf(nil, "LoadState=loaded\nActiveState=%s", state), 0, nil
		case "disable":
			mutations++
			return nil, 0, nil
		case "stop":
			mutations++
			state = service.Inactive
			return nil, 0, nil
		case "daemon-reload":
			mutations++
			present = false
			return nil, 0, nil
		default:
			return nil, 1, os.ErrInvalid
		}
	})
	opts := map[string]string{"install-root": root, "root": bus}
	opts["approve"], opts["yes"] = approveRemove(t, opts, nil), "true"
	state = service.Active
	_, err = removeApproved(t.Context(), opts, nil)
	assertReleaseRefusal(t, err, contract.CodeApprovalStale)
	if mutations != 0 || state != service.Active {
		t.Fatal("stale approval mutated the newly started controller")
	}
	assertRemoveAbsent(t, filepath.Join(root, journalDir))
	delete(opts, "approve")
	opts["approve"] = approveRemove(t, opts, nil)

	writeRemoveFixture(t, file, "edited unit")
	_, err = removeApproved(t.Context(), opts, nil)
	assertReleaseRefusal(t, err, contract.CodeUnsafeLocation)
	if mutations != 0 || state != service.Active {
		t.Fatal("changed unit file reached a manager mutation")
	}
	assertRemoveAbsent(t, filepath.Join(root, journalDir))
	assertRemoveAbsent(t, filepath.Join(root, "installer"))
	writeRemoveFixture(t, file, string(content))

	owned = false
	_, err = removeApproved(t.Context(), opts, nil)
	assertReleaseRefusal(t, err, contract.CodeBusy)
	owned = true
	if mutations != 0 {
		t.Fatal("foreign controller reached a manager mutation")
	}
	pauseRemoval(t, "after remove "+filepath.Base(file), opts)

	_, err = installStatus(t.Context(), opts, nil)
	pending := assertReleaseRefusal(t, err, contract.CodeUpdateIncomplete)
	raw, err := json.Marshal(pending.Data)
	maintenanceOK(t, err)
	var status struct {
		Operation string
		Scope     string
		Effects   []string
		Removed   []removalTarget
		Resume    resumeCommand
	}
	maintenanceOK(t, json.Unmarshal(raw, &status))
	entry, err := findOpenJournal(root)
	maintenanceOK(t, err)
	if entry == nil || status.Operation != removeOperation || status.Scope != "suite" ||
		!reflect.DeepEqual(status.Effects, []string{"controller", "unit"}) ||
		!reflect.DeepEqual(status.Removed, []removalTarget{removeTarget("unit", file)}) ||
		!reflect.DeepEqual(status.Resume, entry.Resume) {
		t.Fatalf("unexpected scoped removal status: %s", raw)
	}
	var output bytes.Buffer
	exit := cli.MainWithHandlers(status.Resume.Argv, nil, &output, io.Discard, cli.Handlers{
		removeOperation: func(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
			return removeApproved(ctx, options, nil)
		},
	})
	if exit != 0 || mutations != 3 {
		t.Fatalf("resume exit %d, manager mutations %d, output %s", exit, mutations, output.String())
	}
	closed, err := readJournal(root, entry.OperationID)
	maintenanceOK(t, err)
	if closed.State != "closed" {
		t.Fatal("scoped journal was not closed")
	}
	var steps [][2]string
	for _, step := range closed.Steps {
		steps = append(steps, [2]string{step.Name, step.Outcome})
	}
	wantSteps := [][2]string{
		{"approved", "ok"},
		{"controller_stopping", "pending"}, {"controller_stopped", "ok"},
		{"unit_removing", "pending"}, {"unit_removed", "ok"},
		{"registration_removing", "pending"}, {"registration_removed", "ok"},
	}
	if !reflect.DeepEqual(steps, wantSteps) {
		t.Fatalf("scoped removal steps = %v, want %v", steps, wantSteps)
	}
	assertRemoveAbsent(t, file)
	got, err := service.ReadRecord(root, otherUnit.Name)
	maintenanceOK(t, err)
	if got == nil || *got != otherRecord {
		t.Fatal("other suite registration changed")
	}
	for path, content := range before {
		assertRemoveFile(t, path, content)
	}
}

package install

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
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

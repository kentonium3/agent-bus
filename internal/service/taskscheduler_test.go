package service

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func taskStep(script, out string, code int) runnerStep {
	return runnerStep{[]string{"-NoProfile", "-NonInteractive", "-Command", script}, out, code}
}

func TestTaskSchedulerStates(t *testing.T) {
	for _, tc := range []struct {
		name, output string
		exit         int
		want         State
	}{
		{"running", "Running\r\n", 0, Active},
		{"queued", "Queued\r\n", 0, Activating},
		{"ready", "Ready\r\n", 0, Inactive},
		{"disabled", "Disabled\r\n", 0, Inactive},
		{"not found", leakMarker, taskNotFound, Absent},
		{"unrecognized", leakMarker, 0, Unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := fakeManager(t, "windows", taskStep(taskActive, tc.output, tc.exit))
			want := Status{State: tc.want}
			if got, err := m.Active(context.Background(), testUnitName); err != nil || got != want {
				t.Fatalf("status = %+v, want %+v", got, want)
			}
		})
	}
}

// mockedCmdletLimit replaces the 60 s product limit in the test below, which
// checks how exit codes are translated and claims nothing about how long
// PowerShell takes. Each call starts a new powershell.exe, and one is suspected
// of passing 60 s on a loaded runner (#383). Three minutes still ends a hung
// call as a failure of this test, inside go test's package limit. The product's
// 60 s cap is checked by schedulerCall.
const mockedCmdletLimit = 3 * time.Minute

// TEMPORARY (#383 red-first): holds the first PowerShell call past the 60 s
// product limit. Removed in the last commit of this change.
var forcedDelay383 = "[System.Threading.Thread]::Sleep(65000); "

func TestTaskSchedulerLookupTranslatesMockedCmdletErrors(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("requires Windows PowerShell to execute the mocked cmdlets")
	}
	const mock = `
$PSModuleAutoLoadingPreference = 'None'
function Get-ScheduledTask {
    [CmdletBinding()] param([string]$TaskPath, [string]$TaskName)
    $failure = [System.Management.Automation.ErrorRecord]::new(
        [System.Exception]::new('mock lookup failure'), $env:AGENT_BUS_TEST_LOOKUP_ERROR,
        [System.Management.Automation.ErrorCategory]::NotSpecified, $null)
    $PSCmdlet.ThrowTerminatingError($failure)
}
function Unregister-ScheduledTask { exit 99 }
`
	// Appended to the two result failures below, so a recurrence shows which
	// call was slow and what it returned (#383).
	const calls = ": active state=%v err=%v took=%s; remove err=%v took=%s; XML copy present=%t"
	for _, tc := range []struct {
		id      string
		missing bool
	}{
		{"CmdletizationQuery_NotFound", true},
		{"HRESULT 0x80070002", true},
		{"HRESULT 0x80070005", false},
		{"HRESULT 0x80041315", false},
	} {
		t.Run(tc.id, func(t *testing.T) {
			m := testManager(t, "windows", func(ctx context.Context, program string, args, env []string) ([]byte, int, error) {
				assertManagerProgram(t, "windows", program)
				if len(args) != 4 || args[0] != "-NoProfile" || args[1] != "-NonInteractive" ||
					args[2] != "-Command" || (args[3] != taskActive && args[3] != taskRemove && args[3] != taskProbe) {
					t.Fatal("unexpected PowerShell invocation")
				}
				delay := forcedDelay383
				forcedDelay383 = ""
				return runTaskPowerShell(ctx, program, append(args[:3:3], delay+mock+args[3]),
					append(env, "AGENT_BUS_TEST_LOOKUP_ERROR="+tc.id))
			})
			scheduler, ok := m.(*taskScheduler)
			if !ok {
				t.Fatal("windows manager is not the task scheduler")
			}
			scheduler.timeout = mockedCmdletLimit
			ctx := context.Background()
			u := managerUnit(t)
			file := taskXMLPath(u)
			if err := os.Mkdir(filepath.Dir(file), 0700); err != nil || os.WriteFile(file, []byte("fixture"), 0600) != nil {
				t.Fatal("could not write XML copy fixture")
			}
			forced383 := forcedDelay383 != ""
			start := time.Now()
			status, activeErr := m.Active(ctx, u.Name)
			activeTook := time.Since(start)
			start = time.Now()
			removeErr := m.Remove(ctx, u.Name, file)
			removeTook := time.Since(start)
			_, statErr := os.Stat(file)
			if tc.missing {
				if status.State != Absent || activeErr != nil || removeErr != nil || !errors.Is(statErr, os.ErrNotExist) {
					t.Fatalf("missing task did not report absent and remove the XML copy"+calls,
						status.State, activeErr, activeTook, removeErr, removeTook, statErr == nil)
				}
			} else if status.State != Unknown || activeErr == nil || removeErr == nil || statErr != nil {
				t.Fatalf("lookup failure did not propagate and preserve the XML copy"+calls,
					status.State, activeErr, activeTook, removeErr, removeTook, statErr == nil)
			} else if tc.id == "HRESULT 0x80070005" &&
				(activeErr.Error() != "powershell.exe exit 1 (access_denied)" ||
					removeErr.Error() != "powershell.exe exit 1 (access_denied)") {
				t.Fatal("lookup failure did not expose the redacted access-denied diagnostic")
			}
			if forced383 && activeTook < 65*time.Second {
				t.Fatalf("forced #383 delay was not applied: active took %s", activeTook)
			}
			if tc.id == "HRESULT 0x80070005" {
				var refusal *contract.Refusal
				if !errors.As(m.Available(ctx), &refusal) || refusal.Code != contract.CodeServiceUnavailable {
					t.Fatal("scheduler probe did not return the expected refusal")
				}
				data, ok := refusal.Data.(map[string]any)
				if !ok || len(data) != 4 || data["manager"] != "task_scheduler" ||
					data["reason"] != "scheduler_unavailable" || data["exit_code"] != 1 || data["detail"] != "access_denied" {
					t.Fatal("scheduler probe did not return the expected redacted diagnostic")
				}
			}
		})
	}
	if forcedDelay383 != "" {
		t.Fatal("forced #383 delay was never used")
	}
}

func TestTaskSchedulerAvailability(t *testing.T) {
	m := fakeManager(t, "windows", taskStep(taskProbe, leakMarker, 0), taskStep(taskProbe, leakMarker, 7))
	ctx := context.Background()
	if err := m.Available(ctx); err != nil {
		t.Fatal("successful scheduler probe refused")
	}
	assertManagerRefusal(t, m.Available(ctx), contract.CodeServiceUnavailable,
		map[string]string{"manager": "task_scheduler", "reason": "scheduler_unavailable"})
}

func TestTaskSchedulerCommandReadback(t *testing.T) {
	u := Unit{
		Name: testUnitName, Exe: `C:\agent bus\current\agent-bus.exe`,
		BusRoot: `C:\a bus’s root\`,
	}
	output := u.Exe + "\r\n" + `controller run --root "C:\a bus’s root\\"` + "\r\n"
	m := fakeManager(t, "windows", taskStep(taskRegistered, output, 0))
	assertReadback(t, m, u)
}

func TestTaskSchedulerStartStopOrder(t *testing.T) {
	for _, tc := range []struct {
		name, script, first, second string
		run                         func(Manager, context.Context, string) error
	}{
		{"start", taskStart, "Enable-ScheduledTask", "Start-ScheduledTask", Manager.Start},
		{"stop", taskStop, "Disable-ScheduledTask", "Stop-ScheduledTask", Manager.Stop},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := strings.Index(tc.script, tc.first)
			second := strings.Index(tc.script, tc.second)
			if first < 0 || second <= first {
				t.Fatal("task commands are missing or out of order")
			}
			ctx := context.Background()
			if err := tc.run(fakeManager(t, "windows", taskStep(tc.script, leakMarker, 0)), ctx, testUnitName); err != nil {
				t.Fatal("task operation failed")
			}
			// The fake models the second cmdlet failing after the first completed.
			if err := tc.run(fakeManager(t, "windows", taskStep(tc.script, leakMarker, 7)), ctx, testUnitName); err == nil ||
				err.Error() != "powershell.exe exit 7" {
				t.Fatal("task operation failure was not returned")
			}
		})
	}
}

func TestTaskSchedulerRegisterAndFreshRemoval(t *testing.T) {
	for _, exit := range []int{0, taskNotFound} {
		name := "registered task"
		if exit == taskNotFound {
			name = "already absent"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("AGENT_BUS_TEST_UNRELATED", leakMarker)
			taskNameKey, taskXMLKey := "AGENT_BUS_TASK_NAME", "AGENT_BUS_TASK_XML"
			if runtime.GOOS == "windows" {
				taskNameKey, taskXMLKey = strings.ToLower(taskNameKey), strings.ToLower(taskXMLKey)
			}
			t.Setenv(taskNameKey, leakMarker)
			t.Setenv(taskXMLKey, leakMarker)
			u := managerUnit(t)
			parent, err := filepath.EvalSymlinks(u.InstallRoot)
			if err != nil {
				t.Fatal("could not resolve the install parent")
			}
			u.InstallRoot = filepath.Join(parent, "install’s root")
			if err := platform.CreateOwnerOnlyDir(u.InstallRoot); err != nil {
				t.Fatal("could not create the fresh install root")
			}
			u.BusRoot = filepath.Join(u.InstallRoot, "bus’s root")
			u.SID = "S-1-5-21-1000"
			file := taskXMLPath(u)
			content, err := Render("windows", u)
			if err != nil {
				t.Fatal("could not render task fixture")
			}
			if bytes.Contains(content, []byte(leakMarker)) {
				t.Fatal("inherited environment value reached the rendered task XML")
			}
			const registerFromFile = `Register-ScheduledTask -TaskPath '\' -TaskName $env:AGENT_BUS_TASK_NAME -Xml (Get-Content -LiteralPath $env:AGENT_BUS_TASK_XML -Raw) -Force | Out-Null`
			if taskRegister != taskPreamble+registerFromFile || strings.Contains(taskPreamble, "env:") {
				t.Fatal("registration must pass the published XML directly to the task cmdlet")
			}
			wantXML := EncodeTaskFile(content)
			register := schedulerCall(t, taskRegister, u.Name, file, 0, func() {
				data, err := os.ReadFile(file)
				if err != nil || !bytes.Equal(data, wantXML) {
					t.Fatal("task was registered before publishing the UTF-16LE XML")
				}
			})
			ctx := context.Background()
			recordFile, err := register.Register(ctx, u, content)
			if err != nil || recordFile != file {
				t.Fatal("XML copy was not registered at the expected path")
			}
			remove := schedulerCall(t, taskRemove, u.Name, "", exit, func() {
				if _, err := os.Stat(file); err != nil {
					t.Fatal("XML copy removed before unregistering")
				}
			})
			if err := remove.Remove(ctx, u.Name, recordFile); err != nil {
				t.Fatal("a fresh adapter failed to remove the task")
			}
			if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("XML copy still exists after cleanup")
			}
			retry := schedulerCall(t, taskRemove, u.Name, "", taskNotFound, func() {})
			if err := retry.Remove(ctx, u.Name, recordFile); err != nil {
				t.Fatal("repeated cleanup failed for the absent task and XML copy")
			}
		})
	}
}

func schedulerCall(t *testing.T, script, name, file string, exit int, check func()) Manager {
	t.Helper()
	called := false
	t.Cleanup(func() {
		if !called {
			t.Error("expected one scheduler call")
		}
	})
	return testManager(t, "windows", func(ctx context.Context, program string, args, env []string) ([]byte, int, error) {
		assertManagerProgram(t, "windows", program)
		if called {
			t.Fatal("unexpected additional scheduler call")
		}
		called = true
		if !slices.Equal(args, taskStep(script, "", 0).args) || strings.Contains(script, name) ||
			(file != "" && strings.Contains(script, file)) {
			t.Fatal("scheduler command is not constant")
		}
		for _, arg := range args {
			if strings.Contains(arg, leakMarker) {
				t.Fatal("inherited environment value reached a PowerShell argument")
			}
		}
		if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) <= 20*time.Second || time.Until(deadline) > 60*time.Second {
			t.Fatal("scheduler call did not receive the 60-second cap")
		}
		cmd := exec.Cmd{Env: env}
		effective := cmd.Environ()
		if !slices.Contains(effective, "AGENT_BUS_TEST_UNRELATED="+leakMarker) ||
			!slices.Contains(effective, "AGENT_BUS_TASK_NAME="+name) ||
			!slices.Contains(effective, "AGENT_BUS_TASK_XML="+file) {
			t.Fatal("scheduler did not inherit the marker and override its task settings")
		}
		for _, entry := range effective {
			key, value, _ := strings.Cut(entry, "=")
			if value == leakMarker && (strings.EqualFold(key, "AGENT_BUS_TASK_NAME") || strings.EqualFold(key, "AGENT_BUS_TASK_XML")) {
				t.Fatal("scheduler inherited stale task settings")
			}
		}
		check()
		return []byte(leakMarker), exit, nil
	})
}

func TestTaskSchedulerRejectsMismatchedXMLPath(t *testing.T) {
	m := fakeManager(t, "windows")
	u := managerUnit(t)
	path := filepath.Join(u.InstallRoot, "units", "other.xml")
	if err := m.Remove(context.Background(), u.Name, path); err == nil {
		t.Fatal("task cleanup accepted another unit’s XML path")
	}
}

func TestTaskSchedulerRejectsPercentPath(t *testing.T) {
	m := fakeManager(t, "windows")
	u := managerUnit(t)
	u.BusRoot += "%"
	var errPath *ErrUnrepresentable
	if _, err := m.Register(context.Background(), u, nil); !errors.As(err, &errPath) ||
		errPath.Reason != "unrepresentable_path" {
		t.Fatal("scheduler registration accepted a percent path")
	}
}

func TestTaskSchedulerRemoveVerifiedUnit(t *testing.T) {
	for _, scenario := range []string{"present", "absent", "lost reply", "foreign command", "changed XML"} {
		t.Run(scenario, func(t *testing.T) {
			content := []byte("owned task XML")
			root, bus, rec := removalFixture(t, "task_scheduler", content)
			rec.File = filepath.Join(root, "units", rec.Unit+".xml")
			if scenario != "absent" {
				prepareUnitFileParent(t, rec.File)
				body := content
				if scenario == "changed XML" {
					body = []byte("edited XML")
				}
				writeServiceFixture(t, rec.File, EncodeTaskFile(body))
			}
			var steps []runnerStep
			switch scenario {
			case "present", "foreign command":
				exe := rec.Exec
				if scenario == "foreign command" {
					exe += "-foreign"
				}
				steps = append(steps, taskStep(taskActive, "Disabled", 0),
					taskStep(taskRegistered, exe+"\r\ncontroller run --root "+quoteWindowsArg(bus)+"\r\n", 0))
				if scenario == "present" {
					steps = append(steps, taskStep(taskRemove, "", 0))
				}
			case "absent", "lost reply":
				steps = append(steps, taskStep(taskActive, "", taskNotFound))
			}
			err := RemoveUnit(t.Context(), fakeManager(t, "windows", steps...), root, rec)
			_, statErr := os.Lstat(rec.File)
			if scenario == "foreign command" || scenario == "changed XML" {
				if err == nil || statErr != nil {
					t.Fatal("foreign task or XML was removed")
				}
			} else if err != nil || !errors.Is(statErr, os.ErrNotExist) {
				t.Fatal("verified removal did not finish")
			}
		})
	}
}

func TestTaskSchedulerRemovalRechecksFileIdentity(t *testing.T) {
	content := []byte("owned task XML")
	root, bus, rec := removalFixture(t, "task_scheduler", content)
	rec.File = filepath.Join(root, "units", rec.Unit+".xml")
	prepareUnitFileParent(t, rec.File)
	encoded := EncodeTaskFile(content)
	writeServiceFixture(t, rec.File, encoded)
	unregistered := false
	m := testManager(t, "windows", func(_ context.Context, _ string, args, _ []string) ([]byte, int, error) {
		switch args[len(args)-1] {
		case taskActive:
			return []byte("Disabled"), 0, nil
		case taskRegistered:
			return []byte(rec.Exec + "\r\ncontroller run --root " + quoteWindowsArg(bus)), 0, nil
		case taskRemove:
			unregistered = true
			writeServiceFixture(t, rec.File, encoded)
			return nil, 0, nil
		default:
			t.Fatal("unexpected task operation")
			return nil, 1, nil
		}
	})
	if err := RemoveUnit(t.Context(), m, root, rec); err == nil || !unregistered {
		t.Fatal("removal did not detect the replaced XML copy")
	}
	if raw, err := os.ReadFile(rec.File); err != nil || !bytes.Equal(raw, encoded) {
		t.Fatal("replacement XML copy was not preserved")
	}
}

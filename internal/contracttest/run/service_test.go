package run

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const serviceMarkerText = "AB_SECRET_MARKER_6b"

type fakeServiceManager struct {
	calls, mutations int
	fail             bool
	config           string
	target           string
}

func (f *fakeServiceManager) run(_ context.Context, capture bool, _ []string, _ string, args ...string) ([]byte, error) {
	f.calls++
	for _, op := range []string{"disable", "stop", "bootout", "daemon-reload"} {
		if slices.Contains(args, op) {
			f.mutations++
			if op != "daemon-reload" && args[len(args)-1] != f.target {
				return nil, errors.New(serviceMarkerText)
			}
		}
	}
	raw := []byte(serviceMarkerText + "\n")
	if f.fail {
		return raw, errors.New("stderr: " + serviceMarkerText)
	}
	if capture && slices.Contains(args, "show-environment") {
		raw = append(raw, []byte("XDG_CONFIG_HOME="+f.config+"\n")...)
	}
	if capture && slices.Contains(args, "show") {
		raw = append(raw, []byte("ActiveState=active\n")...)
	}
	return raw, nil
}

func serviceTestAllocation(t *testing.T, f *fakeServiceManager) (*executor, *serviceAllocation) {
	t.Helper()
	t.Setenv("AGENT_BUS_SERVICE_SMOKE", "1")
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv(runtimeVariable, "/example/runtime")
	s := newServiceRun(t.Context(), "linux", f.run)
	a, outcome, reason := s.allocate()
	if a == nil {
		t.Fatalf("expected service allocation, got %s: %s", outcome, reason)
	}
	tmp, err := makeWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(tmp) })
	root, err := os.OpenRoot(tmp)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return &executor{tmp: tmp, workspace: root, service: a, cli: "agent-bus"}, a
}

func TestServiceOptInBeforeSetup(t *testing.T) {
	t.Setenv("AGENT_BUS_SERVICE_SMOKE", "1")
	t.Setenv("GITHUB_ACTIONS", "")
	var step model.Step
	if err := json.Unmarshal([]byte(`{"supported":"service:ci-only","cli":{"actor":"operator","argv":["agent-bus"]}}`), &step); err != nil {
		t.Fatal(err)
	}
	pkg := &model.Package{Suites: []*model.Suite{{Vectors: []model.Vector{{ID: "service", Steps: []model.Step{step}}}}}}
	fake := &fakeServiceManager{fail: true}
	report := runWithManager(t.Context(), pkg, Options{CLI: "unused"}, defaultRegistry(), fake.run)
	if report.Total != 1 || report.Pending != 1 || report.SetupError != "" ||
		report.Results[0].Outcome != CapabilityAbsent || report.Results[0].Reason != "opt-in" ||
		fake.calls != 0 || fake.mutations != 0 {
		t.Fatal("missing CI opt-in reached setup or the manager")
	}
}

func TestServiceCapabilityProbeOnceAndRedacted(t *testing.T) {
	t.Setenv("AGENT_BUS_SERVICE_SMOKE", "1")
	t.Setenv("GITHUB_ACTIONS", "true")
	for _, tc := range []struct{ goos, reason string }{
		{"linux", "no_user_manager"}, {"darwin", "gui_domain"},
		{"windows", "scheduler_unavailable: powershell.exe exit -1 (launch_failed)"},
	} {
		t.Run(tc.goos, func(t *testing.T) {
			t.Setenv("SystemRoot", t.TempDir())
			fake := &fakeServiceManager{fail: true}
			service := newServiceRun(t.Context(), tc.goos, fake.run)
			for range 2 {
				a, outcome, reason := service.allocate()
				if a != nil || outcome != CapabilityAbsent || reason != tc.reason {
					t.Fatal("probe did not return the expected typed capability absence")
				}
			}
			if fake.calls != 1 || fake.mutations != 0 {
				t.Fatal("probe ran more than once or mutated a manager")
			}
		})
	}
}

func TestServiceSchedulerEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SystemRoot", root)
	t.Setenv("AGENT_BUS_TEST_UNRELATED", serviceMarkerText)
	taskNameKey := "AGENT_BUS_TASK_NAME"
	if runtime.GOOS == "windows" {
		taskNameKey = strings.ToLower(taskNameKey)
	}
	t.Setenv(taskNameKey, serviceMarkerText)
	called := false
	s := newServiceRun(t.Context(), "windows", func(_ context.Context, _ bool, env []string, program string, _ ...string) ([]byte, error) {
		called = true
		cmd := exec.Cmd{Env: env}
		effective := cmd.Environ()
		if program != filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe") ||
			!slices.Contains(effective, "AGENT_BUS_TEST_UNRELATED="+serviceMarkerText) ||
			!slices.Contains(effective, "AGENT_BUS_TASK_NAME=fixture") ||
			slices.Contains(effective, taskNameKey+"="+serviceMarkerText) {
			t.Fatal("unexpected PowerShell executable or child environment")
		}
		return nil, nil
	})
	if _, err := s.scheduler(t.Context(), false, "fixture", "fixture"); err != nil || !called {
		t.Fatal("scheduler did not reach the manager")
	}
}

func TestServiceChildUsesHarnessTempDir(t *testing.T) {
	temp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("cannot resolve the custom temp directory")
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, temp)
	}
	t.Setenv("HARNESS_TEMP_TEST_UNRELATED", serviceMarkerText)

	x, _ := serviceTestAllocation(t, &fakeServiceManager{})
	if filepath.Dir(x.tmp) != temp {
		t.Fatal("workspace was not allocated under the custom temp directory")
	}
	cmd, err := x.command(t.Context(), "operator", nil, map[string]string{
		"TMPDIR": "other", "TMP": "other", "TEMP": "other",
	})
	if err != nil {
		t.Fatal("cannot construct the service-vector child")
	}
	want := map[string]string{"TMPDIR": temp}
	if runtime.GOOS == "windows" {
		want = map[string]string{"TMP": temp, "TEMP": temp}
	}
	for _, entry := range cmd.Env {
		name, value, _ := strings.Cut(entry, "=")
		switch name {
		case "TMPDIR", "TMP", "TEMP":
			if want[name] != value || value == "" {
				t.Fatal("child received an unexpected temp setting")
			}
			delete(want, name)
		case "HARNESS_TEMP_TEST_UNRELATED":
			t.Fatal("child inherited an unrelated parent setting")
		}
	}
	if len(want) != 0 {
		t.Fatal("child is missing a platform temp setting")
	}
}

func TestWindowsServiceCLIInheritsSchedulerEnvironment(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows service CLI environment")
	}
	t.Setenv("AGENT_BUS_TEST_UNRELATED", serviceMarkerText)
	t.Setenv("agent_bus_test_unit_prefix", serviceMarkerText)
	x, a := serviceTestAllocation(t, &fakeServiceManager{})
	cmd, err := x.command(t.Context(), "operator", []string{"install", "plan"}, nil)
	if err != nil {
		t.Fatal("cannot construct the Windows service-vector child")
	}
	effective := cmd.Environ()
	if !slices.Contains(effective, "AGENT_BUS_TEST_UNRELATED="+serviceMarkerText) ||
		!slices.Contains(effective, prefixVariable+"="+a.prefix) ||
		slices.Contains(effective, "agent_bus_test_unit_prefix="+serviceMarkerText) {
		t.Fatal("Windows service CLI did not inherit the runner environment with the guarded prefix")
	}
}

func TestServiceAllocationAndExactCleanup(t *testing.T) {
	fake := &fakeServiceManager{config: t.TempDir()}
	x, a := serviceTestAllocation(t, fake)
	if !regexp.MustCompile(`^agent-bus-test-[0-9a-f]{10}-$`).MatchString(a.prefix) {
		t.Fatal("unexpected allocation prefix shape")
	}
	bus, install := filepath.Join(x.tmp, "bus"), filepath.Join(x.tmp, "install")
	cmd, err := x.command(t.Context(), "operator", []string{
		"controller", "configure", "--root", bus,
	}, nil)
	if err != nil || cmd == nil {
		t.Fatal("cannot reserve configure root")
	}
	if _, err := os.Stat(filepath.Join(bus, serviceMarker)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("configure root must remain empty until the first manager command")
	}
	args := []string{"controller", "start", "--root", filepath.Join(x.tmp, "bus", "..", "bus"), "--install-root", install}
	extra := map[string]string{prefixVariable: "ignored", runtimeVariable: "/example/ignored"}
	cmd, err = x.command(t.Context(), "operator", args, extra)
	if err != nil || !slices.Contains(cmd.Env, prefixVariable+"="+a.prefix) {
		t.Fatal("guarded CLI did not receive the allocation prefix")
	}
	if runtime.GOOS == "linux" && !slices.Contains(cmd.Env, runtimeVariable+"="+a.runtimeDir) {
		t.Fatal("guarded CLI did not receive the harness runtime directory")
	}
	for _, root := range []string{bus, install} {
		file := filepath.Join(root, serviceMarker)
		value, err := os.ReadFile(file)
		if err != nil || string(value) != a.prefix || platform.CheckOwnerOnly(file) != nil {
			t.Fatal("marker content or ownership incorrect")
		}
		info, err := os.Stat(file)
		if err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
			t.Fatal("marker is not mode 0600")
		}
	}
	unit := serviceUnit{a.unitName(bus), bus, install}
	if !a.units[unit] {
		t.Fatal("cleanup target did not use the canonical bus path")
	}
	fake.target = unit.name + ".service"
	dir := filepath.Join(fake.config, "systemd", "user")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	exact := filepath.Join(dir, fake.target)
	sibling := filepath.Join(dir, a.prefix+"controller-000000000000.service")
	for _, file := range []string{exact, sibling} {
		if err := os.WriteFile(file, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.cleanup(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(exact); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("allocated unit file remains")
	}
	if _, err := os.Stat(sibling); err != nil || fake.mutations != 3 {
		t.Fatal("cleanup should disable and stop only the exact unit and reload once")
	}
	calls := fake.calls
	if err := a.cleanup(t.Context()); err != nil || fake.calls != calls {
		t.Fatal("final cleanup revisited an already removed unit")
	}
}

func TestServiceRejectsUnownedRootsAndNames(t *testing.T) {
	fake := &fakeServiceManager{}
	x, a := serviceTestAllocation(t, fake)
	bus, install := filepath.Join(x.tmp, "bus"), filepath.Join(x.tmp, "install")
	args := []string{"controller", "start", "--root", bus, "--install-root", install}
	if err := a.prepare(x, &exec.Cmd{Env: []string{}}, actorDirs{}, args); err == nil ||
		err.Error() != "harness error: missing child service prefix" || fake.mutations != 0 {
		t.Fatal("missing child prefix did not fail before mutations")
	}
	sibling, b := serviceTestAllocation(t, fake)
	siblingBus, siblingInstall := filepath.Join(sibling.tmp, "bus"), filepath.Join(sibling.tmp, "install")
	if _, err := sibling.command(t.Context(), "operator", []string{"controller", "start", "--root", siblingBus, "--install-root", siblingInstall}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := x.command(t.Context(), "operator", []string{"controller", "start", "--root", siblingBus, "--install-root", siblingInstall}, nil); !errors.Is(err, errServiceAllocation) {
		t.Fatal("sibling allocation was accepted")
	}
	if b.prefix == a.prefix {
		t.Fatal("independent service runs reused a prefix")
	}
	if _, err := x.command(t.Context(), "operator", args, nil); err != nil {
		t.Fatal(err)
	}
	forged := serviceUnit{a.prefix + "controller-000000000000", bus, install}
	if err := a.remove(t.Context(), forged); !errors.Is(err, errServiceAllocation) {
		t.Fatal("forged result name was accepted as a cleanup target")
	}
	outside := t.TempDir()
	if _, err := x.command(t.Context(), "operator", []string{"controller", "start", "--root", outside, "--install-root", install}, nil); !errors.Is(err, errServiceAllocation) {
		t.Fatal("unallocated root was accepted")
	}
	if _, err := os.Stat(filepath.Join(outside, serviceMarker)); !errors.Is(err, os.ErrNotExist) || fake.mutations != 0 {
		t.Fatal("an invalid target reached a marker write or a mutation")
	}
}

func TestServiceInspectionAndErrorsRedactManagerOutput(t *testing.T) {
	fake := &fakeServiceManager{config: t.TempDir()}
	x, a := serviceTestAllocation(t, fake)
	bus, install := filepath.Join(x.tmp, "bus"), filepath.Join(x.tmp, "install")
	if _, err := x.command(t.Context(), "operator", []string{"controller", "start", "--root", bus, "--install-root", install}, nil); err != nil {
		t.Fatal(err)
	}
	name := a.unitName(bus)
	if err := os.Mkdir(filepath.Join(install, "units"), 0700); err != nil {
		t.Fatal(err)
	}
	record, _ := json.Marshal(map[string]string{"unit": name})
	if err := os.WriteFile(filepath.Join(install, "units", name+".json"), record, 0600); err != nil {
		t.Fatal(err)
	}
	var step model.Step
	raw := fmt.Sprintf(`{"harness":{"action":"unit_inspect","args":{"root":%q,"install_root":%q,"expect":{"state":"active","record":{"unit":%q}}}}}`, bus, install, name)
	if err := json.Unmarshal([]byte(raw), &step); err != nil {
		t.Fatal(err)
	}
	if err := x.runStep(t.Context(), step, step.Raw, "/steps/0"); err != nil {
		t.Fatal(err)
	}
	fake.fail = true
	stepErr := x.runStep(t.Context(), step, step.Raw, "/steps/0")
	cleanupErr := a.cleanup(t.Context())
	if stepErr == nil || cleanupErr == nil {
		t.Fatal("manager failure did not fail the step and cleanup")
	}
	report := Report{Failed: 1, Total: 1, Results: []VectorResult{
		{ID: "service", Outcome: "failed", Reason: stepErr.Error()},
	}}
	wire, err := json.Marshal(report)
	if err != nil || strings.Contains(string(wire)+stepErr.Error()+cleanupErr.Error(), serviceMarkerText) {
		t.Fatal("manager output escaped into a report or diagnostic")
	}
}

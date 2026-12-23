package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestMachinePlanAndApplyForeignNone(t *testing.T) {
	root := tempInstallRoot(t)
	fakeUpdateManager(t, "systemd")
	bus := applyStore(t, storage.CurrentFormat)
	machineOfflineRegistration(t, root, bus)
	opts, plan := rollbackApplyOptions(t, root, "", "1.0.0", storage.CurrentFormat)
	f := &controllerFixture{bus: bus}
	f.holdStore(t)
	_, _, err := buildInstallPlan(t.Context(), opts)
	refusal := assertReleaseRefusal(t, err, contract.CodeBusy)
	if refusal.RetryAfter < 1 || refusal.Data.(map[string]string)["bus_root"] != platform.ToContractPath(bus) {
		t.Fatal("foreign controller refusal lost its retry hint or suite root")
	}
	refusal = applyRollbackAttempt(t, opts, contract.CodeBusy)
	if refusal.Data.(map[string]string)["reason"] != "controller_running" {
		t.Fatal("apply did not refuse the direct controller")
	}
	assertMachineNoJournal(t, root)
	assertApplyPointer(t, root, "")
	scoped, _, err := buildInstallPlan(t.Context(), map[string]string{
		"install-root": root, "source": opts["source"], "sha256": opts["sha256"], "root": applyStore(t, storage.CurrentFormat),
	})
	maintenanceOK(t, err)
	if len(scoped.Choices) != 1 || scoped.Choices[0].Number != 1 || scoped.Plan.Scope.Kind != "binary+store" {
		t.Fatal("foreign suite suppressed an independent scoped choice")
	}
	f.releaseStore()
	again, _, err := buildInstallPlan(t.Context(), opts)
	maintenanceOK(t, err)
	if again.Plan.Digest != plan.Digest {
		t.Fatal("removing the foreign controller did not restore the preview")
	}
}

type machineTestScheduler struct {
	*updateManager
	last time.Time
	stop func(string, service.Unit) error
}

func (m *machineTestScheduler) LastRun(context.Context, string) (time.Time, error) {
	return m.last, nil
}

func (m *machineTestScheduler) Active(ctx context.Context, name string) (service.Status, error) {
	unit := m.units[name]
	if _, err := os.Lstat(filepath.Join(unit.BusRoot, "controller.stop")); err == nil {
		if err := m.stop(name, unit); err != nil {
			return service.Status{}, err
		}
		m.states[name] = service.Inactive
	}
	status, err := m.updateManager.Active(ctx, name)
	status.PID = 0
	return status, err
}

func TestMachineApplySchedulerRequiresCorrelatedRun(t *testing.T) {
	root, m, fixtures := machineFixtures(t, "task_scheduler")
	stopFor, last := m.stopFor, time.Now().UTC().Truncate(time.Second)
	m.stopFor = nil // The simulated controller handles cleanup on a graceful stop.
	scheduler := &machineTestScheduler{updateManager: m, last: last, stop: func(name string, unit service.Unit) error {
		if err := os.Remove(filepath.Join(unit.BusRoot, "controller.stop")); err != nil {
			return err
		}
		return stopFor(name)
	}}
	controllerManager = func(string, service.Runner) (service.Manager, error) { return scheduler, nil }
	for _, f := range fixtures {
		maintenanceOK(t, writeServiceRun(f.bus, servicePriorRun))
		machineStatusFixture(t, f, "fixture-scheduler-operator")
	}
	opts, _ := rollbackApplyOptions(t, root, "", "1.0.0", storage.CurrentFormat)
	for _, tc := range []struct {
		state service.State
		at    time.Time
	}{
		{service.Activating, last},
		{service.Active, time.Time{}},
		{service.Active, last.Add(time.Minute)},
		{service.Active, last.Add(-time.Minute)},
	} {
		m.states[fixtures[0].name], scheduler.last = tc.state, tc.at
		refusal := applyRollbackAttempt(t, opts, contract.CodeBusy)
		if refusal.Data.(map[string]string)["reason"] != "controller_running" || len(m.mutations) != 0 {
			t.Fatal("uncorrelated task authorized effects")
		}
		assertMachineNoJournal(t, root)
	}
	m.states[fixtures[0].name], scheduler.last = service.Active, last
	applyFixture(t, opts, contract.CodeOK)
	validatedApplyJournal(t, root, contract.CodeOK)
}

func TestMachinePlanStorePreviewsKeepStoresUnchanged(t *testing.T) {
	root := tempInstallRoot(t)
	fakeUpdateManager(t, "systemd")
	useApplyChild(t, func(_ context.Context, _ string, args ...string) ([]byte, error) {
		if len(args) != 1 || args[0] != "--help" {
			t.Error("machine apply ran a store operation")
			return nil, os.ErrInvalid
		}
		return nil, nil
	})
	bus := applyStore(t, 2)
	snapshot := takeRestoreFixture(t, bus, bus)
	machineOfflineRegistration(t, root, bus)
	opts, plan := rollbackApplyOptions(t, root, "", "1.1.0", 3)
	wantCommand := func(p digestedPlan, args ...string) string {
		return cli.ShellCommand(filepath.Join(root, "releases", p.Release.ID, installedBinaryName()), args, runtime.GOOS == "windows")
	}
	if action := plan.Suites[0].Action; action["kind"] != "migrate" ||
		action["command"] != wantCommand(plan, "controller", "migrate", "--root", bus) {
		t.Fatal("missing exact migration preview")
	}
	checkNoStoreChanges := func(options map[string]string) {
		t.Helper()
		before, err := os.ReadFile(filepath.Join(bus, maintenanceDB))
		maintenanceOK(t, err)
		applyFixture(t, options, contract.CodeOK)
		after, err := os.ReadFile(filepath.Join(bus, maintenanceDB))
		maintenanceOK(t, err)
		if string(before) != string(after) {
			t.Fatal("machine apply modified store contents")
		}
	}
	checkNoStoreChanges(opts)
	editApplyStoreMeta(t, bus, func(meta *storage.Meta) { meta.FormatVersion = 3 })
	next, restorePlan := rollbackApplyOptions(t, root, "", "1.2.0", 2)
	if action := restorePlan.Suites[0].Action; action["kind"] != "restore" ||
		action["command"] != wantCommand(restorePlan, "controller", "restore", "--root", bus, "--snapshot", snapshot.name) {
		t.Fatal("missing exact restore preview for the eligible snapshot")
	}
	// Prepare a signed older source against an empty registry so planning it
	// there does not itself trip this install's version floor.
	old, _ := rollbackApplyOptions(t, tempInstallRoot(t), "", "1.0.0", 2)
	old["install-root"] = root
	_, _, err := buildInstallPlan(t.Context(), old)
	refusal := assertReleaseRefusal(t, err, contract.CodeDowngradeRefused)
	if refusal.Data.(map[string]any)["floor"] != plan.Release.Version {
		t.Fatal("compatible snapshot superseded the release-version floor")
	}
	checkNoStoreChanges(next)
}

func TestMachineApplyMissingRootChecksApprovalBeforeCreatingInstall(t *testing.T) {
	opts, _ := approvedApply(t, "")
	root := filepath.Join(opts["install-root"], "missing")
	opts["install-root"], opts["approve"] = root, strings.Repeat("a", 64)
	applyRollbackAttempt(t, opts, contract.CodeApprovalStale)
	if _, err := os.Lstat(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid approval created an install")
	}
}

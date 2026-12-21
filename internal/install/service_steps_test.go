package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type updateManager struct {
	service.Manager
	name              string
	states            map[string]service.State
	units             map[string]service.Unit
	mutations         []string
	start, stop       func() error
	startFor, stopFor func(string) error
}

func (m *updateManager) Name() string { return m.name }

func (*updateManager) Available(context.Context) error { return nil }

func (m *updateManager) Active(ctx context.Context, name string) (service.Status, error) {
	if m.Manager != nil && m.states[name] == service.Activating {
		return m.Manager.Active(ctx, name)
	}
	return service.Status{State: m.states[name], PID: 42}, nil
}

func (m *updateManager) Registered(_ context.Context, name string) (string, []string, error) {
	unit := m.units[name]
	return unit.Exe, []string{"controller", "run", "--root", unit.BusRoot}, nil
}

func (m *updateManager) Stop(_ context.Context, name string) error {
	m.mutations = append(m.mutations, "disable")
	if m.stop != nil {
		if err := m.stop(); err != nil {
			return err
		}
	}
	m.mutations = append(m.mutations, "stop")
	m.states[name] = service.Inactive
	if m.stopFor != nil {
		return m.stopFor(name)
	}
	if m.name == "launchd" {
		m.states[name] = service.Absent // launchd stop is bootout, which unloads the label
	}
	return nil
}

func (m *updateManager) Start(_ context.Context, name string) error {
	m.mutations = append(m.mutations, "enable", "start")
	m.states[name] = service.Active
	if m.startFor != nil {
		return m.startFor(name)
	}
	if m.start != nil {
		return m.start()
	}
	return nil
}

func fakeUpdateManager(t *testing.T, name string) *updateManager {
	t.Helper()
	m := &updateManager{name: name, states: map[string]service.State{}, units: map[string]service.Unit{}}
	prior := controllerManager
	controllerManager = func(string, service.Runner) (service.Manager, error) { return m, nil }
	t.Cleanup(func() { controllerManager = prior })
	return m
}

func recordUpdateUnit(t *testing.T, m *updateManager, root, bus string, state service.State) string {
	t.Helper()
	unit, err := service.ResolveUnitName(root, bus)
	maintenanceOK(t, err)
	exe := filepath.Join(root, currentPointer, installedBinaryName())
	rec := service.Record{
		SchemaVersion: 1, Unit: unit, Manager: m.Name(), BusRoot: platform.ToContractPath(bus),
		InstallRoot: platform.ToContractPath(root), File: filepath.Join(root, "unit"),
		Exec: exe, ContentSHA256: strings.Repeat("a", 64), RegisteredAt: contract.FormatTime(time.Now()),
	}
	maintenanceOK(t, service.WriteRecord(root, rec))
	m.states[unit] = state
	m.units[unit] = service.Unit{Exe: exe, BusRoot: bus}
	return unit
}

func newServiceApply(t *testing.T, format int, state service.State, manager string) (*updateManager, *controllerFixture, map[string]string, digestedPlan) {
	t.Helper()
	f := &controllerFixture{root: tempInstallRoot(t), bus: applyStore(t, format)}
	f.endpoint(t)
	m := fakeUpdateManager(t, manager)
	f.name = recordUpdateUnit(t, m, f.root, f.bus, state)
	stamp := stampOf(readApplyEvidence(t, f.bus))
	if state == service.Active {
		var ep endpoint
		raw, err := platform.ReadOwnerFile(filepath.Join(f.bus, "endpoint.json"))
		maintenanceOK(t, err)
		maintenanceOK(t, decodeMachine(raw, endpointShape, &ep))
		stamp.BusOrigin = ep.Origin
		editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) { meta.BusOrigin = ep.Origin })
		stamp = stampOf(readApplyEvidence(t, f.bus))
		useLiveReply(t, f.bus, stamp)
		f.holdStore(t)
	}
	maintenanceOK(t, writeServiceRun(f.bus, servicePriorRun))
	m.stop = func() error {
		if f.releaseStore != nil {
			f.releaseStore()
		}
		return nil // Keep the old run record to exercise the journaled baseline.
	}
	m.start = func() error {
		if !f.ready.Load() {
			return f.startRun(t, serviceNextRun)(t.Context())
		}
		return nil
	}
	useApplyChild(t, applyFixtureChild)
	// Like applyFixtureChild, the release writes format 3 unless the store is newer.
	opts, plan := rollbackApplyOptions(t, f.root, f.bus, "1.0.0", max(3, format))
	return m, f, opts, plan
}

func TestApplyPendingAndUnknown(t *testing.T) {
	for _, tc := range []struct {
		os, manager, output string
		state               service.State
	}{
		{"darwin", "launchd", "\tstate = waiting\n\tlast exit code = 7\n", service.Activating},
		{"linux", "systemd", "LoadState=loaded\nActiveState=activating\nSubState=auto-restart\n", service.Activating},
		{"darwin", "launchd", "", service.Unknown},
	} {
		t.Run(tc.manager+"/"+string(tc.state), func(t *testing.T) {
			m, f, opts, plan := newServiceApply(t, 3, tc.state, tc.manager)
			if tc.output != "" {
				adapter, err := service.ForOS(tc.os, func(context.Context, string, []string, []string) ([]byte, int, error) {
					return []byte(tc.output), 0, nil
				})
				maintenanceOK(t, err)
				m.Manager = adapter
			}
			got, err := applyRelease(t.Context(), opts, nil)
			if tc.state == service.Unknown {
				refusal := assertReleaseRefusal(t, err, contract.CodeServiceUnverified)
				if refusal.Data.(map[string]any)["action"] != "stop" || len(m.mutations) != 0 {
					t.Fatal("unknown unit was mutated")
				}
				assertApplyPointer(t, f.root, "")
				if _, err := os.Stat(filepath.Join(f.root, "releases")); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("unknown unit allowed release staging")
				}
				validatedApplyResponse(t, contract.RefusalEnvelope(applyOperation, refusal))
				validatedApplyJournal(t, f.root, contract.CodeServiceUnverified)
				return
			}
			maintenanceOK(t, err)
			if got.Code != contract.CodeOK || plan.Controller == nil || !slices.Equal(m.mutations, []string{"disable", "stop", "enable", "start"}) {
				t.Fatal("pending launch was not quiesced and restarted")
			}
			entry := validatedApplyJournal(t, f.root, contract.CodeOK)
			u := applySession{journal: entry}
			if u.step("controller_stopping").Outcome != "activating" || u.step("controller_stopped").Outcome != "unclean" {
				t.Fatal("unexpected stop intent or outcome")
			}
		})
	}
}

func TestApplyReplaysInterruptedDisable(t *testing.T) {
	m, f, opts, _ := newServiceApply(t, 3, service.Active, "systemd")
	stop := errors.New("interrupted during disable")
	normal := m.stop
	m.stop = func() error { panic(stop) }
	func() {
		defer func() {
			if recover() != stop {
				t.Error("controller stop did not reach disable")
			}
		}()
		_, _ = applyRelease(t.Context(), opts, nil)
	}()
	m.stop = normal
	applyFixture(t, opts, contract.CodeOK)
	if !slices.Equal(m.mutations, []string{"disable", "disable", "stop", "enable", "start"}) {
		t.Fatal("resume did not rerun the full stop sequence")
	}
	validatedApplyJournal(t, f.root, contract.CodeOK)
}

func TestApplyRejectsStaleReadinessRecord(t *testing.T) {
	m, f, opts, _ := newServiceApply(t, 3, service.Active, "systemd")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	m.start = func() error {
		f.holdStore(t)
		f.ready.Store(true)
		go func() {
			timer := time.NewTimer(750 * time.Millisecond)
			defer timer.Stop()
			select {
			case <-timer.C:
				cancel()
			case <-ctx.Done():
			}
		}()
		return nil // The only published run is still the old one.
	}
	_, err := applyRelease(ctx, opts, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeServiceUnverified)
	if refusal.Data.(map[string]any)["action"] != "start" {
		t.Fatal("stale run was not refused as unverified start")
	}
	validatedApplyResponse(t, contract.RefusalEnvelope(applyOperation, refusal))
	validatedApplyJournal(t, f.root, contract.CodeServiceUnverified)
	if _, err := os.Stat(filepath.Join(f.bus, "controller.run")); err != nil {
		t.Fatal("fixture did not retain the prior run")
	}
}

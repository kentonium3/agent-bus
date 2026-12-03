package install

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const serviceStepTimeout = 30 * time.Second

func recordedUnit(ctx context.Context, root, bus string, rec *service.Record) (service.Manager, service.Unit, service.State) {
	unit := service.Unit{Name: rec.Unit, Exe: filepath.Join(root, currentPointer, installedBinaryName()), BusRoot: bus, InstallRoot: root}
	if rec.Manager == "launchd" {
		unit.Log = filepath.Join(root, "logs", rec.Unit+".log")
	}
	name, err := service.ResolveUnitName(root, bus)
	if err != nil || name != rec.Unit || rec.BusRoot != platform.ToContractPath(bus) {
		return nil, unit, service.Unknown
	}
	m, err := controllerManager(runtime.GOOS, nil)
	if err != nil || m.Name() != rec.Manager {
		return nil, unit, service.Unknown
	}
	state, registered, err := ourUnit(ctx, m, unit, rec)
	if err == nil && state == service.Unknown && rec.Exec == unit.Exe {
		exe, args, readErr := m.Registered(ctx, rec.Unit)
		registered = readErr == nil && service.SameCommand(exe, args, unit.Exe, bus)
	}
	if err != nil || !registered {
		return nil, unit, service.Unknown
	}
	return m, unit, state
}

type suiteUpdate struct {
	*applySession
	bus, key   string
	controller *planController
}

func (u *applySession) scopedUnit() suiteUpdate {
	return suiteUpdate{u, u.busRoot, "", u.plan.Controller}
}

func (u suiteUpdate) step(name string) *journalStep {
	return u.journal.stepForBus(name, u.key)
}

func (u suiteUpdate) saveStep(step journalStep) error {
	step.BusRoot = u.key
	return u.applySession.saveStep(step)
}

func (u *applySession) stopOurController(ctx context.Context) error {
	return u.scopedUnit().stopOurController(ctx)
}

func (u suiteUpdate) updateUnit(ctx context.Context) (service.Manager, service.Unit, service.State) {
	p := u.controller
	bus := u.bus
	if resolved, err := filepath.EvalSymlinks(bus); err == nil {
		bus = resolved
	}
	rec, err := service.Lookup(u.root, bus)
	if err != nil || rec == nil || rec.Unit != p.Unit || rec.Manager != p.Manager {
		return nil, service.Unit{Name: p.Unit, Exe: u.executable(), BusRoot: bus, InstallRoot: u.root}, service.Unknown
	}
	return recordedUnit(ctx, u.root, bus, rec)
}

func (u suiteUpdate) stopOurController(ctx context.Context) error {
	unverified := &terminalDecision{code: contract.CodeServiceUnverified, reason: "stop"}
	if step := u.step("controller_stopped"); step != nil {
		if step.Outcome == "unverified" {
			return unverified
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
	defer cancel()
	intent := u.step("controller_stopping")
	m, unit, state := u.updateUnit(ctx)
	if m == nil || intent == nil && !serviceRunning(state) {
		return unverified
	}
	if intent == nil {
		if u.key == "" {
			u.journal.Effects = append(u.journal.Effects, "controller")
		}
		if err := u.saveStep(journalStep{Name: "controller_stopping", Outcome: string(state)}); err != nil {
			return err
		}
	}
	if err := applyCheckpoint("before controller stop"); err != nil {
		return err
	}
	deadline, _ := ctx.Deadline()
	stop := "forced"
	var err error
	if u.key != "" {
		m, unit, state = u.updateUnit(ctx)
		if m == nil || state == service.Unknown || !u.mayAct(ctx, m, unit) {
			return unverified
		}
	}
	if u.key != "" && intent != nil && !serviceRunning(state) {
		_, err = service.WaitStopped(ctx, m, unit.Name, unit.BusRoot, deadline)
	} else {
		stop, err = stopUpdateUnit(ctx, m, unit, deadline)
		if u.key != "" && err == nil {
			if stop == "unclean" {
				stop = "forced"
			}
		}
	}
	if err != nil {
		if u.key != "" {
			m, unit, state = u.updateUnit(ctx)
			if m != nil && state != service.Unknown && !serviceRunning(state) && probeServiceStoreLock(unit.BusRoot) == nil {
				if err := u.saveStep(journalStep{Name: "controller_stopped", Outcome: "unverified"}); err != nil {
					return err
				}
			}
		}
		return unverified
	}
	if err := u.saveStep(journalStep{Name: "controller_stopped", Outcome: stop}); err != nil {
		return err
	}
	return applyCheckpoint("after controller stopped")
}

func stopUpdateUnit(ctx context.Context, m service.Manager, unit service.Unit, deadline time.Time) (string, error) {
	if m.Name() == "task_scheduler" {
		// A queued task or a replay after clean shutdown may have no run
		// to address. Disabling and stopping still cancels pending retries.
		if run, err := service.ReadRun(unit.BusRoot); err == nil && run == nil {
			if err := m.Stop(ctx, unit.Name); err != nil {
				return "", err
			}
			_, err := service.WaitStopped(ctx, m, unit.Name, unit.BusRoot, deadline)
			return "forced", err
		}
	}
	stop, _, err := stopUnit(ctx, m, unit.Name, unit.BusRoot, deadline)
	return stop, err
}

func (u suiteUpdate) startOurController(ctx context.Context) error {
	if u.step("controller_started") != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
	defer cancel()
	m, unit, state := u.updateUnit(ctx)
	prior := "none"
	starting := u.step("controller_starting")
	if starting != nil {
		var ok bool
		prior, ok = strings.CutPrefix(starting.Outcome, "prior_run:")
		if !ok || prior == "" {
			return os.ErrInvalid
		}
	} else {
		run, readErr := service.ReadRun(unit.BusRoot)
		if readErr != nil {
			return u.recordControllerStarted(contract.CodeServiceUnverified, service.Observed{State: service.Unknown})
		}
		if run != nil {
			prior = run.RunID
		}
		if err := u.saveStep(journalStep{Name: "controller_starting", Outcome: "prior_run:" + prior}); err != nil {
			return err
		}
	}
	if err := applyCheckpoint("before controller start"); err != nil {
		return err
	}
	code := contract.CodeServiceUnverified
	observation := service.Observed{State: service.Unknown}
	if u.key != "" {
		m, unit, state = u.updateUnit(ctx)
		if m != nil && !u.mayAct(ctx, m, unit) {
			m = nil
		}
	}
	if m != nil {
		var baseline *string
		if prior != "none" {
			baseline = &prior
		}
		deadline, _ := ctx.Deadline()
		var err error
		if u.key != "" && starting != nil && serviceRunning(state) {
			observation, err = service.WaitReady(ctx, m, unit.Name, unit.BusRoot, baseline, deadline)
		} else {
			observation, err = startUnit(ctx, m, unit.Name, unit.BusRoot, baseline, deadline)
		}
		if err == nil {
			code = contract.CodeOK
		}
	}
	return u.recordControllerStarted(code, observation)
}

func (u suiteUpdate) recordControllerStarted(code contract.Code, observation service.Observed) error {
	if u.key == "" {
		u.journal.Effects = slices.DeleteFunc(u.journal.Effects, func(effect string) bool { return effect == "controller" })
	}
	outcome, _ := json.Marshal(observation)
	if err := u.saveStep(journalStep{Name: "controller_started", Code: &code, Outcome: string(outcome)}); err != nil {
		return err
	}
	return applyCheckpoint("after controller started")
}

func (u suiteUpdate) mayAct(ctx context.Context, m service.Manager, unit service.Unit) bool {
	err := probeServiceStoreLock(unit.BusRoot)
	return err == nil || errors.Is(err, storage.ErrServerRunning) &&
		service.OwnsRun(ctx, m, unit.Name, unit.BusRoot, serviceStepTimeout)
}

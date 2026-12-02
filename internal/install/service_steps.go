package install

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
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
	if err == nil && state == service.Unknown && rec.Exec == platform.ToContractPath(unit.Exe) {
		exe, args, readErr := m.Registered(ctx, rec.Unit)
		registered = readErr == nil && service.SameCommand(exe, args, unit.Exe, bus)
	}
	if err != nil || !registered {
		return nil, unit, service.Unknown
	}
	return m, unit, state
}

func (u *applySession) updateUnit(ctx context.Context) (service.Manager, service.Unit, service.State) {
	p := u.plan.Controller
	bus := u.busRoot
	if resolved, err := filepath.EvalSymlinks(bus); err == nil {
		bus = resolved
	}
	rec, err := service.Lookup(u.root, bus)
	if err != nil || rec == nil || rec.Unit != p.Unit || rec.Manager != p.Manager {
		return nil, service.Unit{Name: p.Unit, Exe: u.executable(), BusRoot: bus, InstallRoot: u.root}, service.Unknown
	}
	return recordedUnit(ctx, u.root, bus, rec)
}

func (u *applySession) stopOurController(ctx context.Context) error {
	if u.step("controller_stopped") != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
	defer cancel()
	m, unit, state := u.updateUnit(ctx)
	if m == nil {
		return &terminalDecision{code: contract.CodeServiceUnverified, reason: "stop"}
	}
	if u.step("controller_stopping") == nil {
		if !serviceRunning(state) {
			return &terminalDecision{code: contract.CodeServiceUnverified, reason: "stop"}
		}
		u.journal.Effects = append(u.journal.Effects, "controller")
		if err := u.saveStep(journalStep{Name: "controller_stopping", Outcome: string(state)}); err != nil {
			return err
		}
	}
	if err := applyCheckpoint("before controller stop"); err != nil {
		return err
	}
	deadline, _ := ctx.Deadline()
	stop, err := stopUpdateUnit(ctx, m, unit, deadline)
	if err != nil {
		return &terminalDecision{code: contract.CodeServiceUnverified, reason: "stop"}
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

func (u *applySession) startOurController(ctx context.Context) error {
	if u.step("controller_started") != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
	defer cancel()
	m, unit, _ := u.updateUnit(ctx)
	prior := "none"
	if step := u.step("controller_starting"); step != nil {
		var ok bool
		prior, ok = strings.CutPrefix(step.Outcome, "prior_run:")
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
	if m != nil {
		var baseline *string
		if prior != "none" {
			baseline = &prior
		}
		deadline, _ := ctx.Deadline()
		var err error
		observation, err = startUnit(ctx, m, unit.Name, unit.BusRoot, baseline, deadline)
		if err == nil {
			code = contract.CodeOK
		}
	}
	return u.recordControllerStarted(code, observation)
}

func (u *applySession) recordControllerStarted(code contract.Code, observation service.Observed) error {
	u.journal.Effects = slices.DeleteFunc(u.journal.Effects, func(effect string) bool { return effect == "controller" })
	outcome, _ := json.Marshal(observation)
	if err := u.saveStep(journalStep{Name: "controller_started", Code: &code, Outcome: string(outcome)}); err != nil {
		return err
	}
	return applyCheckpoint("after controller started")
}

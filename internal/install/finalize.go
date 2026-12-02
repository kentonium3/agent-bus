package install

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

// Shared recovery returns a decision to its caller, after any store lock
// held by the recovery path has been released.
type terminalDecision struct {
	code   contract.Code
	reason string
	stamp  *storeStamp // Locked evidence for an approval_stale replacement plan.
}

func (d *terminalDecision) Error() string { return contract.Message(d.code) }

func (u *applySession) finish(ctx context.Context, d terminalDecision) (contract.Result, error) {
	var data map[string]any
	code := d.code
	stopIntent := u.step("controller_stopping") != nil
	if stopIntent {
		if u.step("finalizing") == nil {
			if err := u.saveStep(journalStep{Name: "finalizing", Code: &code, Outcome: d.reason, PreStamp: d.stamp}); err != nil {
				return contract.Result{}, err
			}
		}
		if err := u.startOurController(ctx); err != nil {
			return contract.Result{}, err
		}
		started := u.step("controller_started")
		if started.Code == nil {
			return contract.Result{}, os.ErrInvalid
		}
		data = map[string]any{"controller": map[string]any{"code": *started.Code, "command": u.controllerCommand()}}
		if code == contract.CodeOK {
			code = *started.Code
		}
	}

	var replyErr error
	switch code {
	case contract.CodeOK:
		if !stopIntent {
			code, replyErr = u.restartAfterApply(ctx)
		}
	case contract.CodeBusy:
		replyErr = installBusy("")
	case contract.CodeServiceUnverified:
		action := "start"
		observed := service.Observed{State: service.Unknown}
		if d.reason == "stop" {
			action = "stop"
		} else if err := json.Unmarshal([]byte(u.step("controller_started").Outcome), &observed); err != nil {
			return contract.Result{}, os.ErrInvalid
		}
		replyErr = u.unverifiedUpdate(action, observed)
	case contract.CodeApprovalStale:
		if u.journal.Operation == rollbackOperation {
			var plan rollbackPlan
			if !stopIntent || json.Unmarshal(u.journal.Plan, &plan) != nil {
				return contract.Result{}, os.ErrInvalid
			}
			if *u.step("controller_started").Code != contract.CodeOK {
				plan.Controller = nil
			}
			digest, err := plan.digest(u.root)
			if err != nil {
				return contract.Result{}, err
			}
			data["plan"], data["choices"] = plan, rollbackChoices(u.root, digest)
			break
		}
		plan, err := u.replacementPlan(*d.stamp, stopIntent && *u.step("controller_started").Code == contract.CodeOK)
		if err != nil {
			return contract.Result{}, err
		}
		if data == nil {
			replyErr = contract.Refuse(code).WithData(plan)
		} else {
			data["plan"], data["choices"] = plan.Plan, plan.Choices
		}
	default:
		if d.reason != "" {
			if data == nil {
				data = map[string]any{}
			}
			data["reason"] = d.reason
			if code == contract.CodeRollbackUnverified {
				data["operation_id"] = u.journal.OperationID
				data["effects"] = append([]string{}, u.journal.Effects...)
			}
		}
	}
	if err := u.close(code); err != nil {
		return contract.Result{}, err
	}
	if replyErr != nil {
		return contract.Result{Code: code}, replyErr
	}
	if code != contract.CodeOK {
		if data == nil {
			return contract.Result{}, contract.Refuse(code)
		}
		return contract.Result{}, contract.Refuse(code).WithData(data)
	}
	if data == nil {
		return contract.Result{Code: code}, nil
	}
	return contract.Result{Code: code, Data: data}, nil
}

func (u *applySession) replacementPlan(stamp storeStamp, live bool) (planData, error) {
	var data planData
	binary := u.plan.approvalPlan
	binary.Scope, binary.Store, binary.Controller = installScope{Kind: "binary"}, nil, nil
	binary.Steps = []string{"stage", "switch", "check"}
	if err := data.addChoice(binary, u.root, ""); err != nil {
		return data, err
	}
	scoped := u.plan.approvalPlan
	scoped.setStore(stamp)
	if !live {
		scoped.Controller = nil
	}
	err := data.addChoice(scoped, u.root, u.busRoot)
	return data, err
}

func (u *applySession) controllerCommand() string {
	exe, _ := platform.FromContractPath(u.journal.Resume.Executable)
	return controllerStartCommand(exe, u.root, u.busRoot, runtime.GOOS == "windows")
}

func (u *applySession) unverifiedUpdate(action string, observed service.Observed) *contract.Refusal {
	p := u.plan.Controller
	rec, _ := service.ReadRecord(u.root, p.Unit)
	unit := service.Unit{Name: p.Unit, BusRoot: u.busRoot, InstallRoot: u.root, Exe: u.executable()}
	if p.Manager == "launchd" {
		unit.Log = filepath.Join(u.root, "logs", p.Unit+".log")
	}
	info := map[string]string{"name": unit.Name, "manager": p.Manager, "exec": platform.ToContractPath(unit.Exe),
		"bus_root": platform.ToContractPath(unit.BusRoot), "install_root": platform.ToContractPath(unit.InstallRoot)}
	if rec != nil {
		info["file"] = rec.File
	}
	refusal := serviceUnverified(info, unit, action, observed)
	command := u.controllerCommand()
	if short := nextStepCommand(command); short != "" {
		return refusal.WithCommand(short)
	}
	refusal.Data.(map[string]any)["command"] = command
	return refusal
}

func (u *applySession) restartAfterApply(ctx context.Context) (contract.Code, error) {
	if u.busRoot != "" {
		return restartResult(u.root, u.busRoot)
	}
	records, _ := service.List(u.root)
	var units []map[string]string
	ctx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
	defer cancel()
	for i := range records {
		rec := &records[i]
		bus, _ := platform.FromContractPath(rec.BusRoot)
		m, _, state := recordedUnit(ctx, u.root, bus, rec)
		if m != nil && serviceRunning(state) {
			units = append(units, unitRestartEntry(*rec, runtime.GOOS == "windows"))
		}
	}
	if len(units) == 0 {
		return contract.CodeOK, nil
	}
	restart := map[string]any{"units": units}
	refusal := contract.Refuse(contract.CodeRestartRequired).WithData(map[string]any{"restart": restart})
	if len(units) == 1 {
		command := units[0]["command"]
		restart["command"] = command
		refusal.WithCommand(nextStepCommand(command))
	}
	return refusal.Code, refusal
}

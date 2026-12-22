package install

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/cli"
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
	if stopIntent || len(u.plan.Suites) > 0 {
		if u.step("finalizing") == nil {
			if err := u.saveStep(journalStep{Name: "finalizing", Code: &code, Outcome: d.reason, PreStamp: d.stamp}); err != nil {
				return contract.Result{}, err
			}
		}
		suites, unverified, err := u.finalizeUnits(ctx, d)
		if err != nil {
			return contract.Result{}, err
		}
		if len(suites) > 0 {
			return u.finishMachine(ctx, d, suites, unverified)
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
			code, replyErr = restartResult(u.root, u.busRoot)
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
		replyErr = u.scopedUnit().unverifiedUpdate(action, observed)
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
	report := u.migrationReport()
	var refusal *contract.Refusal
	if errors.As(replyErr, &refusal) {
		if fields, ok := refusal.Data.(map[string]any); ok {
			maps.Copy(fields, report)
		}
	} else if data == nil && len(report) > 0 {
		data = report
	} else {
		maps.Copy(data, report)
	}
	var payload any
	if data != nil {
		payload = data
	}
	return u.closeApply(code, payload, replyErr)
}

func (u *applySession) closeApply(code contract.Code, data any, replyErr error) (contract.Result, error) {
	if err := u.close(code); err != nil {
		return contract.Result{}, err
	}
	if replyErr != nil {
		return contract.Result{Code: code}, replyErr
	}
	if code != contract.CodeOK {
		return contract.Result{}, contract.Refuse(code).WithData(data)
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

func (u *applySession) controllerCommand() string { return u.scopedUnit().controllerCommand("start") }

func (u suiteUpdate) controllerCommand(action string) string {
	exe, _ := platform.FromContractPath(u.journal.Resume.Executable)
	return cli.ShellCommand(exe, []string{"controller", action, "--root", u.bus, "--install-root", u.root}, runtime.GOOS == "windows")
}

func (u suiteUpdate) unverifiedUpdate(action string, observed service.Observed) *contract.Refusal {
	p := u.controller
	rec, _ := service.ReadRecord(u.root, p.Unit)
	unit := service.Unit{Name: p.Unit, BusRoot: u.bus, InstallRoot: u.root, Exe: u.executable()}
	if p.Manager == "launchd" {
		unit.Log = filepath.Join(u.root, "logs", p.Unit+".log")
	}
	info := map[string]string{"name": unit.Name, "manager": p.Manager, "exec": unit.Exe,
		"bus_root": platform.ToContractPath(unit.BusRoot), "install_root": platform.ToContractPath(unit.InstallRoot)}
	if rec != nil {
		info["file"] = rec.File
	}
	refusal := serviceUnverified(info, unit, action, observed)
	command := u.controllerCommand(action)
	if u.key == "" {
		command = u.controllerCommand("start")
	}
	if short := nextStepCommand(command); short != "" {
		return refusal.WithCommand(short)
	}
	refusal.Data.(map[string]any)["command"] = command
	return refusal
}

func (u *applySession) finalizeUnits(ctx context.Context, d terminalDecision) ([]map[string]any, *contract.Refusal, error) {
	var suites []map[string]any
	var failure *contract.Refusal
	for i := range max(1, len(u.plan.Suites)) {
		unit := u.scopedUnit()
		machine := len(u.plan.Suites) > 0
		var s machineSuite
		if machine {
			s = u.plan.Suites[i]
			unit = u.machineUnit(&s)
		}
		stopped := unit.step("controller_stopped")
		if !machine || stopped != nil {
			if err := unit.startOurController(ctx); err != nil || !machine {
				return nil, nil, err
			}
		}
		stop, restart, action := "not_needed", "not_needed", ""
		observed := service.Observed{State: service.Unknown}
		if s.State == "running" {
			stop, restart = "not_attempted", "not_attempted"
			if stopped != nil {
				stop = stopped.Outcome
				started := unit.step("controller_started")
				if started.Code == nil || json.Unmarshal([]byte(started.Outcome), &observed) != nil {
					return nil, nil, os.ErrInvalid
				}
				restart = "ready"
				if *started.Code != contract.CodeOK {
					restart, action = "unverified", "start"
				}
			}
			if d.reason == "stop" && (stop == "not_attempted" || stop == "unverified") {
				stop, action, d.reason, observed = "unverified", "stop", "", service.Observed{State: service.Unknown}
			}
		}
		var command any
		if action != "" {
			command = unit.controllerCommand(action)
			if failure == nil || action == "stop" {
				failure = unit.unverifiedUpdate(action, observed)
			}
		}
		suites = append(suites, map[string]any{"bus_root": s.BusRoot, "unit": s.Unit, "stop": stop, "restart": restart, "command": command})
	}
	return suites, failure, nil
}

func (u *applySession) finishMachine(ctx context.Context, d terminalDecision, suites []map[string]any, failure *contract.Refusal) (contract.Result, error) {
	code := d.code
	data := map[string]any{"suites": suites}
	if code == contract.CodeOK && failure != nil {
		code = failure.Code
	}
	switch code {
	case contract.CodeApprovalStale:
		data["plan"], data["choices"] = nil, []planChoice{}
		p := u.plan.Release
		replacement, _, err := buildInstallPlan(ctx, map[string]string{"install-root": u.root, "source": p.Source, "sha256": p.ManifestSHA256})
		if err == nil {
			data["plan"], data["choices"] = replacement.Plan, replacement.Choices
		}
	case contract.CodeServiceUnverified:
		if failure == nil {
			return contract.Result{}, os.ErrInvalid
		}
		failure.Data.(map[string]any)["suites"] = suites
		return u.closeApply(code, nil, failure)
	default:
		if d.reason != "" {
			data["reason"] = d.reason
		}
	}
	return u.closeApply(code, data, nil)
}

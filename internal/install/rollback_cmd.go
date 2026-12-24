package install

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type rollbackPlan struct {
	Operation  string          `json:"operation"`
	From       releaseRef      `json:"from"`
	To         releaseRef      `json:"to"`
	Case       string          `json:"case"`
	Root       *string         `json:"root"`
	Snapshot   *string         `json:"snapshot"`
	Controller *planController `json:"controller,omitempty"`
}

type rollbackChoice struct {
	Number   int    `json:"number"`
	Digest   string `json:"digest"`
	Approver string `json:"approver"`
	Command  string `json:"command"`
}

func rollbackChoices(root, digest string) []rollbackChoice {
	args := rollbackArgs(root, digest)
	return []rollbackChoice{{1, digest, operatorApprover, cli.ShellCommand("agent-bus", args, runtime.GOOS == "windows")}}
}

func (p rollbackPlan) digest(root string) (string, error) {
	members := map[string]any{
		"operation": p.Operation, "install_root": platform.ToContractPath(root),
		"from": p.From, "to": p.To, "case": p.Case, "bus_root": p.Root, "snapshot": p.Snapshot,
	}
	if p.Controller != nil {
		members["controller"] = p.Controller
	}
	return digestPlan(members)
}

func rollbackArgs(root, digest string) []string {
	return []string{"install", "rollback", "--install-root", root, "--approve", digest, "--yes"}
}

func rollbackRelease(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	var result contract.Result
	root, err := normalizedInstallRoot(options["install-root"])
	if err != nil {
		return result, err
	}
	if _, err := os.Lstat(root); errors.Is(err, os.ErrNotExist) {
		return result, contract.Refuse(contract.CodeNoPreviousRelease)
	} else if err != nil {
		return result, err
	}
	unlock, err := lockInstall(root)
	if err != nil {
		return result, err
	}
	defer unlock()

	entry, err := findOpenJournal(root)
	if err != nil {
		return result, rollbackForwardFix()
	}
	u := applySession{root: root, journal: entry}
	var plan rollbackPlan
	var pre *storeStamp
	if entry != nil {
		args := rollbackArgs(root, options["approve"])
		if entry.Operation != rollbackOperation || options["yes"] == "" || !slices.Equal(args, entry.Resume.Argv) {
			// An apply can have migration evidence here before its pointer
			// record is synced. Its original command still owns recovery.
			return result, pendingInstall(root, entry)
		}
		plan, pre, err = u.resumeRequestedRollback()
	} else {
		plan, pre, err = u.beginRequestedRollback(ctx, options)
	}
	if err != nil {
		return result, err
	}
	u.plan.Controller = plan.Controller
	if step := u.step("finalizing"); step != nil {
		if plan.Controller == nil || u.step("controller_stopping") == nil || step.Code == nil {
			return result, os.ErrInvalid
		}
		return u.finish(ctx, terminalDecision{code: *step.Code, reason: step.Outcome})
	}
	if plan.Controller != nil {
		if err := u.stopOurController(ctx); err != nil {
			var decision *terminalDecision
			if errors.As(err, &decision) {
				return u.finish(ctx, *decision)
			}
			return result, err
		}
	}
	if plan.Case == "b" && u.journal.Migration == nil {
		return u.finish(ctx, rollbackStoreWritten)
	}
	if err := u.rollbackIntent("requested", plan.From, &plan.To); err != nil {
		return result, err
	}
	if err := u.undoUpdate(ctx, plan.From, &plan.To, pre); err != nil {
		var refusal *contract.Refusal
		if errors.As(err, &refusal) {
			switch refusal.Code {
			case contract.CodePreviousReleaseIncomplete:
				return u.finish(ctx, terminalDecision{code: refusal.Code})
			case contract.CodeRollbackUnverified:
				// undoUpdate already finalizes shared terminal decisions.
				if plan.Controller == nil {
					data, _ := refusal.Data.(map[string]any)
					switch data["reason"] {
					case rollbackStoreWritten.reason:
						return result, rollbackForwardFix()
					case "snapshot_unusable":
						return result, contract.Refuse(refusal.Code).WithData(map[string]string{"reason": "snapshot_unusable"})
					}
				}
			}
		}
		return result, err
	}
	result, err = u.finish(ctx, terminalDecision{code: contract.CodeOK})
	if u.busRoot != "" && result.Code == contract.CodeRestartRequired {
		command := u.controllerCommand()
		err = contract.Refuse(result.Code).WithData(map[string]any{"restart": map[string]string{"command": command}}).
			WithCommand(nextStepCommand(command))
	}
	return result, err
}

func rollbackForwardFix() error {
	return contract.Refuse(rollbackStoreWritten.code).WithData(map[string]string{"reason": rollbackStoreWritten.reason})
}

func (u *applySession) beginRequestedRollback(ctx context.Context, options map[string]string) (rollbackPlan, *storeStamp, error) {
	var plan rollbackPlan
	current, record, err := readInstallPointer(u.root)
	if err != nil || !pointerAgrees(current, record) {
		return plan, nil, rollbackForwardFix()
	}
	if record == nil || record.Previous == nil {
		return plan, nil, contract.Refuse(contract.CodeNoPreviousRelease)
	}

	origin, err := readJournal(u.root, record.OperationID)
	if err != nil || origin.Operation != applyOperation || origin.State != "closed" {
		return plan, nil, rollbackForwardFix()
	}
	source := applySession{root: u.root, journal: origin}
	if !validApplyStepNames(origin.Steps) || json.Unmarshal(origin.Plan, &source.plan) != nil ||
		source.validatePlan() != nil || source.step("checked") == nil ||
		source.plan.Release.ID != current || source.plan.Release.ManifestSHA256 != record.Current.ManifestSHA256 ||
		source.plan.TargetFormat != record.Current.StoreFormat || !equalScopeRoot(source.plan.Scope.BusRoot, record.Current.Root) ||
		source.plan.From == nil || *source.plan.From != record.Previous.releaseRef ||
		!reflect.DeepEqual(origin.Migration, record.Current.Migration) {
		return plan, nil, rollbackForwardFix()
	}
	pre := source.plan.Store
	if migrating := source.step("migrating"); migrating != nil {
		pre = migrating.PreStamp
	}
	plan = rollbackPlan{Operation: rollbackOperation, From: record.Current.releaseRef, To: record.Previous.releaseRef,
		Case: "a", Root: record.Current.Root}
	if origin.Migration != nil || source.step("migrated") != nil || source.needsMigration() {
		plan.Case = "b"
		if origin.Migration != nil {
			plan.Snapshot = origin.Migration.Snapshot
		}
	}
	u.busRoot = source.busRoot
	if err := u.planRollbackController(ctx); err != nil {
		return plan, nil, err
	}
	plan.Controller = u.plan.Controller

	digest, err := plan.digest(u.root)
	if err != nil {
		return plan, nil, err
	}
	args := rollbackArgs(u.root, digest)
	if options["approve"] != digest || options["yes"] == "" {
		code := contract.CodeApprovalRequired
		if options["approve"] != "" && options["yes"] != "" {
			code = contract.CodeApprovalStale
		}
		return plan, nil, contract.Refuse(code).WithData(struct {
			Plan    rollbackPlan     `json:"plan"`
			Choices []rollbackChoice `json:"choices"`
		}{plan, rollbackChoices(u.root, digest)})
	}
	if !u.verifyPrevious(ctx, *record.Previous) {
		return plan, nil, contract.Refuse(contract.CodePreviousReleaseIncomplete)
	}
	// A refusal that is already certain comes before the journal and the
	// stop: a stopped controller may not start again, as with a faulty
	// settings file. An unanswered probe leaves the check to the locked store.
	if plan.Controller != nil {
		if format, generation, _, _, err := probeRootStamp(ctx, u.busRoot); err == nil &&
			storeWrittenSince(format, generation, pre, origin.Migration) {
			return plan, nil, rollbackForwardFix()
		}
	}

	raw, err := json.Marshal(plan)
	if err != nil {
		return plan, nil, err
	}
	id, err := contract.NewID('o')
	if err != nil {
		return plan, nil, err
	}
	executable, err := retainInstaller(u.root)
	if err != nil {
		return plan, nil, err
	}
	u.journal = &updateJournal{
		SchemaVersion: 1, OperationID: id, Operation: rollbackOperation, State: "open",
		Resume: newResumeCommand(executable, args), Plan: raw, Migration: origin.Migration,
		Approval: journalApproval{digest, time.Now().UTC(), operatorApprover},
	}
	if err := u.saveStep(journalStep{Name: "approved", PreStamp: pre}); err != nil {
		return plan, nil, err
	}
	return plan, pre, nil
}

// storeWrittenSince reports whether the format and generation a running
// controller states are ones prepareRollbackStore refuses under the lock.
func storeWrittenSince(format int, generation uint64, pre *storeStamp, proof *recordedMigration) bool {
	if proof == nil {
		return pre == nil || format != pre.Format || generation < pre.Generation
	}
	return !proof.canRestore() || generation != *proof.GenerationAfter || format <= proof.PreStamp.Format
}

func (u *applySession) planRollbackController(ctx context.Context) error {
	bus := u.busRoot
	if bus == "" {
		return nil
	}
	if resolved, err := filepath.EvalSymlinks(bus); err == nil {
		bus = resolved
	}
	// Leave missing or invalid store evidence to the journalled 6a checks.
	_, lockErr := os.Lstat(filepath.Join(bus, platform.StoreLockFile))
	held := lockErr == nil && errors.Is(storage.ProbeRootLock(bus), storage.ErrServerRunning)
	rec, err := service.Lookup(u.root, bus)
	if err != nil {
		return err
	}
	if rec != nil {
		ctx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
		defer cancel()
		m, unit, state := recordedUnit(ctx, u.root, bus, rec)
		if state == service.Unknown {
			if m == nil && held {
				return installBusy("controller_running")
			}
			info := map[string]string{"name": rec.Unit, "manager": rec.Manager, "file": rec.File,
				"exec": unit.Exe, "bus_root": rec.BusRoot, "install_root": rec.InstallRoot}
			return serviceUnverified(info, unit, "stop", service.Observed{State: state})
		}
		if serviceRunning(state) {
			u.plan.Controller = &planController{rec.Unit, rec.Manager}
			return nil
		}
	}
	if held {
		return installBusy("controller_running")
	}
	return nil
}

func (u *applySession) resumeRequestedRollback() (rollbackPlan, *storeStamp, error) {
	var plan rollbackPlan
	if !validApplyStepNames(u.journal.Steps) || json.Unmarshal(u.journal.Plan, &plan) != nil {
		return plan, nil, rollbackForwardFix()
	}
	digest, err := plan.digest(u.root)
	approved := u.step("approved")
	if err != nil || digest != u.journal.Approval.Digest || plan.Operation != rollbackOperation || approved == nil ||
		!slices.Equal(rollbackArgs(u.root, digest), u.journal.Resume.Argv) ||
		(plan.Root == nil) != (approved.PreStamp == nil) {
		return plan, nil, rollbackForwardFix()
	}
	var snapshot *string
	if u.journal.Migration != nil {
		if plan.Case != "b" || plan.Root == nil {
			return plan, nil, rollbackForwardFix()
		}
		snapshot = u.journal.Migration.Snapshot
	}
	if plan.Case != "a" && plan.Case != "b" || !equalScopeRoot(plan.Snapshot, snapshot) {
		return plan, nil, rollbackForwardFix()
	}
	if plan.Root != nil {
		u.busRoot, err = platform.FromContractPath(*plan.Root)
		if err != nil || !filepath.IsAbs(u.busRoot) {
			return plan, nil, rollbackForwardFix()
		}
	}
	if plan.Controller != nil && plan.Root == nil || plan.Controller == nil && u.step("controller_stopping") != nil {
		return plan, nil, rollbackForwardFix()
	}
	return plan, approved.PreStamp, nil
}

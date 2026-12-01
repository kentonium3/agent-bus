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

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func init() { rollbackHandler = rollbackRelease }

type rollbackPlan struct {
	Operation string     `json:"operation"`
	From      releaseRef `json:"from"`
	To        releaseRef `json:"to"`
	Case      string     `json:"case"`
	Root      *string    `json:"root"`
	Snapshot  *string    `json:"snapshot"`
}

type rollbackChoice struct {
	Number   int    `json:"number"`
	Digest   string `json:"digest"`
	Approver string `json:"approver"`
	Command  string `json:"command"`
}

func (p rollbackPlan) digest(root string) (string, error) {
	raw, err := contract.Canonical(map[string]any{
		"operation": p.Operation, "install_root": platform.ToContractPath(root),
		"from": p.From, "to": p.To, "case": p.Case, "bus_root": p.Root, "snapshot": p.Snapshot,
	})
	if err != nil {
		return "", err
	}
	return releaseDigest(raw), nil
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
		plan, pre, err = u.beginRequestedRollback(options)
	}
	if err != nil {
		return result, err
	}
	if plan.Case == "b" && u.journal.Migration == nil {
		return result, errors.Join(rollbackForwardFix(), u.close(contract.CodeRollbackUnverified))
	}
	if err := u.rollbackIntent("requested", plan.From, &plan.To); err != nil {
		return result, err
	}
	if err := u.undoUpdate(ctx, plan.From, &plan.To, pre); err != nil {
		var refusal *contract.Refusal
		if errors.As(err, &refusal) {
			switch refusal.Code {
			case contract.CodePreviousReleaseIncomplete:
				return result, errors.Join(err, u.close(refusal.Code))
			case contract.CodeRollbackUnverified:
				data, _ := refusal.Data.(map[string]any)
				switch data["reason"] {
				case "store_written":
					return result, rollbackForwardFix()
				case "snapshot_unusable":
					return result, contract.Refuse(refusal.Code).WithData(map[string]string{"reason": "snapshot_unusable"})
				}
			}
		}
		return result, err
	}
	code, reply := restartResult(u.root, u.busRoot)
	if err := u.close(code); err != nil {
		return result, u.interrupted("interrupted")
	}
	return contract.Result{Code: code}, reply
}

func rollbackForwardFix() error {
	return contract.Refuse(contract.CodeRollbackUnverified).WithData(map[string]string{"reason": "store_written"})
}

func (u *applySession) beginRequestedRollback(options map[string]string) (rollbackPlan, *storeStamp, error) {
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
	plan = rollbackPlan{Operation: rollbackOperation, From: record.Current.releaseRef, To: record.Previous.releaseRef,
		Case: "a", Root: record.Current.Root}
	if origin.Migration != nil || source.step("migrated") != nil || source.needsMigration() {
		plan.Case = "b"
		if origin.Migration != nil {
			plan.Snapshot = origin.Migration.Snapshot
		}
	}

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
		}{plan, []rollbackChoice{{1, digest, operatorApprover, shellCommand("agent-bus", args, runtime.GOOS == "windows")}}})
	}

	raw, err := json.Marshal(plan)
	if err != nil {
		return plan, nil, err
	}
	id, err := contract.NewID('o')
	if err != nil {
		return plan, nil, err
	}
	executable, err := platform.FromContractPath(origin.Resume.Executable)
	if err != nil {
		return plan, nil, rollbackForwardFix()
	}
	u.busRoot = source.busRoot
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
	return plan, approved.PreStamp, nil
}

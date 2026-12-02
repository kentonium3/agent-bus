package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func init() { autoRollback = rollbackFailedApply }

const rollbackCarry = "counters.carry.json"

func rollbackFailedApply(ctx context.Context, u *applySession) (contract.Result, error) {
	var result contract.Result
	from := releaseRef{u.plan.Release.ID, u.plan.Release.ManifestSHA256}
	to := u.plan.From
	if u.step("switched") == nil {
		return result, u.interrupted("interrupted")
	}
	if err := u.rollbackIntent("automatic", from, to); err != nil {
		return result, err
	}
	pre := u.plan.Store
	if intent := u.step("migrating"); intent != nil {
		pre = intent.PreStamp
	}
	if err := u.undoUpdate(ctx, from, to, pre); err != nil {
		var decision *terminalDecision
		if errors.As(err, &decision) {
			return u.finish(ctx, *decision)
		}
		var refusal *contract.Refusal
		if errors.As(err, &refusal) && refusal.Code == contract.CodePreviousReleaseIncomplete {
			return u.finish(ctx, terminalDecision{code: refusal.Code})
		}
		return result, err
	}
	return u.finish(ctx, terminalDecision{code: contract.CodePostSwitchCheckFailed})
}

func (u *applySession) rollbackIntent(direction string, from releaseRef, to *releaseRef) error {
	mode := "a"
	if u.journal.Migration != nil || u.step("migrated") != nil {
		mode = "b"
	}
	var target *string
	if to != nil {
		target = &to.ReleaseID
	}
	if step := u.step("rolling_back"); step != nil {
		if step.Direction != direction || step.Case != mode ||
			dereference(step.From) != from.ReleaseID || dereference(step.To) != dereference(target) {
			return u.interrupted("interrupted")
		}
		return nil
	}
	return u.saveStep(journalStep{Name: "rolling_back", Direction: direction, Case: mode, From: &from.ReleaseID, To: target})
}

// undoUpdate is shared by rollback directions. The install lock is held by
// the caller. pre describes the scope and identity when there was no migration.
func (u *applySession) undoUpdate(ctx context.Context, from releaseRef, to *releaseRef, pre *storeStamp) (err error) {
	// Requested rollback still consumes the shared refusal in its 6a path.
	if u.journal.Operation == rollbackOperation {
		defer func() {
			var decision *terminalDecision
			if errors.As(err, &decision) {
				_, err = u.finish(ctx, *decision)
			}
		}()
	}
	previous, pending, pointerChange, err := u.rollbackFiles(from, to)
	if err != nil {
		return err
	}
	if err := u.publishRollback(ctx, previous, pending, pointerChange, pre); err != nil {
		return err
	}
	if previous != nil {
		if err := checkInstalledBinary(ctx, u.executable(), u.busRoot, previous.StoreFormat); err != nil {
			// The old executable probes through the shared root lock.
			return u.interrupted("interrupted")
		}
	}
	return u.completeRollbackStep("rollback_verified")
}

func (u *applySession) rollbackFiles(from releaseRef, to *releaseRef) (*recordedRelease, bool, bool, error) {
	current, err := readCurrentRelease(u.root)
	if err != nil {
		return nil, false, false, u.interrupted("interrupted")
	}
	record, err := readPointerRecord(u.root)
	if err != nil {
		return nil, false, false, u.interrupted("interrupted")
	}
	target := ""
	if to != nil {
		target = to.ReleaseID
	}
	if current != from.ReleaseID && current != target {
		return nil, false, false, u.interrupted("interrupted")
	}
	if record == nil {
		if to == nil && current == "" && u.step("current_removed") != nil {
			return nil, false, false, nil
		}
		return nil, false, false, u.interrupted("interrupted")
	}
	if to != nil && current == target && record.Current.releaseRef == *to &&
		record.OperationID == u.journal.OperationID && record.Previous == nil &&
		(target != from.ReleaseID || u.step("switched") != nil && !equalScopeRoot(record.Current.Root, u.plan.Scope.BusRoot)) {
		return &record.Current, false, false, nil
	}
	if record.Current.releaseRef != from ||
		!equalScopeRoot(record.Current.Root, rollbackRoot(u.busRoot)) ||
		u.journal.Operation == applyOperation && record.OperationID != u.journal.OperationID {
		return nil, false, false, u.interrupted("interrupted")
	}
	// Apply keeps evidence in its journal until the new release passes its check.
	if (u.journal.Operation != applyOperation || record.Current.Migration != nil) &&
		!reflect.DeepEqual(record.Current.Migration, u.journal.Migration) {
		return nil, false, false, u.refuseStoreWrite()
	}
	if to == nil && record.Previous == nil {
		return nil, true, current != "", nil
	}
	if to == nil || record.Previous == nil || record.Previous.releaseRef != *to {
		return nil, false, false, contract.Refuse(contract.CodePreviousReleaseIncomplete)
	}
	return record.Previous, true, current != target, nil
}

func rollbackRoot(root string) *string {
	if root == "" {
		return nil
	}
	path := platform.ToContractPath(root)
	return &path
}

func (u *applySession) publishRollback(ctx context.Context, previous *recordedRelease, pending, pointerChange bool, pre *storeStamp) (err error) {
	if previous != nil && previous.Root != nil &&
		!equalScopeRoot(previous.Root, rollbackRoot(u.busRoot)) {
		// rollback_unverified covers an existing target whose scoped store is outside
		// the update's verified evidence. Never restore or repoint across that boundary.
		return u.refuseStoreWrite()
	}
	if u.busRoot != "" {
		lock, err := lockRollbackStore(u.busRoot)
		if err != nil {
			return u.evidenceUnavailable(err)
		}
		defer func() {
			if lock.Unlock() != nil && err == nil {
				err = u.interrupted("interrupted")
			}
		}()
		if previous != nil && !u.verifyPrevious(ctx, *previous) {
			return contract.Refuse(contract.CodePreviousReleaseIncomplete)
		}
		format := 0
		if previous != nil {
			format = previous.StoreFormat
		}
		restore, err := u.prepareRollbackStore(lock, pre, format, pointerChange)
		if err != nil {
			return err
		}
		if restore.cleanup != nil {
			defer restore.cleanup()
		}
		if (pointerChange || restore.candidate != "") && quarantineRollbackCarry(filepath.Dir(lock.Path()), u.journal.OperationID) != nil {
			return u.interrupted("interrupted")
		}
		if err := u.putBackStore(lock, restore); err != nil {
			return err
		}
	} else if previous != nil && !u.verifyPrevious(ctx, *previous) {
		return contract.Refuse(contract.CodePreviousReleaseIncomplete)
	}
	if previous == nil {
		return u.compensateFirstInstall()
	}
	if pending {
		if err := u.flipRollbackPointer(*previous); err != nil {
			return err
		}
	}
	u.setApplyEffects()
	return u.completeRollbackStep("rollback_switched")
}

func (u *applySession) verifyPrevious(ctx context.Context, previous recordedRelease) bool {
	path := filepath.Join(u.root, "releases", previous.ReleaseID)
	if !previous.valid() || platform.CheckOwnerOnly(filepath.Dir(path)) != nil {
		return false
	}
	release, err := loadRelease(ctx, path, previous.ManifestSHA256, nil)
	return err == nil && release.ID() == previous.ReleaseID && release.Manifest.StoreFormat == previous.StoreFormat &&
		verifyStagedRelease(path, release)
}

func (u *applySession) flipRollbackPointer(previous recordedRelease) error {
	if err := applyCheckpoint("before rollback pointer"); err != nil {
		return err
	}
	err := swapApplyPointer(u.root, currentPointer, filepath.Join("releases", previous.ReleaseID))
	current, readErr := readCurrentRelease(u.root)
	if readErr != nil || current != previous.ReleaseID || err != nil {
		// A strict replacement can publish the pointer and still fail its sync.
		if readErr == nil && current == previous.ReleaseID {
			u.setApplyEffects()
		}
		return u.interrupted("interrupted")
	}
	u.setApplyEffects()
	if err := applyCheckpoint("after rollback pointer"); err != nil {
		return err
	}
	record := pointerRecord{SchemaVersion: 1, Current: previous, OperationID: u.journal.OperationID, UpdatedAt: time.Now().UTC()}
	if err := u.publishPointerRecord("rollback pointer record", record); err != nil {
		return err
	}
	check, err := readPointerRecord(u.root)
	if err != nil || check == nil || check.OperationID != record.OperationID || check.Previous != nil ||
		!reflect.DeepEqual(check.Current, previous) {
		return u.interrupted("interrupted")
	}
	return nil
}

func (u *applySession) completeRollbackStep(name string) error {
	if u.step(name) != nil {
		return nil
	}
	return u.saveStep(journalStep{Name: name})
}

func quarantineRollbackCarry(root, op string) error {
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	if _, err := dir.Lstat(rollbackCarry); errors.Is(err, os.ErrNotExist) {
		// A previous attempt may have renamed the carry before its sync failed.
		return dir.Sync()
	} else if err != nil {
		return err
	}
	carry, err := dir.OpenOwnerFile(rollbackCarry)
	if err != nil {
		return err
	}
	if err := carry.Close(); err != nil {
		return err
	}
	base := rollbackCarry + ".rolled-back-" + op
	name := base
	for i := 1; ; i++ {
		if _, err := dir.Lstat(name); errors.Is(err, os.ErrNotExist) {
			break
		} else if err != nil {
			return err
		}
		name = fmt.Sprintf("%s.%d", base, i)
	}
	if err := dir.Rename(rollbackCarry, name); err != nil {
		return err
	}
	return dir.Sync()
}

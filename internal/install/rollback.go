package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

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
	step, err := u.withRefusal(journalStep{Name: "rolling_back", Direction: direction, Case: mode, From: &from.ReleaseID, To: target})
	if err != nil {
		return err
	}
	if migrated := u.step("migrated"); migrated != nil {
		step.Code, step.Outcome = migrated.Code, migrated.Outcome // A resumed run has no child of its own.
	}
	return u.saveStep(step)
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
	current, record, err := readInstallPointer(u.root)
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
	suites := u.journal.machineSuites()
	machine := u.busRoot == "" && len(suites) > 0
	if !machine && previous != nil && previous.Root != nil &&
		!equalScopeRoot(previous.Root, rollbackRoot(u.busRoot)) {
		// rollback_unverified covers an existing target whose scoped store is outside
		// the update's verified evidence. Never restore or repoint across that boundary.
		return u.refuseStoreWrite()
	}
	targetErr := u.verifyRollbackRelease(ctx, previous)
	if u.busRoot == "" && targetErr != nil {
		return targetErr
	}
	var probeErr error
	// The child needs the shared store lock. Check before taking the
	// exclusive lock, then validate store evidence before acting on the result.
	if targetErr == nil && previous != nil && pointerChange && u.journal.Operation == applyOperation &&
		u.step("migrating") == nil && u.step("migrated") == nil && u.journal.Migration == nil {
		probeErr = u.probeRollbackRelease(ctx, *previous)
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
		if targetErr != nil {
			return targetErr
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
		if probeErr != nil {
			return probeErr
		}
		if (pointerChange || restore.candidate != "") && quarantineRollbackCarry(filepath.Dir(lock.Path()), u.journal.OperationID) != nil {
			return u.interrupted("interrupted")
		}
		if err := u.putBackStore(lock, restore); err != nil {
			return err
		}
	} else if probeErr != nil {
		return probeErr
	}
	if machine {
		release, lockErr := u.lockMachineRollback(ctx, suites, previous)
		if lockErr != nil {
			return lockErr
		}
		defer func() {
			if unlockErr := release(); unlockErr != nil && err == nil {
				err = u.evidenceUnavailable(unlockErr)
			}
		}()
	}
	if previous == nil {
		return u.compensateFirstInstall()
	}
	if pending {
		// Publish the pinned predecessor's recorded release verbatim, including
		// its root and migration metadata. The pointer records this operation.
		if err := u.flipRollbackPointer(*previous); err != nil {
			return err
		}
	}
	u.setApplyEffects()
	return u.completeRollbackStep("rollback_switched")
}

// The machine caller has stopped owned active units. Reacquire the approved
// roots' locks for every compensation attempt, including a legacy predecessor
// root outside the registration inventory. No store contents are opened.
func (u *applySession) lockMachineRollback(ctx context.Context, suites []journalSuite, previous *recordedRelease) (func() error, error) {
	roots := make([]string, 0, len(suites)+1)
	for _, suite := range suites {
		if suite.State == "running" {
			stopped := u.journal.stepForBus("controller_stopped", suite.BusRoot)
			if stopped == nil || stopped.Outcome == "unverified" {
				return nil, u.interrupted("interrupted")
			}
		}
		roots = append(roots, suite.BusRoot)
	}
	if previous != nil && previous.Root != nil {
		root := *previous.Root
		if !slices.ContainsFunc(roots, func(bus string) bool {
			return bus == root || runtime.GOOS == "windows" && strings.EqualFold(bus, root)
		}) {
			roots = append(roots, root)
		}
	}
	slices.Sort(roots)
	var unlocks []func() error
	release := func() error {
		var err error
		for _, unlock := range slices.Backward(unlocks) {
			err = errors.Join(err, unlock())
		}
		return err
	}
	for _, path := range roots {
		root, err := platform.FromContractPath(path)
		if err != nil || ctx.Err() != nil {
			_ = release()
			return nil, u.interrupted("interrupted")
		}
		lock, err := lockRollbackStore(root)
		if err != nil {
			_ = release()
			return nil, u.evidenceUnavailable(err)
		}
		unlocks = append(unlocks, lock.Unlock)
	}
	return release, nil
}

func (u *applySession) verifyRollbackRelease(ctx context.Context, previous *recordedRelease) error {
	if previous == nil || u.verifyPrevious(ctx, *previous) {
		return nil
	}
	if u.journal.Operation == rollbackOperation || ctx.Err() == nil && u.previousReleaseDamaged(ctx, *previous) {
		return contract.Refuse(contract.CodePreviousReleaseIncomplete)
	}
	return u.interrupted("interrupted")
}

func (u *applySession) previousReleaseDamaged(ctx context.Context, previous recordedRelease) bool {
	dir := filepath.Join(u.root, "releases", previous.ReleaseID)
	if err := platform.CheckOwnerOnly(filepath.Dir(dir)); err != nil {
		return errors.Is(err, os.ErrNotExist)
	}
	root, err := platform.OpenOwnerRoot(dir)
	if err != nil {
		return errors.Is(err, os.ErrNotExist)
	}
	defer root.Close()
	for _, name := range []string{releaseManifestName, installedBinaryName()} {
		info, err := root.Lstat(name)
		if err != nil {
			return errors.Is(err, os.ErrNotExist)
		}
		if !regularReleaseFile(info) {
			return true
		}
	}
	release, err := loadRelease(ctx, dir, previous.ManifestSHA256, nil)
	if err != nil {
		var refusal *contract.Refusal
		return errors.As(err, &refusal) && (refusal.Code == contract.CodeReleaseUntrusted ||
			refusal.Code == contract.CodeReleaseInvalid || refusal.Code == contract.CodeUnsupported)
	}
	if release.ID() != previous.ReleaseID || release.Manifest.StoreFormat != previous.StoreFormat {
		return true
	}
	binary, err := openReleaseFile(root, installedBinaryName())
	if err != nil {
		return false
	}
	defer binary.Close()
	hash, err := maintenanceFileHash(binary)
	return err == nil && hash != release.Artefact.SHA256
}

func (u *applySession) probeRollbackRelease(ctx context.Context, previous recordedRelease) error {
	binary := filepath.Join(u.root, "releases", previous.ReleaseID, installedBinaryName())
	priorExit := 0
	for range 2 {
		probe, cancel := context.WithTimeout(ctx, 60*time.Second)
		err := checkInstalledBinary(probe, binary, u.busRoot, previous.StoreFormat)
		interrupted := probe.Err() != nil
		cancel()
		if err == nil && !interrupted {
			return nil
		}
		var exit *exec.ExitError
		if interrupted || !errors.As(err, &exit) || exit.ExitCode() <= 0 ||
			priorExit != 0 && priorExit != exit.ExitCode() {
			return u.evidenceUnavailable(err)
		}
		priorExit = exit.ExitCode()
	}
	return contract.Refuse(contract.CodePreviousReleaseIncomplete)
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

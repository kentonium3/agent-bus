package install

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

type rollbackStore struct {
	before    maintenanceState
	snapshot  migrate.Manifest
	candidate string
	cleanup   func()
}

func lockRollbackStore(root string) (*storage.LockedRoot, error) {
	// The approved store already has a lock file. Do not create one in a
	// replacement root while trying to establish its identity.
	if _, err := os.Lstat(filepath.Join(root, platform.StoreLockFile)); err != nil {
		return nil, err
	}
	return storage.LockRootForEvidence(root)
}

func (u *applySession) prepareRollbackStore(lock *storage.LockedRoot, pre *storeStamp, previousFormat int, pointerChange bool) (rollbackStore, error) {
	var restore rollbackStore
	seen, err := lock.Evidence()
	if err != nil {
		return restore, u.evidenceUnavailable(err)
	}
	proof := u.journal.Migration
	if proof == nil {
		if u.step("migrated") != nil || pre == nil || migrationObserved(*pre, seen) ||
			previousFormat != 0 && previousFormat != seen.Format {
			return restore, u.refuseStoreWrite()
		}
		return restore, nil
	}
	if !proof.valid() || !proof.canRestore() || (pre != nil && *pre != proof.PreStamp) ||
		previousFormat != 0 && previousFormat != proof.PreStamp.Format ||
		seen.Hat != proof.PreStamp.Hat || seen.BusOrigin != proof.PreStamp.BusOrigin {
		return restore, u.refuseStoreWrite()
	}
	// A pre-format store is eligible for reconciliation only after a durable
	// put-back intent, and only if it is byte-for-byte the recorded snapshot.
	resuming := u.step("restoring_store") != nil && seen.Format == proof.PreStamp.Format
	if !resuming && (seen.Generation != *proof.GenerationAfter || seen.Format <= proof.PreStamp.Format ||
		!pointerChange || u.step("rollback_store_restored") != nil) {
		return restore, u.refuseStoreWrite()
	}

	root := filepath.Dir(lock.Path())
	snapshotDir := filepath.Join(root, "snapshots")
	path, err := platform.FromContractPath(*proof.Snapshot)
	if err != nil || filepath.Join(snapshotDir, filepath.Base(path)) != filepath.Clean(path) {
		return restore, u.unusableSnapshot()
	}
	name := filepath.Base(path)
	manifest, err := migrate.ReadManifest(snapshotDir, name)
	if err != nil || manifest.SHA256 != *proof.SnapshotSHA256 || manifest.FormatVersion != proof.PreStamp.Format ||
		manifest.Generation < proof.IntentGeneration || manifest.Hat != seen.Hat || manifest.Origin != seen.BusOrigin {
		return restore, u.unusableSnapshot()
	}
	if !resuming && !reflect.DeepEqual(captureMigration(proof.PreStamp, proof.TargetFormat, seen, root), *proof) {
		return restore, u.refuseStoreWrite()
	}

	hash, err := rollbackFileHash(root, maintenanceDB)
	if err != nil {
		return restore, u.interrupted("interrupted")
	}
	restore.snapshot = manifest
	if resuming {
		if !snapshotStampMatches(stampOf(seen), manifest) || hash != manifest.SHA256 {
			return restore, u.refuseStoreWrite()
		}
		dir, err := platform.OpenPublicationDir(root)
		if err != nil {
			return restore, u.interrupted("interrupted")
		}
		if errors.Join(dir.Sync(), dir.Close()) != nil {
			return restore, u.interrupted("interrupted")
		}
		return restore, nil
	}

	restore.before = maintenanceState{hash: hash, generation: seen.Generation}
	candidate, cleanup, err := verifiedRollbackCandidate(root, snapshotDir, name, manifest)
	if err != nil {
		return restore, u.unusableSnapshot()
	}
	restore.candidate, restore.cleanup = candidate, cleanup
	return restore, nil
}

func verifiedRollbackCandidate(root, snapshotDir, name string, manifest migrate.Manifest) (string, func(), error) {
	source, err := openMaintenanceSource(snapshotDir, name)
	if err != nil {
		return "", nil, err
	}
	defer source.Close()
	dir := filepath.Join(root, ".rollback-"+rand.Text())
	if err := platform.CreateOwnerOnlyDir(dir); err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	candidate := filepath.Join(dir, maintenanceDB)
	hash, err := copyMaintenanceFile(source, candidate)
	if err != nil || hash != manifest.SHA256 {
		cleanup()
		return "", nil, os.ErrInvalid
	}
	stamp, err := migrate.ReadStamp(dir)
	if err != nil || !snapshotStampMatches(storeStamp(stamp), manifest) {
		cleanup()
		return "", nil, os.ErrInvalid
	}
	return candidate, cleanup, nil
}

func snapshotStampMatches(stamp storeStamp, manifest migrate.Manifest) bool {
	return stamp == (storeStamp{manifest.FormatVersion, manifest.Generation, manifest.Hat, manifest.Origin})
}

func rollbackFileHash(root, name string) (string, error) {
	file, err := openMaintenanceSource(root, name)
	if err != nil {
		return "", err
	}
	hash, err := maintenanceFileHash(file)
	return hash, errors.Join(err, file.Close())
}

func (u *applySession) putBackStore(lock *storage.LockedRoot, restore rollbackStore) error {
	if restore.snapshot.SHA256 == "" {
		return nil
	}
	if restore.candidate != "" {
		if err := u.completeRollbackStep("restoring_store"); err != nil {
			return err
		}
		root := filepath.Dir(lock.Path())
		if _, err := backupMaintenanceDB(root, restore.before, time.Now().UTC()); err != nil {
			return u.interrupted("interrupted")
		}
		if err := applyCheckpoint("before put-back"); err != nil {
			return err
		}
		if _, err := replaceMaintenanceDB(lock.Path(), restore.candidate, restore.snapshot.SHA256, platform.WriteAtomicStrict); err != nil {
			return u.interrupted("interrupted")
		}
		if err := applyCheckpoint("after put-back"); err != nil {
			return err
		}
		seen, err := lock.Evidence()
		hash, hashErr := rollbackFileHash(root, maintenanceDB)
		if err != nil || hashErr != nil || hash != restore.snapshot.SHA256 ||
			!snapshotStampMatches(stampOf(seen), restore.snapshot) {
			return u.interrupted("interrupted")
		}
	}
	u.journal.Effects = slices.DeleteFunc(u.journal.Effects, func(effect string) bool { return effect == "store" })
	return u.completeRollbackStep("rollback_store_restored")
}

var rollbackStoreWritten = terminalDecision{code: contract.CodeRollbackUnverified, reason: "store_written"}

func (u *applySession) refuseStoreWrite() error {
	decision := rollbackStoreWritten
	return &decision
}

func (u *applySession) unusableSnapshot() error {
	if u.step("controller_stopping") != nil {
		return &terminalDecision{code: contract.CodeRollbackUnverified, reason: "snapshot_unusable"}
	}
	return u.interrupted("snapshot_unusable")
}

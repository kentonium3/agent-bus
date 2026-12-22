package install

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

var runInstallChild = func(ctx context.Context, executable string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, executable, args...).Output()
}

var storeEvidenceTimeout = 30 * time.Second

func (u *applySession) executable() string {
	return filepath.Join(u.root, currentPointer, installedBinaryName())
}

func (u *applySession) verifyRelease(ctx context.Context, path string) bool {
	if platform.CheckOwnerOnly(filepath.Dir(path)) != nil {
		return false
	}
	release, err := loadRelease(ctx, path, u.plan.Release.ManifestSHA256, nil)
	return err == nil && release.ID() == u.plan.Release.ID &&
		release.Artefact.SHA256 == u.plan.Release.ArtefactSHA256 && verifyStagedRelease(path, release)
}

func (u *applySession) verifyCurrent(ctx context.Context) bool {
	current, err := readCurrentRelease(u.root)
	return err == nil && current == u.plan.Release.ID &&
		u.verifyRelease(ctx, filepath.Join(u.root, "releases", current))
}

func (u *applySession) check(ctx context.Context) error {
	record, err := readPointerRecord(u.root)
	if err != nil || record == nil || record.OperationID != u.journal.OperationID ||
		record.Current.releaseRef != (releaseRef{u.plan.Release.ID, u.plan.Release.ManifestSHA256}) ||
		record.Current.StoreFormat != u.plan.TargetFormat || !equalScopeRoot(record.Current.Root, u.plan.Scope.BusRoot) ||
		!u.verifyCurrent(ctx) {
		return os.ErrInvalid
	}
	return checkInstalledBinary(ctx, u.executable(), u.busRoot, u.plan.TargetFormat)
}

func checkInstalledBinary(ctx context.Context, executable, root string, format int) error {
	if root == "" {
		_, err := checkInstallChild(ctx, executable, "--help")
		return err
	}
	stamp, err := migrate.ReadStamp(root)
	if err != nil {
		return err
	}
	if stamp.Format != format {
		return os.ErrInvalid
	}
	for _, report := range []string{"--journal", "--plan"} {
		raw, err := checkInstallChild(ctx, executable, "controller", "migrate", report, "--root", root, "--json")
		var reply struct {
			Code contract.Code
			Data struct {
				From int `json:"from_version"`
				To   int `json:"to_version"`
			}
		}
		decodeErr := json.Unmarshal(raw, &reply)
		if decodeErr == nil && reply.Code == contract.CodeBusy {
			return storage.ErrServerRunning
		}
		if err != nil {
			return err
		}
		if decodeErr != nil {
			return decodeErr
		}
		if report == "--journal" && reply.Code != contract.CodeOK ||
			report == "--plan" && (reply.Code != contract.CodeUnchanged || reply.Data.From != format || reply.Data.To != format) {
			return os.ErrInvalid
		}
	}
	return nil
}

func checkInstallChild(ctx context.Context, executable string, args ...string) ([]byte, error) {
	checkCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	return runInstallChild(checkCtx, executable, args...)
}

// migrateStore records the reconciliation before releasing the store lock.
// After a lost reply, committed rows are inspected before launching any child.
func (u *applySession) migrateStore(ctx context.Context) (bool, error) {
	if u.step("migrated") != nil {
		stamp, err := migrate.ReadStamp(u.busRoot)
		if err != nil {
			return false, u.evidenceUnavailable(err)
		}
		return stamp.Format == u.plan.TargetFormat && stamp.Hat == u.plan.Store.Hat &&
			stamp.BusOrigin == u.plan.Store.BusOrigin, nil
	}
	newIntent := u.step("migrating") == nil
	if newIntent {
		pre := u.plan.Store
		if switched := u.step("switched"); switched != nil && switched.PreStamp != nil {
			pre = switched.PreStamp
		}
		if err := u.saveStep(journalStep{Name: "migrating", PreStamp: pre}); err != nil {
			return false, err
		}
	}

	lock, seen, err := waitStoreEvidence(ctx, u.busRoot)
	if err != nil {
		return false, u.evidenceUnavailable(err)
	}
	pre := *u.step("migrating").PreStamp
	if !migrationObserved(pre, seen) && u.verifyCurrent(ctx) {
		if err := lock.Unlock(); err != nil {
			return false, u.evidenceUnavailable(err)
		}
		if err := applyCheckpoint("before migrate child"); err != nil {
			return false, err
		}
		// The exit status and reply cannot prove which transactions committed.
		// A refusal is kept only to report why the update went back.
		reply, _ := runInstallChild(ctx, u.executable(), "controller", "migrate", "--root", u.busRoot, "--json")
		u.refused = childRefusal(reply)
		if err := applyCheckpoint("after migrate child"); err != nil {
			return false, err
		}
		lock, seen, err = waitStoreEvidence(ctx, u.busRoot)
		if err != nil {
			return false, u.evidenceUnavailable(err)
		}
		newIntent = false
	}
	defer lock.Unlock()

	healthy := seen.Format == u.plan.TargetFormat && seen.Hat == pre.Hat && seen.BusOrigin == pre.BusOrigin
	if !migrationObserved(pre, seen) {
		return healthy, nil
	}
	u.setApplyEffects("pointer", "store")
	evidence := captureMigration(pre, u.plan.TargetFormat, seen, filepath.Dir(lock.Path()))
	if newIntent {
		// A change observed before this operation ever called its child cannot
		// be attributed to that child, even if the rows would form a chain.
		evidence = ambiguousMigration(pre, u.plan.TargetFormat)
	}
	u.journal.Migration = &evidence
	step, err := u.withRefusal(journalStep{Name: "migrated"})
	if err != nil {
		return false, err
	}
	return healthy, u.saveStep(step)
}

// withRefusal records the refusal of this run's migrate child in step.
func (u *applySession) withRefusal(step journalStep) (journalStep, error) {
	if u.refused == nil {
		return step, nil
	}
	raw, err := json.Marshal(u.refused)
	step.Code, step.Outcome = &u.refused.Code, string(raw)
	return step, err
}

type migrationRefusal struct {
	Code    contract.Code   `json:"code"`
	Data    json.RawMessage `json:"data"`
	Command *string         `json:"command"`
}

func childRefusal(raw []byte) *migrationRefusal {
	var reply struct {
		migrationRefusal
		Status   string
		NextStep *struct{ Command *string } `json:"next_step"`
	}
	if json.Unmarshal(raw, &reply) != nil || reply.Status != "refused" {
		return nil
	}
	if reply.NextStep != nil {
		reply.Command = reply.NextStep.Command
	}
	return &reply.migrationRefusal
}

// migrationReport is what an apply adds to its own reply about the migration
// it ran: the settings files that lie moved aside in the bus root, and the
// migration's own refusal when that is why the update went back. The refusal
// is read from the journal, so a resumed apply reports it too.
func (u *applySession) migrationReport() map[string]any {
	report := map[string]any{}
	if u.journal.Operation != applyOperation || u.step("migrating") == nil {
		return report
	}
	if files, err := migrate.SupersededSettings(u.busRoot); err == nil && len(files) > 0 {
		report["superseded"] = files
	}
	var refused migrationRefusal
	if step := u.step("rolling_back"); step != nil && json.Unmarshal([]byte(step.Outcome), &refused) == nil {
		report["migration"] = refused
	}
	return report
}

func (u *applySession) syncMigrationRecord() error {
	record, err := readPointerRecord(u.root)
	if err != nil || record == nil || record.OperationID != u.journal.OperationID {
		return u.interrupted("interrupted")
	}
	record.Current.Migration = u.journal.Migration
	record.UpdatedAt = time.Now().UTC()
	return u.publishPointerRecord("migration pointer record", *record)
}

func waitStoreEvidence(ctx context.Context, root string) (*storage.LockedRoot, storage.Evidence, error) {
	ctx, cancel := context.WithTimeout(ctx, storeEvidenceTimeout)
	defer cancel()
	retry := time.NewTicker(100 * time.Millisecond)
	defer retry.Stop()
	for {
		lock, err := storage.LockRootForEvidence(root)
		if err == nil {
			seen, err := lock.Evidence()
			if err == nil {
				return lock, seen, nil
			}
			return nil, storage.Evidence{}, errors.Join(err, lock.Unlock())
		}
		if !errors.Is(err, storage.ErrServerRunning) {
			return nil, storage.Evidence{}, err
		}
		select {
		case <-retry.C:
		case <-ctx.Done():
			return nil, storage.Evidence{}, err
		}
	}
}

func migrationObserved(pre storeStamp, seen storage.Evidence) bool {
	return seen.Format != pre.Format || seen.Hat != pre.Hat || seen.BusOrigin != pre.BusOrigin ||
		seen.Generation < pre.Generation || slices.ContainsFunc(seen.Rows, func(row storage.MigrationRow) bool {
		return row.GenerationBefore >= pre.Generation
	})
}

func ambiguousMigration(pre storeStamp, target int) recordedMigration {
	return recordedMigration{PreStamp: pre, TargetFormat: target, IntentGeneration: pre.Generation, Evidence: evidenceAmbiguous}
}

func captureMigration(pre storeStamp, target int, seen storage.Evidence, root string) recordedMigration {
	record := ambiguousMigration(pre, target)
	if seen.Hat != pre.Hat || seen.BusOrigin != pre.BusOrigin {
		return record
	}
	rows := make([]storage.MigrationRow, 0, len(seen.Rows))
	for _, row := range seen.Rows {
		if row.GenerationBefore >= pre.Generation {
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		return record
	}
	slices.SortFunc(rows, func(a, b storage.MigrationRow) int {
		return cmp.Compare(a.GenerationBefore, b.GenerationBefore)
	})
	first := rows[0]
	format, generation := pre.Format, first.GenerationBefore
	for _, row := range rows {
		if row.Result != "applied" || row.FromVersion != format || row.ToVersion != format+1 || row.ToVersion > target ||
			row.GenerationBefore != generation || row.GenerationAfter <= generation || row.Snapshot != first.Snapshot {
			return record
		}
		format, generation = row.ToVersion, row.GenerationAfter
	}
	if seen.Format != format || seen.Generation < generation {
		return record
	}
	snapshot := filepath.Clean(first.Snapshot)
	snapshotDir := filepath.Join(root, "snapshots")
	if !filepath.IsAbs(snapshot) || !strings.EqualFold(filepath.VolumeName(snapshot), filepath.VolumeName(snapshotDir)) {
		return record
	}
	rel, err := filepath.Rel(snapshotDir, snapshot)
	if err != nil || !filepath.IsLocal(rel) || filepath.Base(rel) != rel {
		return record
	}
	manifest, err := migrate.ReadManifest(snapshotDir, rel)
	if err != nil || manifest.FormatVersion != pre.Format || manifest.Generation != first.GenerationBefore ||
		manifest.Hat != pre.Hat || manifest.Origin != pre.BusOrigin {
		return record
	}
	path := platform.ToContractPath(snapshot)
	record.Evidence, record.Snapshot = evidenceChain, &path
	record.SnapshotSHA256, record.GenerationAfter = &manifest.SHA256, &generation
	return record
}

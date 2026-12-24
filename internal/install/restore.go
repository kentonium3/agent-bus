package install

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

type ResetInput = struct {
	Origin, Hat string
	Clock       platform.Clock
	Previous    *storage.Store
	LiveEpoch   uint64
}

type ResetResult = struct {
	Credentials, RegistrationKeys, Sessions, StalledWork, Alerts int
	OperatorID, OperatorSecret                                   string
}

const (
	maintenanceDB  = "store.db"
	operatorBearer = "operator.bearer"
)

// The points at which a restore can be interrupted. A test stops the command
// at one of them, as a crash would, and then runs it again.
const (
	restoreSourceStaged       = 1  // the snapshot is copied into the stage
	restoreSourceVerified     = 2  // the staged copy is verified, and migrated if it was older
	restoreBackedUp           = 3  // the live store and settings are backed up
	restoreStoreReset         = 4  // the staged store is reset
	restoreStoreChecked       = 5  // the reset store is read back
	restoreBearerStaged       = 6  // the new bearer is in the stage
	restoreDatabasePublished  = 7  // the live store is the staged one
	restoreBearerPublished    = 8  // the live bearer is the staged one
	restorePairingInvalidated = 9  // the hosted pairing is removed
	restoreStageDurable       = 10 // backups and stage are synced, no record yet
	restoreRecorded           = 11 // the record is durable, nothing is replaced
	restoreSettingsPublished  = 12 // the live settings are the staged ones
	restoreRecordCleared      = 13 // the record is removed, the stage is not
	restoreSettingsAside      = 14 // no live settings file: the staged one is created next
)

var restoreCheckpoint = func(step int) error { return nil }
var copyMaintenanceBytes = io.Copy

func ControllerRestore(families []storage.Family, reset func(*storage.Store, ResetInput) (ResetResult, error)) cli.Handler {
	return func(_ context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
		root, unlock, err := lockMaintenanceRoot(options["root"], unsafeLocation("root"))
		if err != nil {
			return contract.Result{}, err
		}
		defer unlock()
		r := restoration{root: root, given: commandRoot(options["root"], root), families: families, reset: reset, log: os.Stderr}
		return r.run(options["snapshot"], options["confirm"])
	}
}

func restore(root, name, confirm string, families []storage.Family, reset func(*storage.Store, ResetInput) (ResetResult, error), log io.Writer) (contract.Result, error) {
	r := restoration{root: root, given: root, families: families, reset: reset, log: log}
	return r.run(name, confirm)
}

// restoration is one run of the restore command. The caller holds the root lock.
type restoration struct {
	root, given string
	families    []storage.Family
	reset       func(*storage.Store, ResetInput) (ResetResult, error)
	log         io.Writer
	ep          endpoint
	suite       hostedSuite
}

// restoreSource is a snapshot that passed every check that needs no copy.
type restoreSource struct {
	name     string
	manifest migrate.Manifest
	settings []byte // nil below the settings format
}

func (s restoreSource) settingsDigest() *string {
	if s.manifest.AdminSettings.SHA256 == "" {
		return nil
	}
	return &s.manifest.AdminSettings.SHA256
}

// run reads the record first, under the root lock, before anything is
// removed or replaced (AD-7). With a record, the run continues that restore:
// it needs no new confirmation, and it is the only restore the root accepts.
// Without one nothing was replaced, so a stage left behind is discarded and
// the restore starts again.
func (r *restoration) run(name, confirm string) (contract.Result, error) {
	fault := contract.Refuse(contract.CodeInternalError)
	record, raw, pending, err := readRestoreRecord(r.root)
	if err != nil {
		return contract.Result{}, fault
	}
	if pending && name != record.Snapshot.Name {
		return contract.Result{}, adminsettings.RestorePending(raw, r.given)
	}
	keep := ""
	if pending {
		keep = record.Stage.Directory
	}
	if err := discardRestoreStages(r.root, keep); err != nil {
		return contract.Result{}, fault
	}
	if !pending {
		return r.begin(name, confirm)
	}
	if err := r.readEndpoint(); err != nil {
		return contract.Result{}, err
	}
	release, err := r.fence()
	if err != nil {
		return contract.Result{}, err
	}
	defer release()
	if r.stageDamaged(record) {
		if record, err = r.rebuild(record, confirm); err != nil {
			return contract.Result{}, err
		}
	} else if err := discardIssuanceAttempts(r.ep.Origin); err != nil {
		return contract.Result{}, err
	}
	return r.finish(record)
}

func (r *restoration) readEndpoint() error {
	raw, err := platform.ReadOwnerFile(filepath.Join(r.root, "endpoint.json"))
	if err != nil {
		return unsafeLocation("root")
	}
	return decodeMachine(raw, endpointShape, &r.ep)
}

// fence takes the hosted suite's lock when the root has hosted files, so no
// hosted command runs between the replacements.
func (r *restoration) fence() (func(), error) {
	if sameHostedDestination(filepath.Join(r.root, hostedFeatureFile), nil) &&
		sameHostedDestination(filepath.Join(r.root, t3PairingFile), nil) {
		return func() {}, nil
	}
	suite, err := openHostedSuite(r.root, r.ep.Hat, r.ep.Origin)
	if err != nil {
		return nil, err
	}
	release, _, err := suite.lock(false)
	if err != nil {
		return nil, err
	}
	r.suite = suite
	return func() { _ = release() }, nil
}

// source verifies the snapshot's manifest and settings and that it belongs to
// this root. The database bytes are verified as they are copied, in stage.
func (r *restoration) source(name string) (restoreSource, error) {
	// The manifest alone says whose snapshot this is. That is answered before
	// the settings member is looked at.
	dir := filepath.Join(r.root, "snapshots")
	manifest, err := migrate.ReadManifest(dir, name)
	switch {
	case errors.Is(err, migrate.ErrSnapshotName), errors.Is(err, migrate.ErrSnapshotMissing):
		return restoreSource{}, contract.Refuse(contract.CodeNotFound)
	case errors.Is(err, migrate.ErrSnapshotUnsafe):
		return restoreSource{}, unsafeLocation("snapshot")
	case err != nil:
		return restoreSource{}, contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]string{"role": "snapshot_manifest"})
	}
	if err := r.readEndpoint(); err != nil {
		return restoreSource{}, err
	}
	switch {
	case manifest.Hat != r.ep.Hat:
		return restoreSource{}, contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"member": "hat"})
	case manifest.Origin != r.ep.Origin:
		return restoreSource{}, contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"member": "origin"})
	case manifest.FormatVersion < 1 || manifest.FormatVersion > storage.CurrentFormat:
		// An older snapshot is migrated in the stage. Nothing reads a newer one.
		return restoreSource{}, storage.FormatRequired(manifest.FormatVersion)
	}
	_, settings, err := migrate.ReadSnapshot(dir, name)
	switch {
	case errors.Is(err, migrate.ErrSnapshotSettings):
		// The manifest binds the settings too: they are absent or changed.
		return restoreSource{}, snapshotMismatch("sha256")
	case errors.Is(err, migrate.ErrSnapshotUnsafe):
		return restoreSource{}, unsafeLocation("snapshot")
	case err != nil:
		return restoreSource{}, contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]string{"role": "snapshot_manifest"})
	}
	return restoreSource{name, manifest, settings}, nil
}

// restoreLive is the live store and settings as a restore finds them. Absent
// and unreadable are different: an absent file has no digest and no backup, an
// unreadable store has both and only its epoch and join intents are lost.
type restoreLive struct {
	store        maintenanceState
	storeDigest  *string
	settings     []byte
	settingsHash *string
}

func (r *restoration) inspectLive() (restoreLive, error) {
	var live restoreLive
	path := filepath.Join(r.root, maintenanceDB)
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		state, err := inspectLiveMaintenanceDB(path, r.families)
		if errors.Is(err, storage.ErrServerRunning) {
			return live, err
		}
		if state.hash == "" {
			// An unreadable database can still be backed up as owner-only bytes.
			rawHash, hashErr := rollbackFileHash(r.root, maintenanceDB)
			if hashErr != nil {
				return live, err
			}
			state.hash = rawHash
		}
		live.store, live.storeDigest = state, &state.hash
	}
	settings, exists, err := readLiveSettings(r.root)
	if err != nil {
		return live, contract.Refuse(contract.CodeInternalError)
	}
	if exists {
		digest := bytesDigest(settings)
		live.settings, live.settingsHash = settings, &digest
	}
	return live, nil
}

// readLiveSettings reads the settings file whatever its mode: an editor may
// have widened it, and the restore replaces it all the same. Anything that is
// not a regular file is an error, since it cannot be backed up as bytes.
func readLiveSettings(root string) ([]byte, bool, error) {
	path := adminsettings.Path(root)
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return nil, false, errors.Join(err, os.ErrInvalid)
	}
	data, err := platform.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	return data, err == nil, err
}

// restoreConfirmation binds what a restore reads and what it replaces: the
// snapshot, its settings, the live store and the live settings. A nil digest
// states that the file is absent and is encoded as null.
func restoreConfirmation(source string, sourceSettings, liveStore, liveSettings *string) string {
	raw, _ := json.Marshal([4]*string{&source, sourceSettings, liveStore, liveSettings})
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

// restoreCandidate is the staged store, verified and at the current format,
// held open for the reset. pin keeps the file that was verified.
type restoreCandidate struct {
	stage, path string
	pin         *os.File
	identity    os.FileInfo
	store       *storage.Store
	verify      func(*storage.Store) error
	// settings is the digest of the settings this store runs with, from the
	// verified snapshot or from the migration that derived them.
	settings string
}

func (c *restoreCandidate) close() {
	if c.store != nil {
		c.store.Close()
		c.store = nil
	}
	if c.pin != nil {
		c.pin.Close()
	}
}

func (c *restoreCandidate) open(families []storage.Family) (string, error) {
	st, hash, err := openMaintenanceDBMatching(c.path, families, storage.Options{Clock: platform.SystemClock{}}, c.identity)
	if err != nil {
		return "", err
	}
	c.store = st
	return hash, c.verify(st)
}

// stage copies the snapshot into a new stage directory and verifies the copy.
// It is one step: the database is hashed as it is copied and must match the
// manifest, and the copy must open at the format the manifest states and
// agree with it. A snapshot from before the current format is then migrated
// in the stage, by the steps of controller migrate, and the settings that
// migration derives are staged beside it. Nothing outside the stage changes.
func (r *restoration) stage(src restoreSource) (c *restoreCandidate, err error) {
	dir := filepath.Join(r.root, "snapshots")
	source, err := openMaintenanceSource(dir, src.name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, contract.Refuse(contract.CodeNotFound)
	}
	if err != nil {
		return nil, unsafeLocation("snapshot")
	}
	defer source.Close()
	stage, err := newRestoreStage(r.root)
	if err != nil {
		return nil, err
	}
	c = &restoreCandidate{stage: stage, path: filepath.Join(r.root, stage, stageStore), verify: func(*storage.Store) error { return nil }}
	staged := c // A failed return sets c to nil.
	defer func() {
		if err != nil {
			staged.close()
			os.RemoveAll(filepath.Join(r.root, stage))
		}
	}()
	hash, err := copyMaintenanceFile(source, c.path)
	if err != nil {
		return nil, err
	}
	if err := restoreCheckpoint(restoreSourceStaged); err != nil {
		return nil, err
	}
	if hash != src.manifest.SHA256 {
		return nil, snapshotMismatch("sha256")
	}
	// Pin once: the reset runs on the very file that was verified.
	if c.pin, err = platform.OpenOwnerOnly(c.path); err != nil {
		return nil, snapshotMismatch("format_version")
	}
	if c.identity, err = c.pin.Stat(); err != nil {
		return nil, snapshotMismatch("format_version")
	}
	stagedSettings := filepath.Join(r.root, stage, stageSettings)
	if src.manifest.FormatVersion == storage.CurrentFormat {
		c.verify = func(st *storage.Store) error { return verifySnapshot(st, src.manifest) }
		pinned, err := c.open(r.families)
		var refusal *contract.Refusal
		if err != nil && !errors.As(err, &refusal) {
			return nil, snapshotMismatch("format_version")
		}
		if pinned != hash {
			return nil, snapshotMismatch("sha256")
		}
		if err != nil {
			return nil, err
		}
		// The settings the snapshot ran with, byte for byte.
		if err := platform.WriteAtomic(stagedSettings, src.settings, 0600); err != nil {
			return nil, err
		}
		c.settings = src.manifest.AdminSettings.SHA256
	} else {
		carried := src.manifest.FormatVersion >= migrate.SettingsFormat
		if carried {
			// No later step makes a settings file: the snapshot's own are staged.
			if err := platform.WriteAtomic(stagedSettings, src.settings, 0600); err != nil {
				return nil, err
			}
		}
		c.settings, err = migrateStaged(filepath.Join(r.root, stage), filepath.Join(dir, src.name), func(store *storage.MigrationStore, format int) error {
			if format != src.manifest.FormatVersion {
				return snapshotMismatch("format_version")
			}
			if err := store.Validate(format); err != nil {
				return snapshotMismatch("format_version")
			}
			return verifySnapshot(store, src.manifest)
		})
		if err != nil {
			return nil, err
		}
		if carried {
			c.settings = src.manifest.AdminSettings.SHA256
		}
		if _, err := c.open(r.families); err != nil {
			return nil, contract.Refuse(contract.CodeInternalError)
		}
	}
	return c, restoreCheckpoint(restoreSourceVerified)
}

// migrateStaged brings the store in dir, a private copy, to the current
// format with the steps of controller migrate: a copy from before the settings
// format has its settings extracted from the format-6 view and published in
// dir, never in the root (settings is their digest, empty for a later copy,
// whose settings the caller stages), and each journal
// row names source, the file the copy was made from. verify runs first, on
// the copy as it was written, with the definitions of its own format.
func migrateStaged(dir, source string, verify func(*storage.MigrationStore, int) error) (settings string, err error) {
	if err := migrate.Validate(); err != nil {
		return "", err
	}
	err = storage.WithMigrationStore(dir, migrate.Families(), false, func(store *storage.MigrationStore, format int) error {
		if err := verify(store, format); err != nil {
			return err
		}
		if format < 1 || format >= storage.CurrentFormat {
			return storage.FormatRequired(format)
		}
		var generation uint64
		if err := store.View(func(tx *storage.Tx) error {
			meta, err := tx.Meta()
			generation = meta.Generation
			return err
		}); err != nil {
			return err
		}
		if err := store.OpenWritable(format, generation); err != nil {
			return err
		}
		for _, step := range migrate.Steps()[format-1 : storage.CurrentFormat-1] {
			options := storage.MigrationStepOptions{Final: step.To == storage.CurrentFormat}
			if step.To == migrate.SettingsFormat {
				data, err := migrate.ExtractSettings(store)
				if err != nil {
					return err
				}
				published, err := migrate.PublishSettings(dir, data)
				if err != nil {
					return err
				}
				options.AdminSettingsSHA256, settings = published.SHA256, published.SHA256
			}
			if _, err := store.Apply(step.From, step.To, source, step.Apply, options); err != nil {
				return err
			}
		}
		return store.StrictReopen(storage.CurrentFormat, nil)
	})
	return settings, err
}

// begin starts a restore: it verifies the source, asks for the confirmation,
// and only then backs up, resets and stages. The record is published last,
// when everything it names is durable. Until then the live files are
// untouched and an interruption leaves nothing in force.
func (r *restoration) begin(name, confirm string) (contract.Result, error) {
	src, err := r.source(name)
	if err != nil {
		return contract.Result{}, err
	}
	candidate, err := r.stage(src)
	if err != nil {
		return contract.Result{}, err
	}
	recorded := false
	defer func() {
		candidate.close()
		if !recorded {
			os.RemoveAll(filepath.Join(r.root, candidate.stage))
		}
	}()
	live, err := r.inspectLive()
	if err != nil {
		return contract.Result{}, err
	}
	expected := restoreConfirmation(src.manifest.SHA256, src.settingsDigest(), live.storeDigest, live.settingsHash)
	if confirm != expected {
		return contract.Result{}, contract.Refuse(contract.CodeConfirmationRequired).
			WithData(map[string]string{"expected_digest": expected})
	}
	release, err := r.fence()
	if err != nil {
		return contract.Result{}, err
	}
	defer release()

	// Backups are new files: neither replaces anything.
	var original restoreOriginal
	now := platform.SystemClock{}.Now()
	if live.storeDigest != nil {
		backup, err := backupMaintenanceDB(r.root, live.store, now)
		if err != nil {
			return contract.Result{}, err
		}
		original.Store = &restoreBackup{SHA256: live.store.hash, Backup: backup}
	}
	if live.settingsHash != nil {
		backup, err := backupSettings(r.root, live.settings, now)
		if err != nil {
			return contract.Result{}, err
		}
		original.Settings = &restoreBackup{SHA256: *live.settingsHash, Backup: backup}
	}
	if err := restoreCheckpoint(restoreBackedUp); err != nil {
		return contract.Result{}, err
	}
	record, err := r.build(src, candidate, original)
	if err != nil {
		return contract.Result{}, err
	}
	if err := discardIssuanceAttempts(r.ep.Origin); err != nil {
		return contract.Result{}, err
	}
	if err := r.record(record); err != nil {
		// A rename can succeed before its directory sync reports an error:
		// what was published decides whether the stage is still needed.
		recorded = r.published(record)
		return contract.Result{}, err
	}
	recorded = true
	return r.finish(record)
}

// published reports whether the record in the root names this record's
// stage. A record that cannot be read may: its stage is then kept.
func (r *restoration) published(record restoreRecord) bool {
	live, _, exists, err := readRestoreRecord(r.root)
	return err != nil || exists && live.Stage.Directory == record.Stage.Directory
}

// record publishes the record once the stage and the backups are durable.
func (r *restoration) record(record restoreRecord) error {
	if err := syncRestoreStage(r.root, record.Stage.Directory); err != nil {
		return err
	}
	// The record names only files that are what it says they are.
	stage := filepath.Join(r.root, record.Stage.Directory)
	if hash, err := rollbackFileHash(stage, stageStore); err != nil || hash != record.Stage.Store ||
		ownerFileDigest(filepath.Join(stage, stageSettings)) != record.Stage.Settings ||
		ownerFileDigest(filepath.Join(stage, stageBearer)) != record.Stage.Bearer {
		return contract.Refuse(contract.CodeInternalError)
	}
	if err := restoreCheckpoint(restoreStageDurable); err != nil {
		return err
	}
	if err := publishRestoreRecord(r.root, record); err != nil {
		return err
	}
	return restoreCheckpoint(restoreRecorded)
}

// build resets the staged store and stages the new bearer beside it. The
// reset reads the identity epoch and the join intents of the store that the
// restore replaces from that store's backup, with the format the backup has,
// so a rebuilt stage gets the same epoch and the same intents as the first.
func (r *restoration) build(src restoreSource, candidate *restoreCandidate, original restoreOriginal) (restoreRecord, error) {
	fault := contract.Refuse(contract.CodeInternalError)
	var record restoreRecord
	input := ResetInput{Origin: r.ep.Origin, Hat: r.ep.Hat, Clock: platform.SystemClock{}}
	if original.Store != nil {
		previous, epoch, err := r.previous(*original.Store, candidate.stage)
		if err != nil {
			return record, err
		}
		if previous != nil {
			defer previous.Close()
		}
		input.Previous, input.LiveEpoch = previous, epoch
	}
	st := candidate.store
	result, resetErr := r.reset(st, input)
	if input.Previous != nil && errors.Is(resetErr, storage.ErrLiveJoinIntentCorrupt) {
		// The failed update rolled back. Reopen the pinned candidate so reset
		// can claim fresh storage owner handles.
		candidate.store = nil
		if st.Close() != nil {
			return record, fault
		}
		if _, err := candidate.open(r.families); err != nil {
			return record, fault
		}
		st = candidate.store
		logMaintenanceWarning(r.log, platform.SystemClock{}, "damaged_join_intent_skipped", string(contract.CodeRecordCorrupt))
		input.Previous = nil
		result, resetErr = r.reset(st, input)
	}
	candidate.store = nil
	closeErr := st.Close()
	if resetErr != nil || closeErr != nil || result.OperatorSecret == "" {
		// A reset implementation can return an error containing sensitive input.
		return record, fault
	}
	if _, err := candidate.pin.Seek(0, io.SeekStart); err != nil {
		return record, fault
	}
	resetHash, err := maintenanceFileHash(candidate.pin)
	if err != nil {
		return record, fault
	}
	if err := restoreCheckpoint(restoreStoreReset); err != nil {
		return record, err
	}
	after, err := inspectMaintenanceDB(candidate.path, r.families, false)
	if err != nil || after.hash != resetHash {
		return record, fault
	}
	if err := restoreCheckpoint(restoreStoreChecked); err != nil {
		return record, err
	}
	stage := filepath.Join(r.root, candidate.stage)
	bearer := []byte(result.OperatorSecret + "\n")
	if err := platform.WriteAtomic(filepath.Join(stage, stageBearer), bearer, 0600); err != nil {
		return record, err
	}
	if err := restoreCheckpoint(restoreBearerStaged); err != nil {
		return record, err
	}
	// The staged settings are the verified source's, not whatever is there.
	if candidate.settings == "" || ownerFileDigest(filepath.Join(stage, stageSettings)) != candidate.settings ||
		ownerFileDigest(filepath.Join(stage, stageBearer)) != bytesDigest(bearer) {
		return record, fault
	}
	return restoreRecord{
		Snapshot: restoreSnapshot{Name: src.name, SHA256: src.manifest.SHA256, SettingsSHA256: src.settingsDigest()},
		Original: original,
		Stage:    restoreStage{Directory: candidate.stage, Store: resetHash, Settings: candidate.settings, Bearer: bytesDigest(bearer)},
		Result: restoreOutcome{
			Credentials: result.Credentials, RegistrationKeys: result.RegistrationKeys, Sessions: result.Sessions,
			StalledWork: result.StalledWork, Alerts: result.Alerts, EpochFallback: input.LiveEpoch == 0,
		},
	}, nil
}

// previous opens the backup of the store that the restore replaces and reads
// its identity epoch. A store at the current format is opened as it is. One
// from before the current format is read with its own frozen format: a copy in
// the stage is brought forward by the migration's steps and then opened. Only
// bytes that are not a store (storage.UnreadableContent) give no intents and the epoch the metadata still shows, if any. Every other
// failure, such as a directory, a copy or a write that fails, aborts the
// restore: a full disk must not drop the join intents or reuse an old epoch.
func (r *restoration) previous(original restoreBackup, stage string) (*storage.Store, uint64, error) {
	fault := contract.Refuse(contract.CodeInternalError)
	path := filepath.Join(r.root, original.Backup)
	state, err := inspectLiveMaintenanceDB(path, r.families)
	if state.hash == "" {
		// An unreadable store has no state, only its bytes.
		state.hash, _ = rollbackFileHash(r.root, original.Backup)
	}
	if state.hash != original.SHA256 {
		// The backup is not the store that was confirmed.
		return nil, 0, fault
	}
	if err == nil {
		previous, hash, err := openMaintenanceDB(path, r.families, storage.Options{ReadOnly: true})
		if err != nil || hash != original.SHA256 {
			if previous != nil {
				_ = previous.Close()
			}
			return nil, 0, fault
		}
		return previous, state.identityEpoch, nil
	}
	if !storage.UnreadableContent(err) {
		return nil, 0, fault
	}
	previous, epoch, err := r.frozenPrevious(path, original.SHA256, filepath.Join(r.root, stage, "previous"))
	switch {
	case err == nil:
		return previous, epoch, nil
	case storage.UnreadableContent(err):
		return nil, state.identityEpoch, nil
	}
	return nil, 0, fault
}

// frozenPrevious migrates a private copy of an older store and opens it. A
// panic of the storage engine on damaged pages is reported as unreadable
// content. Preparing the copy can only fail for reasons outside the store.
func (r *restoration) frozenPrevious(path, hash, dir string) (previous *storage.Store, epoch uint64, err error) {
	source, err := openMaintenanceSource(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, 0, err
	}
	defer source.Close()
	if err := errors.Join(os.RemoveAll(dir), platform.CreateOwnerOnlyDir(dir)); err != nil {
		return nil, 0, err
	}
	copied := filepath.Join(dir, maintenanceDB)
	if got, err := copyMaintenanceFile(source, copied); err != nil || got != hash {
		return nil, 0, errors.Join(err, os.ErrInvalid)
	}
	defer func() {
		if recover() != nil {
			previous, epoch, err = nil, 0, storage.ErrPinnedInspectionPanic
		}
	}()
	keep := func(*storage.MigrationStore, int) error { return nil }
	if _, err := migrateStaged(dir, path, keep); err != nil {
		return nil, 0, err
	}
	state, err := inspectMaintenanceDB(copied, r.families, false)
	if err != nil {
		return nil, 0, err
	}
	previous, _, err = openMaintenanceDB(copied, r.families, storage.Options{ReadOnly: true})
	return previous, state.identityEpoch, err
}

// stageDamaged reports whether a staged file that a replacement still needs
// is missing or is not the file the record names. A staged file whose live
// file is already in place is no longer needed.
func (r *restoration) stageDamaged(record restoreRecord) bool {
	stage := filepath.Join(r.root, record.Stage.Directory)
	for _, file := range []struct{ name, live, staged string }{
		{stageStore, liveStoreDigest(r.root), record.Stage.Store},
		{stageSettings, ownerFileDigest(adminsettings.Path(r.root)), record.Stage.Settings},
		{stageBearer, ownerFileDigest(filepath.Join(r.root, operatorBearer)), record.Stage.Bearer},
	} {
		if file.live != file.staged && ownerFileDigest(filepath.Join(stage, file.name)) != file.staged {
			return true
		}
	}
	return false
}

// liveStoreDigest is the digest of the live store's bytes, or "" without one.
func liveStoreDigest(root string) string {
	hash, err := rollbackFileHash(root, maintenanceDB)
	if err != nil {
		return ""
	}
	return hash
}

// rebuild replaces a damaged stage. It asks for a confirmation again, bound
// to the same snapshot and to the live files as they now are. With it, a
// complete set is built from the verified snapshot and the original backup,
// so the reset starts from the original identity epoch and join intents, and
// the record is replaced in one step. Until that step the old record stays in
// force and a rerun finds the stage damaged again.
func (r *restoration) rebuild(old restoreRecord, confirm string) (restoreRecord, error) {
	src, err := r.source(old.Snapshot.Name)
	if err != nil {
		return old, err
	}
	if settings := src.settingsDigest(); src.manifest.SHA256 != old.Snapshot.SHA256 ||
		(settings == nil) != (old.Snapshot.SettingsSHA256 == nil) || settings != nil && *settings != *old.Snapshot.SettingsSHA256 {
		// Not the snapshot, or not the settings, that the record was confirmed with.
		return old, snapshotMismatch("sha256")
	}
	candidate, err := r.stage(src)
	if err != nil {
		return old, err
	}
	recorded := false
	defer func() {
		candidate.close()
		if !recorded {
			os.RemoveAll(filepath.Join(r.root, candidate.stage))
		}
	}()
	live, err := r.inspectLive()
	if err != nil {
		return old, err
	}
	expected := restoreConfirmation(src.manifest.SHA256, src.settingsDigest(), live.storeDigest, live.settingsHash)
	if confirm != expected {
		return old, contract.Refuse(contract.CodeConfirmationRequired).
			WithData(map[string]string{"expected_digest": expected})
	}
	record, err := r.build(src, candidate, old.Original)
	if err != nil {
		return old, err
	}
	if err := discardIssuanceAttempts(r.ep.Origin); err != nil {
		return old, err
	}
	if err := r.record(record); err != nil {
		recorded = r.published(record)
		return old, err
	}
	recorded = true
	// The old stage is named by no record now.
	if err := discardRestoreStages(r.root, record.Stage.Directory); err != nil {
		return old, contract.Refuse(contract.CodeInternalError)
	}
	return record, nil
}

// finish makes the live files the staged ones, in the order store, settings,
// bearer, and skips each that is already in place. A failure leaves the record
// and the stage as they are: a rename can succeed before its directory sync
// reports an error, so the next run reads what was published and goes on from
// there. When all three live files match the record it is removed, its
// directory synced, and only then the stage discarded.
func (r *restoration) finish(record restoreRecord) (contract.Result, error) {
	fault := contract.Refuse(contract.CodeInternalError)
	stage := filepath.Join(r.root, record.Stage.Directory)
	live := filepath.Join(r.root, maintenanceDB)
	if r.suite.root != "" && !sameHostedDestination(filepath.Join(r.suite.root, t3PairingFile), nil) {
		if err := r.suite.invalidateT3Pairing(r.log); err != nil {
			return contract.Result{}, err
		}
	}
	if found := liveStoreDigest(r.root); found != record.Stage.Store {
		if err := r.preserveStore(record, found); err != nil {
			return contract.Result{}, err
		}
		if _, err := replaceMaintenanceDB(live, filepath.Join(stage, stageStore), record.Stage.Store, platform.WriteAtomicStrict); err != nil {
			return contract.Result{}, err
		}
	}
	if err := restoreCheckpoint(restoreDatabasePublished); err != nil {
		return contract.Result{}, err
	}
	if err := r.replaceSettings(record); err != nil {
		return contract.Result{}, err
	}
	if err := restoreCheckpoint(restoreSettingsPublished); err != nil {
		return contract.Result{}, err
	}
	bearerPath := filepath.Join(r.root, operatorBearer)
	if ownerFileDigest(bearerPath) != record.Stage.Bearer {
		bearer, err := platform.ReadOwnerFile(filepath.Join(stage, stageBearer))
		if err != nil || bytesDigest(bearer) != record.Stage.Bearer {
			return contract.Result{}, fault
		}
		if err := platform.WriteAtomic(bearerPath, bearer, 0600); err != nil {
			return contract.Result{}, err
		}
	}
	if err := restoreCheckpoint(restoreBearerPublished); err != nil {
		return contract.Result{}, err
	}
	// All three, or the record stays.
	if liveStoreDigest(r.root) != record.Stage.Store || ownerFileDigest(adminsettings.Path(r.root)) != record.Stage.Settings ||
		ownerFileDigest(bearerPath) != record.Stage.Bearer {
		return contract.Result{}, fault
	}
	if err := clearRestoreRecord(r.root); err != nil {
		// The removal can have happened before its sync failed. If the record
		// is gone the restore is complete; otherwise the next run clears it.
		if _, _, pending, readErr := readRestoreRecord(r.root); pending || readErr != nil {
			return contract.Result{}, err
		}
		// Out of view is not durable: a record that came back after a power
		// cut would stand beside a bus that has taken new writes. Sync again,
		// and keep the stage for that record if this fails too.
		if err := syncRestoreRoot(r.root); err != nil {
			return contract.Result{}, err
		}
	}
	if err := restoreCheckpoint(restoreRecordCleared); err != nil {
		return contract.Result{}, err
	}
	if err := os.RemoveAll(stage); err != nil {
		logMaintenanceWarning(r.log, platform.SystemClock{}, "restore_stage_kept", string(contract.CodeInternalError))
	}
	data := map[string]any{
		"root": platform.ToContractPath(r.root), "snapshot": record.Snapshot.Name,
		"credentials_revoked": record.Result.Credentials, "registration_keys_revoked": record.Result.RegistrationKeys,
		"sessions_retired": record.Result.Sessions, "work_stalled": record.Result.StalledWork,
		"alerts": record.Result.Alerts, "operator_bearer_file": operatorBearer,
	}
	if record.Original.Store != nil {
		data["backup"] = record.Original.Store.Backup
	}
	if record.Result.EpochFallback {
		data["identity_epoch_fallback"] = true
	}
	return contract.Result{Code: contract.CodeOK, Data: data}, nil
}

// preserveStore makes sure the live store about to be replaced is kept
// somewhere. It normally is the confirmed original, whose backup the record
// names. Any other store, such as the one an earlier stage published before it
// was damaged, is backed up first, as a new file.
func (r *restoration) preserveStore(record restoreRecord, found string) error {
	if found == "" {
		if _, err := os.Lstat(filepath.Join(r.root, maintenanceDB)); errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		// A store that cannot be read as an owner-only file is not replaced.
		return contract.Refuse(contract.CodeInternalError)
	}
	if original := record.Original.Store; original != nil && original.SHA256 == found {
		if hash, err := rollbackFileHash(r.root, original.Backup); err == nil && hash == found {
			return nil
		}
	}
	// The backup's name states the generation of the store it holds, when
	// the store can be read; an unreadable one is kept under generation 0.
	state, _ := inspectLiveMaintenanceDB(filepath.Join(r.root, maintenanceDB), r.families)
	if state.hash != found {
		state = maintenanceState{hash: found}
	}
	_, err := backupMaintenanceDB(r.root, state, platform.SystemClock{}.Now())
	return err
}

// replaceSettings makes the live settings the staged bytes without losing a
// file an admin may have edited. An editor takes no lock, so the file can
// change at any moment. The live file is therefore never written over: it is
// moved to a new name, whatever it holds at that moment, and the staged file
// is created where no file is. A save that lands between the two is moved
// aside in turn.
func (r *restoration) replaceSettings(record restoreRecord) error {
	fault := contract.Refuse(contract.CodeInternalError)
	path := adminsettings.Path(r.root)
	staged, err := platform.ReadOwnerFile(filepath.Join(r.root, record.Stage.Directory, stageSettings))
	for range 4 {
		if ownerFileDigest(path) == record.Stage.Settings {
			return nil
		}
		if err != nil || bytesDigest(staged) != record.Stage.Settings {
			return fault
		}
		if err := moveSettingsAside(r.root); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := restoreCheckpoint(restoreSettingsAside); err != nil {
			return err
		}
		if err := adminsettings.Create(r.root, staged); !errors.Is(err, fs.ErrExist) {
			return err
		}
	}
	return fault
}

func settingsBackupName(stamp time.Time) string {
	return settingsBackupPrefix + strings.ReplaceAll(contract.FormatTime(stamp), ":", "-")
}

// backupSettings publishes data as a new owner-only backup file and returns
// its name. It replaces nothing: a taken name moves the stamp on.
func backupSettings(root string, data []byte, stamp time.Time) (string, error) {
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	for ; ; stamp = stamp.Add(time.Millisecond) {
		name := settingsBackupName(stamp)
		err := dir.Publish(func(w io.Writer) error {
			_, err := w.Write(data)
			return err
		}, func() (string, error) { return name, nil })
		if !errors.Is(err, fs.ErrExist) {
			return name, err
		}
	}
}

// moveSettingsAside renames the live settings file to a new backup name. The
// rename never replaces a file, so the bytes an admin last saved are kept
// whatever they are.
func moveSettingsAside(root string) error {
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	for stamp := time.Now(); ; stamp = stamp.Add(time.Millisecond) {
		if err := dir.MoveNew(adminsettings.FileName, settingsBackupName(stamp)); !errors.Is(err, fs.ErrExist) {
			return err
		}
	}
}

func logMaintenanceWarning(w io.Writer, clock platform.Clock, event, code string) {
	const component = "maintenance"
	logger := platform.NewLogger(w, clock, platform.Registry{
		Components: []string{component}, Events: []string{event}, Codes: []string{code},
	})
	logger.Log("warn", component, event, platform.Fields{Code: code, Count: 1})
}

func verifySnapshot(st interface {
	WithSnapshot(func(storage.Meta, uint64, func(io.Writer) error) error) error
}, m migrate.Manifest) error {
	readMetadata := false
	err := st.WithSnapshot(func(meta storage.Meta, last uint64, _ func(io.Writer) error) error {
		readMetadata = true
		switch {
		case meta.FormatVersion != m.FormatVersion:
			return snapshotMismatch("format_version")
		case meta.Generation != m.Generation:
			return snapshotMismatch("generation")
		case last != m.LastSequence:
			return snapshotMismatch("last_sequence")
		case meta.Hat != m.Hat:
			return snapshotMismatch("hat")
		case meta.BusOrigin != m.Origin:
			return snapshotMismatch("origin")
		}
		return nil
	})
	if err != nil && !readMetadata {
		return snapshotMismatch("last_sequence")
	}
	return err
}

func snapshotMismatch(member string) error {
	return contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]string{"role": "snapshot", "member": member})
}

func openMaintenanceSource(dir, name string) (*os.File, error) {
	root, err := platform.OpenOwnerRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return platform.VerifiedDatabase(root)(filepath.Join(dir, name), os.O_RDONLY, 0)
}

func lockMaintenanceRoot(path string, invalid error) (string, func() error, error) {
	abs, err := filepath.Abs(path)
	if err != nil || path == "" {
		return "", nil, contract.Refuse(contract.CodeUsageInvalid)
	}
	root, err := physicalRoot(abs)
	if err != nil || platform.CheckOwnerOnly(root) != nil {
		return "", nil, invalid
	}
	unlock, err := storage.LockRoot(root)
	return root, unlock, err
}

func openMaintenanceDB(path string, families []storage.Family, opts storage.Options) (*storage.Store, string, error) {
	return openMaintenanceDBMatching(path, families, opts, nil)
}

func openMaintenanceDBMatching(path string, families []storage.Family, opts storage.Options, identity os.FileInfo) (*storage.Store, string, error) {
	root, err := platform.OpenOwnerRoot(filepath.Dir(path))
	if err != nil {
		return nil, "", err
	}
	defer root.Close()
	open := platform.VerifiedDatabase(root)
	opts.OpenFile = open
	if identity != nil {
		opts.OpenFile = func(path string, flags int, mode os.FileMode) (*os.File, error) {
			file, err := open(path, flags, mode)
			if err != nil {
				return nil, err
			}
			info, err := file.Stat()
			if err != nil || !os.SameFile(identity, info) {
				file.Close()
				return nil, os.ErrPermission
			}
			return file, nil
		}
	}
	return storage.OpenPinned(path, families, opts)
}

func maintenanceFileHash(file *os.File) (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

type maintenanceState struct {
	generation    uint64
	identityEpoch uint64
	hash          string
	digest        string
	readable      bool
}

func inspectLiveMaintenanceDB(path string, families []storage.Family) (maintenanceState, error) {
	root, err := platform.OpenOwnerRoot(filepath.Dir(path))
	if err != nil {
		return maintenanceState{}, err
	}
	defer root.Close()

	meta, hash, err := storage.InspectPinned(path, families, platform.VerifiedDatabase(root))
	state := maintenanceState{hash: hash, identityEpoch: meta.IdentityEpoch}
	if err == nil {
		state.generation, state.readable = meta.Generation, true
	}
	return state, err
}

func inspectMaintenanceDB(path string, families []storage.Family, digest bool) (maintenanceState, error) {
	st, hash, err := openMaintenanceDB(path, families, storage.Options{ReadOnly: true})
	if err != nil {
		return maintenanceState{}, err
	}
	state := maintenanceState{hash: hash}
	err = state.read(st, digest)
	return state, errors.Join(err, st.Close())
}

func (state *maintenanceState) read(st *storage.Store, digest bool) error {
	return st.View(func(tx *storage.Tx) error {
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		state.generation, state.identityEpoch = meta.Generation, meta.IdentityEpoch
		if digest {
			state.digest, err = tx.ContentDigest()
			return err
		}
		return nil
	})
}

func removeMaintenanceFile(path string) error {
	file, err := platform.OpenOwnerOnly(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Remove(path)
}

func copyMaintenanceFile(src io.Reader, path string) (string, error) {
	file, err := platform.CreateOwnerOnly(path)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(file, hash), src)
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		os.Remove(path)
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func backupMaintenanceDB(root string, live maintenanceState, stamp time.Time) (string, error) {
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	source, err := dir.OpenOwnerFile(maintenanceDB)
	if err != nil {
		return "", err
	}
	defer source.Close()
	// Advance by a millisecond on collision to keep the contract's timestamp format.
	for ; ; stamp = stamp.Add(time.Millisecond) {
		name := fmt.Sprintf("%s.replaced-%d-%s", maintenanceDB, live.generation,
			strings.ReplaceAll(contract.FormatTime(stamp), ":", "-"))
		err := dir.Publish(func(dst io.Writer) error {
			if _, err := source.Seek(0, io.SeekStart); err != nil {
				return err
			}
			hash := sha256.New()
			if _, err := copyMaintenanceBytes(io.MultiWriter(dst, hash), source); err != nil {
				return err
			}
			if hex.EncodeToString(hash.Sum(nil)) != live.hash {
				return contract.Refuse(contract.CodeInternalError)
			}
			return nil
		}, func() (string, error) { return name, nil })
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return name, err
	}
}

func replaceMaintenanceDB(live, candidate, hash string, write func(string, []byte, os.FileMode) error) (int, error) {
	data, err := platform.ReadOwnerFile(candidate)
	if err != nil {
		return 0, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != hash {
		return 0, contract.Refuse(contract.CodeInternalError)
	}
	return len(data), write(live, data, 0600)
}

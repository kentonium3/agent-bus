package install

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// A restore replaces three files: the store, the settings and the operator
// bearer. restore.pending.json makes them one set (plan AD-7). It is published
// once every backup and every staged file is durable, and removed once all
// three live files are the staged ones. Until then the root holds a restore
// that only the same command may finish: whatever is in the record decides
// what a rerun does, and nothing is decided from the stage alone.
const (
	restoreRecordFile  = contract.RestorePendingFile
	restoreStagePrefix = "restore.stage-"
	// The staged files keep the names of the live files they replace.
	stageStore, stageSettings, stageBearer = maintenanceDB, adminsettings.FileName, operatorBearer
	settingsBackupPrefix                   = adminsettings.FileName + ".replaced-"
)

type restoreRecord struct {
	SchemaVersion int             `json:"schema_version"`
	Snapshot      restoreSnapshot `json:"snapshot"`
	Original      restoreOriginal `json:"original"`
	Stage         restoreStage    `json:"stage"`
	Result        restoreOutcome  `json:"result"`
}

type restoreSnapshot struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	// SettingsSHA256 is nil for a snapshot from before the settings format.
	SettingsSHA256 *string `json:"settings_sha256"`
}

// restoreOriginal describes the live files at confirmation. A nil member
// states that the file was absent: only a file that exists is backed up.
type restoreOriginal struct {
	Store    *restoreBackup `json:"store"`
	Settings *restoreBackup `json:"settings"`
}

type restoreBackup struct {
	SHA256 string `json:"sha256"`
	Backup string `json:"backup"`
}

// restoreStage names the stage directory and the digest of each staged file.
// The bearer's digest covers the file as written, the secret and its newline.
// The secret has 128 random bits, so the digest does not help to find it.
type restoreStage struct {
	Directory string `json:"directory"`
	Store     string `json:"store_sha256"`
	Settings  string `json:"settings_sha256"`
	Bearer    string `json:"bearer_sha256"`
}

// restoreOutcome is what the reset reported, kept so that a resumed restore
// answers as the first run would have, without resetting again.
type restoreOutcome struct {
	Credentials      int  `json:"credentials_revoked"`
	RegistrationKeys int  `json:"registration_keys_revoked"`
	Sessions         int  `json:"sessions_retired"`
	StalledWork      int  `json:"work_stalled"`
	Alerts           int  `json:"alerts"`
	EpochFallback    bool `json:"identity_epoch_fallback"`
}

var errRestoreRecord = errors.New("the restore record does not match its schema")

// encodeRestoreRecord returns the bytes of record, checked against the closed
// shape the reader uses, so nothing is published that a rerun would refuse.
func encodeRestoreRecord(record restoreRecord) ([]byte, error) {
	record.SchemaVersion = 1
	raw, err := json.Marshal(record)
	if err != nil {
		return nil, err
	}
	if _, err := decodeRestoreRecord(raw); err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

func decodeRestoreRecord(raw []byte) (restoreRecord, error) {
	var record restoreRecord
	if _, refusal := contract.Decode(raw, contract.RestorePendingShape); refusal != nil {
		return record, errRestoreRecord
	}
	if err := json.Unmarshal(raw, &record); err != nil {
		return record, errRestoreRecord
	}
	return record, nil
}

// readRestoreRecord returns the record of root, its bytes, and whether there
// is one. The caller holds the root lock. A record that cannot be read as an
// owner-only file, or that is not exactly its shape, is an error: the restore
// is refused and nothing is replaced or removed on a guess.
func readRestoreRecord(root string) (restoreRecord, []byte, bool, error) {
	path := filepath.Join(root, restoreRecordFile)
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return restoreRecord{}, nil, false, nil
	}
	raw, err := platform.ReadOwnerFile(path)
	if err != nil {
		return restoreRecord{}, nil, true, errRestoreRecord
	}
	record, err := decodeRestoreRecord(raw)
	return record, raw, true, err
}

// publishRestoreRecord makes record the root's record in one step: a first
// record appears whole, and a replacement takes the place of the earlier one
// without a moment in which there is none.
var publishRestoreRecord = func(root string, record restoreRecord) error {
	raw, err := encodeRestoreRecord(record)
	if err != nil {
		return err
	}
	return platform.WriteAtomicStrict(filepath.Join(root, restoreRecordFile), raw, 0600)
}

// clearRestoreRecord removes the record and syncs its directory.
var clearRestoreRecord = func(root string) error {
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.RemoveDurably(restoreRecordFile)
}

// syncRestoreRoot makes the root directory's entries durable.
var syncRestoreRoot = func(root string) error {
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

// newRestoreStage creates an empty owner-only stage directory in root.
func newRestoreStage(root string) (string, error) {
	name := restoreStagePrefix + rand.Text()
	return name, platform.CreateOwnerOnlyDir(filepath.Join(root, name))
}

// restoreStageName is the generated form of a stage's name, as the record's
// schema states it.
var restoreStageName = regexp.MustCompile(`^restore\.stage-[A-Z2-7]{26,64}$`)

// discardRestoreStages removes every stage directory of root but keep. A
// stage that no record names was never in force: its restore did not get as
// far as the record, or the record was replaced or cleared. Only a real
// directory whose name has the generated form is a stage; anything else with
// a similar name is somebody's and stays.
func discardRestoreStages(root, keep string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if name := entry.Name(); entry.Type().IsDir() && restoreStageName.MatchString(name) && name != keep {
			if err := os.RemoveAll(filepath.Join(root, name)); err != nil {
				return err
			}
		}
	}
	return nil
}

// syncRestoreStage makes the stage directory and its entry in root durable.
func syncRestoreStage(root, stage string) error {
	dir, err := platform.OpenPublicationDir(filepath.Join(root, stage))
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

// pendingRestoreRefusal turns storage's report of an unfinished restore into
// the refusal that names the restore command; any other error passes through.
func pendingRestoreRefusal(err error, given string) error {
	var pending *storage.RestorePending
	if errors.As(err, &pending) {
		return adminsettings.RestorePending(pending.Record, given)
	}
	return err
}

// refusePendingRestore refuses a command that an unfinished restore blocks
// (AD-7), before the caller reads the store's format, the store or the
// settings. It looks under the root lock when it can have it. A lock that is
// held proves nothing: a controller that is starting, or a service that keeps
// restarting, holds it for a moment beside an unfinished restore. The record
// is then read without the lock; a running controller has none. With lock
// false the lock is not asked for at all, so a starting controller never
// finds it taken by this check. A root without a lock file gets none.
func refusePendingRestore(root, given string, lock bool) error {
	if _, err := os.Lstat(filepath.Join(root, platform.StoreLockFile)); err == nil && lock {
		if unlock, err := storage.LockRoot(root); err == nil {
			defer unlock()
		}
	}
	return pendingRestoreRefusal(storage.PendingRestore(root), given)
}

func bytesDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// ownerFileDigest returns the digest of an owner-only file, or "" when the
// file is absent, has another mode or cannot be read.
func ownerFileDigest(path string) string {
	data, err := platform.ReadOwnerFile(path)
	if err != nil {
		return ""
	}
	return bytesDigest(data)
}

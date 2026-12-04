package install

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

const pointerRecordFile = "install-pointer.json"

type storeStamp struct {
	Format     int    `json:"format"`
	Generation uint64 `json:"generation"`
	Hat        string `json:"hat"`
	BusOrigin  string `json:"bus_origin"`
}

type migrationEvidence string

const (
	evidenceChain     migrationEvidence = "chain"
	evidenceAmbiguous migrationEvidence = "ambiguous"
)

type recordedMigration struct {
	PreStamp         storeStamp        `json:"pre_stamp"`
	TargetFormat     int               `json:"target_format"`
	IntentGeneration uint64            `json:"intent_generation"`
	Evidence         migrationEvidence `json:"evidence"`
	Snapshot         *string           `json:"snapshot,omitempty"`
	SnapshotSHA256   *string           `json:"snapshot_sha256,omitempty"`
	GenerationAfter  *uint64           `json:"generation_after,omitempty"`
}

// canRestore requires the evidence from one invocation. The rollback engine
// still checks the live store stamp and exact snapshot under its exclusive lock.
func (m recordedMigration) canRestore() bool {
	return m.Evidence == evidenceChain &&
		m.Snapshot != nil && *m.Snapshot != "" &&
		m.SnapshotSHA256 != nil && releaseDigestShape.Pattern.MatchString(*m.SnapshotSHA256) &&
		m.GenerationAfter != nil && *m.GenerationAfter > m.IntentGeneration
}

func (m recordedMigration) valid() bool {
	if m.PreStamp.Format < 1 || m.TargetFormat <= m.PreStamp.Format ||
		m.PreStamp.Generation != m.IntentGeneration {
		return false
	}
	return m.canRestore() ||
		m.Evidence == evidenceAmbiguous && m.Snapshot == nil && m.SnapshotSHA256 == nil && m.GenerationAfter == nil
}

type recordedRelease struct {
	releaseRef
	Version     string             `json:"version"`
	StoreFormat int                `json:"store_format"`
	Root        *string            `json:"root"`
	Migration   *recordedMigration `json:"migration"`
}

func (r recordedRelease) valid() bool {
	if !validReleaseVersion(r.Version) || !releaseDigestShape.Pattern.MatchString(r.ManifestSHA256) ||
		r.ReleaseID != releaseID(r.Version, r.ManifestSHA256) || r.StoreFormat < 1 {
		return false
	}
	if r.Root == nil {
		return r.Migration == nil
	}
	root, err := platform.FromContractPath(*r.Root)
	return err == nil && filepath.IsAbs(root) && (r.Migration == nil || r.Migration.valid())
}

type pointerRecord struct {
	SchemaVersion int              `json:"schema_version"`
	Current       recordedRelease  `json:"current"`
	Previous      *recordedRelease `json:"previous"`
	OperationID   string           `json:"operation_id"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

func (p pointerRecord) valid() bool {
	return p.SchemaVersion == 1 && stageOperationID.MatchString(p.OperationID) && !p.UpdatedAt.IsZero() &&
		p.Current.valid() && (p.Previous == nil || p.Previous.valid())
}

// A missing record is the initial state. A malformed record must never be
// used to choose a release, store or snapshot.
func readPointerRecord(root string) (*pointerRecord, error) {
	raw, err := platform.ReadOwnerFile(filepath.Join(root, pointerRecordFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodePointerRecord(raw)
}

func decodePointerRecord(raw []byte) (*pointerRecord, error) {
	var record pointerRecord
	if err := jsonv2.Unmarshal(raw, &record, jsonv2.RejectUnknownMembers(true)); err != nil {
		return nil, err
	}
	if !record.valid() {
		return nil, os.ErrInvalid
	}
	return &record, nil
}

func writePointerRecord(root string, record pointerRecord) error {
	if !record.valid() {
		return os.ErrInvalid
	}
	return writeInstallRecord(filepath.Join(root, pointerRecordFile), record)
}

func writeInstallRecord(path string, record any) error {
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return platform.WriteAtomicStrict(path, raw, 0600)
}

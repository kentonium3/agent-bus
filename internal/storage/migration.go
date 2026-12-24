package storage

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// MigrationStore owns the lock across the format probe, writable open and
// final physical reopen. The callback's handle is only valid during its call.
type MigrationStore struct {
	store    *Store
	ordered  []Family
	families func(int) ([]Family, bool)
	path     string
	open     databaseOpener
	engine   *Bolt
}

// WithMigrationStore opens an existing, verified store and probes its format
// read-only. Shared mode is for ReadFormat. Only an exclusive session may upgrade.
// Registrations may be a fixed []Family or a slice that supplies migration definitions by format.
func WithMigrationStore(root string, registrations any, shared bool, fn func(*MigrationStore, int) error) (err error) {
	dir, err := platform.OpenOwnerRoot(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	path := filepath.Join(dir.Name(), storeFile)
	m := &MigrationStore{path: path, open: platform.VerifiedDatabase(dir)}
	switch families := registrations.(type) {
	case interface{ MigrationFamilies(int) ([]Family, bool) }:
		m.families = families.MigrationFamilies
	case []Family:
		m.families = func(int) ([]Family, bool) { return families, false }
	case nil:
	default:
		return fmt.Errorf("invalid migration family registration %T", registrations)
	}
	unlock, err := lockRoot(dir.Name(), shared)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, m.closeEngine(), unlock()) }()
	if !shared {
		// Only an exclusive session can write. An unfinished restore owns the root.
		if err := PendingRestore(dir.Name()); err != nil {
			return err
		}
	}
	if err := m.reopen(true); err != nil {
		return err
	}
	return m.withFormat(shared, fn)
}

func (m *MigrationStore) withFormat(shared bool, fn func(*MigrationStore, int) error) error {
	version, err := m.format()
	if err != nil {
		return err
	}
	if shared {
		// A shared probe lends no handle with which to reopen for writes.
		return fn(nil, version)
	}
	m.store, m.ordered, err = m.definitions(version)
	if err != nil {
		return err
	}
	return fn(m, version)
}

func (m *MigrationStore) definitions(format int) (*Store, []Family, error) {
	shape := metaShape
	var families []Family
	if m.families != nil {
		var frozen bool
		families, frozen = m.families(format)
		if frozen {
			shape = formatMetaShape(format)
		}
	}
	s, ordered, err := newStoreWithMeta(families, shape)
	if err == nil {
		s.engine = m.engine
	}
	return s, ordered, err
}

func (m *MigrationStore) format() (int, error) {
	tx, err := m.engine.Begin(false)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	return readFormat(tx)
}

func (m *MigrationStore) closeEngine() error {
	if m.engine == nil {
		return nil
	}
	err := m.engine.Close()
	m.engine = nil
	if m.store != nil {
		m.store.engine = nil
	}
	return err
}

func (m *MigrationStore) reopen(readOnly bool) error {
	if err := m.closeEngine(); err != nil {
		return err
	}
	engine, err := openBolt(m.path, openTimeout, m.open, readOnly)
	if err != nil {
		return err
	}
	m.engine = engine
	if m.store != nil {
		m.store.engine = engine
	}
	return nil
}

// OpenWritable promotes the read-only probe under the existing exclusive lock.
func (m *MigrationStore) OpenWritable(format int, generation uint64) error {
	if err := m.reopen(false); err != nil {
		return err
	}
	return m.store.View(func(tx *Tx) error {
		version, err := readFormat(tx.engine)
		if err != nil {
			return err
		}
		if version != format {
			return FormatRequired(version)
		}
		if tx.Generation() != generation {
			return errors.New("store generation changed after the pre-migration snapshot")
		}
		return nil
	})
}

// Validate checks the probed store without opening it for writes.
func (m *MigrationStore) Validate(format int) error {
	return m.store.validate(m.ordered, format)
}

// StrictReopen physically reopens and validates the committed format under the lock.
func (m *MigrationStore) StrictReopen(format int, beforeOpen func() error) error {
	if err := m.closeEngine(); err != nil {
		return err
	}
	if beforeOpen != nil {
		if err := beforeOpen(); err != nil {
			return err
		}
	}
	if err := m.reopen(true); err != nil {
		return err
	}
	return m.Validate(format)
}

// WithSnapshot uses the store already opened under the migration lock.
func (m *MigrationStore) WithSnapshot(publish func(Meta, uint64, func(io.Writer) error) error) error {
	return m.store.WithSnapshot(publish)
}

// WithSnapshot supplies metadata and a database copy from the same read
// transaction. The write function is valid only during publish.
func (s *Store) WithSnapshot(publish func(Meta, uint64, func(io.Writer) error) error) error {
	return s.View(func(tx *Tx) error {
		meta, last, err := s.snapshotMetadata(tx)
		if err != nil {
			return err
		}
		return publish(meta, last, func(w io.Writer) error {
			_, err := tx.engine.(*boltTx).WriteTo(w)
			return err
		})
	})
}

// View runs a read-only transaction on the store at its present format. Like
// a step, it can read every product bucket through MigrationBucket.
func (m *MigrationStore) View(fn func(*Tx) error) error {
	return m.store.View(func(tx *Tx) error {
		tx.migration = true
		return fn(tx)
	})
}

// MigrationBucket lends a product bucket only during a format step or a
// MigrationStore view. Get and Scan and Put can work with record shapes from
// different formats.
func (tx *Tx) MigrationBucket(owner string) (*Bucket, error) {
	if !tx.migration || owner == "storage" {
		return nil, errors.New("product buckets are available only during a migration step")
	}
	if _, known := tx.store.owners[owner]; !known {
		return nil, fmt.Errorf("unknown storage owner %q", owner)
	}
	return &Bucket{&Owned{tx.store, owner}, tx}, nil
}

// CreateMigrationFamily creates a registered product family in the step transaction.
func (tx *Tx) CreateMigrationFamily(owner, family string) error {
	bucket, err := tx.MigrationBucket(owner)
	if err != nil {
		return err
	}
	if _, err := bucket.family(family); err != nil {
		return err
	}
	return tx.write(func() error { return tx.engine.CreateFamily(owner, family) })
}

// ValidateMigrationSource checks rows against the step's source definitions.
func (tx *Tx) ValidateMigrationSource(ordered []Family) error {
	if tx.migrationSource == nil {
		return errors.New("source definitions are available only during a migration step")
	}
	return tx.migrationSource.validateFamilies(tx.engine, ordered)
}

// ValidateMigrationTarget checks the selected target families before the format stamp.
func (tx *Tx) ValidateMigrationTarget(ordered []Family) error {
	if !tx.migration {
		return errors.New("target validation is available only during a migration step")
	}
	return tx.store.validateFamilies(tx.engine, ordered)
}

type JournalRow struct {
	ID               string `json:"id"`
	From             int    `json:"from_version"`
	To               int    `json:"to_version"`
	Snapshot         string `json:"snapshot"`
	GenerationBefore uint64 `json:"generation_before"`
	GenerationAfter  uint64 `json:"generation_after"`
	StartedAt        string `json:"started_at"`
	FinishedAt       string `json:"finished_at"`
	Result           string `json:"result"`
	// AdminSettingsSHA256 is the settings file published for this step (D112).
	AdminSettingsSHA256 string `json:"admin_settings_sha256,omitempty"`
}

// MigrationRollbackError confirms that the step transaction rolled back.
type MigrationRollbackError struct{ Err error }

func (e *MigrationRollbackError) Error() string { return e.Err.Error() }
func (e *MigrationRollbackError) Unwrap() error { return e.Err }

// MigrationCommitError indicates that the outcome of the engine commit is unverified.
type MigrationCommitError struct{ Err error }

func (e *MigrationCommitError) Error() string { return e.Err.Error() }
func (e *MigrationCommitError) Unwrap() error { return e.Err }

type MigrationStepOptions struct {
	Final        bool
	BeforeCommit func() error
	Commit       func(func() error) error // Optional engine commit override for tests.
	// AdminSettingsSHA256 is recorded in the journal row with the step.
	AdminSettingsSHA256 string
}

// Apply runs one step and writes its journal and format stamp atomically.
// Any callback error aborts the whole transaction, including committing refusals.
func (m *MigrationStore) Apply(from, to int, snapshot string, apply func(*Tx) error, opts MigrationStepOptions) (JournalRow, error) {
	var row JournalRow
	s := m.store
	target, ordered, err := m.definitions(to)
	if err != nil {
		return row, err
	}
	s.writerMu.Lock()
	defer s.writerMu.Unlock()
	commit := &migrationCommit{engineCommit: opts.Commit, validate: func(tx *Tx) error {
		if opts.Final {
			if err := target.validateFamilies(tx.engine, ordered); err != nil {
				return err
			}
		}
		if opts.BeforeCommit != nil {
			return opts.BeforeCommit()
		}
		return nil
	}}
	err = target.transactWithPolicy(true, commit, func(tx *Tx) error {
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		if from < 1 || to <= from || to-from != 1 || meta.FormatVersion != from {
			return fmt.Errorf("cannot migrate format %d with step %d to %d", meta.FormatVersion, from, to)
		}
		journal := &Bucket{&Owned{target, "storage"}, tx}
		key := []any{uint64(from)}
		if _, exists, err := journal.Get("migrations", key); err != nil || exists {
			return errors.Join(err, errors.New("cannot establish unused migration journal sequence"))
		}
		now := time.Now()
		tx.SetNow(now)
		tx.Change(Change{By: "command", Name: "controller.migrate"})
		tx.migration = true
		tx.migrationSource = s
		if err := apply(tx); err != nil {
			return err
		}
		tx.migration = false
		row = JournalRow{
			ID: strconv.Itoa(from), From: from, To: to, Snapshot: snapshot,
			GenerationBefore: meta.Generation, GenerationAfter: meta.Generation + 1,
			StartedAt: contract.FormatTime(now), FinishedAt: contract.FormatTime(time.Now()),
			Result: "applied", AdminSettingsSHA256: opts.AdminSettingsSHA256,
		}
		if err := journal.PutRecord("migrations", key, row); err != nil {
			return err
		}
		meta, err = tx.Meta()
		if err != nil {
			return err
		}
		meta.FormatVersion = to
		if tx.migrationEpoch != 0 {
			meta.IdentityEpoch = tx.migrationEpoch
		}
		tx.migrationSource = nil
		return tx.writeMeta(meta)
	})
	if err == nil {
		m.store, m.ordered = target, ordered
	}
	return row, err
}

func (s *Store) snapshotMetadata(tx *Tx) (Meta, uint64, error) {
	if err := s.validateFamilies(tx.engine, []Family{s.families["storage/meta"]}); err != nil {
		return Meta{}, 0, err
	}
	meta, err := tx.Meta()
	if err != nil {
		return Meta{}, 0, corrupt("storage", "meta")
	}
	messages := &Bucket{&Owned{s, "messaging"}, tx}
	key, err := messages.LastKey("messages")
	if err != nil {
		return Meta{}, 0, corrupt("messaging", "messages")
	}
	if key == nil {
		return meta, 0, nil
	}
	return meta, key[0].(uint64), nil
}

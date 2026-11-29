package storage

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// MigrationStore owns the lock across the format probe, writable open and
// final physical reopen. The callback's handle is only valid during its call.
type MigrationStore struct {
	store   *Store
	ordered []Family
	path    string
	open    databaseOpener
	engine  *Bolt
}

// WithMigrationStore opens an existing, verified store and probes its format
// read-only. Shared mode is for ReadFormat. Only an exclusive session may upgrade.
func WithMigrationStore(root string, families []Family, shared bool, fn func(*MigrationStore, int) error) (err error) {
	dir, err := platform.OpenOwnerRoot(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	s, ordered, err := newStore(families)
	if err != nil {
		return err
	}
	path := filepath.Join(dir.Name(), storeFile)
	m := &MigrationStore{store: s, ordered: ordered, path: path, open: platform.VerifiedDatabase(dir)}
	var unlock func() error
	defer func() {
		err = errors.Join(err, m.closeEngine())
		if unlock != nil {
			err = errors.Join(err, unlock())
		}
	}()
	if shared {
		// Legacy roots have no sidecar. Probe without creating it and check
		// again under bbolt's lock in case a migration has since reserved it.
		legacy, err := m.probeLegacy()
		if err != nil {
			return err
		}
		if legacy {
			return m.withFormat(true, fn)
		}
	}
	unlock, err = lockExisting(path, shared, openTimeout)
	if err != nil {
		return err
	}
	if err := m.reopen(true); err != nil {
		return err
	}
	return m.withFormat(shared, fn)
}

func (m *MigrationStore) probeLegacy() (bool, error) {
	lock := m.path + ".lock"
	if _, err := os.Lstat(lock); !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if err := m.reopen(true); err != nil {
		return false, err
	}
	if _, err := os.Lstat(lock); errors.Is(err, fs.ErrNotExist) {
		return true, nil
	} else if err != nil {
		return false, err
	}
	return false, m.closeEngine()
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
	return fn(m, version)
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
	m.engine, m.store.engine = nil, nil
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
	m.engine, m.store.engine = engine, engine
	return nil
}

// OpenWritable promotes the read-only probe under the existing exclusive lock.
func (m *MigrationStore) OpenWritable(format int) error {
	if err := m.store.View(func(tx *Tx) error {
		return m.store.validateFamilies(tx.engine, m.ordered[:1])
	}); err != nil {
		return err
	}
	if err := m.reopen(false); err != nil {
		return err
	}
	version, err := m.format()
	if err != nil {
		return err
	}
	if version != format {
		return FormatRequired(version)
	}
	return nil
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

// WriteSnapshot copies the database and captures metadata and the highest
// message sequence from the same read transaction.
func (m *MigrationStore) WriteSnapshot(w io.Writer) (Meta, uint64, error) {
	var meta Meta
	var last uint64
	err := m.WithSnapshot(func(snapshotMeta Meta, lastSequence uint64, write func(io.Writer) error) error {
		meta, last = snapshotMeta, lastSequence
		return write(w)
	})
	return meta, last, err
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

// MigrationBucket lends a product bucket only during a format step. Get and
// Scan can read old record shapes. Put validates transformed bytes.
func (tx *Tx) MigrationBucket(owner string) (*Bucket, error) {
	if !tx.migration || !tx.writable || owner == "storage" {
		return nil, errors.New("product buckets are available only during a migration step")
	}
	if _, known := tx.store.owners[owner]; !known {
		return nil, fmt.Errorf("unknown storage owner %q", owner)
	}
	return &Bucket{&Owned{tx.store, owner}, tx}, nil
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
}

// Apply runs one step and writes its journal and format stamp atomically.
// Any callback error aborts the whole transaction, including committing refusals.
func (m *MigrationStore) Apply(from, to int, snapshot string, apply func(*Tx) error, beforeCommit func() error) (JournalRow, error) {
	var row JournalRow
	s := m.store
	s.writerMu.Lock()
	defer s.writerMu.Unlock()
	err := s.transactWithPolicy(true, false, func(tx *Tx) error {
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		if from < 1 || to <= from || to-from != 1 || meta.FormatVersion != from {
			return fmt.Errorf("cannot migrate format %d with step %d to %d", meta.FormatVersion, from, to)
		}
		journal := &Bucket{&Owned{s, "storage"}, tx}
		key := []any{uint64(from)}
		if _, exists, err := journal.Get("migrations", key); err != nil || exists {
			return errors.Join(err, errors.New("cannot establish unused migration journal sequence"))
		}
		now := time.Now()
		tx.SetNow(now)
		tx.Change(Change{By: "command", Name: "controller.migrate"})
		tx.migration = true
		if err := apply(tx); err != nil {
			return err
		}
		tx.migration = false
		row = JournalRow{
			ID: strconv.Itoa(from), From: from, To: to, Snapshot: snapshot,
			GenerationBefore: meta.Generation, GenerationAfter: meta.Generation + 1,
			StartedAt: contract.FormatTime(now), FinishedAt: contract.FormatTime(time.Now()),
			Result: "applied",
		}
		if err := journal.PutRecord("migrations", key, row); err != nil {
			return err
		}
		meta, err = tx.Meta()
		if err != nil {
			return err
		}
		meta.FormatVersion = to
		if err := tx.writeMeta(meta); err != nil {
			return err
		}
		if beforeCommit != nil {
			return beforeCommit()
		}
		return nil
	})
	return row, err
}

func (m *MigrationStore) SnapshotGeneration() (uint64, error) {
	var generation uint64
	err := m.store.View(func(tx *Tx) error {
		meta, _, err := m.store.snapshotMetadata(tx)
		generation = meta.Generation
		return err
	})
	return generation, err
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

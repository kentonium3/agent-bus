package storage

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

var errReadOnly = errors.New("storage transaction is not writable")

// RollbackThen discards the current update and runs a fresh one before releasing the writer lock.
type RollbackThen func(*Tx) error

func (RollbackThen) Error() string { return "replace rolled-back storage update" }

func (s *Store) Update(fn func(*Tx) error) error {
	s.writerMu.Lock()
	defer s.writerMu.Unlock()
	err := s.transact(true, fn)
	if next, ok := err.(RollbackThen); ok {
		return s.transact(true, next)
	}
	return err
}

func (s *Store) View(fn func(*Tx) error) error { return s.transact(false, fn) }

func (s *Store) transact(writable bool, fn func(*Tx) error) error {
	return s.transactWithPolicy(writable, nil, fn)
}

func (s *Store) transactWithPolicy(writable bool, migration *migrationCommit, fn func(*Tx) error) (err error) {
	engine, err := s.engine.Begin(writable)
	if err != nil {
		return err
	}
	tx := &Tx{store: s, engine: engine, writable: writable}
	defer func() {
		rollback := engine.Rollback()
		if _, uncertain := err.(*MigrationCommitError); migration != nil && err != nil && !uncertain && (rollback == nil || tx.rolledBack) {
			err = &MigrationRollbackError{Err: err}
		}
	}()
	if writable && s.clock != nil {
		tx.SetNow(s.clock.Now())
	}
	meta, err := tx.Meta()
	if err != nil {
		return err
	}
	tx.generation = meta.Generation
	result := fn(tx)
	var refusal *contract.Refusal
	if !writable || result != nil && !(migration == nil && errors.As(result, &refusal) && refusal.Commit) {
		return result
	}
	if err := tx.commitWith(migration); err != nil {
		return err
	}
	return result
}

func (tx *Tx) Now() time.Time        { return tx.now }
func (tx *Tx) SetNow(now time.Time)  { tx.now = now }
func (tx *Tx) Change(change Change)  { tx.change = change }
func (tx *Tx) CurrentChange() Change { return tx.change }
func (tx *Tx) Generation() uint64    { return tx.generation }
func (tx *Tx) Wrote() bool           { return tx.committed && tx.wrote }

// Scratch holds caller-owned state for the lifetime of this transaction.
// It is not safe for concurrent use and is discarded with the transaction,
// including on rollback.
func (tx *Tx) Scratch() map[any]any {
	if tx.scratch == nil {
		tx.scratch = make(map[any]any)
	}
	return tx.scratch
}

// WriteGeneration is the generation a write in this transaction will have.
func (tx *Tx) WriteGeneration() uint64 {
	if tx.wrote {
		return tx.generation
	}
	return tx.generation + 1
}

func (tx *Tx) Meta() (Meta, error) { return tx.readMeta(nil) }

func (tx *Tx) readMeta(shape *contract.Shape) (Meta, error) {
	raw, err := tx.engine.Get("storage", "meta", []byte("meta"))
	if err != nil {
		return Meta{}, err
	}
	if shape != nil {
		if _, refusal := contract.Decode(raw, shape); refusal != nil {
			return Meta{}, corrupt("storage", "meta")
		}
	}
	var meta Meta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return Meta{}, corrupt("storage", "meta")
	}
	return meta, nil
}

func (tx *Tx) writeMeta(meta Meta) error {
	store := tx.store
	if tx.migrationSource != nil {
		store = tx.migrationSource
	}
	raw, err := encodeStored(meta, store.families["storage/meta"].Shape)
	if err != nil {
		return err
	}
	return tx.engine.Put("storage", "meta", []byte("meta"), raw)
}

// IdentityEpoch returns zero for a store whose format predates epochs.
func (tx *Tx) IdentityEpoch() (uint64, error) {
	meta, err := tx.Meta()
	return meta.IdentityEpoch, err
}

// SetIdentityEpoch stages the target epoch during a migration or updates live metadata.
func (tx *Tx) SetIdentityEpoch(epoch uint64) error {
	if epoch == 0 || epoch > MaxIdentityEpoch {
		return errors.New("identity epoch out of range")
	}
	if tx.migration {
		tx.migrationEpoch = epoch
		return nil
	}
	return tx.updateMeta(func(meta *Meta) { meta.IdentityEpoch = epoch })
}

// LastRestoreGeneration returns zero if the store has never been restored.
func (tx *Tx) LastRestoreGeneration() (uint64, error) {
	meta, err := tx.Meta()
	return meta.LastRestoreGeneration, err
}

// SetLastRestoreGeneration records a restore within the caller's write transaction.
func (tx *Tx) SetLastRestoreGeneration(generation uint64) error {
	if generation == 0 {
		return errors.New("restore generation must be positive")
	}
	return tx.updateMeta(func(meta *Meta) { meta.LastRestoreGeneration = generation })
}

func (tx *Tx) updateMeta(update func(*Meta)) error {
	if err := tx.checkStamp(); err != nil {
		return err
	}
	meta, err := tx.Meta()
	if err != nil {
		return err
	}
	update(&meta)
	if !tx.wrote {
		meta.RecordMeta = tx.stamp(meta.RecordMeta, tx.WriteGeneration())
	}
	if err := tx.writeMeta(meta); err != nil {
		return err
	}
	tx.wrote, tx.generation = true, meta.Generation
	return nil
}

func (tx *Tx) checkStamp() error {
	if !tx.writable {
		return errReadOnly
	}
	if tx.now.IsZero() || tx.change.By == "" || tx.change.Name == "" {
		return errors.New("storage write requires transaction time and change")
	}
	return nil
}

// The first successful mutation writes the generation and its common fields.
func (tx *Tx) write(mutate func() error) error {
	if !tx.writable {
		return errReadOnly
	}
	if tx.wrote {
		return mutate()
	}
	if err := tx.checkStamp(); err != nil {
		return err
	}
	meta, err := tx.Meta()
	if err != nil {
		return err
	}
	meta.RecordMeta = tx.stamp(meta.RecordMeta, tx.WriteGeneration())
	if err := mutate(); err != nil {
		return err
	}
	if err := tx.writeMeta(meta); err != nil {
		// The mutation cannot safely commit without the matching metadata.
		tx.writable = false
		tx.rolledBack = tx.engine.Rollback() == nil
		return err
	}
	tx.wrote, tx.generation = true, meta.Generation
	return nil
}

func (tx *Tx) Writable() bool { return tx.writable }

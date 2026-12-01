package storage

import (
	"encoding/json"
	"errors"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Evidence is the store stamp and raw migration journal from one read transaction.
type Evidence struct {
	Format         int
	Generation     uint64
	Hat, BusOrigin string
	Rows           []MigrationRow
}

// LockedRoot holds the exclusive root lock until Unlock is called.
type LockedRoot struct {
	path   string
	unlock func() error
}

func LockRootForEvidence(root string) (*LockedRoot, error) {
	root, err := platform.VerifiedPath(root)
	if err != nil {
		return nil, err
	}
	unlock, err := LockRoot(root)
	if err != nil {
		return nil, err
	}
	return &LockedRoot{path: filepath.Join(root, storeFile), unlock: unlock}, nil
}

func (r *LockedRoot) Unlock() error { return r.unlock() }
func (r *LockedRoot) Path() string  { return r.path }

// Evidence reads under the existing lock and closes the database before returning.
// Call it only while holding the lock.
func (r *LockedRoot) Evidence() (evidence Evidence, err error) {
	err = withEvidenceTx(r.Path(), func(tx EngineTx) error {
		meta, err := (&Tx{engine: tx}).readMeta(openRecordShape)
		if err != nil {
			return err
		}
		evidence = Evidence{Format: meta.FormatVersion, Generation: meta.Generation, Hat: meta.Hat, BusOrigin: meta.BusOrigin}
		return tx.Scan("storage", "migrations", nil, func(_, raw []byte) (bool, error) {
			var row MigrationRow
			if _, refusal := contract.Decode(raw, openRecordShape); refusal != nil || json.Unmarshal(raw, &row) != nil {
				return false, corrupt("storage", "migrations")
			}
			evidence.Rows = append(evidence.Rows, row)
			return true, nil
		})
	})
	if err != nil {
		return Evidence{}, err
	}
	return evidence, nil
}

// ReadMigrationMeta reads the store metadata under the shared migration probe.
func ReadMigrationMeta(root string) (meta Meta, err error) {
	err = WithMigrationStore(root, nil, true, func(_ *MigrationStore, _ int) error {
		// The shared callback supplies only the format. Read metadata through
		// a verified read handle while the probe still holds the root lock.
		return withEvidenceTx(filepath.Join(root, storeFile), func(tx EngineTx) error {
			meta, err = (&Tx{engine: tx}).readMeta(openRecordShape)
			return err
		})
	})
	return meta, err
}

func withEvidenceTx(path string, read func(EngineTx) error) (err error) {
	dir, err := platform.OpenOwnerRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	engine, err := openBolt(filepath.Join(dir.Name(), storeFile), openTimeout, platform.VerifiedDatabase(dir), true)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, engine.Close()) }()
	tx, err := engine.Begin(false)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	return read(tx)
}

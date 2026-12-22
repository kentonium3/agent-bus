package storage

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"go.etcd.io/bbolt"
)

type Bolt struct {
	db     *bbolt.DB
	unlock func() error
}
type boltTx struct{ *bbolt.Tx }

// syncDisabled makes stores opened afterwards skip bbolt's per-commit flush.
// Only test binaries set it, through the hook below (agent-bus#245).
var syncDisabled atomic.Bool

// DisableSyncForTests makes every store this process opens afterwards use
// bbolt NoSync, so commits skip the disk flush. It exists for test binaries
// whose tests do not assert crash durability; on Windows each flush is a
// FlushFileBuffers call (agent-bus#245). Production code must never call it:
// TestSyncHookCallers in this package pins its callers.
func DisableSyncForTests() {}

var _ Engine = (*Bolt)(nil)
var _ EngineTx = (*boltTx)(nil)

// OpenBolt opens an existing file. Create provisions its permissions separately.
func OpenBolt(path string, timeout time.Duration) (*Bolt, error) {
	unlock, err := LockRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	return openLockedBolt(path, timeout, os.OpenFile, false, unlock)
}

func openLockedBolt(path string, timeout time.Duration, openFile databaseOpener, readOnly bool, unlock func() error) (*Bolt, error) {
	engine, err := openBolt(path, timeout, openFile, readOnly)
	if err != nil {
		return nil, errors.Join(err, unlock())
	}
	engine.unlock = unlock
	return engine, nil
}

type databaseOpener = func(string, int, os.FileMode) (*os.File, error)

func openBolt(path string, timeout time.Duration, openFile func(string, int, os.FileMode) (*os.File, error), readOnly bool) (*Bolt, error) {
	db, err := bbolt.Open(path, 0600, &bbolt.Options{Timeout: timeout, ReadOnly: readOnly, OpenFile: func(name string, flags int, mode os.FileMode) (*os.File, error) {
		return openFile(name, flags&^os.O_CREATE, mode)
	}})
	if errors.Is(err, bbolt.ErrTimeout) {
		return nil, ErrServerRunning
	}
	if err != nil {
		return nil, err
	}
	return &Bolt{db: db}, nil
}

func (b *Bolt) Begin(writable bool) (EngineTx, error) {
	tx, err := b.db.Begin(writable)
	if err != nil {
		return nil, err
	}
	return &boltTx{tx}, nil
}

func (b *Bolt) Close() error {
	err := b.db.Close()
	if b.unlock != nil {
		err = errors.Join(err, b.unlock())
	}
	return err
}

func (tx *boltTx) CreateOwner(owner string) error {
	_, err := tx.CreateBucketIfNotExists([]byte(owner))
	return err
}

func (tx *boltTx) CreateFamily(owner, family string) error {
	bucket := tx.Bucket([]byte(owner))
	if bucket == nil {
		return fmt.Errorf("missing storage owner %s", owner)
	}
	_, err := bucket.CreateBucketIfNotExists([]byte(family))
	return err
}

func (tx *boltTx) bucket(owner, family string) (*bbolt.Bucket, error) {
	if tx.DB() != nil {
		if b := tx.Bucket([]byte(owner)); b != nil {
			// For every family, reads of a missing bucket are empty and Put creates it; strict open and migration must refuse missing non-additive families.
			return b.Bucket([]byte(family)), nil
		}
	}
	return nil, fmt.Errorf("storage family %s/%s unavailable", owner, family)
}

func (tx *boltTx) HasFamily(owner, family string) (bool, error) {
	b, err := tx.bucket(owner, family)
	return b != nil, err
}

func (tx *boltTx) Get(owner, family string, key []byte) ([]byte, error) {
	b, err := tx.bucket(owner, family)
	if err != nil || b == nil {
		return nil, err
	}
	return bytes.Clone(b.Get(key)), nil
}

func (tx *boltTx) Put(owner, family string, key, value []byte) error {
	if err := tx.CreateFamily(owner, family); err != nil {
		return err
	}
	b, err := tx.bucket(owner, family)
	if err != nil {
		return err
	}
	return b.Put(key, bytes.Clone(value))
}

func (tx *boltTx) Delete(owner, family string, key []byte) error {
	b, err := tx.bucket(owner, family)
	if err != nil || b == nil {
		return err
	}
	return b.Delete(key)
}

func (tx *boltTx) Scan(owner, family string, start []byte, fn func([]byte, []byte) (bool, error)) error {
	b, err := tx.bucket(owner, family)
	if err != nil || b == nil {
		return err
	}
	cursor := b.Cursor()
	for key, value := cursor.Seek(start); key != nil; key, value = cursor.Next() {
		if more, err := fn(bytes.Clone(key), bytes.Clone(value)); err != nil || !more {
			return err
		}
	}
	return nil
}

func (tx *boltTx) LastKey(owner, family string) ([]byte, error) {
	b, err := tx.bucket(owner, family)
	if err != nil || b == nil {
		return nil, err
	}
	key, _ := b.Cursor().Last()
	return bytes.Clone(key), nil
}

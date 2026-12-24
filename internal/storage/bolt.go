package storage

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"go.etcd.io/bbolt"
)

type Bolt struct {
	db     *bbolt.DB
	unlock func() error
}
type boltTx struct{ *bbolt.Tx }

var syncDisabled atomic.Bool

// DisableSyncForTests makes later store opens use bbolt NoSync. Test binaries only; TestSyncHookCallers pins its callers (agent-bus#245).
func DisableSyncForTests() { syncDisabled.Store(true) }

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

// openBolt opens an existing store. The engine's writable open reads pages
// the metadata names, and lays out an empty file, before the size check in
// openBoltOnce can run: on a file cut short that kills the process. So a
// writable open first opens read-only, which only checks, and writes nothing
// to a file that fails (agent-bus#322). Callers hold the root lock across both.
func openBolt(path string, timeout time.Duration, openFile databaseOpener, readOnly bool) (*Bolt, error) {
	if !readOnly {
		probe, err := openBoltOnce(path, timeout, openFile, true)
		if err != nil {
			return nil, err
		}
		if err := probe.Close(); err != nil {
			return nil, err
		}
	}
	return openBoltOnce(path, timeout, openFile, readOnly)
}

// openBoltOnce is one open by the engine. Only Create calls it for writing
// without openBolt's check: it starts from an empty file.
func openBoltOnce(path string, timeout time.Duration, openFile databaseOpener, readOnly bool) (*Bolt, error) {
	// The file as it was opened, and its size then: path may be a name that
	// only openFile knows.
	var opened *os.File
	size := int64(-1)
	db, err := bbolt.Open(path, 0600, &bbolt.Options{NoSync: syncDisabled.Load(), Timeout: timeout, ReadOnly: readOnly, OpenFile: func(name string, flags int, mode os.FileMode) (*os.File, error) {
		file, err := openFile(name, flags&^os.O_CREATE, mode)
		if err != nil {
			return nil, err
		}
		info, err := file.Stat()
		if err != nil {
			return nil, errors.Join(err, file.Close())
		}
		opened, size = file, info.Size()
		return file, nil
	}})
	if errors.Is(err, bbolt.ErrTimeout) {
		return nil, ErrServerRunning
	}
	if err != nil {
		// An empty file, or one the engine finds shorter than its two
		// metadata pages, was cut short. The engine says so in words only;
		// its version is pinned and a test holds the wording. Every other
		// failure to open says nothing about the content.
		if size == 0 || size > 0 && strings.HasPrefix(err.Error(), "file size too small") {
			return nil, fmt.Errorf("%w: %d bytes", ErrNotAStore, size)
		}
		return nil, err
	}
	// The metadata pages state how far the store's pages reach. A shorter
	// file was cut: reading a mapped page past its end would kill the
	// process, so this comes before any data page is read.
	tx, err := db.Begin(false)
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	used := tx.Size()
	if err := tx.Rollback(); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	info, err := opened.Stat() // Now: a writable open has just laid out an empty file.
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if info.Size() < used {
		if err := db.Close(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %d of %d bytes", ErrNotAStore, info.Size(), used)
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

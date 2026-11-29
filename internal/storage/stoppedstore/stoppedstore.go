// Package stoppedstore gives the contract-test harness raw access to a stopped
// server's store. The caller is responsible for RFC 8785 canonicalisation of
// store_write records (R8).
//
// Open checks for a zero-length store file before bbolt acquires its lock.
// Callers must not truncate or reset the file concurrently with Open. The
// harness serialises those operations with Open.
package stoppedstore

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
	bolt "go.etcd.io/bbolt"
)

// Mode controls which operations are allowed on a store.
type Mode int

const (
	// ReadOnly opens a store for scans with a shared lock.
	ReadOnly Mode = iota
	// ReadWrite opens a store for scans and writes with an exclusive lock.
	ReadWrite
)

var (
	// ErrServerRunning indicates that the store lock could not be acquired.
	ErrServerRunning = errors.New("store lock is held")
	// ErrNoStore indicates that store.db is missing or empty.
	ErrNoStore = errors.New("store.db is missing or empty")
	// ErrUnknownFamily indicates a bucket and family with no registered layout.
	ErrUnknownFamily = keylayout.ErrUnknownFamily
	// ErrReadOnly indicates that a write was attempted in ReadOnly mode.
	ErrReadOnly = errors.New("store is read-only")
)

// Store is an open handle to a stopped server's bbolt database.
type Store struct {
	db     *bolt.DB
	mode   Mode
	unlock func() error
}

// Record holds a decoded key and an owned copy of its stored bytes.
type Record struct {
	Key []any
	Raw []byte
}

// KeyLayout returns the part types for a bucket and family.
func KeyLayout(bucket, family string) ([]keylayout.PartKind, error) {
	return keylayout.Layout(bucket, family)
}

// EncodeKey encodes a typed key for a bucket and family.
func EncodeKey(bucket, family string, key []any) ([]byte, error) {
	return keylayout.Encode(bucket, family, key)
}

// DecodeKey decodes a stored key for a bucket and family.
func DecodeKey(bucket, family string, raw []byte) ([]any, error) {
	return keylayout.Decode(bucket, family, raw)
}

// Open locks an existing store.db for access in the requested mode.
func Open(root string, mode Mode) (*Store, error) {
	path := filepath.Join(root, "store.db")
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoStore
	}
	if err != nil {
		return nil, err
	}
	if info.Size() == 0 {
		return nil, ErrNoStore
	}
	if mode != ReadOnly && mode != ReadWrite {
		return nil, fmt.Errorf("invalid store mode %d", mode)
	}

	const timeout = 250 * time.Millisecond
	unlock, err := platform.LockWithin(path+".lock", mode == ReadOnly, timeout)
	if errors.Is(err, platform.ErrLockTimeout) {
		return nil, ErrServerRunning
	}
	if err != nil {
		return nil, err
	}
	db, err := bolt.Open(path, 0600, &bolt.Options{
		ReadOnly: mode == ReadOnly,
		Timeout:  timeout,
		OpenFile: func(name string, flags int, perm fs.FileMode) (*os.File, error) {
			// Check the opened file in case it was replaced after the path check.
			file, err := os.OpenFile(name, flags&^os.O_CREATE, perm)
			if err != nil {
				return nil, err
			}
			info, err := file.Stat()
			if err != nil {
				_ = file.Close()
				return nil, err
			}
			if info.Size() == 0 {
				_ = file.Close()
				return nil, ErrNoStore
			}
			return file, nil
		},
	})
	if err != nil {
		_ = unlock()
	}
	switch {
	case errors.Is(err, bolt.ErrTimeout):
		return nil, ErrServerRunning
	case errors.Is(err, fs.ErrNotExist):
		return nil, ErrNoStore
	case err != nil:
		return nil, err
	}
	return &Store{db: db, mode: mode, unlock: unlock}, nil
}

// Close releases the database handle and its lock.
func (s *Store) Close() error {
	return errors.Join(s.db.Close(), s.unlock())
}

// Scan returns the family's records in encoded key order.
func (s *Store) Scan(bucket, family string) ([]Record, error) {
	if _, err := KeyLayout(bucket, family); err != nil {
		return nil, err
	}

	records := make([]Record, 0)
	err := s.db.View(func(tx *bolt.Tx) error {
		top := tx.Bucket([]byte(bucket))
		if top == nil {
			return nil
		}
		nested := top.Bucket([]byte(family))
		if nested == nil {
			return nil
		}

		return nested.ForEach(func(key, value []byte) error {
			if value == nil {
				return nil
			}
			parts, err := DecodeKey(bucket, family, key)
			if err != nil {
				return err
			}
			records = append(records, Record{Key: parts, Raw: bytes.Clone(value)})
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("scan %s/%s: %w", bucket, family, err)
	}
	return records, nil
}

// Put stores value verbatim, replacing an existing record with the same key.
func (s *Store) Put(bucket, family string, key []any, value []byte) error {
	if s.mode == ReadOnly {
		return fmt.Errorf("%s/%s key %v: %w", bucket, family, key, ErrReadOnly)
	}
	raw, err := EncodeKey(bucket, family, key)
	if err != nil {
		return err
	}

	err = s.db.Update(func(tx *bolt.Tx) error {
		top, err := tx.CreateBucketIfNotExists([]byte(bucket))
		if err != nil {
			return err
		}
		nested, err := top.CreateBucketIfNotExists([]byte(family))
		if err != nil {
			return err
		}
		return nested.Put(raw, value)
	})
	if err != nil {
		return fmt.Errorf("%s/%s key %v: %w", bucket, family, key, err)
	}
	return nil
}

package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"os"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"go.etcd.io/bbolt"
)

// OpenPinned strictly opens path without the root lock and returns its input
// file digest. The caller must hold storage.LockRoot for the root that contains path.
func OpenPinned(path string, families []Family, opts Options) (*Store, string, error) {
	start := time.Now()
	s, ordered, err := newStore(families)
	if err != nil {
		return nil, "", err
	}
	engine, hash, err := openPinned(path, opts.OpenFile, opts.ReadOnly)
	if err != nil {
		return nil, "", err
	}
	s.engine, s.clock = engine, opts.Clock
	if err := s.validate(ordered, CurrentFormat); err != nil {
		s.Close()
		return nil, "", err
	}
	s.recordReopen(start)
	return s, hash, nil
}

// ErrPinnedInspectionPanic reports a panic while inspecting a damaged database.
var ErrPinnedInspectionPanic = errors.New("live database inspection panicked")

// ErrNotAStore reports a file too short to hold a store: it was cut short.
var ErrNotAStore = errors.New("file is too short to be a store")

// minStoreBytes is the least a store occupies. The engine writes four pages
// when it creates one, and no supported system has pages under 4096 bytes.
const minStoreBytes = 4 * 4096

// UnreadableContent reports whether err says that a file's bytes are not a
// store this build can read: the file is too short, the engine rejects or
// panics on them, a record fails its shape, or the format is not the current
// one. Any other error, such as a failed open, copy, write or close, says
// nothing about the content. An error that joins several is unreadable
// content only if every one of them is.
func UnreadableContent(err error) bool {
	switch e := err.(type) {
	case nil:
		return false
	case *contract.Refusal:
		return e.Code == contract.CodeRecordCorrupt || e.Code == contract.CodeMigrationRequired
	case interface{ Unwrap() []error }:
		members := e.Unwrap()
		return len(members) != 0 && !slices.ContainsFunc(members, func(member error) bool { return !UnreadableContent(member) })
	}
	switch err {
	case ErrNotAStore, ErrPinnedInspectionPanic, bbolt.ErrInvalid, bbolt.ErrVersionMismatch, bbolt.ErrChecksum:
		return true
	}
	return UnreadableContent(errors.Unwrap(err))
}

// InspectPinned reads the metadata and strictly validates the same pinned file.
// The digest and validated metadata, when available, survive a later failure.
// The caller holds the root lock and supplies a verified opener.
func InspectPinned(path string, families []Family, openFile databaseOpener) (meta Meta, hash string, err error) {
	s, ordered, err := newStore(families)
	if err != nil {
		return Meta{}, "", err
	}
	var opened *os.File
	defer func() {
		if recover() != nil {
			err = ErrPinnedInspectionPanic
			if s.engine == nil && opened != nil {
				// An open panic may occur before the engine can close the file.
				_ = opened.Close()
			}
		}
	}()
	engine, hash, err := openPinned(path, func(name string, flags int, mode os.FileMode) (*os.File, error) {
		file, err := openFile(name, flags, mode)
		opened = file
		return file, err
	}, true)
	if err != nil {
		return Meta{}, "", err
	}
	s.engine = engine
	defer func() { err = errors.Join(err, engine.Close()) }()
	tx, err := engine.Begin(false)
	if err != nil {
		return Meta{}, hash, err
	}
	defer tx.Rollback()
	meta, err = (&Tx{engine: tx}).readMeta(formatMetaShape(CurrentFormat))
	if err != nil {
		return Meta{}, hash, err
	}
	return meta, hash, s.validateFamilies(tx, ordered)
}

func openPinned(path string, openFile databaseOpener, readOnly bool) (*Bolt, string, error) {
	if openFile == nil {
		openFile = os.OpenFile
	}
	hash := sha256.New()
	engine, err := openBolt(path, openTimeout, func(name string, flags int, mode os.FileMode) (*os.File, error) {
		f, err := openFile(name, flags, mode)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(hash, io.NewSectionReader(f, 0, math.MaxInt64)); err != nil {
			return nil, errors.Join(err, f.Close())
		}
		return f, nil
	}, readOnly)
	if err != nil {
		return nil, "", err
	}
	return engine, hex.EncodeToString(hash.Sum(nil)), nil
}

// CompactTo copies every bucket into a new owner-only file. The caller checks
// the copy's ContentDigest before publishing it.
func (s *Store) CompactTo(path string) (err error) {
	src, ok := s.engine.(*Bolt)
	if !ok {
		return errors.New("storage compaction requires bbolt")
	}
	f, err := platform.CreateOwnerOnly(path)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(path))
		}
	}()
	if err := f.Close(); err != nil {
		return err
	}
	dst, err := bbolt.Open(path, 0600, nil)
	if err != nil {
		return err
	}
	err = bbolt.Compact(dst, src.db, 0)
	if err == nil {
		err = dst.Sync()
	}
	return errors.Join(err, dst.Close())
}

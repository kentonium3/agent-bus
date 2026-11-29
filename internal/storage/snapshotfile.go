package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"os"
	"time"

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
	openFile := opts.OpenFile
	if openFile == nil {
		openFile = os.OpenFile
	}
	hash := sha256.New()
	s.engine, err = openBolt(path, openTimeout, func(name string, flags int, mode os.FileMode) (*os.File, error) {
		f, err := openFile(name, flags, mode)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(hash, io.NewSectionReader(f, 0, math.MaxInt64)); err != nil {
			return nil, errors.Join(err, f.Close())
		}
		return f, nil
	}, opts.ReadOnly)
	if err != nil {
		return nil, "", err
	}
	s.clock = opts.Clock
	if err := s.validate(ordered, CurrentFormat); err != nil {
		s.Close()
		return nil, "", err
	}
	s.reopenTime = time.Since(start)
	return s, hex.EncodeToString(hash.Sum(nil)), nil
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

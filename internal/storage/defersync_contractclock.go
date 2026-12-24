//go:build contractclock

package storage

import (
	"errors"
	"fmt"
	"sync"
)

// ErrSyncDeferred refuses a second DeferSync on a store at the same time.
var ErrSyncDeferred = errors.New("the store already runs with a delayed flush")

// syncDeferring holds the stores that run a DeferSync now. The state is here,
// not in Store, so the release program has no trace of it.
var syncDeferring sync.Map

// DeferSync runs a function while commits skip their flush to disk, and
// flushes once before it returns: also after an error or a panic. It exists
// for the contract harness only (agent-bus#320).
func (s *Store) DeferSync(run func() error) error {
	engine, ok := s.engine.(*Bolt)
	if !ok {
		return errors.New("this storage engine cannot delay its flush")
	}
	return s.deferSync(engine.db.Sync, run)
}

func (s *Store) deferSync(flush func() error, run func() error) (err error) {
	if _, busy := syncDeferring.LoadOrStore(s, nil); busy {
		return ErrSyncDeferred
	}
	defer syncDeferring.Delete(s)
	db := s.engine.(*Bolt).db
	// Commits read the switch under the writer lock. It is held to change the
	// switch and to flush, never while run works: its writes need the lock.
	s.writerMu.Lock()
	former := db.NoSync
	db.NoSync = true
	s.writerMu.Unlock()
	defer func() {
		s.writerMu.Lock()
		defer s.writerMu.Unlock()
		db.NoSync = former
		if failed := flush(); failed != nil {
			err = errors.Join(err, fmt.Errorf("flush the store: %w", failed))
		}
	}()
	return run()
}

//go:build contractclock

package storage

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func deferWrite(t *testing.T, s *Store, value uint64) {
	t.Helper()
	mustOK(t, s.Update(func(tx *Tx) error {
		tx.SetNow(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		tx.Change(Change{By: "command", Name: "test.write"})
		return tx.SetLastRestoreGeneration(value)
	}))
}

func deferRead(t *testing.T, s *Store) (value uint64) {
	t.Helper()
	mustOK(t, s.View(func(tx *Tx) (err error) {
		value, err = tx.LastRestoreGeneration()
		return err
	}))
	return value
}

// within ends the test program instead of hanging when the writer lock is held
// too long: closing the store would need that lock too.
func within(run func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		run()
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		panic("the call hangs: the writer lock is held while the function runs")
	}
}

type flushCount struct {
	calls atomic.Int32
	err   error
}

func (f *flushCount) flush() error { f.calls.Add(1); return f.err }

func TestDeferSyncFlushesOnceBeforeItReturns(t *testing.T) {
	store := tempStore(t, nil, nil)
	var flushed flushCount
	within(func() {
		err := store.deferSync(flushed.flush, func() error {
			for value := uint64(1); value <= 3; value++ {
				deferWrite(t, store, value)
				if got := deferRead(t, store); got != value {
					t.Errorf("read inside = %d, want %d", got, value)
				}
			}
			if !noSync(t, store) {
				t.Error("writes inside still flush")
			}
			// A clean-up write from another goroutine takes the same lock.
			cleaned := make(chan struct{})
			go func() { defer close(cleaned); deferWrite(t, store, 4) }()
			<-cleaned
			if flushed.calls.Load() != 0 {
				t.Error("flushed before the end")
			}
			return nil
		})
		if err != nil {
			t.Errorf("deferSync: %v", err)
		}
	})
	if got := flushed.calls.Load(); got != 1 {
		t.Fatalf("flushes = %d, want 1", got)
	}
	if noSync(t, store) {
		t.Fatal("a write afterwards does not flush")
	}
	deferWrite(t, store, 5)
	if got := deferRead(t, store); got != 5 {
		t.Fatalf("read afterwards = %d", got)
	}
}

func TestDeferSyncRestoresTheFormerSetting(t *testing.T) {
	store := tempStore(t, nil, nil)
	store.engine.(*Bolt).db.NoSync = true
	var flushed flushCount
	mustOK(t, store.deferSync(flushed.flush, func() error { return nil }))
	if !noSync(t, store) || flushed.calls.Load() != 1 {
		t.Fatalf("NoSync = %t after %d flushes, want the former true after 1", noSync(t, store), flushed.calls.Load())
	}
}

func TestDeferSyncFlushesAfterFailureAndPanic(t *testing.T) {
	failed := errors.New("example failure")
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"error", func() error { return failed }},
		{"panic", func() error { panic(failed) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := tempStore(t, nil, nil)
			var flushed flushCount
			var err error
			func() {
				defer func() {
					if cause := recover(); cause != nil {
						err = cause.(error)
					}
				}()
				err = store.deferSync(flushed.flush, func() error {
					deferWrite(t, store, 1)
					return tc.run()
				})
			}()
			if !errors.Is(err, failed) {
				t.Fatalf("cause = %v", err)
			}
			if flushed.calls.Load() != 1 || noSync(t, store) {
				t.Fatalf("flushes = %d, NoSync = %t, want 1 and false", flushed.calls.Load(), noSync(t, store))
			}
			// The store takes the next plan.
			mustOK(t, store.DeferSync(func() error { deferWrite(t, store, 2); return nil }))
		})
	}
}

func TestDeferSyncReportsAFailedFlush(t *testing.T) {
	store := tempStore(t, nil, nil)
	failed, cause := errors.New("example flush failure"), errors.New("example failure")
	flushed := flushCount{err: failed}
	if err := store.deferSync(flushed.flush, func() error { return nil }); !errors.Is(err, failed) {
		t.Fatalf("after success: %v", err)
	}
	if err := store.deferSync(flushed.flush, func() error { return cause }); !errors.Is(err, failed) || !errors.Is(err, cause) {
		t.Fatalf("after an error: %v", err)
	}
	if noSync(t, store) {
		t.Fatal("a failed flush left the switch on")
	}
}

// The exported call flushes the engine's own file: closed, it cannot flush.
func TestDeferSyncFlushesTheRealFile(t *testing.T) {
	store, err := Create(t.TempDir(), Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, nil, nil)
	mustOK(t, err)
	if err := store.DeferSync(store.Close); err == nil {
		t.Fatal("no error although the file was closed before the flush")
	}
}

func TestDeferSyncRefusesASecondCall(t *testing.T) {
	store, other := tempStore(t, nil, nil), tempStore(t, nil, nil)
	within(func() {
		mustOK(t, store.DeferSync(func() error {
			if err := store.DeferSync(func() error { t.Error("the second call ran"); return nil }); !errors.Is(err, ErrSyncDeferred) {
				t.Errorf("second call: %v", err)
			}
			if !noSync(t, store) {
				t.Error("the refused call changed the switch")
			}
			return other.DeferSync(func() error { return nil })
		}))
	})
}

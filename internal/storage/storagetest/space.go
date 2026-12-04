// Package storagetest holds helpers for tests of packages that use storage.
// Production code must not import it.
package storagetest

import (
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage"
)

// ReservedWriteSpace is the payload ReserveWriteSpace writes and frees. The
// freed pages, plus the map slack the write leaves, absorb a few small
// overtaking writes on 4, 16 and 64 KiB pages.
const ReservedWriteSpace = 4 << 20

var reserveKey = []any{"test-reserved-write-space"}

// ReserveWriteSpace lets a test write while it holds an open read transaction
// on the same goroutine, as tests that overtake a read do. Production never
// does this. Such a write deadlocks if its commit must grow bbolt's memory
// map, because the remap waits for every open read, the caller's included.
//
// It commits three writes with no read open:
//  1. put a ReservedWriteSpace record, which grows the file and the map
//     (leaving slack past the high-water mark);
//  2. delete it, which parks its pages as pending under that transaction;
//  3. commit a no-op write; beginning it releases those pending pages to the
//     free list, because no older read is open.
//
// Without the third commit, a read opened right after the delete keeps the
// pages pending, and writes inside the read can allocate only from the map
// slack before they must remap.
//
// owner must be the store's "storage" owner, claimed by the caller, since an
// owner can be claimed only once.
func ReserveWriteSpace(t testing.TB, store *storage.Store, owner *storage.Owned, now time.Time) {
	t.Helper()
	change := storage.Change{By: "command", Name: "test.reserve"}
	for _, step := range []func(*storage.Bucket) error{
		func(b *storage.Bucket) error {
			return b.Put("retry_keys", reserveKey, make([]byte, ReservedWriteSpace))
		},
		func(b *storage.Bucket) error { return b.Delete("retry_keys", reserveKey) },
		func(*storage.Bucket) error { return nil },
	} {
		if err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(now)
			tx.Change(change)
			return step(owner.In(tx))
		}); err != nil {
			t.Fatalf("reserve write space: %v", err)
		}
	}
}

// TempStore creates a store with example metadata and checks its cleanup.
func TempStore(t testing.TB, families []storage.Family, first func(*storage.Store, *storage.Tx) error) *storage.Store {
	t.Helper()
	store, err := storage.Create(t.TempDir(), storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, first)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

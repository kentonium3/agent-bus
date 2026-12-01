package storagetest

import (
	"fmt"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage"
)

var testNow = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// TestReserveWriteSpaceAllowsWritesInsideRead writes three 1 MiB records
// inside an open read, each in its own commit, the way tests that overtake a
// read do. Three MiB is more than the memory map's slack after the reserving
// put, so the writes fit only if the freed span is allocatable: without the
// reservation, or without its third commit, a commit must grow the map,
// which waits for the open read and deadlocks.
func TestReserveWriteSpaceAllowsWritesInsideRead(t *testing.T) {
	store, err := storage.Create(t.TempDir(), storage.Meta{Hat: "example", BusOrigin: "https://192.0.2.1"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	owner := store.Owner("storage")
	ReserveWriteSpace(t, store, owner, testNow)

	change := storage.Change{By: "command", Name: "test.overtake"}
	write := func(i int, del bool) error {
		return store.Update(func(tx *storage.Tx) error {
			tx.SetNow(testNow)
			tx.Change(change)
			key := []any{fmt.Sprintf("test-overtake-%d", i)}
			if del {
				return owner.In(tx).Delete("retry_keys", key)
			}
			return owner.In(tx).Put("retry_keys", key, make([]byte, 1<<20))
		})
	}
	done := make(chan error, 1)
	go func() {
		done <- store.View(func(*storage.Tx) error {
			for i := range 3 {
				if err := write(i, false); err != nil {
					return err
				}
			}
			return nil
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(20 * time.Second):
		// The read and its writer stay blocked; closing the store would too.
		t.Fatal("a write inside the open read blocked: the reserved span was not allocatable")
	}
	for i := range 3 {
		if err := write(i, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
}

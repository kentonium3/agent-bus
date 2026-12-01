package storagetest

import (
	"fmt"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage"
)

var testNow = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// TestReserveWriteSpaceAllowsWritesInsideRead writes three 1 MiB records
// while a read transaction is open, each in its own commit, the way tests that
// overtake a read do. bbolt keeps the three keys in one leaf and rewrites it
// at about 1, 2 and then 3 MiB. Those growing allocations exhaust the map
// slack the reserving put leaves, unless the freed pages are allocatable.
// Without the reservation, or without its third commit, a commit must grow
// the map, and the remap waits for the open read.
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

	// The reader holds its transaction open until released, so a blocked
	// writer can always be unblocked and both joined before the store closes.
	opened, release, read := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		read <- store.View(func(*storage.Tx) error {
			close(opened)
			<-release
			return nil
		})
	}()
	<-opened
	wrote := make(chan error, 1)
	go func() {
		for i := range 3 {
			if err := write(i, false); err != nil {
				wrote <- err
				return
			}
		}
		wrote <- nil
	}()
	var writeErr error
	timedOut := false
	select {
	case writeErr = <-wrote:
	case <-time.After(20 * time.Second):
		timedOut = true
	}
	close(release)
	if timedOut {
		writeErr = <-wrote
	}
	if err := <-read; err != nil {
		t.Error(err)
	}
	if timedOut {
		t.Error("timed out: a write inside the open read waited for it to close (a remap)")
	} else if writeErr != nil {
		t.Error(writeErr)
	}
	for i := range 3 {
		if err := write(i, true); err != nil {
			t.Error(err)
		}
	}
	if err := store.Close(); err != nil {
		t.Error(err)
	}
}

package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestProbeRootLockReturnsReleaseError(t *testing.T) {
	releaseErr := errors.New("release failed")
	err := probeRootLock("test root", func(root string) (func() error, error) {
		if root != "test root" {
			t.Fatalf("acquire root = %q", root)
		}
		return func() error { return releaseErr }, nil
	})
	if !errors.Is(err, releaseErr) {
		t.Fatalf("probe error = %v, want %v", err, releaseErr)
	}
}

// Risk: a controller or a migration opens the store between the replacements
// of an interrupted restore and runs on a mixed set (AD-7). While the record
// exists every exclusive open refuses under the root lock, before the store
// file is read: a store at another format, or none at all, makes no
// difference. A reader takes the shared lock and is not held up.
func TestPendingRestoreRefusesEveryExclusiveOpen(t *testing.T) {
	root := closedStoreRoot(t)
	record := []byte(`{"any":"bytes"}`)
	if err := platform.WriteAtomic(filepath.Join(root, contract.RestorePendingFile), record, 0600); err != nil {
		t.Fatal(err)
	}
	pending := func(err error) {
		t.Helper()
		var refused *RestorePending
		if !errors.As(err, &refused) || string(refused.Record) != string(record) {
			t.Fatalf("error = %v, want the pending restore with its record", err)
		}
	}
	for _, missing := range []bool{false, true} {
		if missing {
			if err := os.Remove(filepath.Join(root, storeFile)); err != nil {
				t.Fatal(err)
			}
		}
		_, err := Open(root, nil, Options{})
		pending(err)
		pending(WithMigrationStore(root, nil, false, func(*MigrationStore, int) error {
			t.Fatal("the migration reached the store")
			return nil
		}))
		pending(PendingRestore(root))
		if unlock, err := LockRoot(root); err != nil {
			t.Fatal("a refused open kept the root lock")
		} else if err := unlock(); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(root, contract.RestorePendingFile)); err != nil {
		t.Fatal(err)
	}
	if err := PendingRestore(root); err != nil {
		t.Fatalf("a root without the record is pending: %v", err)
	}
}

// A reader of a root with a pending restore still reads: the store file is
// always a whole store, and status and plan commands must keep working.
func TestPendingRestoreLeavesReadersAlone(t *testing.T) {
	root := closedStoreRoot(t)
	if err := platform.WriteAtomic(filepath.Join(root, contract.RestorePendingFile), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(root, nil, Options{ReadOnly: true})
	if err != nil {
		t.Fatalf("read-only open = %v", err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadMigrationMeta(root); err != nil {
		t.Fatalf("shared probe = %v", err)
	}
}

func closedStoreRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "root")
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	store, err := Create(root, Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}

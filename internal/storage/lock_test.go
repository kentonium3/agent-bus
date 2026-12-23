package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"go.etcd.io/bbolt"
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
	// An entry that exists but cannot be read as the record still blocks: it
	// is not known that no restore is pending.
	if err := os.Mkdir(filepath.Join(root, contract.RestorePendingFile), 0700); err != nil {
		t.Fatal(err)
	}
	var refused *RestorePending
	if err := PendingRestore(root); !errors.As(err, &refused) || refused.Record != nil {
		t.Fatalf("an unreadable entry = %v, want a pending restore without a record", err)
	}
}

// Risk: a damaged store is taken for an operational failure, or the other
// way round. A restore replaces the first and must stop on the second, so a
// full disk never drops join intents. A joined error is unreadable content
// only if every member is.
func TestUnreadableContent(t *testing.T) {
	corrupt := contract.Refuse(contract.CodeRecordCorrupt)
	for name, tc := range map[string]struct {
		err  error
		want bool
	}{
		"no error":               {nil, false},
		"engine rejects":         {bbolt.ErrInvalid, true},
		"too short":              {fmt.Errorf("open: %w", ErrNotAStore), true},
		"another format":         {&FormatError{Version: 2}, true},
		"record fails its shape": {errors.Join(corrupt, nil), true},
		"all members":            {errors.Join(corrupt, ErrPinnedInspectionPanic), true},
		"operational":            {os.ErrPermission, false},
		"mixed":                  {errors.Join(corrupt, os.ErrPermission), false},
		"mixed, nested":          {fmt.Errorf("close: %w", errors.Join(ErrNotAStore, errors.Join(bbolt.ErrInvalid, fs.ErrClosed))), false},
		"another refusal":        {contract.Refuse(contract.CodeInternalError), false},
	} {
		if got := UnreadableContent(tc.err); got != tc.want {
			t.Errorf("%s: UnreadableContent = %v, want %v", name, got, tc.want)
		}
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
	// Resolved, as macOS and Windows hand out a test directory through a
	// link or a short name, which the store refuses for a root.
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "root")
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

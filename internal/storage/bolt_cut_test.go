package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.etcd.io/bbolt"
)

// engineFile writes a store file with the engine itself, at a page size of
// its own, with enough data that its pages go well past the two metadata pages.
func engineFile(t *testing.T, pageSize int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "store.db")
	db, err := bbolt.Open(path, 0600, &bbolt.Options{PageSize: pageSize})
	if err != nil {
		t.Fatal(err)
	}
	err = db.Update(func(tx *bbolt.Tx) error {
		for _, name := range []string{"a", "b", "c", "d"} {
			bucket, err := tx.CreateBucket([]byte(name))
			if err != nil {
				return err
			}
			if err := bucket.Put([]byte("key"), make([]byte, pageSize)); err != nil {
				return err
			}
		}
		return nil
	})
	if err = errors.Join(err, db.Close()); err != nil {
		t.Fatal(err)
	}
	return path
}

func opens(t *testing.T, path string) {
	t.Helper()
	for _, readOnly := range []bool{true, false} {
		engine, err := openBolt(path, openTimeout, os.OpenFile, readOnly)
		if err != nil {
			t.Fatalf("a healthy store did not open (read-only %v): %v", readOnly, err)
		}
		if err := engine.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// Risk: a store file that was cut short is opened, and the engine then reads
// a mapped page past the end of the file, which kills the process; or the cut
// is reported as an operational error, so a restore refuses to replace the
// store. The opener compares the file with the size the store itself states,
// before any data page is read, and names the cut ErrNotAStore. It must not
// take a healthy store, or a file it could not open, for a cut one.
func TestOpenBoltNamesAFileCutShort(t *testing.T) {
	for _, pageSize := range []int{4096, 16384} {
		fresh := engineFile(t, pageSize)
		opens(t, fresh)
		compacted := filepath.Join(t.TempDir(), "compacted.db")
		src, err := bbolt.Open(fresh, 0600, &bbolt.Options{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		dst, err := bbolt.Open(compacted, 0600, &bbolt.Options{PageSize: pageSize})
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(bbolt.Compact(dst, src, 0), dst.Close(), src.Close()); err != nil {
			t.Fatal(err)
		}
		opens(t, compacted)

		info, err := os.Stat(fresh)
		if err != nil || info.Size() < int64(6*pageSize) {
			t.Fatalf("fixture: %d bytes at page size %d: %v", info.Size(), pageSize, err)
		}
		// One page, one page and a bit, and all but the last page the store uses.
		src, err = bbolt.Open(fresh, 0600, &bbolt.Options{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		var used int64
		err = errors.Join(src.View(func(tx *bbolt.Tx) error { used = tx.Size(); return nil }), src.Close())
		if err != nil || used < int64(6*pageSize) {
			t.Fatalf("fixture: the store uses %d bytes: %v", used, err)
		}
		for _, size := range []int64{0, 1, int64(pageSize), int64(pageSize) + 100, 2*int64(pageSize) - 1, 2 * int64(pageSize), used - int64(pageSize), used - 1} {
			cut := engineFile(t, pageSize)
			if err := os.Truncate(cut, size); err != nil {
				t.Fatal(err)
			}
			// Read-only, as a restore inspects the store it replaces, and
			// writable, as the controller opens it. The engine's own
			// writable open would load the free list and lay out an empty
			// file before the opener can look, so a writable open checks
			// read-only first and leaves the file as it is (agent-bus#322).
			for _, readOnly := range []bool{true, false} {
				engine, err := openBolt(cut, openTimeout, os.OpenFile, readOnly)
				if engine != nil {
					engine.Close()
				}
				// One byte holds no metadata: the engine itself calls it invalid.
				if !UnreadableContent(err) || size != 1 && !errors.Is(err, ErrNotAStore) {
					t.Errorf("page size %d, cut to %d bytes, read-only %v: %v, want ErrNotAStore", pageSize, size, readOnly, err)
				}
				if info, err := os.Stat(cut); err != nil || info.Size() != size {
					t.Errorf("page size %d, cut to %d bytes, read-only %v: the file is now %d bytes: %v", pageSize, size, readOnly, info.Size(), err)
				}
			}
		}
	}

	// A small file that cannot be opened is not known to be damaged.
	small := filepath.Join(t.TempDir(), "small.db")
	if err := os.WriteFile(small, make([]byte, 100), 0600); err != nil {
		t.Fatal(err)
	}
	for name, failure := range map[string]error{"permission": os.ErrPermission, "input/output": errors.New("input/output error")} {
		_, err := openBolt(small, openTimeout, func(string, int, os.FileMode) (*os.File, error) { return nil, failure }, true)
		if !errors.Is(err, failure) || errors.Is(err, ErrNotAStore) || UnreadableContent(err) {
			t.Errorf("%s error on a small file = %v, want it as it is", name, err)
		}
	}
}

// Risk: the check that refuses a cut store also refuses the empty file a new
// store starts from, or an open lays a fresh store out over a store that was
// cut to nothing. Only Create writes into an empty file (agent-bus#322).
func TestOnlyCreateOpensAnEmptyFile(t *testing.T) {
	root := t.TempDir()
	store, err := Create(root, Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, nil, nil)
	mustOK(t, err)
	mustOK(t, store.Close())
	path := filepath.Join(root, storeFile)
	mustOK(t, os.Truncate(path, 0))
	store, err = Open(root, nil, Options{})
	if store != nil {
		store.Close()
	}
	if !errors.Is(err, ErrNotAStore) {
		t.Errorf("writable open of an empty store = %v, want ErrNotAStore", err)
	}
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Errorf("the empty store is now %d bytes: %v", info.Size(), err)
	}
}

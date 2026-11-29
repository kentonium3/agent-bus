package stoppedstore

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
	bolt "go.etcd.io/bbolt"
)

func createStore(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	db, err := bolt.Open(filepath.Join(root, "store.db"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return root
}

func openStore(t *testing.T, root string, mode Mode) *Store {
	t.Helper()
	store, err := Open(root, mode)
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

func TestOpenNoStore(t *testing.T) {
	for _, mode := range []Mode{ReadOnly, ReadWrite} {
		root := t.TempDir()
		path := filepath.Join(root, "store.db")
		if _, err := Open(root, mode); !errors.Is(err, ErrNoStore) {
			t.Fatalf("Open without file: %v, want ErrNoStore", err)
		}
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("stat after Open: %v, want file absent", err)
		}
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(root, mode); !errors.Is(err, ErrNoStore) {
			t.Fatalf("Open empty file: %v, want ErrNoStore", err)
		}
		info, err := os.Stat(path)
		if err != nil || info.Size() != 0 {
			t.Fatalf("empty file was changed: %v, %v", info, err)
		}
	}
}

func TestOpenWhileLocked(t *testing.T) {
	root := createStore(t)
	db, err := bolt.Open(filepath.Join(root, "store.db"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, mode := range []Mode{ReadOnly, ReadWrite} {
		if store, err := Open(root, mode); !errors.Is(err, ErrServerRunning) {
			if store != nil {
				_ = store.Close()
			}
			t.Errorf("Open with lock held in mode %d: %v, want ErrServerRunning", mode, err)
		}
	}
}

func TestReadOnly(t *testing.T) {
	root := createStore(t)
	store := openStore(t, root, ReadOnly)
	openStore(t, root, ReadOnly)
	if err := store.Put("identity", "credentials", []any{"id"}, []byte{0xff}); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("Put: %v, want ErrReadOnly", err)
	}
}

func TestPutAndScan(t *testing.T) {
	store := openStore(t, createStore(t), ReadWrite)
	raw := []byte{0xff, 0, 42}
	for _, n := range []uint64{256, 2, 1, 2} {
		value := []byte{byte(n)}
		if n == 2 {
			value = append(bytes.Clone(raw), byte(n))
		}
		if err := store.Put("messaging", "messages", []any{n}, value); err != nil {
			t.Fatal(err)
		}
		raw[2]++
	}
	got, err := store.Scan("messaging", "messages")
	want := []Record{
		{Key: []any{uint64(1)}, Raw: []byte{1}},
		{Key: []any{uint64(2)}, Raw: []byte{0xff, 0, 45, 2}},
		{Key: []any{uint64(256)}, Raw: []byte{0}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Scan = %+v, %v, want %+v", got, err, want)
	}
}

func TestScanMissingAndUnknown(t *testing.T) {
	store := openStore(t, createStore(t), ReadWrite)
	if err := store.Put("identity", "credentials", []any{"id"}, nil); err != nil {
		t.Fatal(err)
	}
	for _, entry := range [][2]string{{"storage", "meta"}, {"identity", "registration_keys"}} {
		got, err := store.Scan(entry[0], entry[1])
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("Scan %v = %v, %v, want empty slice", entry, got, err)
		}
	}
	if _, err := store.Scan("identity", "unknown"); !errors.Is(err, ErrUnknownFamily) {
		t.Errorf("Scan: %v, want ErrUnknownFamily", err)
	}
	if err := store.Put("identity", "unknown", nil, nil); !errors.Is(err, ErrUnknownFamily) {
		t.Errorf("Put: %v, want ErrUnknownFamily", err)
	}
}

func TestScanSkipsBucketsAndReportsMalformedKey(t *testing.T) {
	root := createStore(t)
	db, err := bolt.Open(filepath.Join(root, "store.db"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Update(func(tx *bolt.Tx) error {
		top, err := tx.CreateBucket([]byte("identity"))
		if err != nil {
			return err
		}
		valid, err := top.CreateBucket([]byte("credentials"))
		if err != nil {
			return err
		}
		if _, err := valid.CreateBucket([]byte("nested")); err != nil {
			return err
		}
		if err := valid.Put([]byte("id"), nil); err != nil {
			return err
		}
		invalid, err := top.CreateBucket([]byte("registration_keys"))
		if err != nil {
			return err
		}
		return invalid.Put([]byte("\xff"), []byte("value-that-must-stay-private"))
	})
	closeErr := db.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("prepare store: %v, %v", err, closeErr)
	}

	store := openStore(t, root, ReadOnly)
	got, err := store.Scan("identity", "credentials")
	if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0].Key, []any{"id"}) || len(got[0].Raw) != 0 {
		t.Fatalf("Scan = %+v, %v, want the empty-valued record", got, err)
	}
	_, err = store.Scan("identity", "registration_keys")
	if err == nil || !strings.Contains(err.Error(), "identity/registration_keys") ||
		!strings.Contains(err.Error(), "ff") || strings.Contains(err.Error(), "value-that-must-stay-private") {
		t.Fatalf("Scan error lacks key context or exposes the value: %v", err)
	}
}

func TestRawAfterCloseAndReopen(t *testing.T) {
	root := createStore(t)
	got, raw := func() ([]byte, []byte) {
		store, err := Open(root, ReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := store.Close(); err != nil {
				t.Error(err)
			}
		}()
		// A page-sized value keeps the bucket out of line. bbolt can copy
		// unaligned inline buckets even in a read transaction.
		raw := make([]byte, store.db.Info().PageSize)
		copy(raw, []byte{0xff, 0, 1})
		if err := store.Put("identity", "credentials", []any{"id"}, raw); err != nil {
			t.Fatal(err)
		}
		scanRaw := func() []byte {
			t.Helper()
			records, err := store.Scan("identity", "credentials")
			if err != nil || len(records) != 1 {
				t.Fatalf("Scan returned %d records, %v, want one record", len(records), err)
			}
			if !bytes.Equal(records[0].Raw, raw) {
				t.Fatal("Scan Raw differs from the original value")
			}
			return records[0].Raw
		}
		first, second := scanRaw(), scanRaw()
		if &first[0] == &second[0] {
			t.Fatal("two scans share Raw backing storage")
		}
		if err := store.db.View(func(tx *bolt.Tx) error {
			bucket := tx.Bucket([]byte("identity")).Bucket([]byte("credentials"))
			if bucket.RootPage() == 0 {
				t.Fatal("test requires a non-inline bbolt bucket")
			}
			stored := bucket.Get([]byte("id"))
			if !bytes.Equal(stored, raw) {
				t.Fatal("bbolt value differs from the original value")
			}
			if &first[0] == &stored[0] || &second[0] == &stored[0] {
				t.Fatal("Scan Raw aliases bbolt's mapped value")
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return first, raw
	}()
	reopened := openStore(t, root, ReadWrite)
	if err := reopened.Put("identity", "credentials", []any{"id"}, []byte{0}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, raw) {
		t.Fatal("Raw changed after Close and replacement")
	}
}

func TestPutPreservesFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not support Unix permission bits")
	}
	root := createStore(t)
	path := filepath.Join(root, "store.db")
	const want = 0640
	if err := os.Chmod(path, want); err != nil {
		t.Fatal(err)
	}
	store := openStore(t, root, ReadWrite)
	if err := store.Put("identity", "credentials", []any{"id"}, []byte{1}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Fatalf("store permissions = %o, want %o", got, want)
	}
}

func TestKeyLayoutDelegates(t *testing.T) {
	if ErrUnknownFamily != keylayout.ErrUnknownFamily {
		t.Fatal("ErrUnknownFamily has a different identity")
	}
	layout, err := KeyLayout("messaging", "messages")
	if err != nil || !reflect.DeepEqual(layout, []keylayout.PartKind{keylayout.PartUint64}) {
		t.Fatalf("KeyLayout = %v, %v", layout, err)
	}
	raw, err := EncodeKey("messaging", "messages", []any{7})
	if err != nil {
		t.Fatal(err)
	}
	key, err := DecodeKey("messaging", "messages", raw)
	if err != nil || !reflect.DeepEqual(key, []any{uint64(7)}) {
		t.Fatalf("DecodeKey = %v, %v", key, err)
	}
}

func TestCommandDoesNotImportStoppedStore(t *testing.T) {
	goTool, err := exec.LookPath("go")
	if errors.Is(err, exec.ErrNotFound) {
		t.Skip("go executable absent from PATH")
	}
	if err != nil {
		t.Fatal(err)
	}
	const command = "github.com/kentonium3/agent-bus/cmd/agent-bus"
	const stoppedStore = "github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
	cmd := exec.Command(goTool, "list", "-deps", command)
	cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=go1.27.4", "GOPROXY=off")
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			t.Fatalf("go list -deps %s: %v\n%s", command, err, exitErr.Stderr)
		}
		t.Fatalf("go list -deps %s: %v", command, err)
	}
	for _, dep := range strings.Fields(string(out)) {
		if dep == stoppedStore {
			t.Fatalf("%s depends on %s", command, stoppedStore)
		}
	}
}

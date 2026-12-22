package storage

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func noSync(t *testing.T, s *Store) bool {
	t.Helper()
	engine, ok := s.engine.(*Bolt)
	if !ok {
		t.Fatalf("engine = %T, want *Bolt", s.engine)
	}
	return engine.db.NoSync
}

// TestDisableSyncForTestsAffectsLaterOpens covers agent-bus#245: the hook
// turns on bbolt NoSync for stores opened after it, through the openBolt seam
// that Create, Open, OpenPinned, migration and evidence reads all share.
func TestDisableSyncForTestsAffectsLaterOpens(t *testing.T) {
	t.Cleanup(func() { syncDisabled.Store(false) })
	meta := Meta{Hat: "example", BusOrigin: "https://bus.example.test"}

	before := t.TempDir()
	store, err := Create(before, meta, nil, nil)
	mustOK(t, err)
	if noSync(t, store) {
		t.Fatal("NoSync before the hook = true, want false")
	}
	mustOK(t, store.Close())

	DisableSyncForTests()
	root := t.TempDir()
	created, err := Create(root, meta, nil, nil)
	mustOK(t, err)
	if !noSync(t, created) {
		t.Fatal("Create after the hook: NoSync = false, want true")
	}
	mustOK(t, created.Close())
	opened, err := Open(root, nil, Options{})
	mustOK(t, err)
	if !noSync(t, opened) {
		t.Fatal("Open after the hook: NoSync = false, want true")
	}
	mustOK(t, opened.Close())
	pinned, err := openBolt(filepath.Join(root, storeFile), openTimeout, os.OpenFile, true)
	mustOK(t, err)
	if !pinned.db.NoSync {
		t.Fatal("openBolt after the hook: NoSync = false, want true")
	}
	mustOK(t, pinned.Close())

	syncDisabled.Store(false)
	again, err := Open(root, nil, Options{})
	mustOK(t, err)
	if noSync(t, again) {
		t.Fatal("Open after reset: NoSync = true, want false")
	}
	mustOK(t, again.Close())
}

// TestSyncHookCallers is a regression check, not a proof: it pins every file
// in the module that names the hook or its flag (agent-bus#245).
func TestSyncHookCallers(t *testing.T) {
	allowed := map[string]bool{
		"internal/storage/bolt.go":             true,
		"internal/storage/bolt_nosync_test.go": true,
		"internal/api/main_test.go":            true,
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	mustOK(t, err)
	hook, flag := []byte("DisableSyncForTests"), []byte("syncDisabled")
	seen := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); path != root && (strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Contains(data, hook) && !bytes.Contains(data, flag) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		seen[rel] = true
		if !allowed[rel] {
			t.Errorf("%s names the test-only sync hook; only %v may", rel, allowed)
		}
		return nil
	})
	mustOK(t, err)
	if !seen["internal/api/main_test.go"] {
		t.Error("internal/api/main_test.go no longer calls the hook; update the allowlist")
	}
	src, err := os.ReadFile("bolt.go")
	mustOK(t, err)
	if n := bytes.Count(src, []byte("syncDisabled.Store(")); n != 1 {
		t.Errorf("bolt.go sets syncDisabled %d times, want 1 (inside the hook)", n)
	}
	if n := bytes.Count(src, []byte("DisableSyncForTests(")); n != 1 {
		t.Errorf("bolt.go names DisableSyncForTests( %d times, want 1 (its declaration)", n)
	}
}

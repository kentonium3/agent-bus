package migrate

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestSnapshotFilesTrackPublisher(t *testing.T) {
	root := fixture(t, seedPending)
	dest := filepath.Join(root, "snapshots")
	want, err := Snapshot(root, dest)
	must(t, err)
	db, manifest := SnapshotFiles(want)
	entries, err := os.ReadDir(dest)
	must(t, err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !reflect.DeepEqual(names, []string{db, manifest}) {
		t.Fatalf("OP-8: locator names (%q, %q) differ from published names %q", db, manifest, names)
	}
	got, err := ReadManifest(dest, db)
	must(t, err)
	if got != want {
		t.Fatal("manifest did not round-trip")
	}

	path := filepath.Join(dest, manifest)
	raw := read(t, path)
	check := func(name string, want error) {
		t.Helper()
		if _, err := ReadManifest(dest, name); !errors.Is(err, want) {
			t.Errorf("ReadManifest returned %v, want %v", err, want)
		}
	}
	must(t, os.Remove(path))
	check(db, ErrManifestInvalid)

	for name, transform := range map[string]func(map[string]any){
		"unknown member":   func(data map[string]any) { data["extra"] = true },
		"missing sequence": func(data map[string]any) { delete(data, "last_sequence") },
		"null generation":  func(data map[string]any) { data["generation"] = nil },
		"invalid hash":     func(data map[string]any) { data["sha256"] = "invalid" },
		"empty time":       func(data map[string]any) { data["taken_at"] = "" },
	} {
		t.Run(name, func(t *testing.T) {
			var data map[string]any
			must(t, json.Unmarshal(raw, &data))
			transform(data)
			edited, err := json.Marshal(data)
			must(t, err)
			must(t, platform.WriteAtomic(path, edited, 0600))
			check(db, ErrManifestInvalid)
		})
	}
	must(t, platform.WriteAtomic(path, append(append([]byte(nil), raw...), []byte("{}")...), 0600))
	check(db, ErrManifestInvalid)

	renamed := "renamed.db"
	must(t, os.Rename(filepath.Join(dest, db), filepath.Join(dest, renamed)))
	must(t, platform.WriteAtomic(filepath.Join(dest, renamed+".manifest.json"), raw, 0600))
	check(renamed, ErrManifestInvalid)
	must(t, os.Rename(filepath.Join(dest, renamed), filepath.Join(dest, db)))

	target := filepath.Join(dest, "manifest-copy")
	must(t, os.Rename(path, target))
	if err := os.Symlink(target, path); runtime.GOOS == "windows" && errors.Is(err, os.ErrPermission) {
		// Still exercise a non-regular manifest on runners without symlink privileges.
		must(t, platform.CreateOwnerOnlyDir(path))
	} else {
		must(t, err)
	}
	check(db, ErrSnapshotUnsafe)
	must(t, os.Remove(path))
	if runtime.GOOS != "windows" {
		must(t, os.Rename(target, path))
		must(t, os.Chmod(path, 0644))
		check(db, ErrSnapshotUnsafe)
	}
}

func TestSnapshotFilesShortHash(t *testing.T) {
	if db, manifest := SnapshotFiles(Manifest{SHA256: "short"}); db != "" || manifest != "" {
		t.Fatal("short hashes must not produce snapshot filenames")
	}
}

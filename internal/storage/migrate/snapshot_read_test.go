package migrate

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestSnapshotFilesTrackPublisher(t *testing.T) {
	root := settledFixture(t, seedPending)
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
	if !reflect.DeepEqual(names, []string{SettingsFile(want), db, manifest}) {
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
		// Risk: a snapshot of a cut-over store without its settings is restored.
		"missing settings":       func(data map[string]any) { delete(data, "admin_settings") },
		"null settings":          func(data map[string]any) { data["admin_settings"] = nil },
		"settings without size":  func(data map[string]any) { delete(data["admin_settings"].(map[string]any), "size") },
		"settings extra member":  func(data map[string]any) { data["admin_settings"].(map[string]any)["path"] = "x" },
		"settings short digest":  func(data map[string]any) { data["admin_settings"].(map[string]any)["sha256"] = "00" },
		"settings negative size": func(data map[string]any) { data["admin_settings"].(map[string]any)["size"] = -1 },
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

// Risk: a restore puts back settings that are not the ones the snapshot was
// taken with, because the member was edited, cut, replaced or removed.
func TestReadSnapshotVerifiesTheSettingsMember(t *testing.T) {
	root := settledFixture(t, seedPending)
	dest := filepath.Join(root, "snapshots")
	manifest, err := Snapshot(root, dest)
	must(t, err)
	db, _ := SnapshotFiles(manifest)
	member := filepath.Join(dest, SettingsFile(manifest))
	original := read(t, member)
	if got, stored, err := ReadSnapshot(dest, db); err != nil || got != manifest || string(stored) != string(original) ||
		string(stored) != string(read(t, adminsettings.Path(root))) {
		t.Fatalf("snapshot did not return its settings bytes (error %v)", err)
	}
	tampered := append([]byte(nil), original...)
	tampered[len(tampered)/2] ^= 1
	for name, content := range map[string][]byte{
		"same size": tampered, "shorter": original[:len(original)-1], "longer": append(append([]byte(nil), original...), ' '), "empty": {},
	} {
		must(t, platform.WriteAtomic(member, content, 0600))
		if got, stored, err := ReadSnapshot(dest, db); !errors.Is(err, ErrSnapshotSettings) || stored != nil || got != (Manifest{}) {
			t.Errorf("%s member: ReadSnapshot returned %v, want the settings error and nothing else", name, err)
		}
	}
	must(t, os.Remove(member))
	if _, _, err := ReadSnapshot(dest, db); !errors.Is(err, ErrSnapshotSettings) {
		t.Errorf("missing member: ReadSnapshot returned %v, want the settings error", err)
	}
	// The manifest alone stays readable, so a caller can refuse a wrong hat or format first.
	if got, err := ReadManifest(dest, db); err != nil || got != manifest {
		t.Errorf("missing member: ReadManifest returned %v", err)
	}
	if runtime.GOOS != "windows" {
		must(t, os.WriteFile(member, original, 0644))
		if _, _, err := ReadSnapshot(dest, db); !errors.Is(err, ErrSnapshotUnsafe) {
			t.Errorf("shared member: ReadSnapshot returned %v, want unsafe", err)
		}
	}
}

// Risk: a snapshot from before the cutover stops being readable, or one
// that claims settings its format never had is accepted.
func TestReadSnapshotOfAnOlderFormatHasNoSettings(t *testing.T) {
	root := pinnedFormat1Store(t)
	dest := filepath.Join(root, "snapshots")
	manifest, err := Snapshot(root, dest)
	must(t, err)
	db, name := SnapshotFiles(manifest)
	got, settings, err := ReadSnapshot(dest, db)
	if err != nil || got != manifest || settings != nil || SettingsFile(manifest) != "" {
		t.Fatalf("older snapshot: manifest %+v, settings %q, error %v", got, settings, err)
	}
	entries, err := os.ReadDir(dest)
	must(t, err)
	if len(entries) != 2 {
		t.Fatalf("older snapshot published %d files, want its database and manifest", len(entries))
	}
	var data map[string]any
	must(t, json.Unmarshal(read(t, filepath.Join(dest, name)), &data))
	data["admin_settings"] = map[string]any{"sha256": digestHex(nil), "size": 0}
	raw, err := json.Marshal(data)
	must(t, err)
	must(t, platform.WriteAtomic(filepath.Join(dest, name), raw, 0600))
	if _, _, err := ReadSnapshot(dest, db); !errors.Is(err, ErrManifestInvalid) {
		t.Fatalf("older manifest with settings: ReadSnapshot returned %v, want invalid manifest", err)
	}
}

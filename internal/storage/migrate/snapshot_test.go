package migrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

func TestSnapshotStore(t *testing.T) {
	st, owner, dest := openSnapshotFixture(t)
	must(t, writeSnapshotCounter(st, owner))
	manifest, err := SnapshotStore(st, dest, loadedSettings)
	must(t, err)
	if manifest.Generation != 2 {
		t.Fatalf("snapshot generation = %d, want 2 after the first update", manifest.Generation)
	}
	checkSnapshotCounter(t, dest, manifest)
}

func TestOfflineSnapshotValidatesMetadataForTheProbedFormat(t *testing.T) {
	root := pinnedFormat1Store(t)
	dest := filepath.Join(root, "snapshots")
	manifest, err := Snapshot(root, dest)
	must(t, err)
	if manifest.FormatVersion != 1 {
		t.Fatalf("snapshot format = %d, want 1", manifest.FormatVersion)
	}

	metaKey := []any{"meta"}
	var meta map[string]json.RawMessage
	must(t, json.Unmarshal(stoppedRow(t, root, "storage", "meta", metaKey), &meta))
	meta["last_restore_generation"] = json.RawMessage("1")
	raw, err := json.Marshal(meta)
	must(t, err)
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("storage", "meta", metaKey, raw))
	must(t, db.Close())

	invalidDest := filepath.Join(root, "invalid-snapshot")
	_, err = Snapshot(root, invalidDest)
	refusal(t, err, contract.CodeRecordCorrupt)
	assertAbsent(t, invalidDest)
}

func TestOfflineSnapshotAndMigrateRefuseCorruptMetadata(t *testing.T) {
	for _, tc := range []struct{ name, field, value string }{
		{"typed generation", "generation", `"bad"`},
		{"negative format", "format_version", `-1`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := format2Fixture(t, nil)
			key := []any{"meta"}
			var meta map[string]json.RawMessage
			must(t, json.Unmarshal(stoppedRow(t, root, "storage", "meta", key), &meta))
			meta[tc.field] = json.RawMessage(tc.value)
			raw, err := json.Marshal(meta)
			must(t, err)
			db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
			must(t, err)
			must(t, db.Put("storage", "meta", key, raw))
			must(t, db.Close())
			dest := filepath.Join(root, "snapshots")
			assertCorrupt := func(err error) {
				t.Helper()
				r := refusal(t, err, contract.CodeRecordCorrupt)
				data, _ := r.Data.(map[string]any)
				if data["bucket"] != "storage" || data["family"] != "meta" {
					t.Fatalf("refusal data = %v, want storage/meta", r.Data)
				}
				assertAbsent(t, dest)
			}
			_, err = Snapshot(root, dest)
			assertCorrupt(err)
			result, err := Migrate(root, storage.CurrentFormat, dest)
			assertCorrupt(err)
			if len(result.Steps) != 0 || result.Snapshot != nil {
				t.Fatalf("migration advanced with corrupt metadata: %+v", result)
			}
		})
	}
}

func TestSnapshotDoesNotOverwriteHashedNames(t *testing.T) {
	root := settledFixture(t, nil)
	dest := filepath.Join(root, "snapshots")
	original, err := Snapshot(root, dest)
	must(t, err)
	name, _ := SnapshotFiles(original)
	path := filepath.Join(dest, name)
	again, err := Snapshot(root, dest)
	must(t, err)
	if again != original || manifestFor(t, path) != original {
		t.Fatal("identical snapshot was replaced")
	}
	must(t, os.Remove(path))
	if _, err := Snapshot(root, dest); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("snapshot with manifest-only collision = %v, want existence error", err)
	}
	assertAbsent(t, path)
	must(t, platform.WriteAtomic(path, []byte("different"), 0600))
	if _, err := Snapshot(root, dest); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("snapshot with database collision = %v, want existence error", err)
	}
	if string(read(t, path)) != "different" {
		t.Fatal("existing database was overwritten")
	}
}

func TestSnapshotReuseRejectsInvalidManifest(t *testing.T) {
	for field, value := range map[string]string{"unknown_field": "extra", "taken_at": "invalid"} {
		t.Run(field, func(t *testing.T) {
			st, _, dest := openSnapshotFixture(t)
			original, err := SnapshotStore(st, dest, loadedSettings)
			must(t, err)
			db, manifest := SnapshotFiles(original)
			path := filepath.Join(dest, manifest)
			var doc map[string]json.RawMessage
			must(t, json.Unmarshal(read(t, path), &doc))
			doc[field], err = json.Marshal(value)
			must(t, err)
			raw, err := json.Marshal(doc)
			must(t, err)
			must(t, platform.WriteAtomic(path, raw, 0600))

			if _, err := ReadManifest(dest, db); !errors.Is(err, ErrManifestInvalid) {
				t.Fatalf("restore manifest reader returned %v, want invalid manifest", err)
			}
			if _, err := SnapshotStore(st, dest, loadedSettings); err == nil {
				t.Error("snapshot reuse accepted a manifest the restore reader rejects")
			}
			if string(read(t, path)) != string(raw) {
				t.Error("snapshot reuse changed the existing manifest")
			}
		})
	}
}

func TestSnapshotStoreConcurrentWrites(t *testing.T) {
	st, owner, dest := openSnapshotFixture(t)
	stop, done := make(chan struct{}), make(chan struct{})
	committed := make(chan struct{}, 1)
	var writerErr error
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			if writerErr = writeSnapshotCounter(st, owner); writerErr != nil {
				return
			}
			select {
			case committed <- struct{}{}:
			default:
			}
		}
	}()
	defer func() {
		close(stop)
		<-done
		must(t, writerErr)
	}()

	var previous uint64
	for i := range 12 {
		select {
		case <-committed:
		case <-done:
			t.Fatalf("writer exited: %v", writerErr)
		}
		snapshotDir := fmt.Sprintf("%s-%d", dest, i)
		manifest, err := SnapshotStore(st, snapshotDir, loadedSettings)
		must(t, err)
		if manifest.Generation < 2 || manifest.Generation < previous {
			t.Fatalf("snapshot generation = %d after generation %d", manifest.Generation, previous)
		}
		previous = manifest.Generation
		checkSnapshotCounter(t, snapshotDir, manifest)
	}
}

// loadedSettings stands for the bytes a controller loaded at start. The
// snapshot writer treats them as opaque.
var loadedSettings = []byte("{\"example\":\"loaded settings\"}\n")

// settledFixture is a stopped store at the current format with its settings file.
func settledFixture(t *testing.T, first func(*storage.Store, *storage.Tx) error) string {
	t.Helper()
	root := fixture(t, first)
	settingstest.Write(t, root, adminsettings.Default("example"))
	return root
}

// Risk: a running controller's snapshot takes an edited file the bus never
// ran on, or publishes a manifest whose settings bytes are not there.
func TestSnapshotStoreCarriesTheGivenSettings(t *testing.T) {
	st, _, dest := openSnapshotFixture(t)
	root := filepath.Dir(dest)
	edited := settingstest.Write(t, root, adminsettings.Default("example"))
	manifest, err := SnapshotStore(st, dest, loadedSettings)
	must(t, err)
	if manifest.AdminSettings != (SettingsMember{digestHex(loadedSettings), int64(len(loadedSettings))}) {
		t.Fatalf("manifest binds %+v, want the given bytes", manifest.AdminSettings)
	}
	db, _ := SnapshotFiles(manifest)
	got, stored, err := ReadSnapshot(dest, db)
	must(t, err)
	if got != manifest || !bytes.Equal(stored, loadedSettings) || bytes.Equal(stored, edited) {
		t.Fatal("snapshot does not return the given settings bytes")
	}
	if _, err := SnapshotStore(st, filepath.Join(root, "other"), nil); !errors.Is(err, ErrSnapshotSettings) {
		t.Fatalf("snapshot without settings = %v, want the settings error", err)
	}
	assertAbsent(t, filepath.Join(root, "other"))
}

// Risk: after the admin edits the settings and restarts, a snapshot of an
// unchanged store is refused, or replaces the earlier snapshot, so one of the
// two pairs of store and settings is lost.
func TestSnapshotOfTheSameStoreWithOtherSettingsHasItsOwnName(t *testing.T) {
	st, _, dest := openSnapshotFixture(t)
	root := filepath.Dir(dest)
	load := func(file adminsettings.File) []byte {
		t.Helper()
		must(t, platform.WriteAtomic(adminsettings.Path(root), adminsettings.Encode(file), 0600))
		settings, err := adminsettings.Require(root, "example", root)
		must(t, err)
		return settings.Bytes()
	}
	file := adminsettings.Default("example")
	before := load(file)
	first, err := SnapshotStore(st, dest, before)
	must(t, err)

	file.Defaults["join_intent_seconds"]++
	after := load(file) // the edit, loaded as a restart loads it
	second, err := SnapshotStore(st, dest, after)
	must(t, err)
	firstDB, _ := SnapshotFiles(first)
	secondDB, _ := SnapshotFiles(second)
	if second.SHA256 != first.SHA256 || second.Generation != first.Generation || bytes.Equal(before, after) || firstDB == secondDB {
		t.Fatalf("want one unchanged store under two names, got %s and %s", firstDB, secondDB)
	}
	for db, want := range map[string][]byte{firstDB: before, secondDB: after} {
		manifest, stored, err := ReadSnapshot(dest, db)
		if err != nil || !bytes.Equal(stored, want) || manifestFor(t, filepath.Join(dest, db)) != manifest {
			t.Fatalf("%s does not read back with its own settings (error %v)", db, err)
		}
	}

	// Repeating either snapshot returns the existing manifest, as before.
	again, err := SnapshotStore(st, dest, before)
	must(t, err)
	entries, err := os.ReadDir(dest)
	must(t, err)
	if again != first || len(entries) != 6 {
		t.Fatalf("a repeated snapshot was not reused: %d files", len(entries))
	}
}

// Risk: a settings member name that holds other bytes is replaced, or a
// manifest is published that names bytes which are not there.
func TestSnapshotNeverReplacesASettingsMember(t *testing.T) {
	st, _, dest := openSnapshotFixture(t)
	other := []byte("more settings")
	occupied := filepath.Join(dest, SettingsFile(Manifest{AdminSettings: SettingsMember{SHA256: digestHex(other)}}))
	must(t, platform.CreateOwnerOnlyDir(dest))
	must(t, platform.WriteAtomic(occupied, []byte("foreign"), 0600))
	if _, err := SnapshotStore(st, dest, other); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("snapshot over a foreign settings member = %v, want existence error", err)
	}
	manifests, err := filepath.Glob(filepath.Join(dest, "*.manifest.json"))
	must(t, err)
	if string(read(t, occupied)) != "foreign" || len(manifests) != 0 {
		t.Fatal("a foreign settings member was replaced, or a manifest names it")
	}
}

// Risk: an offline snapshot carries an invalid or absent file, which a
// restore would then put back.
func TestOfflineSnapshotCarriesTheValidatedFile(t *testing.T) {
	root := fixture(t, nil)
	dest := filepath.Join(root, "snapshots")
	_, err := Snapshot(root, dest)
	refusal(t, err, contract.CodeAdminSettingsMissing)
	must(t, platform.WriteAtomic(adminsettings.Path(root), []byte("{"), 0600))
	_, err = Snapshot(root, dest)
	refusal(t, err, contract.CodeAdminSettingsInvalid)
	assertAbsent(t, dest)

	must(t, os.Remove(adminsettings.Path(root)))
	file := settingstest.Write(t, root, adminsettings.Default("example"))
	manifest, err := Snapshot(root, dest)
	must(t, err)
	db, _ := SnapshotFiles(manifest)
	if _, stored, err := ReadSnapshot(dest, db); err != nil || !bytes.Equal(stored, file) {
		t.Fatalf("offline snapshot does not carry the file (error %v)", err)
	}
}

func openSnapshotFixture(t *testing.T) (*storage.Store, *storage.Owned, string) {
	t.Helper()
	root := fixture(t, seedPending)
	st, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	t.Cleanup(func() { must(t, st.Close()) })
	return st, st.Owner("messaging"), filepath.Join(root, "snapshots")
}

var counterRecords = []struct {
	family, field string
	key           []any
}{
	{"messages", "body", []any{sequence}},
	{"deliveries", "effect_key", []any{deliveryID}},
}

func writeSnapshotCounter(st *storage.Store, owner *storage.Owned) error {
	return st.Update(func(tx *storage.Tx) error {
		tx.SetNow(time.Now())
		tx.Change(storage.Change{By: "command", Name: "snapshot.test"})
		// Both fields accept the same 64-character value, including the hex-only effect key.
		counter := fmt.Sprintf("%064x", tx.Generation()+1)
		bucket := owner.In(tx)
		for _, entry := range counterRecords {
			raw, exists, err := bucket.Get(entry.family, entry.key)
			if err != nil || !exists {
				return errors.Join(err, fmt.Errorf("missing counter in %s", entry.family))
			}
			var record map[string]json.RawMessage
			if err := json.Unmarshal(raw, &record); err != nil {
				return err
			}
			record[entry.field] = json.RawMessage(fmt.Sprintf("%q", counter))
			if err := bucket.PutRecord(entry.family, entry.key, record); err != nil {
				return err
			}
		}
		return nil
	})
}

func checkSnapshotCounter(t *testing.T, dest string, manifest Manifest) {
	t.Helper()
	name, _ := SnapshotFiles(manifest)
	snapshotPath := filepath.Join(dest, name)
	if manifestFor(t, snapshotPath) != manifest || manifest.LastSequence != sequence {
		t.Fatalf("unexpected snapshot publication: %+v", manifest)
	}

	root, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	must(t, platform.WriteAtomic(filepath.Join(root, "store.db"), read(t, snapshotPath), 0600))
	lock, err := platform.CreateOwnerOnly(filepath.Join(root, platform.StoreLockFile))
	must(t, err)
	must(t, lock.Close())
	restored, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	defer func() { must(t, restored.Close()) }()
	owner := restored.Owner("messaging")
	must(t, restored.View(func(tx *storage.Tx) error {
		if tx.Generation() != manifest.Generation {
			return fmt.Errorf("reopened generation = %d, manifest = %d", tx.Generation(), manifest.Generation)
		}
		want := fmt.Sprintf("%q", fmt.Sprintf("%064x", manifest.Generation))
		for _, entry := range counterRecords {
			raw, exists, err := owner.In(tx).Get(entry.family, entry.key)
			if err != nil || !exists {
				return errors.Join(err, fmt.Errorf("missing snapshot counter in %s", entry.family))
			}
			var record map[string]json.RawMessage
			if err := json.Unmarshal(raw, &record); err != nil {
				return err
			}
			if got := string(record[entry.field]); got != want {
				return fmt.Errorf("%s counter = %s, want %s for generation %d", entry.family, got, want, manifest.Generation)
			}
		}
		return nil
	}))
}

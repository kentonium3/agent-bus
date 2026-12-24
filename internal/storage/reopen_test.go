package storage

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

func TestCreateCloseReopen(t *testing.T) {
	root := t.TempDir()
	families := []Family{projectFamily()}
	key := []any{"example"}
	s, err := Create(root, exampleMeta(), families, func(s *Store, tx *Tx) error {
		if tx.Generation() != 1 {
			t.Errorf("bootstrap transaction generation = %d, want 1", tx.Generation())
		}
		return s.Owner("governance").In(tx).PutRecord("projects", key, map[string]any{"id": "example", "enabled": true})
	})
	mustOK(t, err)
	mustOK(t, s.Close())

	// Read the stopped store through the harness adapter to check the layout.
	stopped, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	mustOK(t, err)
	records, err := stopped.Scan("governance", "projects")
	mustOK(t, stopped.Close())
	mustOK(t, err)
	if len(records) != 1 || !reflect.DeepEqual(records[0].Key, key) {
		t.Fatalf("stopped-store project keys = %v, want %v", records, key)
	}

	s, err = Open(root, families, Options{})
	mustOK(t, err)
	defer s.Close()
	assertGeneration(t, s, 1)
	governance, storage := s.Owner("governance"), s.Owner("storage")
	mustOK(t, s.View(func(tx *Tx) error {
		meta, err := tx.Meta()
		mustOK(t, err)
		if meta.ID != "meta" || meta.FormatVersion != CurrentFormat || meta.Hat != exampleMeta().Hat || meta.BusOrigin != exampleMeta().BusOrigin {
			t.Errorf("reopened meta = %+v", meta)
		}
		if _, refusal := contract.Decode(mustGet(t, storage.In(tx), "meta", []any{"meta"}), metaShape); refusal != nil {
			t.Errorf("meta does not decode: %v", refusal)
		}
		got := readRecordMeta(t, governance.In(tx), "projects", key)
		if got.ID != "example" || got.Generation != 1 || got.Revision != 1 || got.CreatedAt != meta.CreatedAt {
			t.Errorf("bootstrap project metadata = %+v", got)
		}
		return nil
	}))
}

func TestReopenTypedIndexes(t *testing.T) {
	const credID = "c-0123456789abcdefghijklmnop"
	examples := []shapeExample{
		{"identity.credential_by_hash", indexShape(contract.PatternedString(`^c-[0-9a-z]{26}$`)), `{"schema_version":1,"target":"` + credID + `"}`},
		{"governance.policy_current", indexShape(&contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}), `{"schema_version":1,"target":1}`},
		{"messaging.message_ids", indexShape(&contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}), `{"schema_version":1,"target":41}`},
	}
	assertShapesWithExamples(t, examples...)
	var families []Family
	for _, example := range examples {
		families = append(families, Family{strings.Replace(example.family, ".", "/", 1), Index, example.shape, false})
	}
	root := t.TempDir()
	key := []any{"example"}
	s, err := Create(root, exampleMeta(), families, func(s *Store, tx *Tx) error {
		return s.Owner("identity").In(tx).PutIndex("credential_by_hash", key, credID)
	})
	mustOK(t, err)
	defer s.Close()
	governance, messaging := s.Owner("governance"), s.Owner("messaging")
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		return governance.In(tx).PutIndex("policy_current", key, uint64(1))
	}))
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		return messaging.In(tx).PutIndex("message_ids", key, uint64(41))
	}))
	mustOK(t, s.Close())
	reopened, err := Open(root, families, Options{})
	mustOK(t, err)
	defer reopened.Close()
	assertGeneration(t, reopened, 3)
	mustOK(t, reopened.View(func(tx *Tx) error {
		for _, example := range examples {
			owner, family, _ := strings.Cut(example.family, ".")
			if got := string(mustGet(t, reopened.Owner(owner).In(tx), family, key)); got != example.body {
				t.Errorf("%s after reopen = %s, want %s", example.family, got, example.body)
			}
		}
		return nil
	}))
}

func requireRefusal(t *testing.T, err error, code contract.Code, data any, retryAfter int) {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) {
		t.Fatalf("Open returned %v, want %s", err, code)
	}
	if refusal.Code != code || refusal.RetryAfter != retryAfter || !reflect.DeepEqual(refusal.Data, data) {
		t.Fatalf("Open refusal = %s, data=%v, retry=%d, want %s, data=%v, retry=%d", refusal.Code, refusal.Data, refusal.RetryAfter, code, data, retryAfter)
	}
}

func TestSecondOpenerBusy(t *testing.T) {
	root := t.TempDir()
	s, err := Create(root, exampleMeta(), nil, nil)
	mustOK(t, err)
	t.Cleanup(func() { mustOK(t, s.Close()) })

	for _, tc := range []struct {
		name     string
		readOnly bool
	}{{"read-write", false}, {"read-only", true}} {
		t.Run(tc.name, func(t *testing.T) {
			second, err := Open(root, nil, Options{ReadOnly: tc.readOnly})
			if second != nil {
				mustOK(t, second.Close())
				t.Fatal("second opener acquired the store")
			}
			requireRefusal(t, err, contract.CodeBusy, nil, 1)
			if !errors.Is(err, ErrServerRunning) {
				t.Fatalf("Open error = %v, want ErrServerRunning", err)
			}
		})
	}
	stopped, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	if stopped != nil {
		mustOK(t, stopped.Close())
	}
	if !errors.Is(err, stoppedstore.ErrServerRunning) {
		t.Fatalf("stoppedstore.Open = %v, want ErrServerRunning", err)
	}
	mustOK(t, s.Close())
	unlock, err := LockRoot(root)
	mustOK(t, err)
	mustOK(t, unlock())

}

func TestRootLockSurvivesDatabaseReplacement(t *testing.T) {
	root := t.TempDir()
	st, err := Create(root, exampleMeta(), nil, nil)
	mustOK(t, err)
	mustOK(t, st.Close())
	lock := filepath.Join(root, platform.StoreLockFile)
	mustOK(t, os.WriteFile(lock, []byte("keep"), 0600))
	unlock, err := LockRoot(root)
	mustOK(t, err)
	t.Cleanup(func() { mustOK(t, unlock()) })

	replacement := filepath.Join(root, "replacement")
	mustOK(t, os.WriteFile(replacement, []byte("different database"), 0600))
	err = os.Rename(replacement, filepath.Join(root, storeFile))
	if err != nil {
		if runtime.GOOS != "windows" {
			t.Fatal(err)
		}
		// Windows can refuse replacement. Both files should still exist.
		_, err = os.Stat(replacement)
		mustOK(t, err)
		_, err = os.Stat(filepath.Join(root, storeFile))
		mustOK(t, err)
	}
	second, err := LockRoot(root)
	if second != nil {
		mustOK(t, second())
	}
	if !errors.Is(err, ErrServerRunning) {
		t.Fatalf("second LockRoot = %v, want ErrServerRunning", err)
	}
	opened, err := Open(root, nil, Options{})
	if opened != nil {
		mustOK(t, opened.Close())
	}
	if !errors.Is(err, ErrServerRunning) {
		t.Fatalf("Open = %v, want ErrServerRunning", err)
	}
	stopped, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	if stopped != nil {
		mustOK(t, stopped.Close())
	}
	if !errors.Is(err, stoppedstore.ErrServerRunning) {
		t.Fatalf("stoppedstore.Open = %v, want ErrServerRunning", err)
	}
	mustOK(t, unlock())
	again, err := LockRoot(root)
	mustOK(t, err)
	mustOK(t, again())
	contents, err := os.ReadFile(lock)
	mustOK(t, err)
	if string(contents) != "keep" {
		t.Fatalf("root lock contents = %q, want keep", contents)
	}
}

func TestOpenRefusals(t *testing.T) {
	metaData := map[string]any{"bucket": "storage", "family": "meta"}
	projectData := map[string]any{"bucket": "governance", "family": "projects"}
	for _, tc := range []struct {
		name, owner, family, key, value string
		code                            contract.Code
		data                            any
	}{
		{"an additive family absent from an older store reads as empty; a missing frozen family stays record_corrupt", "", "", "", "", "", nil},
		{"st-older-format", "storage", "meta", "meta", `{"format_version":0}`, contract.CodeMigrationRequired, map[string]any{"from_version": 0}},
		{"st-newer-format", "storage", "meta", "meta", fmt.Sprintf(`{"format_version":%d}`, CurrentFormat+1), contract.CodeMigrationRequired, map[string]any{"from_version": CurrentFormat + 1}},
		{"st-corrupt", "governance", "projects", "example", `{"schema_version":1,"id":"example","revision":1,"generation":1,"created_at":"2000-01-01T00:00:00Z","updated_at":"2000-01-01T00:00:00Z","last_change":{"by":"command","name":"project.configure","actor":null},"enabled":true,"example_extra":true}`, contract.CodeRecordCorrupt, projectData},
		{"format-2 unknown member", "governance", "projects", "example", `{"schema_version":1,"id":"example","revision":1,"generation":1,"created_at":"2000-01-01T00:00:00.000Z","updated_at":"2000-01-01T00:00:00.000Z","last_change":{"by":"command","name":"project.configure","actor":null},"enabled":true,"example_extra":true}`, contract.CodeRecordCorrupt, projectData},
		{"invalid key", "governance", "projects", "example\x00extra", "{}", contract.CodeRecordCorrupt, projectData},
		{"missing meta", "storage", "meta", "meta", "", contract.CodeRecordCorrupt, metaData},
		{"malformed meta", "storage", "meta", "meta", "{", contract.CodeRecordCorrupt, metaData},
		{"missing version", "storage", "meta", "meta", "{}", contract.CodeRecordCorrupt, metaData},
		{"negative version", "storage", "meta", "meta", `{"format_version":-1}`, contract.CodeRecordCorrupt, metaData},
		{"negative overflow", "storage", "meta", "meta", `{"format_version":-9999999999999999999999999}`, contract.CodeRecordCorrupt, metaData},
		{"fractional syntax", "storage", "meta", "meta", `{"format_version":1.0}`, contract.CodeRecordCorrupt, metaData},
		{"string version", "storage", "meta", "meta", `{"format_version":"1"}`, contract.CodeRecordCorrupt, metaData},
		{"bad current meta", "storage", "meta", "meta", fmt.Sprintf(`{"format_version":%d,"identity_epoch":1}`, CurrentFormat), contract.CodeRecordCorrupt, metaData},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.code == "" {
				assertAdditiveFamily(t)
				return
			}
			root := t.TempDir()
			families := []Family{projectFamily()}
			s, err := Create(root, exampleMeta(), families, nil)
			mustOK(t, err)
			defer s.Close()
			tx, err := s.engine.Begin(true)
			mustOK(t, err)
			defer tx.Rollback()
			if tc.owner == "storage" {
				// Metadata errors take precedence over corrupt owner records.
				mustOK(t, tx.Put("governance", "projects", []byte("z"), []byte("{}")))
			}
			raw := []byte(tc.value)
			if tc.name == "invalid key" {
				// Use a valid record body so only the invalid key can trigger the refusal.
				raw, err = encodeStored(map[string]any{
					"schema_version": 1, "id": "example", "revision": 1, "generation": 1,
					"created_at": contract.FormatTime(testTime), "updated_at": contract.FormatTime(testTime),
					"last_change": Change{By: "command", Name: "project.configure"}, "enabled": true,
				}, projectFamily().Shape)
				mustOK(t, err)
			}
			if tc.value == "" {
				mustOK(t, tx.Delete(tc.owner, tc.family, []byte(tc.key)))
			} else {
				mustOK(t, tx.Put(tc.owner, tc.family, []byte(tc.key), raw))
			}
			mustOK(t, tx.Commit())
			mustOK(t, s.Close())

			dbPath := filepath.Join(root, storeFile)
			var before [sha256.Size]byte
			if tc.name == "st-newer-format" {
				raw, err := os.ReadFile(dbPath)
				mustOK(t, err)
				before = sha256.Sum256(raw)
			}
			for _, readOnly := range []bool{false, true} {
				reopened, err := Open(root, families, Options{ReadOnly: readOnly})
				if reopened != nil {
					mustOK(t, reopened.Close())
					t.Fatalf("Open (read-only: %t) returned a store after corruption", readOnly)
				}
				requireRefusal(t, err, tc.code, tc.data, 0)
				if tc.name == "st-newer-format" {
					after, err := os.ReadFile(dbPath)
					mustOK(t, err)
					if sha256.Sum256(after) != before {
						t.Fatalf("Open (read-only: %t) modified the newer store", readOnly)
					}
				}
			}
			engine, err := OpenBolt(dbPath, time.Second)
			mustOK(t, err)
			mustOK(t, engine.Close())
		})
	}
}

func TestOpenIgnoresUnregisteredFamily(t *testing.T) {
	root := t.TempDir()
	s, err := Create(root, exampleMeta(), []Family{projectFamily()}, nil)
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		return s.Owner("governance").In(tx).Put("projects", []any{"example"}, []byte("{}"))
	}))
	mustOK(t, s.Close())
	reopened, err := Open(root, nil, Options{})
	mustOK(t, err)
	defer reopened.Close()
	assertGeneration(t, reopened, 2)
}

// The absent-family case owns compatibility, read-only stability and lazy writes.
func assertAdditiveFamily(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	s, err := Create(root, exampleMeta(), nil, nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	path := filepath.Join(root, storeFile)
	before, err := os.ReadFile(path)
	mustOK(t, err)
	family := Family{Name: "messaging/capacity", Kind: Record, Shape: projectFamily().Shape, Additive: true}
	families := []Family{family}
	for _, readOnly := range []bool{true, false} {
		reopened, err := Open(root, []Family{projectFamily()}, Options{ReadOnly: readOnly})
		if reopened != nil {
			mustOK(t, reopened.Close())
			t.Fatal("missing frozen family returned a store")
		}
		requireRefusal(t, err, contract.CodeRecordCorrupt, map[string]any{"bucket": "governance", "family": "projects"}, 0)
	}
	key := []any{"example", "worker", "session"}
	for _, readOnly := range []bool{true, false} {
		s, err = Open(root, families, Options{ReadOnly: readOnly})
		mustOK(t, err)
		owner := s.Owner("messaging")
		mustOK(t, s.View(func(tx *Tx) error {
			b := owner.In(tx)
			_, found, err := b.Get("capacity", key)
			mustOK(t, err)
			if found {
				t.Fatal("absent family returned a record")
			}
			mustOK(t, b.Scan("capacity", nil, func([]any, []byte) error {
				t.Fatal("absent family returned a scan row")
				return nil
			}))
			last, err := b.LastKey("capacity")
			mustOK(t, err)
			if last != nil {
				t.Fatal("absent family returned a last key")
			}
			stats, err := tx.FamilyStats()
			mustOK(t, err)
			for _, stat := range stats {
				if stat.Name == "messaging/capacity" && stat.Records != 0 {
					t.Fatal("absent family has a nonzero count")
				}
			}
			return nil
		}))
		mustOK(t, s.Close())
		after, err := os.ReadFile(path)
		mustOK(t, err)
		if sha256.Sum256(after) != sha256.Sum256(before) {
			t.Fatal("reopen or reads changed the store bytes")
		}
	}
	s, err = Open(root, families, Options{})
	mustOK(t, err)
	defer s.Close()
	owner := s.Owner("messaging")
	write := func(tx *Tx) error {
		stampTestTx(tx)
		return owner.In(tx).PutRecord("capacity", key, map[string]any{"id": "example", "enabled": true})
	}
	rollback := errors.New("rollback first family write")
	if err := s.Update(func(tx *Tx) error {
		mustOK(t, write(tx))
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatalf("first write rollback = %v", err)
	}
	mustOK(t, s.View(func(tx *Tx) error {
		b, err := tx.engine.(*boltTx).bucket("messaging", "capacity")
		mustOK(t, err)
		if b != nil {
			t.Fatal("rolled-back first write left a bucket")
		}
		return nil
	}))
	mustOK(t, s.Update(write))
	mustOK(t, s.Close())
	s, err = Open(root, families, Options{})
	mustOK(t, err)
	defer s.Close()
	owner = s.Owner("messaging")
	mustOK(t, s.View(func(tx *Tx) error {
		if got := readRecordMeta(t, owner.In(tx), "capacity", key); got.Revision != 1 {
			t.Fatalf("first family record revision = %d", got.Revision)
		}
		return nil
	}))
}

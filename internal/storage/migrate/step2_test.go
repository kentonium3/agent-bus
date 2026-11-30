package migrate

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

func format1Fixture(t *testing.T, seed func(*storage.Store, *storage.Tx) error) string {
	t.Helper()
	root := fixture(t, seed)
	rewriteFormat(t, root, 1)
	return root
}

func rewriteFormat(t *testing.T, root string, format int) {
	t.Helper()
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	defer func() { must(t, db.Close()) }()
	rows, err := db.Scan("storage", "meta")
	must(t, err)
	if len(rows) != 1 {
		t.Fatalf("got %d meta rows, want one", len(rows))
	}
	var meta map[string]json.RawMessage
	must(t, json.Unmarshal(rows[0].Raw, &meta))
	meta["format_version"] = json.RawMessage(fmt.Sprint(format))
	raw, err := json.Marshal(meta)
	must(t, err)
	must(t, db.Put("storage", "meta", rows[0].Key, raw))
}

func stoppedRow(t *testing.T, root, owner, family string, key []any) []byte {
	t.Helper()
	db, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	must(t, err)
	defer func() { must(t, db.Close()) }()
	rows, err := db.Scan(owner, family)
	must(t, err)
	for _, row := range rows {
		if slices.Equal(row.Key, key) {
			return row.Raw
		}
	}
	t.Fatalf("missing %s/%s key %v", owner, family, key)
	return nil
}

func slice1PendingFixture(t *testing.T) string {
	t.Helper()
	root := fixtureWithFamilies(t, slice1Families(), seedPending)
	rewriteFormat(t, root, 1)
	return root
}

func slice1Families() []storage.Family {
	return slices.DeleteFunc(Families(), func(family storage.Family) bool {
		switch family.Name {
		case "identity/lockouts", "governance/programs", "governance/exceptions":
			return true
		default:
			return false
		}
	})
}

func strictReopenFormat1(t *testing.T, root string, families []storage.Family) {
	t.Helper()
	assertFormat(t, root, 1)
	must(t, storage.WithMigrationStore(root, families, false, func(store *storage.MigrationStore, _ int) error {
		return store.StrictReopen(1, nil)
	}))
}

func TestFormat2UpgradeKeepsPendingDeliveryAndOpenObligation(t *testing.T) {
	root := slice1PendingFixture(t)
	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	must(t, err)
	if result.FromVersion != 1 || result.ToVersion != 2 || result.Snapshot == nil ||
		len(result.Steps) != 1 || result.Steps[0] != (AppliedStep{From: 1, To: 2, Name: "format-2", GenerationBefore: 1, GenerationAfter: 2}) {
		t.Fatalf("upgrade = %+v", result)
	}
	row := journal(t, root, 1)[0]
	if row.Snapshot != *result.Snapshot || row.GenerationBefore != 1 || row.GenerationAfter != 2 {
		t.Fatalf("journal = %+v", row)
	}
	assertFormat(t, root, 2)

	store, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	defer func() { must(t, store.Close()) }()
	owner := store.Owner("messaging")
	must(t, store.View(func(tx *storage.Tx) error {
		assertPendingRows(t, func(family string, key []any) []byte {
			raw, found, err := owner.In(tx).Get(family, key)
			must(t, err)
			if !found {
				t.Fatalf("missing %s key %v", family, key)
			}
			return raw
		})
		return nil
	}))
}

func TestFormat2SnapshotRestoresToFormat1(t *testing.T) {
	root := slice1PendingFixture(t)
	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	must(t, err)
	if result.Snapshot == nil || manifestFor(t, *result.Snapshot).FormatVersion != 1 {
		t.Fatalf("expected a format-1 snapshot, got %+v", result)
	}
	copySnapshot(t, *result.Snapshot, filepath.Join(root, "store.db"))
	strictReopenFormat1(t, root, slice1Families())
	journal(t, root, 0)
	assertPendingRows(t, func(family string, key []any) []byte {
		return stoppedRow(t, root, "messaging", family, key)
	})
}

func TestFormat2KeepsPolicyRowsByteForByte(t *testing.T) {
	const expiry = `{"handover_lease_seconds":4,"heartbeat_seconds":2,"join_intent_seconds":120,"launch_join_seconds":4,"observation_interval_seconds":2,"retirement_seconds":12,"session_lease_seconds":6,"stall_not_begun_seconds":8}`
	const lead = `{"capacity":0,"grants":["send"],"instructions":"Example lead instructions.","limit":1,"needs_approval":true,"role":"lead"}`
	const scopedV1 = `{"expiry":` + expiry + `,"project":"example","roles":[` + lead + `],"schema_version":1}`
	const exceptions = `[{"scope":"project","name":"example","rule":{"grant":"send","effect":"deny"},"valid_until":"2030-01-01T00:00:00.000Z"}]`
	const programs = `[{"program":"example","directives":["Example program directive."]}]`
	const exportFields = `,"source":{"name":"example","revision":"1"},"project":"example","roles":[` + lead + `],"expiry":` + expiry
	const recordFields = `,"schema_version":1,"generation":1,"created_at":"2000-01-01T00:00:00.000Z","updated_at":"2000-01-01T00:00:00.000Z","last_change":{"by":"command","name":"governance.publish","actor":null},"project":"example","roles":[]`
	policies := []struct {
		export, digest string
	}{
		{`{"schema_version":1` + exportFields + `}`, fmt.Sprintf("%x", sha256.Sum256([]byte(scopedV1)))},
		{`{"schema_version":2` + exportFields + `,"exceptions":` + exceptions + `,"programs":` + programs + `}`,
			fmt.Sprintf("%x", sha256.Sum256([]byte(`{"exceptions":`+exceptions+`,"expiry":`+expiry+`,"programs":`+programs+`,"project":"example","roles":[`+lead+`],"schema_version":2}`)))},
	}
	root := format1Fixture(t, func(store *storage.Store, tx *storage.Tx) error {
		bucket := store.Owner("governance").In(tx)
		for i, policy := range policies {
			revision := uint64(i + 1)
			raw := fmt.Appendf(nil, `{"id":"example/%d","revision":%d%s,"project_digest":%q,"policy":%s}`,
				revision, revision, recordFields, policy.digest, policy.export)
			if err := bucket.Put("policies", []any{"example", revision}, raw); err != nil {
				return err
			}
		}
		return nil
	})
	before := make([][]byte, len(policies))
	for i := range policies {
		before[i] = stoppedRow(t, root, "governance", "policies", []any{"example", uint64(i + 1)})
	}

	_, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	must(t, err)
	store, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	defer func() { must(t, store.Close()) }()
	owner := store.Owner("governance")
	must(t, store.View(func(tx *storage.Tx) error {
		for i, want := range policies {
			raw, found, err := owner.In(tx).Get("policies", []any{"example", uint64(i + 1)})
			must(t, err)
			if !found || !bytes.Equal(raw, before[i]) {
				t.Fatalf("policy revision %d changed bytes", i+1)
			}
			var stored struct {
				Digest string          `json:"project_digest"`
				Policy json.RawMessage `json:"policy"`
			}
			must(t, json.Unmarshal(raw, &stored))
			if stored.Digest != want.digest || string(stored.Policy) != want.export {
				t.Fatalf("policy revision %d changed its digest or export", i+1)
			}
		}
		return nil
	}))
}

func TestFormat3StoreRefusedWithoutWrites(t *testing.T) {
	root := format1Fixture(t, seedPending)
	dest := filepath.Join(root, "snapshots")
	_, err := Migrate(root, storage.CurrentFormat, dest)
	must(t, err)
	rewriteFormat(t, root, 3)
	must(t, os.WriteFile(filepath.Join(dest, "prior-backup.db"), []byte("example prior backup"), 0600))

	before := hashRootFiles(t, root)
	priorJournal := stoppedRow(t, root, "storage", "migrations", []any{uint64(1)})
	store, err := storage.Open(root, Families(), storage.Options{})
	if store != nil {
		must(t, store.Close())
		t.Fatal("Open accepted format 3")
	}
	refusal(t, err, contract.CodeMigrationRequired)
	assertRootUnchanged(t, root, before)
	result, err := Migrate(root, storage.CurrentFormat, dest)
	refusal(t, err, contract.CodeMigrationRequired)
	if result.Snapshot != nil || len(result.Steps) != 0 {
		t.Fatalf("refused migration returned %+v", result)
	}
	assertRootUnchanged(t, root, before)
	if !bytes.Equal(priorJournal, stoppedRow(t, root, "storage", "migrations", []any{uint64(1)})) {
		t.Fatal("refusal changed an existing journal row")
	}
}

func hashRootFiles(t *testing.T, root string) map[string][sha256.Size]byte {
	t.Helper()
	hashes := make(map[string][sha256.Size]byte)
	must(t, filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		hashes[name] = sha256.Sum256(read(t, path))
		return nil
	}))
	return hashes
}

func assertRootUnchanged(t *testing.T, root string, before map[string][sha256.Size]byte) {
	t.Helper()
	after := hashRootFiles(t, root)
	if !maps.Equal(after, before) {
		t.Fatalf("root file hashes changed\nbefore: %x\nafter: %x", before, after)
	}
}

func TestFormat2RollsBackOnCorruptProductRow(t *testing.T) {
	root := slice1PendingFixture(t)
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("messaging", "messages", []any{sequence}, []byte("{}")))
	must(t, db.Close())

	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	var step *StepError
	if !errors.As(err, &step) || step.Step.Name != "format-2" {
		t.Fatalf("expected format-2 step failure, got %v", err)
	}
	refusal(t, step.Err, contract.CodeRecordCorrupt)
	if result.ToVersion != 1 || len(result.Steps) != 0 {
		t.Fatalf("corrupt upgrade = %+v", result)
	}
	assertFormat(t, root, 1)
	journal(t, root, 0)
}

func TestFormat2MigratesTenThousandRecordsUnderThirtySeconds(t *testing.T) {
	root := format1Fixture(t, func(store *storage.Store, tx *storage.Tx) error {
		bucket := store.Owner("messaging").In(tx)
		for seq := uint64(1); seq <= 10_000; seq++ {
			if err := bucket.PutRecord("messages", []any{seq}, map[string]any{
				"id": fmt.Sprintf("m-%026d", seq), "sequence": seq, "conversation": "example", "kind": "request",
				"sender": core.MessageSender{Kind: "session", Agent: agent, Session: requester, Role: "lead"},
				"to":     []string{assignee}, "recipients": []string{assignee}, "subject": nil, "body": "Example request.",
				"reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil, "intent_sha256": nil,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	dest := filepath.Join(root, "snapshots")
	start := time.Now()
	_, err := Migrate(root, storage.CurrentFormat, dest)
	elapsed := time.Since(start)
	must(t, err)
	t.Logf("migrated 10,000 records in %s", elapsed)
	if elapsed >= 30*time.Second {
		t.Fatalf("migration took %s, want under 30s", elapsed)
	}
}

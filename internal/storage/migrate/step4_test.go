package migrate

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

// Format-4 sequence (contract-tests.md D96). The st-migrate-format-4-* vectors
// own roster, status, inspect and re-acknowledgement through the product.
var (
	oldDigest      = strings.Repeat("1", 64)
	notifiedDigest = strings.Repeat("2", 64)
	projectAck     = []any{assignee, "project"}
	staleAck       = []any{requester, "project"}
	programAck     = []any{assignee, "program:example"}
)

func format3AcknowledgementFixture(t *testing.T, extra func(*storage.Bucket) error) string {
	t.Helper()
	root := fixtureWithFamilies(t, frozenFamilies[3], func(s *storage.Store, tx *storage.Tx) error {
		if err := seedPending(s, tx); err != nil {
			return err
		}
		b := s.Owner("membership").In(tx)
		for _, ack := range []struct {
			key      []any
			state    string
			notified string
		}{
			{projectAck, "current", notifiedDigest},
			{staleAck, "stale", ""},
			{programAck, "current", notifiedDigest},
		} {
			row := map[string]any{"id": ack.key[0].(string) + "/" + ack.key[1].(string), "session": ack.key[0], "scope": ack.key[1],
				"digest": oldDigest, "state": ack.state, "acknowledged_at": fixtureTime}
			if ack.notified != "" {
				row["notified_digest"] = ack.notified
			}
			if err := b.PutRecord("acknowledgements", ack.key, row); err != nil {
				return err
			}
		}
		if extra != nil {
			return extra(b)
		}
		return nil
	})
	rewriteFormat(t, root, 3)
	return root
}

func acknowledgementRows(t *testing.T, root string) map[string][]byte {
	t.Helper()
	db, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	must(t, err)
	scanned, err := db.Scan("membership", "acknowledgements")
	must(t, err)
	must(t, db.Close())
	rows := map[string][]byte{}
	for _, row := range scanned {
		rows[keyName(row.Key)] = row.Raw
	}
	// The outstanding delivery and its open obligation must survive the cutover.
	rows["deliveries"] = stoppedRow(t, root, "messaging", "deliveries", []any{deliveryID})
	rows["obligations"] = stoppedRow(t, root, "messaging", "obligations", []any{requestID, assignee})
	return rows
}

func keyName(key []any) string { return key[0].(string) + "/" + key[1].(string) }

// strictFormat3Reader stands in for the format-3 binary: the frozen format-3
// registry is the shape set that binary read (TestFrozenCurrentFormatMatchesLiveFamilies
// held it equal to live before format 4).
func strictFormat3Reader(root string) error {
	return storage.WithMigrationStore(root, Families(), false, func(m *storage.MigrationStore, _ int) error {
		return m.StrictReopen(3, nil)
	})
}

// Risk: the cutover rewrites a digest into a form the strict reader rejects
// (B1), touches program acknowledgements or outstanding deliveries, cannot be
// rerun, or cannot be rolled back to the format-3 store.
func TestFormat4CutoverMarksProjectAcknowledgementsStaleAndRollsBack(t *testing.T) {
	root := format3AcknowledgementFixture(t, nil)
	storePath := filepath.Join(root, "store.db")
	before := acknowledgementRows(t, root)
	sourceGeneration := migrationMeta(t, root).Generation

	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	must(t, err)
	if result.FromVersion != 3 || result.ToVersion != 4 || len(result.Steps) != 1 || result.Steps[0].Name != "format-4" {
		t.Fatalf("migration = %+v", result)
	}
	if manifest := assertMigrationSnapshot(t, result, 3); manifest.Generation != sourceGeneration {
		t.Fatalf("rollback snapshot generation = %d, want source %d", manifest.Generation, sourceGeneration)
	}

	// 1. Only the project acknowledgements change: the old digest stays, the
	// state is stale and notified_digest is absent. Everything else keeps its bytes.
	after := acknowledgementRows(t, root)
	for name, raw := range before {
		var old, got map[string]any
		must(t, json.Unmarshal(raw, &old))
		must(t, json.Unmarshal(after[name], &got))
		if name == keyName(projectAck) || name == keyName(staleAck) {
			delete(old, "notified_digest")
			old["state"] = "stale"
			if got["digest"] != oldDigest || !reflect.DeepEqual(got, old) {
				t.Errorf("project acknowledgement %s = %s", name, after[name])
			}
			continue
		}
		if !bytes.Equal(after[name], raw) {
			t.Errorf("%s changed: %s", name, after[name])
		}
	}
	if !bytes.Contains(after[keyName(programAck)], []byte(`"notified_digest"`)) {
		t.Fatal("program acknowledgement lost notified_digest")
	}

	// The upgraded store reopens strictly through the live reader.
	store, err := storage.Open(root, Families(), storage.Options{ReadOnly: true})
	must(t, err)
	must(t, store.Close())

	// 4. Rerunning is a no-op.
	upgraded := read(t, storePath)
	rerun, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	must(t, err)
	if rerun.FromVersion != 4 || len(rerun.Steps) != 0 || rerun.Snapshot != nil || !bytes.Equal(read(t, storePath), upgraded) {
		t.Fatalf("rerun = %+v", rerun)
	}

	// 3. A snapshot of the upgraded store restores and reopens strictly at format 4.
	manifest, err := Snapshot(root, filepath.Join(root, "format4"))
	must(t, err)
	name, _ := SnapshotFiles(manifest)
	if manifest.FormatVersion != 4 {
		t.Fatalf("upgraded snapshot = %+v", manifest)
	}
	copySnapshot(t, filepath.Join(root, "format4", name), storePath)
	store, err = storage.Open(root, Families(), storage.Options{ReadOnly: true})
	must(t, err)
	must(t, store.Close())
	if !reflect.DeepEqual(acknowledgementRows(t, root), after) {
		t.Fatal("format-4 snapshot restore changed acknowledgements or deliveries")
	}

	// 2. Restoring the pre-migration snapshot undoes the cutover (P15).
	copySnapshot(t, *result.Snapshot, storePath)
	assertFormat(t, root, 3)
	must(t, strictFormat3Reader(root))
	journal(t, root, 0)
	if !reflect.DeepEqual(acknowledgementRows(t, root), before) {
		t.Fatal("format-3 restore changed acknowledgements or outstanding deliveries")
	}
}

// Risk: a corrupt acknowledgement is skipped or half-repaired, leaving a
// partially upgraded store.
func TestFormat4CorruptAcknowledgementLeavesFormat3Store(t *testing.T) {
	root := format3AcknowledgementFixture(t, func(b *storage.Bucket) error {
		// Sorts after the valid project acknowledgements, so a rewrite precedes it.
		return b.Put("acknowledgements", []any{"s-99999999999999999999999999", "project"}, []byte(`{"schema_version":1}`))
	})
	storePath := filepath.Join(root, "store.db")
	source := read(t, storePath)

	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	got := refusal(t, err, contract.CodeRecordCorrupt)
	if want := map[string]any{"bucket": "membership", "family": "acknowledgements"}; !reflect.DeepEqual(got.Data, want) {
		t.Fatalf("refusal data = %v, want %v", got.Data, want)
	}
	// The snapshot shows the 3 -> 4 step ran and refused, not an earlier check.
	if result.Snapshot == nil || result.ToVersion != 3 || len(result.Steps) != 0 || !bytes.Equal(read(t, storePath), source) {
		t.Fatalf("corrupt acknowledgement changed the store: %+v", result)
	}
	assertFormat(t, root, 3)
	journal(t, root, 0)
}

// Risk: a format-3 store holding a malformed additive capacity row migrates
// "successfully", then the live open refuses it as corrupt.
func TestFormat4ValidatesCapacityWhenPresent(t *testing.T) {
	root := format3AcknowledgementFixture(t, nil)
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("messaging", "capacity", []any{"example", "lead", "cp-00000000000000000000000001"}, []byte(`{"schema_version":1}`)))
	must(t, db.Close())
	storePath := filepath.Join(root, "store.db")
	source := read(t, storePath)

	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	got := refusal(t, err, contract.CodeRecordCorrupt)
	if want := map[string]any{"bucket": "messaging", "family": "capacity"}; !reflect.DeepEqual(got.Data, want) {
		t.Fatalf("refusal data = %v, want %v", got.Data, want)
	}
	if result.ToVersion != 3 || len(result.Steps) != 0 || !bytes.Equal(read(t, storePath), source) {
		t.Fatalf("malformed capacity changed the store: %+v", result)
	}
	assertFormat(t, root, 3)
	journal(t, root, 0)
}

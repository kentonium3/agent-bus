package migrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

func pinnedFormat1Store(t *testing.T) string {
	t.Helper()
	fixture := filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts", "vectors", "fixtures", "store-slice1.db")
	parent, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	root := filepath.Join(parent, "controller")
	must(t, platform.CreateOwnerOnlyDir(root))
	must(t, platform.WriteAtomic(filepath.Join(root, "store.db"), read(t, fixture), 0600))
	return root
}

func TestFrozenReaderMigratesPinnedFormat1Store(t *testing.T) {
	root := pinnedFormat1Store(t)
	strictReopenFormat1(t, root, Families())
	dest := filepath.Join(root, "snapshots")
	result, err := Migrate(root, storage.CurrentFormat, dest)
	must(t, err)
	if result.FromVersion != 1 || result.ToVersion != storage.CurrentFormat ||
		len(result.Steps) != storage.CurrentFormat-1 || result.Snapshot == nil {
		t.Fatalf("migration = %+v", result)
	}
	manifest := manifestFor(t, *result.Snapshot)
	if manifest.FormatVersion != 1 || manifest.LastSequence == 0 {
		t.Fatalf("source manifest = %+v", manifest)
	}
	rows := journal(t, root, storage.CurrentFormat-1)
	for i, row := range rows {
		if row.Snapshot != *result.Snapshot || row.GenerationBefore != manifest.Generation+uint64(i) {
			t.Fatalf("journal row %d = %+v", i, row)
		}
	}
}

func TestFrozenFormat1RejectsFormat2JoinOffer(t *testing.T) {
	root := pinnedFormat1Store(t)
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	rows, err := db.Scan("membership", "join_intents")
	must(t, err)
	if len(rows) == 0 {
		t.Fatal("the pinned producer fixture has no join intents")
	}
	var intent map[string]json.RawMessage
	must(t, json.Unmarshal(rows[0].Raw, &intent))
	intent["offer"] = json.RawMessage(`{"by":"operator","project":"example","role":"worker"}`)
	raw, err := json.Marshal(intent)
	must(t, err)
	for _, family := range frozenFamilies[2] {
		if family.Name == "membership/join_intents" {
			if _, rejected := contract.Decode(raw, family.Shape); rejected != nil {
				t.Fatalf("format 2 rejected the join offer: %v", rejected)
			}
		}
	}
	must(t, db.Put("membership", "join_intents", rows[0].Key, raw))
	must(t, db.Close())

	err = offline(root, false, func(store *storage.MigrationStore, format int) error {
		return store.StrictReopen(format, nil)
	})
	refusal(t, err, contract.CodeRecordCorrupt)
	result, err := Migrate(root, 2, filepath.Join(root, "snapshots"))
	got := refusal(t, err, contract.CodeRecordCorrupt)
	if data, _ := got.Data.(map[string]any); data["bucket"] != "membership" || data["family"] != "join_intents" {
		t.Fatalf("corrupt source data = %v, want membership/join_intents", got.Data)
	}
	if result.ToVersion != 1 || len(result.Steps) != 0 {
		t.Fatalf("corrupt source migrated: %+v", result)
	}
	journal(t, root, 0)
}

func TestFullMigrationRejectsCorruptFormat2OnlyRowBeforeStamp(t *testing.T) {
	root := pinnedFormat1Store(t)
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("governance", "programs", []any{"example"}, []byte("{}")))
	must(t, db.Close())

	strictReopenFormat1(t, root, Families())
	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	got := refusal(t, err, contract.CodeRecordCorrupt)
	data, _ := got.Data.(map[string]any)
	if data["bucket"] != "governance" || data["family"] != "programs" {
		t.Fatalf("format 2 reported corruption in %v, want governance/programs", got.Data)
	}
	if result.FromVersion != 1 || result.ToVersion != 1 || len(result.Steps) != 0 {
		t.Fatalf("corrupt intermediate target left an applied step: %+v", result)
	}
	assertFormat(t, root, 1)
	journal(t, root, 0)
}

func TestFrozenFormat3IdentityRowsRequireBoundedEpoch(t *testing.T) {
	fixtures := map[string]string{
		"identity/credentials":       `"kind":"operator","subject":"example","hash":"0000000000000000000000000000000000000000000000000000000000000000","capabilities":[],"audience":{"origin":"https://bus.example.test","hat":"example"},"issued_at":"2000-01-01T00:00:00.000Z","expires_at":null,"revoked_at":null`,
		"identity/registration_keys": `"hash":"0000000000000000000000000000000000000000000000000000000000000000","status":"active","expires_at":"2000-01-01T00:00:00.000Z","max_registrations":1,"uses":0`,
	}
	for name, fields := range fixtures {
		t.Run(name, func(t *testing.T) {
			v2, v3 := frozenShape(t, 2, name), frozenShape(t, 3, name)
			for _, tc := range []struct {
				suffix string
				v2, v3 bool
			}{
				{"", true, false},
				{`,"epoch":1`, false, true},
				{`,"epoch":9007199254740991`, false, true},
				{`,"epoch":0`, false, false},
				{`,"epoch":9007199254740992`, false, false},
			} {
				raw := exampleRecord(fields + tc.suffix)
				if _, refused := contract.Decode(raw, v2); (refused == nil) != tc.v2 {
					t.Errorf("format 2 with %q: %v", tc.suffix, refused)
				}
				if _, refused := contract.Decode(raw, v3); (refused == nil) != tc.v3 {
					t.Errorf("format 3 with %q: %v", tc.suffix, refused)
				}
			}
		})
	}
}

func TestFrozenFormat3PendingAge(t *testing.T) {
	const family = "messaging/deliveries"
	root := settledFixture(t, seedPending)
	key := []any{deliveryID}
	dest := filepath.Join(root, "snapshots")
	manifest, err := Snapshot(root, dest)
	must(t, err)
	name, _ := SnapshotFiles(manifest)
	legacy := frozenShape(t, 2, family) // This family was identical in formats 1–3 at 927d0916.
	before := stoppedRow(t, root, "messaging", "deliveries", key)
	populated := append(bytes.Clone(before[:len(before)-1]), `,"pending_since":"2000-01-01T00:00:00.000Z"}`...)
	for format := 1; format <= 3; format++ {
		if _, refused := contract.Decode(populated, frozenShape(t, format, family)); (refused == nil) != (format == 3) {
			t.Errorf("format %d rejects populated age: %v", format, refused)
		}
	}
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("messaging", "deliveries", key, populated))
	must(t, db.Close())
	copySnapshot(t, filepath.Join(dest, name), filepath.Join(root, "store.db"))
	raw := stoppedRow(t, root, "messaging", "deliveries", key)
	if _, refused := contract.Decode(raw, legacy); refused != nil || !bytes.Equal(raw, before) {
		t.Errorf("pre-write snapshot does not contain the original legacy row: %v", refused)
	}
}

func TestFrozenIntentApprovalScopes(t *testing.T) {
	fields := `"kind":"intent","bound_to":"j-00000000000000000000000001","approved_by":"c-00000000000000000000000001","approved_at":"2000-01-01T00:00:00.000Z","state":"approved"`
	for format := 1; format <= 3; format++ {
		shape := frozenShape(t, format, "governance/approvals")
		for _, tc := range []struct {
			extra    string
			accepted bool
		}{
			{"", true},
			{`,"project":"example","role":"worker"`, format >= 2},
			{`,"project":"example"`, false},
			{`,"role":"worker"`, false},
		} {
			if _, refused := contract.Decode(exampleRecord(fields+tc.extra), shape); (refused == nil) != tc.accepted {
				t.Errorf("format %d with %q: %v", format, tc.extra, refused)
			}
		}
	}
}

func exampleRecord(fields string) []byte {
	return []byte(`{"schema_version":1,"id":"example","revision":1,"generation":1,"created_at":"2000-01-01T00:00:00.000Z","updated_at":"2000-01-01T00:00:00.000Z","last_change":{"by":"command","name":"controller.configure","actor":null},` + fields + "}")
}

func frozenShape(t *testing.T, format int, name string) *contract.Shape {
	t.Helper()
	for _, family := range frozenFamilies[format] {
		if family.Name == name {
			return family.Shape
		}
	}
	t.Fatalf("format %d has no family %s", format, name)
	return nil
}

type testFormatDefinitions struct{}

func (testFormatDefinitions) MigrationFamilies(format int) ([]storage.Family, bool) {
	return frozenFamilies[format], true
}

func TestMigrationChangesMetaShapeOnlyAtFormatStamp(t *testing.T) {
	root := slice1PendingFixture(t)
	must(t, storage.WithMigrationStore(root, testFormatDefinitions{}, false, func(store *storage.MigrationStore, format int) error {
		manifest, snapshotPath, err := snapshot(store, filepath.Join(root, "snapshots"), fileSettings(root), nil)
		must(t, err)
		must(t, store.OpenWritable(format, manifest.Generation))
		first, err := store.Apply(1, 2, snapshotPath, applyFormat2, storage.MigrationStepOptions{Final: true})
		must(t, err)
		_, err = store.Apply(2, 3, snapshotPath, func(*storage.Tx) error { return nil }, storage.MigrationStepOptions{Final: true})
		var rollback *storage.MigrationRollbackError
		if !errors.As(err, &rollback) {
			t.Fatalf("format 3 must roll back without an epoch, got %v", err)
		}
		must(t, store.Validate(2))

		second, err := store.Apply(2, 3, snapshotPath, func(tx *storage.Tx) error {
			epoch, err := tx.IdentityEpoch()
			must(t, err)
			if epoch != 0 {
				t.Fatalf("source epoch = %d, want 0", epoch)
			}
			return tx.SetIdentityEpoch(1)
		}, storage.MigrationStepOptions{Final: true})
		must(t, err)
		if second.GenerationBefore != first.GenerationAfter || second.GenerationAfter != first.GenerationAfter+1 {
			t.Fatalf("step generations = %+v, %+v", first, second)
		}
		must(t, store.StrictReopen(3, nil))
		var copy bytes.Buffer
		meta, _, err := writeSnapshot(store, &copy)
		must(t, err)
		if meta.FormatVersion != 3 || meta.IdentityEpoch != 1 {
			t.Fatalf("target meta = %+v", meta)
		}
		return nil
	}))
	journal(t, root, 2)
}

package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestMigrationsJournal(t *testing.T) {
	compiler := jsonschema.NewCompiler()
	const schemas = "../../docs/design/"
	for _, path := range []string{
		"slice-1-contracts/schemas/common.schema.json",
		"slice-1-contracts/schemas/envelope.schema.json",
		"slice-1-contracts/schemas/store/storage-migrations.schema.json",
		"slice-5-contracts/schemas/cli/controller.migrate.response.schema.json",
	} {
		raw, err := os.ReadFile(schemas + path)
		mustOK(t, err)
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		mustOK(t, err)
		mustOK(t, compiler.AddResource(doc.(map[string]any)["$id"].(string), doc))
	}
	storedSchema, err := compiler.Compile("urn:agent-bus:contract:store.storage.migrations:1")
	mustOK(t, err)
	viewSchema, err := compiler.Compile("urn:agent-bus:contract:cli.controller.migrate.response:2#/$defs/journal/properties/rows/items")
	mustOK(t, err)

	parent, err := filepath.EvalSymlinks(t.TempDir())
	mustOK(t, err)
	root := filepath.Join(parent, "controller")
	mustOK(t, platform.CreateOwnerOnlyDir(root))
	s, err := Create(root, exampleMeta(), nil, nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	mustOK(t, WithMigrationStore(root, nil, false, func(m *MigrationStore, version int) error {
		mustOK(t, m.OpenWritable(version, 1))
		applied, err := m.Apply(version, version+1, "snapshot.db", func(*Tx) error { return nil }, MigrationStepOptions{})
		mustOK(t, err)
		failed := MigrationRow{
			RecordMeta:  RecordMeta{ID: "other"},
			FromVersion: applied.To, ToVersion: applied.To + 1, Snapshot: "other-snapshot.db",
			GenerationBefore: applied.GenerationAfter, StartedAt: applied.StartedAt, Result: "failed",
		}
		// This sequence differs from the row ID and from_version.
		const failedSequence uint64 = 10
		mustOK(t, m.store.Update(func(tx *Tx) error {
			stampTestTx(tx)
			journal := &Bucket{&Owned{m.store, "storage"}, tx}
			return journal.PutRecord("migrations", []any{failedSequence}, failed)
		}))
		return m.store.View(func(tx *Tx) error {
			rows, err := tx.Migrations()
			mustOK(t, err)
			want := []MigrationView{
				{uint64(version), applied.From, applied.To, applied.GenerationBefore, applied.GenerationAfter,
					applied.StartedAt, &applied.FinishedAt, "applied"},
				{failedSequence, failed.FromVersion, failed.ToVersion, failed.GenerationBefore, 0,
					failed.StartedAt, nil, "failed"},
			}
			if !reflect.DeepEqual(rows, want) {
				t.Fatalf("Migrations = %+v, want %+v", rows, want)
			}
			journal := &Bucket{&Owned{m.store, "storage"}, tx}
			for _, row := range rows {
				raw, found, err := journal.Get("migrations", []any{row.Sequence})
				mustOK(t, err)
				if !found {
					t.Fatalf("missing journal sequence %d", row.Sequence)
				}
				value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
				mustOK(t, err)
				mustOK(t, storedSchema.Validate(value))

				raw, err = json.Marshal(row)
				mustOK(t, err)
				value, err = jsonschema.UnmarshalJSON(bytes.NewReader(raw))
				mustOK(t, err)
				mustOK(t, viewSchema.Validate(value))
			}
			return nil
		})
	}))
}

func TestMigrationsRejectMalformedJournal(t *testing.T) {
	s := tempStore(t, nil, nil)
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		journal := &Bucket{&Owned{s, "storage"}, tx}
		return journal.Put("migrations", []any{uint64(1)}, []byte(`{"id":"incomplete"}`))
	}))
	mustOK(t, s.View(func(tx *Tx) error {
		_, err := tx.Migrations()
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != contract.CodeRecordCorrupt {
			t.Errorf("Migrations on malformed data = %v, want record_corrupt", err)
		}
		return nil
	}))
}

package storage

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestMigrationApplyRejectsRollbackReplacementAndDuplicateJournal(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	mustOK(t, err)
	root := filepath.Join(parent, "controller")
	mustOK(t, platform.CreateOwnerOnlyDir(root))
	families := []Family{projectFamily()}
	store, err := Create(root, exampleMeta(), families, nil)
	mustOK(t, err)
	mustOK(t, store.Close())
	mustOK(t, WithMigrationStore(root, families, false, func(m *MigrationStore, version int) error {
		mustOK(t, m.OpenWritable(version, 1))
		ranReplacement := false
		replacement := RollbackThen(func(*Tx) error {
			ranReplacement = true
			return nil
		})
		_, err := m.Apply(version, version+1, "snapshot.db", func(tx *Tx) error {
			b, err := tx.MigrationBucket("governance")
			mustOK(t, err)
			mustOK(t, b.PutRecord("projects", []any{"example"}, map[string]any{"id": "example", "enabled": true}))
			return replacement
		}, MigrationStepOptions{})
		var typed RollbackThen
		if !errors.As(err, &typed) || ranReplacement {
			t.Fatalf("replacement was processed by migration transaction: %v", err)
		}
		mustOK(t, m.store.View(func(tx *Tx) error {
			b := &Bucket{&Owned{m.store, "governance"}, tx}
			_, found, err := b.Get("projects", []any{"example"})
			if err != nil || found || tx.Generation() != 1 {
				t.Fatalf("replacement left committed changes: exists=%t, generation=%d, error=%v", found, tx.Generation(), err)
			}
			if _, err := tx.MigrationBucket("governance"); err == nil {
				t.Fatal("a regular transaction can borrow another owner's bucket")
			}
			return nil
		}))
		mustOK(t, m.store.Update(func(tx *Tx) error {
			tx.SetNow(platform.SystemClock{}.Now())
			tx.Change(Change{By: "command", Name: "controller.migrate"})
			journal := &Bucket{&Owned{m.store, "storage"}, tx}
			return journal.Put("migrations", []any{uint64(version)}, []byte("{}"))
		}))
		_, err = m.Apply(version, version+1, "snapshot.db", func(*Tx) error {
			t.Fatal("step ran with an occupied journal sequence")
			return nil
		}, MigrationStepOptions{})
		if err == nil {
			t.Fatal("migration accepted an occupied journal sequence")
		}
		return nil
	}))
}

func TestMigrationPromotionRechecksGeneration(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	mustOK(t, err)
	controller := filepath.Join(root, "controller")
	mustOK(t, platform.CreateOwnerOnlyDir(controller))
	st, err := Create(controller, exampleMeta(), nil, nil)
	mustOK(t, err)
	mustOK(t, st.Close())
	mustOK(t, WithMigrationStore(controller, nil, false, func(m *MigrationStore, format int) error {
		err := m.OpenWritable(format, 2)
		if err == nil || err.Error() != "store generation changed after the pre-migration snapshot" {
			t.Fatalf("promotion returned %v for mismatched generation", err)
		}
		return nil
	}))
}

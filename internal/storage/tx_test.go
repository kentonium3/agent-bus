package storage

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

var testTime = time.Date(2000, 1, 1, 0, 0, 0, 123000000, time.UTC)

func stampTestTx(tx *Tx) {
	tx.SetNow(testTime)
	tx.Change(Change{By: "command", Name: "project.configure"})
}

func assertGeneration(t *testing.T, s *Store, want uint64) {
	t.Helper()
	mustOK(t, s.View(func(tx *Tx) error {
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		if tx.Generation() != want || meta.Generation != want || meta.Revision != want {
			t.Errorf("generation tx/meta and meta revision = %d/%d/%d, want %d", tx.Generation(), meta.Generation, meta.Revision, want)
		}
		return nil
	}))
}

func TestGenerationAndReadOnlyTransactions(t *testing.T) {
	s := tempStore(t, []Family{projectFamily()}, nil)
	owner := s.Owner("governance")
	key := []any{"example"}
	var written *Tx
	mustOK(t, s.Update(func(tx *Tx) error {
		written = tx
		stampTestTx(tx)
		b := owner.In(tx)
		mustOK(t, b.PutRecord("projects", key, map[string]any{"id": "example", "enabled": true}))
		mustOK(t, b.PutRecord("projects", []any{"other"}, map[string]any{"id": "other", "enabled": false}))
		if tx.Generation() != 2 || tx.Wrote() {
			t.Errorf("before commit, generation = %d, Wrote = %t", tx.Generation(), tx.Wrote())
		}
		return nil
	}))
	if !written.Wrote() {
		t.Error("committed write was not reported")
	}
	assertGeneration(t, s, 2)

	mustOK(t, s.View(func(tx *Tx) error {
		b := owner.In(tx)
		for _, id := range []string{"example", "other"} {
			if got := readRecordMeta(t, b, "projects", []any{id}); got.Generation != 2 {
				t.Errorf("%s generation = %d, want 2", id, got.Generation)
			}
		}
		for name, err := range map[string]error{
			"put":            b.Put("projects", key, []byte("{}")),
			"put record":     b.PutRecord("projects", key, nil),
			"delete":         b.Delete("projects", key),
			"delete missing": b.Delete("projects", []any{"absent"}),
		} {
			if !errors.Is(err, errReadOnly) {
				t.Errorf("%s in View = %v, want read-only error", name, err)
			}
		}
		return nil
	}))
	mustOK(t, s.Update(func(tx *Tx) error {
		written = tx
		b := owner.In(tx)
		mustGet(t, b, "projects", key)
		return b.Delete("projects", []any{"absent"})
	}))
	if written.Wrote() {
		t.Error("read and no-op delete reported a write")
	}
	assertGeneration(t, s, 2)

	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		return owner.In(tx).Delete("projects", key)
	}))
	assertGeneration(t, s, 3)
	mustOK(t, s.View(func(tx *Tx) error {
		assertMissing(t, owner.In(tx), "projects", key)
		return nil
	}))
}

func TestUpdateRefusalCommitRuleAcrossReopen(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result error
		commit bool
	}{
		{"plain error", errors.New("example failure"), false},
		{"refusal", contract.Refuse(contract.CodeSessionExpired), false},
		{"wrapped committing refusal", fmt.Errorf("example: %w", contract.Refuse(contract.CodeSessionExpired).Committing()), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			families := []Family{projectFamily()}
			s, err := Create(root, exampleMeta(), families, nil)
			mustOK(t, err)
			defer s.Close()
			owner := s.Owner("governance")
			key := []any{"example"}
			var written *Tx
			err = s.Update(func(tx *Tx) error {
				written = tx
				stampTestTx(tx)
				mustOK(t, owner.In(tx).PutRecord("projects", key, map[string]any{"id": "example", "enabled": true}))
				return tc.result
			})
			if err != tc.result || written.Wrote() != tc.commit {
				t.Errorf("Update error = %v, Wrote = %t, want %v and %t", err, written.Wrote(), tc.result, tc.commit)
			}
			mustOK(t, s.Close())
			reopened, err := Open(root, families, Options{})
			mustOK(t, err)
			defer reopened.Close()
			owner = reopened.Owner("governance")
			want := uint64(1)
			if tc.commit {
				want++
			}
			assertGeneration(t, reopened, want)
			mustOK(t, reopened.View(func(tx *Tx) error {
				if tc.commit {
					mustGet(t, owner.In(tx), "projects", key)
				} else {
					assertMissing(t, owner.In(tx), "projects", key)
				}
				return nil
			}))
		})
	}
}

package storage

import (
	"errors"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestOnCommittingOrderAndHookWrites(t *testing.T) {
	s := tempStore(t, []Family{projectFamily()}, nil)
	owner := s.Owner("governance")
	refusal := contract.Refuse(contract.CodeSessionExpired).Committing()
	var order []string
	var written *Tx
	err := s.Update(func(tx *Tx) error {
		written = tx
		stampTestTx(tx)
		tx.OnCommitting(func(tx *Tx) error {
			order = append(order, "first")
			tx.OnCommitting(func(*Tx) error {
				order = append(order, "queued")
				return nil
			})
			return owner.In(tx).PutRecord("projects", []any{"from-hook"}, map[string]any{"id": "from-hook", "enabled": true})
		})
		tx.OnCommitting(func(tx *Tx) error {
			order = append(order, "second")
			meta := readRecordMeta(t, owner.In(tx), "projects", []any{"from-hook"})
			if tx.Wrote() || meta.Generation != 2 {
				t.Errorf("second hook sees Wrote=%t, generation=%d", tx.Wrote(), meta.Generation)
			}
			return nil
		})
		tx.OnCommitted(func() {
			order = append(order, "committed")
		})
		order = append(order, "body")
		return refusal
	})
	if err != refusal || !written.Wrote() {
		t.Errorf("Update = %v, Wrote=%t, want original committing refusal and writes", err, written.Wrote())
	}
	if want := []string{"body", "first", "second", "queued", "committed"}; !slices.Equal(order, want) {
		t.Errorf("hook order = %v, want %v", order, want)
	}
	assertGeneration(t, s, 2)
	mustOK(t, s.View(func(tx *Tx) error {
		mustGet(t, owner.In(tx), "projects", []any{"from-hook"})
		mustPanic(t, func() { tx.OnCommitting(func(*Tx) error { return nil }) })
		return nil
	}))
}

func TestOnCommittingRollback(t *testing.T) {
	for _, failHook := range []bool{false, true} {
		name := "body error"
		if failHook {
			name = "hook error"
		}
		t.Run(name, func(t *testing.T) {
			s := tempStore(t, []Family{projectFamily()}, nil)
			owner := s.Owner("governance")
			failure := errors.New("example failure")
			var order []string
			var written *Tx
			err := s.Update(func(tx *Tx) error {
				written = tx
				stampTestTx(tx)
				b := owner.In(tx)
				mustOK(t, b.PutRecord("projects", []any{"body"}, map[string]any{"id": "body", "enabled": true}))
				tx.OnCommitting(func(*Tx) error {
					order = append(order, "first")
					return b.PutRecord("projects", []any{"hook"}, map[string]any{"id": "hook", "enabled": true})
				})
				tx.OnCommitting(func(*Tx) error {
					order = append(order, "failing")
					return failure
				})
				tx.OnCommitting(func(*Tx) error {
					t.Error("hook after failure ran")
					return nil
				})
				tx.OnCommitted(func() { t.Error("post-commit hook ran on rollback") })
				if failHook {
					return nil
				}
				return failure
			})
			var want []string
			if failHook {
				want = []string{"first", "failing"}
			}
			if err != failure || written.Wrote() || !slices.Equal(order, want) {
				t.Errorf("Update = %v, Wrote=%t, hooks=%v, want failure, no write, hooks=%v", err, written.Wrote(), order, want)
			}
			assertGeneration(t, s, 1)
			mustOK(t, s.View(func(tx *Tx) error {
				for _, id := range []string{"body", "hook"} {
					assertMissing(t, owner.In(tx), "projects", []any{id})
				}
				return nil
			}))
		})
	}
}

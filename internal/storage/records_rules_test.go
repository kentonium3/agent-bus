package storage

import (
	"slices"
	"testing"
)

func TestRulesAfterCommit(t *testing.T) {
	s := tempStore(t, []Family{
		projectFamily(),
		{"governance/policy_current", Index, indexShape(nil), false},
	}, nil)
	owner := s.Owner("governance")
	var rules []string
	var committed bool
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		b := owner.In(tx)
		project := map[string]any{"id": "example", "enabled": true}
		key := []any{"example"}
		mustOK(t, b.PutRecord("projects", key, project))
		tx.Change(Change{By: "rule", Name: "absent_record"})
		mustOK(t, b.Delete("projects", []any{"absent"}))
		tx.Change(Change{By: "rule", Name: "session_lease"})
		mustOK(t, b.PutRecord("projects", key, project))
		mustOK(t, b.PutRecord("projects", key, project))
		tx.Change(Change{By: "rule", Name: "delivery_stalled"})
		mustOK(t, b.PutIndex("policy_current", key, nil))
		tx.OnCommitted(func() {
			committed = true
			rules = tx.Rules()
			if len(rules) > 0 {
				rules[0] = "modified copy"
			}
			rules = tx.Rules()
		})
		return nil
	}))
	want := []string{"session_lease", "delivery_stalled"}
	if !committed || !slices.Equal(rules, want) {
		t.Errorf("committed = %t, Rules = %v, want %v", committed, rules, want)
	}

	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		b := owner.In(tx)
		tx.Change(Change{By: "rule", Name: "session_lease"})
		mustOK(t, b.PutRecord("projects", []any{"example"}, map[string]any{"id": "example", "enabled": false}))
		tx.Change(Change{By: "command", Name: "project.configure"})
		mustOK(t, b.PutRecord("projects", []any{"example"}, map[string]any{"id": "example", "enabled": true}))
		tx.OnCommitted(func() { rules = tx.Rules() })
		return nil
	}))
	if !slices.Equal(rules, []string{"session_lease"}) {
		t.Errorf("Rules after rule and command writes = %v, want [session_lease]", rules)
	}
	mustOK(t, s.View(func(tx *Tx) error {
		if rules := tx.Rules(); len(rules) != 0 {
			t.Errorf("Rules in a View = %v, want empty", rules)
		}
		return nil
	}))
}

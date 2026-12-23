package migrate

import (
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() {
	if err := Register(Step{From: 5, To: 6, Name: "format-6", Apply: applyFormat6}); err != nil {
		panic(err)
	}
}

// applyFormat6 adds the seat entry members to every seat (D110, AD-5):
// autostart false, role_approval and operator_profile null. Nothing is guessed:
// conversation_ref keeps its value, and every other family keeps its bytes.
func applyFormat6(tx *storage.Tx) error {
	const family = "seats"
	corrupt := contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"bucket": "membership", "family": family})
	source, target := familyShape(format5, "membership/"+family), familyShape(format6, "membership/"+family)
	// Policies and grants keep their bytes, so the step never decodes them: check
	// them against format 5 here, or the rollback snapshot could hold a row the
	// format-5 reader refuses.
	for _, widened := range format5 {
		if widened.Name == "governance/policies" || widened.Name == "governance/approvals" {
			if err := tx.ValidateMigrationSource([]storage.Family{widened}); err != nil {
				return err
			}
		}
	}
	bucket, err := tx.MigrationBucket("membership")
	if err != nil {
		return err
	}
	var keys [][]any
	if err := bucket.Scan(family, nil, func(key []any, _ []byte) error {
		keys = append(keys, key)
		return nil
	}); err != nil {
		return corrupt
	}
	for _, key := range keys {
		raw, exists, err := bucket.Get(family, key)
		if err != nil {
			return err
		}
		value, refusal := contract.Decode(raw, source)
		if !exists || refusal != nil {
			return corrupt
		}
		row := value.(*contract.Object)
		row.Fields = append(row.Fields, contract.Field{Name: "autostart", Value: false}, contract.Field{Name: "role_approval"}, contract.Field{Name: "operator_profile"})
		updated, err := contract.Canonical(row)
		if err != nil {
			return corrupt
		}
		if _, refusal := contract.Decode(updated, target); refusal != nil {
			return corrupt
		}
		// As in formats 3 to 5, write the validated bytes directly so revision,
		// generation, timestamps and last_change are preserved.
		if err := bucket.Put(family, key, updated); err != nil {
			return err
		}
	}
	// Only a final step is validated by migrate; format 7 follows this one.
	return tx.ValidateMigrationTarget(format6)
}

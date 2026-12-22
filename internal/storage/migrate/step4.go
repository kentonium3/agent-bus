package migrate

import (
	"bytes"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() {
	if err := Register(Step{From: 3, To: 4, Name: "format-4", Apply: applyFormat4}); err != nil {
		panic(err)
	}
}

// applyFormat4 records the project digest formula change (AD-3). The old
// digest stays: it is a valid SHA-256 that no longer matches the served
// digest, so standing reads stale. The step marks the record stale and drops
// the optional notified_digest so the next republish notifies. Program
// acknowledgements and every other family keep their bytes.
func applyFormat4(tx *storage.Tx) error {
	const family = "acknowledgements"
	corrupt := contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"bucket": "membership", "family": family})
	shape := format3Changes["membership/"+family] // Formats 3 and 4 share it.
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
		value, refusal := contract.Decode(raw, shape)
		if !exists || refusal != nil {
			return corrupt
		}
		row := value.(*contract.Object)
		if scope, _ := row.Get("scope"); scope != "project" {
			continue
		}
		row.Fields = slices.DeleteFunc(row.Fields, func(f contract.Field) bool { return f.Name == "notified_digest" })
		for i := range row.Fields {
			if row.Fields[i].Name == "state" {
				row.Fields[i].Value = "stale"
			}
		}
		updated, err := contract.Canonical(row)
		if err != nil {
			return corrupt
		}
		if _, refusal := contract.Decode(updated, shape); refusal != nil {
			return corrupt
		}
		if bytes.Equal(updated, raw) {
			continue
		}
		// As in format 3, write the validated bytes directly so revision,
		// generation, timestamps and last_change are preserved.
		if err := bucket.Put(family, key, updated); err != nil {
			return err
		}
	}
	// Only a final step is validated by migrate; format 5 follows this one.
	return tx.ValidateMigrationTarget(format4)
}

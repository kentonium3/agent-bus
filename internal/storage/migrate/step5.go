package migrate

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() {
	if err := Register(Step{From: 4, To: 5, Name: "format-5", Apply: applyFormat5}); err != nil {
		panic(err)
	}
}

// applyFormat5 adds the away state's members to every session (D109, K-2):
// away_since, retirement and returned_at null, away_episode 0. Every retired
// session becomes a deliberate retirement, so no format-4 session resumes
// (spec A-5): neither last_change nor any timestamp is read as a cause. The
// retirement is dated at the retire deadline when there is one, else at the
// record's last change time. Every other family keeps its bytes.
func applyFormat5(tx *storage.Tx) error {
	const family = "sessions"
	corrupt := contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"bucket": "membership", "family": family})
	source, target := familyShape(format4, "membership/"+family), familyShape(format5, "membership/"+family)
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
		var retirement any
		if state, _ := row.Get("state"); state == "retired" {
			at, _ := row.Get("updated_at")
			if deadline, _ := row.Get("retire_deadline"); deadline != nil {
				if _, err := contract.ParseTime(deadline.(string)); err == nil {
					at = deadline
				}
			}
			retirement = map[string]any{"cause": "deliberate", "at": at}
		}
		row.Fields = append(row.Fields, contract.Field{Name: "away_since"}, contract.Field{Name: "away_episode", Value: json.Number("0")},
			contract.Field{Name: "retirement", Value: retirement}, contract.Field{Name: "returned_at"})
		updated, err := contract.Canonical(row)
		if err != nil {
			return corrupt
		}
		if _, refusal := contract.Decode(updated, target); refusal != nil {
			return corrupt
		}
		// As in formats 3 and 4, write the validated bytes directly so revision,
		// generation, timestamps and last_change are preserved.
		if err := bucket.Put(family, key, updated); err != nil {
			return err
		}
	}
	// Only a final step is validated by migrate; format 6 follows this one.
	return tx.ValidateMigrationTarget(format5)
}

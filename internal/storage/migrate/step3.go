package migrate

import (
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() {
	if err := Register(Step{From: 2, To: 3, Name: "format-3", Apply: applyFormat3}); err != nil {
		panic(err)
	}
}

func applyFormat3(tx *storage.Tx) error {
	const initialEpoch = 1
	if err := tx.SetIdentityEpoch(initialEpoch); err != nil {
		return err
	}
	bucket, err := tx.MigrationBucket("identity")
	if err != nil {
		return err
	}
	for _, family := range []struct {
		name   string
		source *contract.Shape
	}{
		{"credentials", credential2},
		{"registration_keys", key2},
	} {
		target := format3Changes["identity/"+family.name]
		if err := stampIdentityRows(bucket, family.name, family.source, target, initialEpoch); err != nil {
			return err
		}
	}
	// Only a final step is validated by migrate. A later step must not find a
	// committed format-3 store corrupt, such as a half-scoped approval (D36).
	return tx.ValidateMigrationTarget(format3)
}

func stampIdentityRows(bucket *storage.Bucket, family string, source, target *contract.Shape, epoch uint64) error {
	corrupt := contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"bucket": "identity", "family": family})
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
		row.Fields = append(row.Fields, contract.Field{Name: "epoch", Value: epoch})
		raw, err = contract.Canonical(row)
		if err != nil {
			return corrupt
		}
		if _, refusal := contract.Decode(raw, target); refusal != nil {
			return corrupt
		}
		// The epoch is a format addition. Preserve record revision, generation,
		// timestamps and last_change by writing the validated bytes directly.
		if err := bucket.Put(family, key, raw); err != nil {
			return err
		}
	}
	return nil
}

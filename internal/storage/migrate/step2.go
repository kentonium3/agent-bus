package migrate

import (
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() {
	if err := Register(Step{From: 1, To: 2, Name: "format-2", Apply: applyFormat2}); err != nil {
		panic(err)
	}
}

func applyFormat2(tx *storage.Tx) error {
	for _, family := range Families() {
		owner, name, _ := strings.Cut(family.Name, "/")
		switch family.Name {
		case "identity/lockouts", "governance/programs", "governance/exceptions":
			if err := tx.CreateMigrationFamily(owner, name); err != nil {
				return err
			}
		}
		bucket, err := tx.MigrationBucket(owner)
		if err != nil {
			return err
		}
		// Format 2 widens the shapes without changing the bytes of existing rows.
		if err := bucket.Scan(name, nil, func(_ []any, raw []byte) error {
			if _, refusal := contract.Decode(raw, family.Shape); refusal != nil {
				return refusal
			}
			return nil
		}); err != nil {
			return contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"bucket": owner, "family": name})
		}
	}
	return nil
}

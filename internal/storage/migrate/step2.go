package migrate

import (
	"strings"

	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() {
	if err := Register(Step{From: 1, To: 2, Name: "format-2", Apply: applyFormat2}); err != nil {
		panic(err)
	}
}

func applyFormat2(tx *storage.Tx) error {
	// Existing rows are already valid in format 2 once validated in format 1.
	if err := tx.ValidateMigrationSource(frozenFamilies[1]); err != nil {
		return err
	}
	for _, family := range format2Additions {
		owner, name, _ := strings.Cut(family.Name, "/")
		if err := tx.CreateMigrationFamily(owner, name); err != nil {
			return err
		}
	}
	// A newly registered family may already exist on disk and contain rows.
	return tx.ValidateMigrationTarget(format2Additions)
}

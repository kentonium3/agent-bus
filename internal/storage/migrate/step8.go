package migrate

import "github.com/kentonium3/agent-bus/internal/storage"

func init() {
	if err := Register(Step{From: 7, To: 8, Name: "format-8", Apply: applyFormat8}); err != nil {
		panic(err)
	}
}

// applyFormat8 lets a seat carry pending_adoption (D122). The member is
// optional, so every row keeps its bytes and the step writes nothing. It never
// decodes a seat, so it checks them against format 7 here, or the rollback
// snapshot could hold a row the format-7 reader refuses.
func applyFormat8(tx *storage.Tx) error {
	for _, family := range format7 {
		if family.Name == "membership/seats" {
			return tx.ValidateMigrationSource([]storage.Family{family})
		}
	}
	return nil
}

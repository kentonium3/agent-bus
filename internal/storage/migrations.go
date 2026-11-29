package storage

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/contract"
)

type MigrationRow struct {
	RecordMeta
	FromVersion      int     `json:"from_version"`
	ToVersion        int     `json:"to_version"`
	Snapshot         string  `json:"snapshot"`
	GenerationBefore uint64  `json:"generation_before"`
	GenerationAfter  uint64  `json:"generation_after"`
	StartedAt        string  `json:"started_at"`
	FinishedAt       *string `json:"finished_at"`
	Result           string  `json:"result"`
}

type MigrationView struct {
	Sequence         uint64  `json:"sequence"`
	FromVersion      int     `json:"from_version"`
	ToVersion        int     `json:"to_version"`
	GenerationBefore uint64  `json:"generation_before"`
	GenerationAfter  uint64  `json:"generation_after"`
	StartedAt        string  `json:"started_at"`
	FinishedAt       *string `json:"finished_at"`
	Result           string  `json:"result"`
}

func (tx *Tx) Migrations() ([]MigrationView, error) {
	bucket := &Bucket{&Owned{tx.store, "storage"}, tx}
	shape := tx.store.families["storage/migrations"].Shape
	rows := []MigrationView{}
	err := bucket.Scan("migrations", nil, func(key []any, raw []byte) error {
		var row MigrationRow
		if _, refusal := contract.Decode(raw, shape); refusal != nil || json.Unmarshal(raw, &row) != nil {
			return corrupt("storage", "migrations")
		}
		rows = append(rows, MigrationView{
			Sequence: key[0].(uint64), FromVersion: row.FromVersion, ToVersion: row.ToVersion,
			GenerationBefore: row.GenerationBefore, GenerationAfter: row.GenerationAfter,
			StartedAt: row.StartedAt, FinishedAt: row.FinishedAt, Result: row.Result,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

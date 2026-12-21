package manager

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// activeCommitments lists project's active commitments that match keeps.
func activeCommitments(bucket *storage.Bucket, project string, keep func(commitmentRecord) bool) ([]commitmentRecord, error) {
	var active []commitmentRecord
	err := bucket.Scan(commitmentsFamily, []any{project}, func(_ []any, raw []byte) error {
		var r commitmentRecord
		err := json.Unmarshal(raw, &r)
		if err == nil && r.State == "active" && keep(r) {
			active = append(active, r)
		}
		return err
	})
	return active, err
}

// Owned lists the ids of project's active commitments owned by session's seat
// or role, by created_at then id: a roster fact, never a stall (FR-013).
func (s *Service) Owned(tx *storage.Tx, project string, session core.SessionView) ([]string, error) {
	owned, err := activeCommitments(s.owned.In(tx), project, func(r commitmentRecord) bool {
		return session.Seat != nil && r.Owner.Seat == *session.Seat || r.Owner.Role != "" && r.Owner.Role == session.Role
	})
	slices.SortFunc(owned, func(a, b commitmentRecord) int {
		return cmp.Or(cmp.Compare(a.CreatedAt, b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	var ids []string
	for _, r := range owned {
		ids = append(ids, r.ID)
	}
	return ids, err
}

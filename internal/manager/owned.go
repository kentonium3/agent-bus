package manager

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// scanCommitments decodes the commitments under prefix (a project, or nil for
// every project) and returns those that match keep.
func scanCommitments(bucket *storage.Bucket, prefix []any, keep func(commitmentRecord) bool) ([]commitmentRecord, error) {
	var kept []commitmentRecord
	err := bucket.Scan(commitmentsFamily, prefix, func(_ []any, raw []byte) error {
		var r commitmentRecord
		err := json.Unmarshal(raw, &r)
		if err == nil && keep(r) {
			kept = append(kept, r)
		}
		return err
	})
	return kept, err
}

// activeCommitments lists project's active commitments that match keep.
func activeCommitments(bucket *storage.Bucket, project string, keep func(commitmentRecord) bool) ([]commitmentRecord, error) {
	return scanCommitments(bucket, []any{project}, func(r commitmentRecord) bool { return r.State == "active" && keep(r) })
}

// ownedBy reports whether a session with role and seat owns r.
func ownedBy(r commitmentRecord, role string, seat *string) bool {
	return r.Owner.Role != "" && r.Owner.Role == role || r.Owner.Seat != "" && seat != nil && *seat == r.Owner.Seat
}

// Owned lists the ids of project's active commitments owned by session's seat
// or role, by created_at then id: a roster fact, never a stall (FR-013).
func (s *Service) Owned(tx *storage.Tx, project string, session core.SessionView) ([]string, error) {
	owned, err := activeCommitments(s.owned.In(tx), project, func(r commitmentRecord) bool {
		return ownedBy(r, session.Role, session.Seat)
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

// Waiting lists the ids of project's open waits held for session or declared
// by it, by declared_at then id: a roster fact, never a stall or an exclusion
// (FR-011). A wait counts when its subject is a commitment the session owns or
// a delivery it holds the lease on, or when its seat declared it.
func (s *Service) Waiting(tx *storage.Tx, project string, session core.SessionView) ([]string, error) {
	open, err := s.matchingWaits(tx, project, func(w waitRecord) bool { return w.State == "open" })
	if err != nil || len(open) == 0 {
		return nil, err
	}
	owned, err := s.Owned(tx, project, session)
	var ids []string
	for _, w := range open {
		by, _ := w.DeclaredBy.(map[string]any)
		mine := slices.Contains(owned, w.Subject.Commitment) || session.Seat != nil && by["seat"] == *session.Seat
		if err == nil && !mine && w.Subject.Request != "" {
			delivery, _, leased, holderErr := s.deps.Requests.Holder(tx, w.Subject.Request, session.ID)
			if _, refused := errors.AsType[*contract.Refusal](holderErr); !refused { // A refusal: not this session's request.
				err = holderErr
			}
			mine = leased && delivery == w.Subject.Delivery
		}
		if mine {
			ids = append(ids, w.ID)
		}
	}
	return ids, err
}

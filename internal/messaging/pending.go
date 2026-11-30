package messaging

import (
	"cmp"
	"encoding/json"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const PendingStallAfter = 300 * time.Second

type PendingGroup struct {
	Session, Project, Role string
	Count                  int
	Oldest                 time.Time
}

func (s *Service) PendingBefore(tx *storage.Tx, before time.Time) ([]PendingGroup, error) {
	// A nil entry caches a missing or non-live recipient.
	byRecipient := make(map[string]*PendingGroup)
	err := s.owned.In(tx).Scan("deliveries", nil, func(_ []any, raw []byte) error {
		var d deliveryRecord
		if err := json.Unmarshal(raw, &d); err != nil {
			return err
		}
		if d.Consumption != "pending" {
			return nil
		}
		// Slice 1 writes updated_at on entry to pending. Slice 4 must persist
		// pending-since separately when it starts updating the handover facet.
		updated, err := contract.ParseTime(d.UpdatedAt)
		if err != nil || !updated.Before(before) {
			return err
		}
		group, seen := byRecipient[d.Recipient]
		if !seen {
			session, found, err := s.deps.Members.Session(tx, d.Recipient)
			if err != nil {
				return err
			}
			if found && liveSession(session) {
				group = &PendingGroup{Session: d.Recipient, Project: session.Project, Role: session.Role, Oldest: updated}
			}
			byRecipient[d.Recipient] = group
		}
		if group != nil {
			group.Count++
			if updated.Before(group.Oldest) {
				group.Oldest = updated
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	groups := []PendingGroup{}
	for _, group := range byRecipient {
		if group != nil {
			groups = append(groups, *group)
		}
	}
	slices.SortFunc(groups, func(a, b PendingGroup) int {
		if order := a.Oldest.Compare(b.Oldest); order != 0 {
			return order
		}
		return cmp.Compare(a.Session, b.Session)
	})
	return groups, nil
}

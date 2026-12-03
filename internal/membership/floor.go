package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) RestartFloor(tx *storage.Tx, at time.Time) error {
	records, err := s.sessions(tx, sessionRecord.live)
	if err != nil {
		return err
	}
	s.indexLiveSessions(tx, records)
	defer ruleChange(tx, core.RuleSessionLeaseFloor)()
	for _, r := range records {
		if r.State == "idle" {
			updated, err := contract.ParseTime(r.UpdatedAt)
			if err != nil {
				return err
			}
			s.recordIdle(tx, r.ID, updated, false)
		}
		old, next, err := s.leaseWindow(tx, r, at)
		if err != nil {
			return err
		}
		if next.After(old) {
			if err := s.writeLease(tx, &r, old, next); err != nil {
				return err
			}
		}
	}
	return nil
}

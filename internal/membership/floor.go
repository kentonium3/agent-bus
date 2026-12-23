package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// restartFloor is the least lease a restart grants a live session (AD-4): a
// client that has not yet learned a lowered lease gets time to call again.
const restartFloor = 90 * time.Second

// RestartFloor gives every live session the larger of the effective lease and
// restartFloor from the restart. A later stored deadline is kept.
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
		lease, _, err := s.expiryFor(tx, r.Project)
		if err != nil {
			return err
		}
		old, err := contract.ParseTime(r.LeaseDeadline)
		if err != nil {
			return err
		}
		next := at.Add(max(lease, restartFloor)).Truncate(time.Millisecond)
		if next.After(old) {
			if err := s.writeLease(tx, &r, old, next); err != nil {
				return err
			}
		}
	}
	return nil
}

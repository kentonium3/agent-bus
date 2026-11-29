package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) saveSessionKeepingLastChange(tx *storage.Tx, record *sessionRecord) error {
	return s.owned.In(tx).PutRecordKeepingLastChange("sessions", []any{record.ID}, record)
}

// RenewRead renews a live session's lease for a read. The session record
// keeps its last_change; revision, generation and updated_at advance as for Renew.
func (s *Service) RenewRead(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error) {
	r, err := s.requireLive(tx, sessionID)
	if err != nil {
		return core.SessionView{}, err
	}
	lease, _, err := s.expiryFor(tx, r.Project)
	if err != nil {
		return core.SessionView{}, err
	}
	old, err := contract.ParseTime(r.LeaseDeadline)
	if err != nil {
		return core.SessionView{}, err
	}
	wasIdle := r.State == "idle"
	var idle time.Time
	if wasIdle {
		// Preserve the mint time even if nobody read the session before renewal.
		idle, err = contract.ParseTime(r.UpdatedAt)
		if err != nil {
			return core.SessionView{}, err
		}
	}
	next := now.Add(lease).Truncate(time.Millisecond)
	r.LeaseDeadline = contract.FormatTime(next)
	if err := s.saveSessionKeepingLastChange(tx, &r); err != nil {
		return core.SessionView{}, err
	}
	if err := s.replaceLeaseDeadline(tx, r.ID, &old, next); err != nil {
		return core.SessionView{}, err
	}
	s.recordIdle(tx, sessionID, idle, wasIdle)
	return s.sessionView(tx, &r)
}

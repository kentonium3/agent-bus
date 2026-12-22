package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type renewalMode uint8

const (
	readRenewal renewalMode = iota
	activityRenewal
)

// RenewRead renews a live session's lease for a read. The session record
// keeps its last_change; revision, generation and updated_at advance as for Renew.
func (s *Service) RenewRead(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error) {
	return s.renew(tx, sessionID, nil, now, readRenewal)
}

func (s *Service) renew(tx *storage.Tx, sessionID string, presence *string, at time.Time, mode renewalMode) (core.SessionView, error) {
	r, err := s.requireLive(tx, sessionID)
	if err != nil {
		return core.SessionView{}, err
	}
	old, next, err := s.leaseWindow(tx, r, at)
	if err != nil {
		return core.SessionView{}, err
	}
	wasIdle := r.State == "idle"
	if presence != nil {
		r.State, r.Presence = *presence, *presence
	}
	staysIdle := wasIdle && r.State == "idle"
	var idle time.Time
	if staysIdle {
		// Preserve the mint time even if nobody read the session before renewal.
		idle, err = contract.ParseTime(r.UpdatedAt)
		if err != nil {
			return core.SessionView{}, err
		}
	} else if r.State == "idle" {
		idle = at
	}
	if err := s.writeRenewalLease(tx, &r, old, next, mode); err != nil {
		return core.SessionView{}, err
	}
	s.recordIdle(tx, sessionID, idle, staysIdle)
	return s.sessionView(tx, &r)
}

// writeRenewalLease is the one writer of a renewed lease. It keeps the stored
// deadline when the new one would be earlier, so no renewal shortens a lease
// (AD-4). A confirmed seat stop and a departure are not renewals and do not
// come through here.
func (s *Service) writeRenewalLease(tx *storage.Tx, r *sessionRecord, old, next time.Time, mode renewalMode) error {
	if next.Before(old) {
		next = old
	}
	r.LeaseDeadline = contract.FormatTime(next)
	var err error
	if mode == readRenewal {
		err = s.owned.In(tx).PutRecordKeepingLastChange("sessions", []any{r.ID}, r)
	} else {
		err = s.saveSession(tx, r)
	}
	if err != nil {
		return err
	}
	return s.replaceLeaseDeadline(tx, r.ID, &old, next)
}

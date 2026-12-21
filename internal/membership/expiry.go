package membership

import (
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func deadlineKey(at time.Time, rule, subject string) []any {
	return []any{uint64(contract.UnixMS(at)), rule, subject}
}

func (s *Service) replaceDeadline(tx *storage.Tx, rule, subject string, old, next *time.Time) error {
	bucket := s.owned.In(tx)
	if old != nil {
		if next != nil && old.UnixMilli() == next.UnixMilli() {
			return bucket.PutIndex("deadlines", deadlineKey(*next, rule, subject), nil)
		}
		if err := bucket.Delete("deadlines", deadlineKey(*old, rule, subject)); err != nil {
			return err
		}
	}
	if next != nil {
		return bucket.PutIndex("deadlines", deadlineKey(*next, rule, subject), nil)
	}
	return nil
}

func (s *Service) replaceLeaseDeadline(tx *storage.Tx, sessionID string, previous *time.Time, next time.Time) error {
	return s.replaceDeadline(tx, core.RuleSessionLease, sessionID, previous, &next)
}

func retirementDeadline(r *sessionRecord) (time.Time, error) {
	if r.RetireDeadline == nil {
		return time.Time{}, fmt.Errorf("gone session %q lacks retirement deadline", r.ID)
	}
	return contract.ParseTime(*r.RetireDeadline)
}

func ruleChange(tx *storage.Tx, rule string) func() {
	previous := tx.CurrentChange()
	tx.Change(storage.Change{By: "rule", Name: rule})
	return func() { tx.Change(previous) }
}

func (s *Service) endLease(tx *storage.Tx, r *sessionRecord, at time.Time, stopped bool) ([]contract.Effect, error) {
	if !r.live() {
		return nil, fmt.Errorf("cannot expire lease in state %q", r.State)
	}
	lead := leadCandidate(*r, r.Project)
	lease, err := contract.ParseTime(r.LeaseDeadline)
	if err != nil {
		return nil, err
	}
	_, retirement, err := s.expiryFor(tx, r.Project)
	if err != nil {
		return nil, err
	}
	ended := lease
	if stopped && at.Before(lease) {
		ended = at
		r.LeaseDeadline = contract.FormatTime(at)
	}
	next := ended.Add(retirement).Truncate(time.Millisecond)
	formatted := contract.FormatTime(next)
	r.State, r.RetireDeadline = "gone", &formatted
	if !stopped {
		defer ruleChange(tx, core.RuleSessionLease)()
	}
	if err := s.saveSession(tx, r); err != nil {
		return nil, err
	}
	if err := s.replaceDeadline(tx, core.RuleSessionLease, r.ID, &lease, nil); err != nil {
		return nil, err
	}
	if err := s.replaceDeadline(tx, core.RuleRetirement, r.ID, nil, &next); err != nil {
		return nil, err
	}
	if !stopped {
		if err := s.seatSessionEnded(tx, *r); err != nil {
			return nil, err
		}
	}
	s.recordIdle(tx, r.ID, time.Time{}, false)
	effects, err := s.deps.Holds.StallHeldBy(tx, r.ID, ended)
	if err != nil {
		return nil, err
	}
	if err := s.noteAssignee(tx, r.ID, ended, false); err != nil {
		return nil, err
	}
	return effects, s.leadDeparted(tx, r.Project, lead, ended)
}

func (s *Service) retire(tx *storage.Tx, r *sessionRecord, at time.Time) error {
	if r.State != "gone" {
		return fmt.Errorf("cannot retire by rule in state %q", r.State)
	}
	r.State = "retired"
	defer ruleChange(tx, core.RuleRetirement)()
	if err := s.saveSession(tx, r); err != nil {
		return err
	}
	return s.replaceDeadline(tx, core.RuleRetirement, r.ID, &at, nil)
}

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

// AwayHook is the commitment side of the away state. The lead hook implements
// it (manager). SessionAway runs at a lapse and SessionBack at every exit from
// away. Both get the transition's effective time, never the transaction clock.
type AwayHook interface {
	SessionAway(tx *storage.Tx, view core.SessionView, episode uint64, at time.Time) error
	SessionBack(tx *storage.Tx, view core.SessionView, at time.Time) error
}

// AwayNotes is the lead's note of an away episode (session_away). The lead
// hook implements it (manager). since is the lapse's effective time.
type AwayNotes interface {
	OpenAwayNote(tx *storage.Tx, view core.SessionView, episode uint64, since, heldUntil time.Time) error
}

// AwayHolds is the work side of the away state. The claim holder implements it
// (messaging). HoldAway runs at a lapse and HoldReturn at an in-place return.
type AwayHolds interface {
	HoldAway(tx *storage.Tx, sessionID string, at time.Time) error
	HoldReturn(tx *storage.Tx, sessionID string, at time.Time) error
}

func (s *Service) holdAway(tx *storage.Tx, id string, at time.Time, returned bool) error {
	holds, ok := s.deps.Holds.(AwayHolds)
	if !ok {
		return nil
	}
	if returned {
		return holds.HoldReturn(tx, id, at)
	}
	return holds.HoldAway(tx, id, at)
}

func (s *Service) sessionBack(tx *storage.Tx, r *sessionRecord, at time.Time) error {
	hook, ok := s.deps.LeadHook.(AwayHook)
	if !ok {
		return nil
	}
	view, err := s.sessionView(tx, r)
	if err != nil {
		return err
	}
	return hook.SessionBack(tx, view, at)
}

func heldUntil(r *sessionRecord) (time.Time, error) {
	if r.AwaySince == nil {
		return time.Time{}, fmt.Errorf("away session %q lacks away_since", r.ID)
	}
	since, err := contract.ParseTime(*r.AwaySince)
	return since.Add(AwayHold), err
}

// pendingDeadline is the one deadline a session that has not departed waits
// on: its lease while live, the hold's end while away, retirement while gone.
func pendingDeadline(r *sessionRecord) (rule string, at time.Time, err error) {
	switch r.State {
	case "away":
		at, err = heldUntil(r)
		return core.RuleAwayHold, at, err
	case "gone":
		at, err = retirementDeadline(r)
		return core.RuleRetirement, at, err
	default:
		at, err = contract.ParseTime(r.LeaseDeadline)
		return core.RuleSessionLease, at, err
	}
}

// advance is the one admission rule (D109): it applies every transition due at
// now, each at its own effective time, and reports whether any was due. The
// request path and the sweeper both use it. A deadline equal to now is due.
func (s *Service) advance(tx *storage.Tx, r *sessionRecord, now time.Time) (bool, error) {
	return s.transitions(tx, r, now, true)
}

// effective is advance in check-only mode: it moves r to its effective state
// at now and writes nothing.
func (s *Service) effective(tx *storage.Tx, r *sessionRecord, now time.Time) (bool, error) {
	return s.transitions(tx, r, now, false)
}

func (s *Service) transitions(tx *storage.Tx, r *sessionRecord, now time.Time, write bool) (bool, error) {
	due := false
	for !r.departed() {
		rule, at, err := pendingDeadline(r)
		if err != nil || at.After(now) {
			return due, err
		}
		switch rule {
		case core.RuleSessionLease:
			err = s.lapse(tx, r, at, write)
		case core.RuleAwayHold:
			_, err = s.gone(tx, r, at, false, write)
		default:
			err = s.retire(tx, r, at, write)
		}
		if err != nil {
			return due, err
		}
		due = true
	}
	return due, nil
}

// lapse makes a live session away at its lease deadline. Work is not stalled
// and the seat is not touched: claims stay leased for the hold.
func (s *Service) lapse(tx *storage.Tx, r *sessionRecord, at time.Time, write bool) error {
	lead := leadCandidate(*r, r.Project)
	since := contract.FormatTime(at)
	r.State, r.AwaySince = "away", &since
	r.AwayEpisode++
	if !write {
		return nil
	}
	defer ruleChange(tx, core.RuleSessionLease)()
	held := at.Add(AwayHold)
	if err := s.saveSession(tx, r); err != nil {
		return err
	}
	if err := s.replaceDeadline(tx, core.RuleSessionLease, r.ID, &at, nil); err != nil {
		return err
	}
	if err := s.replaceDeadline(tx, core.RuleAwayHold, r.ID, nil, &held); err != nil {
		return err
	}
	s.recordIdle(tx, r.ID, time.Time{}, false)
	if err := s.holdAway(tx, r.ID, at, false); err != nil {
		return err
	}
	if hook, ok := s.deps.LeadHook.(AwayHook); ok {
		view, err := s.sessionView(tx, r)
		if err != nil {
			return err
		}
		if err := hook.SessionAway(tx, view, r.AwayEpisode, at); err != nil {
			return err
		}
	}
	if notes, ok := s.deps.LeadHook.(AwayNotes); ok {
		view, err := s.sessionView(tx, r)
		if err != nil {
			return err
		}
		if err := notes.OpenAwayNote(tx, view, r.AwayEpisode, at, held); err != nil {
			return err
		}
	}
	return s.leadDeparted(tx, r.Project, lead, at)
}

// gone ends a session's hold of its work. By rule (stopped false) it is the
// end of an away hold, dated held_until. After a confirmed stop (stop, which
// advances first) it takes a live or away session and dates it from the stop
// evidence; a live one's lease ends there.
func (s *Service) gone(tx *storage.Tx, r *sessionRecord, at time.Time, stopped, write bool) ([]contract.Effect, error) {
	away := r.State == "away"
	if !away && !(stopped && r.live()) {
		return nil, fmt.Errorf("cannot end session in state %q", r.State)
	}
	rule, pending, err := pendingDeadline(r)
	if err != nil {
		return nil, err
	}
	_, retirement, err := s.expiryFor(tx, r.Project)
	if err != nil {
		return nil, err
	}
	// Lead absence opened at the lapse, so an away lead is not reported again.
	lead := leadCandidate(*r, r.Project)
	if !away {
		r.LeaseDeadline = contract.FormatTime(at)
	}
	next := at.Add(retirement).Truncate(time.Millisecond)
	formatted := contract.FormatTime(next)
	r.State, r.RetireDeadline, r.AwaySince = "gone", &formatted, nil
	if !write {
		return nil, nil
	}
	if !stopped {
		defer ruleChange(tx, core.RuleAwayHold)()
	}
	if err := s.saveSession(tx, r); err != nil {
		return nil, err
	}
	if err := s.replaceDeadline(tx, rule, r.ID, &pending, nil); err != nil {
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
	effects, err := s.deps.Holds.StallHeldBy(tx, r.ID, at)
	if err != nil {
		return nil, err
	}
	if err := s.noteAssignee(tx, r.ID, at, false); err != nil {
		return nil, err
	}
	if away {
		if err := s.sessionBack(tx, r, at); err != nil {
			return nil, err
		}
	}
	return effects, s.leadDeparted(tx, r.Project, lead, at)
}

// stop ends a session after a confirmed stop at the evidence time. Every
// transition due by then applies first, at its own time: a lapsed lease makes
// the session away, and a hold that has ended makes it gone by rule. The stop
// then ends only a session that is still live or away.
func (s *Service) stop(tx *storage.Tx, r *sessionRecord, at time.Time) error {
	if _, err := s.advance(tx, r, at); err != nil || !r.live() && r.State != "away" {
		return err
	}
	_, err := s.gone(tx, r, at, true, true)
	return err
}

// retire retires a gone session by rule at its retirement deadline.
func (s *Service) retire(tx *storage.Tx, r *sessionRecord, at time.Time, write bool) error {
	if r.State != "gone" {
		return fmt.Errorf("cannot retire by rule in state %q", r.State)
	}
	r.State, r.Retirement = "retired", &core.SessionRetirement{Cause: "rule", At: contract.FormatTime(at)}
	if !write {
		return nil
	}
	defer ruleChange(tx, core.RuleRetirement)()
	if err := s.saveSession(tx, r); err != nil {
		return err
	}
	return s.replaceDeadline(tx, core.RuleRetirement, r.ID, &at, nil)
}

// comeBack returns an away session in place at a first external admission:
// same id, credential and incarnation, a fresh lease, state and presence idle.
func (s *Service) comeBack(tx *storage.Tx, r *sessionRecord, now time.Time) error {
	held, err := heldUntil(r)
	if err != nil {
		return err
	}
	lease, _, err := s.expiryFor(tx, r.Project)
	if err != nil {
		return err
	}
	next, returned := now.Add(lease).Truncate(time.Millisecond), contract.FormatTime(now)
	r.State, r.Presence, r.AwaySince, r.ReturnedAt = "idle", "idle", nil, &returned
	r.LeaseDeadline = contract.FormatTime(next)
	if err := s.saveSession(tx, r); err != nil {
		return err
	}
	if err := s.replaceDeadline(tx, core.RuleAwayHold, r.ID, &held, nil); err != nil {
		return err
	}
	if err := s.replaceLeaseDeadline(tx, r.ID, nil, next); err != nil {
		return err
	}
	s.recordIdle(tx, r.ID, now, false)
	if err := s.holdAway(tx, r.ID, now, true); err != nil {
		return err
	}
	if err := s.sessionBack(tx, r, now); err != nil {
		return err
	}
	lead, err := s.CurrentLead(tx, r.ID, r.Project, now)
	if err != nil || !lead || s.deps.LeadHook == nil {
		return err
	}
	return s.deps.LeadHook.LeadArrived(tx, r.Project, r.ID, now)
}

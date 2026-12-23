package manager

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// The absence ladder (FR-005 to FR-008): manager is the sweeper's third rule
// source. Deadlines are computed from the records at Due time, so a policy
// change applies at the next check. The ladder records and alerts only; it
// never assigns, reassigns or changes work (C-002).

// Threshold defaults live at the use site (P3); zero in the policy means unset.
const (
	defaultWindowSeconds       = 3600
	defaultUnresponsiveWindows = 3
	defaultAbandonedSeconds    = 86400
	defaultAwayLimitSeconds    = 259200
	defaultLeadAbsentSeconds   = 600
)

type thresholds struct{ window, unresponsive, abandoned, awayLimit, leadAbsent time.Duration }

// thresholds returns the effective W, N×W, A, L and T for project. Only N and
// T take a program floor (FR-011).
func (s *Service) thresholds(tx *storage.Tx, project string) (thresholds, error) {
	expiry, _, err := s.deps.Policy.Expiry(tx, project)
	if err != nil {
		return thresholds{}, err
	}
	floor, absentFloor, err := s.deps.Policy.ProgramFloors(tx, project)
	seconds := func(value, fallback int) time.Duration {
		return time.Duration(core.ExpirySeconds(value, fallback, value > 0)) * time.Second
	}
	window := seconds(expiry.CommitmentWindowSeconds, defaultWindowSeconds)
	windows := max(core.ExpirySeconds(expiry.CommitmentUnresponsiveWindows, defaultUnresponsiveWindows, expiry.CommitmentUnresponsiveWindows > 0), floor)
	return thresholds{window: window, unresponsive: time.Duration(windows) * window,
		abandoned:  seconds(expiry.CommitmentAbandonedSeconds, defaultAbandonedSeconds),
		awayLimit:  seconds(expiry.CommitmentAwayLimitSeconds, defaultAwayLimitSeconds),
		leadAbsent: max(seconds(expiry.LeadAbsentSeconds, defaultLeadAbsentSeconds), time.Duration(absentFloor)*time.Second)}, err
}

// ladderSteps maps each rule to the stage it enters.
var ladderSteps = map[string]string{
	core.RuleCommitmentQuiet: "quiet", core.RuleCommitmentUnresponsive: "unresponsive", core.RuleCommitmentAbandoned: "abandoned",
}

// holdOf is the derived hold (R-01): a commitment is held while it is paused
// or any open wait names it. The spell starts at the earliest of pause.since
// and the open waits' spell_start (post-plan fold 1).
func holdOf(r commitmentRecord, open []waitRecord) (held bool, spellStart string) {
	if r.Pause != nil {
		held, spellStart = true, r.Pause.Since
	}
	for _, w := range open {
		if !held || w.SpellStart < spellStart {
			held, spellStart = true, w.SpellStart
		}
	}
	return held, spellStart
}

// nextStage is the deadline table (research F-09): later stages anchor to the
// stage's entered_at, never its due_at (post-plan fold 5); a hold leaves only
// the away-limit abandon due, at the spell start plus the limit (R-03).
func nextStage(r commitmentRecord, th thresholds, open []waitRecord) (rule string, deadline time.Time, ok bool, err error) {
	anchor, wait := r.Ladder.EnteredAt, time.Duration(0)
	held, spellStart := holdOf(r, open)
	switch {
	case r.State != "active" || r.Ladder.Stage == "abandoned":
		return "", time.Time{}, false, nil
	case held:
		rule, anchor, wait = core.RuleCommitmentAbandoned, &spellStart, th.awayLimit
	case r.Ladder.Stage == "none":
		rule, anchor, wait = core.RuleCommitmentQuiet, &r.Ladder.ClockStart, th.window
	case r.Ladder.Stage == "quiet":
		rule, wait = core.RuleCommitmentUnresponsive, th.unresponsive
	default:
		rule, wait = core.RuleCommitmentAbandoned, th.abandoned
	}
	if anchor == nil {
		return "", time.Time{}, false, errors.New("commitment stage has no entry time")
	}
	start, err := contract.ParseTime(*anchor)
	return rule, start.Add(wait), err == nil, err
}

// holds lists the open waits on commitment id, by declared_at then id.
func (s *Service) holds(tx *storage.Tx, project, id string) ([]waitRecord, error) {
	return s.matchingWaits(tx, project, func(w waitRecord) bool { return w.State == "open" && w.Subject.Commitment == id })
}

// Due returns each active commitment's next stage, each pending lead absence
// and each open wait's expiry whose deadline is at or before upTo. It reads
// manager/waits once and writes nothing (NFR-008).
func (s *Service) Due(tx *storage.Tx, upTo time.Time) ([]core.Due, error) {
	var due []core.Due
	var parseErr error
	held := map[string][]waitRecord{}
	err := s.scanWaits(tx, "", func(w waitRecord) {
		if w.State != "open" {
			return
		}
		if w.Subject.Commitment != "" {
			held[w.Subject.Commitment] = append(held[w.Subject.Commitment], w)
		}
		deadline, err := contract.ParseTime(w.Deadline)
		if parseErr = errors.Join(parseErr, err); err == nil && !deadline.After(upTo) {
			due = append(due, core.Due{Deadline: deadline, Rule: core.RuleWaitExpired, Subject: w.ID, Owner: "manager"})
		}
	})
	if err = errors.Join(err, parseErr); err != nil {
		return nil, err
	}
	cached := map[string]thresholds{}
	err = s.owned.In(tx).Scan(commitmentsFamily, nil, func(_ []any, raw []byte) error {
		var r commitmentRecord
		if err := json.Unmarshal(raw, &r); err != nil || r.State != "active" {
			return err
		}
		th, found := cached[r.Project]
		if !found {
			var err error
			if th, err = s.thresholds(tx, r.Project); err != nil {
				return err
			}
			cached[r.Project] = th
		}
		rule, deadline, ok, err := nextStage(r, th, held[r.ID])
		if ok && !deadline.After(upTo) {
			due = append(due, core.Due{Deadline: deadline, Rule: rule, Subject: r.ID, Owner: "manager"})
		}
		return err
	})
	if err == nil {
		due, err = s.dueAbsences(tx, upTo, due)
	}
	return due, err
}

// Apply enters the due stage or expires the due wait. It always writes (an
// Apply that declined would loop the sweep).
func (s *Service) Apply(tx *storage.Tx, due core.Due) error {
	switch due.Rule {
	case core.RuleLeadAbsent:
		return s.applyAbsence(tx, due)
	case core.RuleWaitExpired:
		return s.applyWaitExpired(tx, due)
	}
	r, err := findCommitment(s.owned.In(tx), "", due.Subject)
	if err != nil {
		return err
	}
	th, err := s.thresholds(tx, r.Project)
	if err != nil {
		return err
	}
	open, err := s.holds(tx, r.Project, r.ID)
	if err != nil {
		return err
	}
	if rule, deadline, ok, err := nextStage(r, th, open); err != nil || !ok || rule != due.Rule || !deadline.Equal(due.Deadline) {
		return errors.Join(err, errors.New("commitment stage is not due"))
	}
	cause := ""
	if due.Rule == core.RuleCommitmentAbandoned {
		cause = "no_progress"
		if held, _ := holdOf(r, open); held {
			cause = "away_limit"
		}
	}
	return s.enterStage(tx, r, due.Rule, cause, due.Deadline, tx.Now())
}

// applyWaitExpired expires one open wait at its deadline, for either subject
// kind. Writing state expired is what takes the wait out of the due set
// (invariant 2); a commitment subject then follows the hold-end table.
func (s *Service) applyWaitExpired(tx *storage.Tx, due core.Due) error {
	var w *waitRecord
	err := s.scanWaits(tx, "", func(r waitRecord) {
		if r.ID == due.Subject {
			w = &r
		}
	})
	if err != nil {
		return err
	}
	if w == nil || w.State != "open" || w.Deadline != contract.FormatTime(due.Deadline) {
		return errors.New("wait is not due")
	}
	return asRule(tx, core.RuleWaitExpired, func() error { return s.endWait(tx, w, "expired", waitEnd{By: "rule"}) })
}

// holdEnded applies the end of a commitment-subject wait to the ladder (data
// model, "Hold-end transitions"). Met is progress whatever else holds. Any
// other end changes the ladder only when no hold remains (the last-hold rule;
// a pause counts): a clear restarts the window, an expiry or failure enters
// quiet now, and an open episode keeps its stage with entered_at re-based, so
// held time is not charged to the owner (R-02). It never touches work (C-002).
func (s *Service) holdEnded(tx *storage.Tx, w waitRecord) error {
	bucket := s.owned.In(tx)
	r, err := loadCommitment(bucket, w.Project, w.Subject.Commitment)
	if err != nil || r.State != "active" {
		return err
	}
	at := tx.Now()
	now := contract.FormatTime(at)
	if w.State == "met" { // Unlike tagged progress, it closes the episode under a pause too; the pause and its since stay.
		r.LastProgressAt, r.Ladder = &now, commitmentLadder{Stage: "none", Episode: r.Ladder.Episode, ClockStart: now}
		return bucket.PutRecord(commitmentsFamily, []any{r.Project, r.ID}, r)
	}
	open, err := s.holds(tx, r.Project, r.ID)
	if held, _ := holdOf(r, open); err != nil || held || r.Ladder.Stage == "abandoned" {
		return err
	}
	switch {
	case r.Ladder.Stage != "none":
		r.Ladder.EnteredAt = &now
	case w.State == "cleared":
		r.Ladder.ClockStart = now
	default: // Expired or failed: due at the wait's deadline, or now for a failure.
		dueAt := at
		if w.State == "expired" {
			if dueAt, err = contract.ParseTime(w.Deadline); err != nil {
				return err
			}
		}
		return s.enterStage(tx, r, core.RuleCommitmentQuiet, "", dueAt, at)
	}
	return bucket.PutRecord(commitmentsFamily, []any{r.Project, r.ID}, r)
}

// enterStage enters rule's stage for r at at, for the sweep and for a hold
// end. The stage, episode and alert ids are written in the transaction that
// publishes the alerts, so a restart never re-enters a stage (NFR-002).
// Liveness changes only who is told, and is resolved at the actual entry time:
// a delayed sweep must not tell a session whose lease has since expired.
func (s *Service) enterStage(tx *storage.Tx, r commitmentRecord, rule, cause string, dueAt, at time.Time) error {
	l := &r.Ladder
	if l.Stage == "none" { // entering quiet, or abandoned directly from a hold
		l.Episode++
	}
	due, entered := contract.FormatTime(dueAt), contract.FormatTime(at)
	l.Stage, l.DueAt, l.EnteredAt, l.LeadAlert = ladderSteps[rule], &due, &entered, nil
	lead, live, err := s.deps.Leads.LiveLeadAt(tx, r.Project, at)
	if !live {
		lead = ""
	}
	var told *string
	switch rule {
	case core.RuleCommitmentQuiet:
		var owner string
		if err == nil {
			owner, live, _, err = s.deps.Members.OwnerSession(tx, r.Project, r.Owner.Role, r.Owner.Seat, at)
		}
		l.OwnerUnreachable = !live
		if err == nil && live && owner != lead {
			l.OwnerPrompt, err = s.ladderAlert(tx, r, rule, "owner", owner, at)
		}
		if err == nil {
			told, err = s.ladderAlert(tx, r, rule, "lead", lead, at)
			l.LeadAlert = &leadAlert{Rule: rule, Message: told}
		}
	case core.RuleCommitmentUnresponsive:
		if err == nil {
			told, err = s.ladderAlert(tx, r, rule, "lead", lead, at)
		}
		if err == nil {
			l.Step, err = s.putStep(tx, r.Project, rule, r.ID, l.Episode, told)
		}
	default:
		if err == nil {
			l.LeadAlert = &leadAlert{Rule: rule, Cause: cause}
			l.LeadAlert.Message, err = s.ladderAlert(tx, r, rule, "lead", lead, at)
		}
	}
	if err != nil {
		return err
	}
	return asRule(tx, rule, func() error { return s.owned.In(tx).PutRecord(commitmentsFamily, []any{r.Project, r.ID}, r) })
}

// ladderEvent is rule's alert for r as told to the session to in role ("owner"
// or "lead"): who is told, the exact read command, whether the owner could be
// told (quiet and unresponsive), and why it was abandoned (FR-016).
func (s *Service) ladderEvent(tx *storage.Tx, r commitmentRecord, rule, role, to string) (core.AlertEvent, error) {
	event := core.AlertEvent{Rule: rule, Commitment: r.ID, Episode: r.Ladder.Episode, RecipientRole: role,
		OwnerUnreachable: rule != core.RuleCommitmentAbandoned && r.Ladder.OwnerUnreachable}
	if l := r.Ladder.LeadAlert; l != nil && rule == core.RuleCommitmentAbandoned {
		event.Cause = l.Cause
	}
	if session, found, err := s.deps.Members.Session(tx, to); err != nil || !found {
		return event, err
	} else {
		event.Command = "agent-bus commitment read --conversation " + session.ConversationRef + " --commitment " + r.ID
	}
	return event, nil
}

// ladderAlert publishes rule's alert for r to the session to; an empty to
// publishes nothing and returns a nil id (retained for the next lead).
func (s *Service) ladderAlert(tx *storage.Tx, r commitmentRecord, rule, role, to string, at time.Time) (*string, error) {
	if to == "" {
		return nil, nil
	}
	event, err := s.ladderEvent(tx, r, rule, role, to)
	if err != nil {
		return nil, err
	}
	id, err := s.deps.Publisher.PublishAlert(tx, r.Project, to, event, at)
	return &id, err
}

func asRule(tx *storage.Tx, rule string, write func() error) error {
	previous := tx.CurrentChange()
	defer tx.Change(previous)
	tx.Change(storage.Change{By: "rule", Name: rule})
	return write()
}

// retainedAlerts adds each active commitment's retained lead alert of the
// current stage, and the retained lead_absent steps, to the waiting alerts. A
// record holds one lead alert at a time, so a superseded stage's alert is
// never sent.
func (s *Service) retainedAlerts(tx *storage.Tx, prefix []any, at time.Time, recipient func(project string) (string, bool, error), items []waiting) ([]waiting, error) {
	bucket := s.owned.In(tx)
	err := bucket.Scan(commitmentsFamily, prefix, func(_ []any, raw []byte) error {
		var r commitmentRecord
		err := json.Unmarshal(raw, &r)
		if l := r.Ladder; err == nil && r.State == "active" && (l.LeadAlert != nil && l.LeadAlert.Message == nil || l.Stage == "unresponsive" && l.Step != nil) {
			item := waiting{commitment: true, rule: core.RuleCommitmentUnresponsive, subject: r.ID, send: func() error {
				lead, live, err := recipient(r.Project)
				if err != nil || !live {
					return err
				}
				if l.LeadAlert == nil {
					event, err := s.ladderEvent(tx, r, core.RuleCommitmentUnresponsive, "lead", lead)
					if err != nil {
						return err
					}
					return s.deliverStep(tx, r.Project, *l.Step, lead, event, at)
				}
				if l.LeadAlert.Message, err = s.ladderAlert(tx, r, l.LeadAlert.Rule, "lead", lead, at); err != nil {
					return err
				}
				return asRule(tx, l.LeadAlert.Rule, func() error { return bucket.PutRecord(commitmentsFamily, []any{r.Project, r.ID}, r) })
			}}
			if l.LeadAlert != nil {
				item.rule = l.LeadAlert.Rule
			}
			if l.EnteredAt != nil {
				item.at = *l.EnteredAt
			}
			items = append(items, item)
		}
		return err
	})
	if err == nil {
		items, err = s.absentSteps(tx, prefix, at, recipient, items)
	}
	return items, err
}

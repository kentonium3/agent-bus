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

// nextStage is the deadline table (research F-09): later stages anchor to the
// stage's entered_at, never its due_at (post-plan fold 5); a pause holds every
// stage but the away-limit abandon.
func nextStage(r commitmentRecord, th thresholds) (rule string, deadline time.Time, ok bool, err error) {
	anchor, wait := r.Ladder.EnteredAt, time.Duration(0)
	switch {
	case r.State != "active" || r.Ladder.Stage == "abandoned":
		return "", time.Time{}, false, nil
	case r.Pause != nil:
		rule, anchor, wait = core.RuleCommitmentAbandoned, &r.Pause.Since, th.awayLimit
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

// Due returns each active commitment's next stage, and each pending lead
// absence, whose deadline is at or before upTo.
func (s *Service) Due(tx *storage.Tx, upTo time.Time) ([]core.Due, error) {
	var due []core.Due
	cached := map[string]thresholds{}
	err := s.owned.In(tx).Scan(commitmentsFamily, nil, func(_ []any, raw []byte) error {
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
		rule, deadline, ok, err := nextStage(r, th)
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

// Apply enters the due stage. It always writes (an Apply that declined would
// loop the sweep), and the stage, episode and alert ids are written in the
// transaction that publishes the alerts, so a restart never re-enters a stage
// (NFR-002). Liveness changes only who is told, and is resolved at the actual
// entry time: a delayed sweep must not tell a session whose lease has since
// expired.
func (s *Service) Apply(tx *storage.Tx, due core.Due) error {
	if due.Rule == core.RuleLeadAbsent {
		return s.applyAbsence(tx, due)
	}
	bucket := s.owned.In(tx)
	r, err := findCommitment(bucket, "", due.Subject)
	if err != nil {
		return err
	}
	th, err := s.thresholds(tx, r.Project)
	if err != nil {
		return err
	}
	if rule, deadline, ok, err := nextStage(r, th); err != nil || !ok || rule != due.Rule || !deadline.Equal(due.Deadline) {
		return errors.Join(err, errors.New("commitment stage is not due"))
	}
	at, l := tx.Now(), &r.Ladder
	if l.Stage == "none" { // entering quiet, or abandoned directly from a pause
		l.Episode++
	}
	dueAt, entered := contract.FormatTime(due.Deadline), contract.FormatTime(at)
	l.Stage, l.DueAt, l.EnteredAt, l.LeadAlert = ladderSteps[due.Rule], &dueAt, &entered, nil
	lead, live, err := s.deps.Leads.LiveLeadAt(tx, r.Project, at)
	if !live {
		lead = ""
	}
	alert := func(to string) (*string, error) { return s.ladderAlert(tx, r, due.Rule, to, at) }
	var told *string
	switch due.Rule {
	case core.RuleCommitmentQuiet:
		var owner string
		if err == nil {
			owner, live, _, err = s.deps.Members.OwnerSession(tx, r.Project, r.Owner.Role, r.Owner.Seat, at)
		}
		l.OwnerUnreachable = !live
		if err == nil && live && owner != lead {
			l.OwnerPrompt, err = alert(owner)
		}
		if err == nil {
			told, err = alert(lead)
			l.LeadAlert = &leadAlert{Rule: due.Rule, Message: told}
		}
	case core.RuleCommitmentUnresponsive:
		if err == nil {
			told, err = alert(lead)
		}
		if err == nil {
			l.Step, err = s.putStep(tx, r.Project, due.Rule, r.ID, l.Episode, told)
		}
	default:
		if err == nil {
			told, err = alert(lead)
			l.LeadAlert = &leadAlert{Rule: due.Rule, Message: told}
		}
	}
	if err != nil {
		return err
	}
	return asRule(tx, due.Rule, func() error { return bucket.PutRecord(commitmentsFamily, []any{r.Project, r.ID}, r) })
}

// ladderAlert publishes rule's alert for r to the session to; an empty to
// publishes nothing and returns a nil id (retained for the next lead).
func (s *Service) ladderAlert(tx *storage.Tx, r commitmentRecord, rule, to string, at time.Time) (*string, error) {
	if to == "" {
		return nil, nil
	}
	id, err := s.deps.Publisher.PublishAlert(tx, r.Project, to, core.AlertEvent{Rule: rule, Commitment: r.ID, Episode: r.Ladder.Episode,
		OwnerUnreachable: rule == core.RuleCommitmentQuiet && r.Ladder.OwnerUnreachable}, at)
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
					return s.deliverStep(tx, r.Project, *l.Step, lead, at)
				}
				if l.LeadAlert.Message, err = s.ladderAlert(tx, r, l.LeadAlert.Rule, lead, at); err != nil {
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

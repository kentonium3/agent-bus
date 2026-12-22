package manager

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Lead absence (FR-010, research F-13): one record per project, opened by a
// lead departure or a create with no live lead, raised by the sweep at since +
// T. It records and alerts only (C-002). Every write is attributed to the
// lead_absent rule, so no credential id reaches the record (NFR-003).
const absenceFamily = "lead_absence"

type leadAbsence struct {
	storage.RecordMeta
	Project string  `json:"project"`
	Episode uint64  `json:"episode"` // 0: no record yet
	Since   string  `json:"since"`
	Outcome *string `json:"outcome"`
	Step    *string `json:"step"`
}

func (s *Service) absence(tx *storage.Tx, project string) (a leadAbsence, err error) {
	raw, found, err := s.owned.In(tx).Get(absenceFamily, []any{project})
	if err == nil && found {
		err = json.Unmarshal(raw, &a)
	}
	return a, err
}

func (s *Service) putAbsence(tx *storage.Tx, a leadAbsence, outcome *string) error {
	a.Outcome = outcome
	return asRule(tx, core.RuleLeadAbsent, func() error { return s.owned.In(tx).PutRecord(absenceFamily, []any{a.Project}, a) })
}

// LeadDeparted starts a new episode when no other lead is live at at. The
// departing lead proves any earlier absence ended, so an open one is replaced
// (analysis fold U1). Membership calls it only for a live lead.
func (s *Service) LeadDeparted(tx *storage.Tx, project string, at time.Time) error {
	return s.openAbsence(tx, project, at, true)
}

// openAbsence opens an absence when no lead is live at at. The create hook
// (replace false) keeps a pending or raised one: one per continuous absence
// (post-plan fold 1).
func (s *Service) openAbsence(tx *storage.Tx, project string, at time.Time, replace bool) error {
	_, live, err := s.deps.Leads.LiveLeadAt(tx, project, at)
	var a leadAbsence
	if err == nil && !live {
		a, err = s.absence(tx, project)
	}
	if err != nil || live || !replace && a.Episode > 0 && (a.Outcome == nil || *a.Outcome == "raised") {
		return err
	}
	a.ID, a.Project, a.Since, a.Step, a.Episode = project, project, contract.FormatTime(at), nil, a.Episode+1
	return s.putAbsence(tx, a, nil)
}

// endAbsence closes a pending or raised absence when a lead goes live.
func (s *Service) endAbsence(tx *storage.Tx, project string) error {
	a, err := s.absence(tx, project)
	if err != nil || a.Episode == 0 || a.Outcome != nil && *a.Outcome == "ended" {
		return err
	}
	ended := "ended"
	return s.putAbsence(tx, a, &ended)
}

func (s *Service) dueAbsences(tx *storage.Tx, upTo time.Time, due []core.Due) ([]core.Due, error) {
	err := s.owned.In(tx).Scan(absenceFamily, nil, func(_ []any, raw []byte) error {
		var a leadAbsence
		if err := json.Unmarshal(raw, &a); err != nil || a.Outcome != nil {
			return err
		}
		th, err := s.thresholds(tx, a.Project)
		since, parseErr := contract.ParseTime(a.Since)
		if deadline := since.Add(th.leadAbsent); err == nil && parseErr == nil && !deadline.After(upTo) {
			due = append(due, core.Due{Deadline: deadline, Rule: core.RuleLeadAbsent, Subject: a.Project, Owner: "manager"})
		}
		return errors.Join(err, parseErr)
	})
	return due, err
}

// applyAbsence always writes (F-09): raised, with one operator step retaining
// the lead alert, when no lead is live and the project owes work; else ended.
// The sweep has checked the entry is due in this transaction.
func (s *Service) applyAbsence(tx *storage.Tx, due core.Due) error {
	a, err := s.absence(tx, due.Subject)
	if err != nil || a.Episode == 0 || a.Outcome != nil {
		return errors.Join(err, errors.New("lead absence is not pending"))
	}
	_, live, err := s.deps.Leads.LiveLeadAt(tx, a.Project, due.Deadline)
	owes := false
	if err == nil && !live {
		owes, err = s.owesWork(tx, a.Project)
	}
	outcome := "ended"
	if err == nil && owes {
		outcome = "raised"
		a.Step, err = s.putStep(tx, a.Project, core.RuleLeadAbsent, a.Project, a.Episode, nil)
	}
	if err != nil {
		return err
	}
	return s.putAbsence(tx, a, &outcome)
}

// owesWork reports an active commitment or an open obligation in project.
func (s *Service) owesWork(tx *storage.Tx, project string) (bool, error) {
	active, err := activeCommitments(s.owned.In(tx), project, func(commitmentRecord) bool { return true })
	if err != nil || len(active) > 0 {
		return len(active) > 0, err
	}
	return s.deps.Work.OpenWork(tx, project)
}

// absentSteps adds the retained lead_absent step alerts to the waiting alerts;
// such an alert waits for the next lead by design, so it is always current
// (research F-11).
func (s *Service) absentSteps(tx *storage.Tx, prefix []any, at time.Time, recipient func(project string) (string, bool, error), items []waiting) ([]waiting, error) {
	err := s.owned.In(tx).Scan(stepsFamily, prefix, func(_ []any, raw []byte) error {
		var step OperatorStep
		err := json.Unmarshal(raw, &step)
		if err == nil && step.Cause == core.RuleLeadAbsent && step.LeadMessage == nil {
			items = append(items, waiting{commitment: true, rule: step.Cause, at: step.CreatedAt, subject: step.Subject, send: func() error {
				lead, live, err := recipient(step.Project)
				if err != nil || !live {
					return err
				}
				return s.deliverStep(tx, step.Project, step.ID, lead, core.AlertEvent{Rule: step.Cause, Project: step.Subject, Episode: step.Episode}, at)
			}})
		}
		return err
	})
	return items, err
}

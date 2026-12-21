package manager

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const stepsFamily = "operator_steps"

// OperatorStep is a stored manager/operator_steps record: an immutable log
// entry whose lead_message is filled once.
type OperatorStep struct {
	storage.RecordMeta
	Project     string  `json:"project"`
	Cause       string  `json:"cause"`
	Subject     string  `json:"subject"`
	Episode     uint64  `json:"episode"`
	LeadMessage *string `json:"lead_message"`
}

// OperatorChannel is the named operator seam (research F-14). Manager calls it
// once after writing each step. The default does nothing: the record is the
// delivery and leads are told over the bus; there is no notification channel
// (C-005).
type OperatorChannel interface {
	Step(tx *storage.Tx, step OperatorStep) error
}

// putStep writes at most one step per (cause, subject, episode), calls the
// channel and returns the step id.
func (s *Service) putStep(tx *storage.Tx, project, cause, subject string, episode uint64, leadMessage *string) (*string, error) {
	bucket := s.owned.In(tx)
	err := bucket.Scan(stepsFamily, []any{project}, func(_ []any, raw []byte) error {
		var step OperatorStep
		err := json.Unmarshal(raw, &step)
		if err == nil && step.Cause == cause && step.Subject == subject && step.Episode == episode {
			err = errors.New("operator step already recorded for this episode")
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	id, err := contract.NewID('m')
	if err != nil {
		return nil, err
	}
	step := OperatorStep{Project: project, Cause: cause, Subject: subject, Episode: episode, LeadMessage: leadMessage}
	step.ID = "os-" + id[2:]
	err = asRule(tx, cause, func() error { return bucket.PutRecord(stepsFamily, []any{project, step.ID}, step) })
	if err == nil {
		step, err = loadStep(bucket, project, step.ID)
	}
	if err == nil && s.deps.Operator != nil {
		err = s.deps.Operator.Step(tx, step)
	}
	return &step.ID, err
}

func loadStep(bucket *storage.Bucket, project, id string) (OperatorStep, error) {
	var step OperatorStep
	raw, found, err := bucket.Get(stepsFamily, []any{project, id})
	if err == nil && !found {
		err = errors.New("operator step missing")
	}
	if err == nil {
		err = json.Unmarshal(raw, &step)
	}
	return step, err
}

// deliverStep sends a step's retained lead alert to lead and fills
// lead_message once, so a second arrival never repeats it.
func (s *Service) deliverStep(tx *storage.Tx, project, id, lead string, at time.Time) error {
	bucket := s.owned.In(tx)
	step, err := loadStep(bucket, project, id)
	if err != nil || step.LeadMessage != nil {
		return err
	}
	event := core.AlertEvent{Rule: step.Cause, Commitment: step.Subject, Episode: step.Episode}
	if step.Cause == core.RuleLeadAbsent {
		event.Commitment, event.Project = "", step.Subject
	}
	message, err := s.deps.Publisher.PublishAlert(tx, project, lead, event, at)
	if step.LeadMessage = &message; err != nil {
		return err
	}
	return asRule(tx, step.Cause, func() error { return bucket.PutRecord(stepsFamily, []any{project, step.ID}, step) })
}

package manager

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) PublishPending(tx *storage.Tx, at time.Time) error {
	if tx == nil {
		return nil
	}
	queue, _ := tx.Scratch()[alertQueueKey{}].(*alertQueue)
	if queue == nil {
		return nil
	}
	return s.publishQueued(tx, queue, &at)
}

func (s *Service) publishQueued(tx *storage.Tx, queue *alertQueue, at *time.Time) error {
	remaining := queue.pending[:0]
	for _, item := range queue.pending {
		if at != nil && !item.at.Equal(*at) {
			remaining = append(remaining, item)
			continue
		}
		// LeadArrived may already have published this alert in the same transaction.
		raw, _, err := s.owned.In(tx).Get(alertsFamily, item.record.key())
		if err != nil {
			return err
		}
		var record alertRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		if record.Rule != item.record.Rule || record.Subject != item.record.Subject || record.Episode != item.record.Episode {
			return errors.New("queued alert tuple does not match storage key")
		}
		if record.Message != nil {
			continue
		}
		// A membership expiry and a continuity return can occur in one call.
		// Check the final episode before publishing its queued departure alert.
		if _, tracksWork := s.deps.Publisher.(WorkPublisher); tracksWork {
			state, err := s.deps.Publisher.DeliveryState(tx, record.Subject)
			if err != nil {
				return err
			}
			episode, current, err := s.workStallState(tx, record.Subject, state, record.Rule)
			if err != nil {
				return err
			}
			if episode != record.Episode || !episodeOpen(record.Rule, state.Consumption, current) {
				continue
			}
		}
		lead, ok, err := s.deps.Leads.LiveLeadAt(tx, item.project, item.at)
		if err != nil {
			return err
		}
		if ok {
			if err := s.publish(tx, record, item.project, lead, item.request, item.at); err != nil {
				return err
			}
		}
	}
	clear(queue.pending[len(remaining):])
	queue.pending = remaining
	return nil
}

func (s *Service) publish(tx *storage.Tx, record alertRecord, project, lead string, request *string, at time.Time) error {
	previous := tx.CurrentChange()
	defer tx.Change(previous)
	tx.Change(storage.Change{By: "rule", Name: record.Rule})
	messageID, err := s.deps.Publisher.PublishAlert(tx, project, lead, core.AlertEvent{
		Rule: record.Rule, Delivery: record.Subject, Request: request, Episode: record.Episode,
	}, at)
	if err != nil {
		return err
	}
	record.Message = &messageID
	tx.Change(storage.Change{By: "rule", Name: record.Rule})
	return s.owned.In(tx).PutRecord(alertsFamily, record.key(), record)
}

func (s *Service) LeadArrived(tx *storage.Tx, project, sessionID string, at time.Time) error {
	recipient := func(alertProject string) (string, bool, error) {
		return sessionID, alertProject == project, nil
	}
	return errors.Join(s.publishOpen(tx, at, recipient), s.publishRetained(tx, []any{project}, at, recipient), s.endAbsence(tx, project))
}

func (s *Service) PublishOpenAlerts(tx *storage.Tx, at time.Time) error {
	recipient := func(project string) (string, bool, error) {
		return s.deps.Leads.LiveLeadAt(tx, project, at)
	}
	return errors.Join(s.publishOpen(tx, at, recipient), s.publishRetained(tx, nil, at, recipient))
}

func (s *Service) publishOpen(tx *storage.Tx, at time.Time, recipient func(project string) (string, bool, error)) error {
	var undelivered []alertRecord
	err := s.owned.In(tx).Scan(alertsFamily, nil, func(_ []any, raw []byte) error {
		var record alertRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		if record.Message == nil && record.Rule != "handover_uncertain" {
			undelivered = append(undelivered, record)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, record := range undelivered {
		state, err := s.deps.Publisher.DeliveryState(tx, record.Subject)
		if err != nil {
			return err
		}
		episode, current, err := s.workStallState(tx, record.Subject, state, record.Rule)
		if err != nil {
			return err
		}
		if episode != record.Episode || !episodeOpen(record.Rule, state.Consumption, current) {
			continue
		}
		lead, ok, err := recipient(state.Project)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		var request *string
		if state.Request != "" {
			request = &state.Request
		}
		if err := s.publish(tx, record, state.Project, lead, request, at); err != nil {
			return err
		}
	}
	return nil
}

func episodeOpen(rule, consumption string, current bool) bool {
	switch rule {
	case core.RuleNotBegun:
		return consumption == "pending" && current
	case core.RuleDeliveryStalled:
		return consumption == "stalled"
	case core.RuleInactive:
		return consumption == "leased"
	case core.RuleAssigneeGone:
		return consumption == "pending" && !current
	}
	return false
}

package manager

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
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
		// An away note has no work episode: it is published whatever the
		// session's state is now.
		if _, tracksWork := s.deps.Publisher.(WorkPublisher); tracksWork && record.Rule != ruleSessionAway {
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
	event := core.AlertEvent{Rule: record.Rule, Delivery: record.Subject, Request: request, Episode: record.Episode}
	if record.Rule == ruleSessionAway {
		event = core.AlertEvent{Rule: record.Rule, Episode: record.Episode, Session: record.Subject, Away: record.Away}
	}
	messageID, err := s.deps.Publisher.PublishAlert(tx, project, lead, event, at)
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
	// The lead is also caught up on an open signal episode.
	_, _, _, err := s.applySignal(tx, signalPower, at, signalEvent{rule: signalArrived, project: project, session: sessionID})
	return errors.Join(s.publishWaiting(tx, []any{project}, at, recipient), s.endAbsence(tx, project), err)
}

func (s *Service) PublishOpenAlerts(tx *storage.Tx, at time.Time) error {
	return s.publishWaiting(tx, nil, at, func(project string) (string, bool, error) {
		return s.deps.Leads.LiveLeadAt(tx, project, at)
	})
}

// waiting is one alert held for a lead, with its place in the publish order.
type waiting struct {
	commitment        bool // a commitment or absence alert, after the request rules (research F-11)
	rule, at, subject string
	send              func() error
}

// publishWaiting sends every alert held for a lead in one fixed order, not in
// random record-id order (WP10, lead ruling m-oxnb97be7bnymzmg9wfr97hwbr):
// request rules and away notes, then commitments and absence; within each,
// by rule, the alert's own time (fixed width) and subject id.
func (s *Service) publishWaiting(tx *storage.Tx, prefix []any, at time.Time, recipient func(project string) (string, bool, error)) error {
	items, err := s.openAlerts(tx, at, recipient)
	if err == nil {
		items, err = s.retainedAlerts(tx, prefix, at, recipient, items)
	}
	slices.SortStableFunc(items, func(a, b waiting) int {
		if a.commitment != b.commitment {
			return map[bool]int{true: -1, false: 1}[b.commitment]
		}
		return cmp.Or(strings.Compare(a.rule, b.rule), strings.Compare(a.at, b.at), strings.Compare(a.subject, b.subject))
	})
	for _, item := range items {
		if err == nil {
			err = item.send()
		}
	}
	return err
}

func (s *Service) openAlerts(tx *storage.Tx, at time.Time, recipient func(project string) (string, bool, error)) ([]waiting, error) {
	var items []waiting
	err := s.owned.In(tx).Scan(alertsFamily, nil, func(_ []any, raw []byte) error {
		var record alertRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		if record.Message != nil || record.Rule == "handover_uncertain" {
			return nil
		}
		item := waiting{rule: record.Rule, at: record.RaisedAt, subject: record.Subject, send: func() error { return s.publishOpen(tx, record, at, recipient) }}
		if record.Away != nil {
			item.at = record.Away.Since
		}
		items = append(items, item)
		return nil
	})
	return items, err
}

func (s *Service) publishOpen(tx *storage.Tx, record alertRecord, at time.Time, recipient func(project string) (string, bool, error)) error {
	// An away note carries its own subject and stays open until it is
	// published, even after the session has returned (D109).
	if record.Rule == ruleSessionAway {
		lead, ok, err := recipient(record.Away.Project)
		if err == nil && ok {
			err = s.publish(tx, record, record.Away.Project, lead, nil, at)
		}
		return err
	}
	state, err := s.deps.Publisher.DeliveryState(tx, record.Subject)
	if err != nil {
		return err
	}
	episode, current, err := s.workStallState(tx, record.Subject, state, record.Rule)
	if err != nil {
		return err
	}
	if episode != record.Episode || !episodeOpen(record.Rule, state.Consumption, current) {
		return nil
	}
	lead, ok, err := recipient(state.Project)
	if err != nil || !ok {
		return err
	}
	var request *string
	if state.Request != "" {
		request = &state.Request
	}
	return s.publish(tx, record, state.Project, lead, request, at)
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

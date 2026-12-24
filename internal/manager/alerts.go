package manager

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	alertsFamily    = "alerts"
	ruleSessionAway = "session_away"
)

var (
	alertTime = contract.PatternedString(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	positive  = &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}
	// The session_away subject detail, captured at the lapse (D109).
	awayNoteShape = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
		contract.RequiredMember("project", slug), contract.RequiredMember("role", slug),
		contract.RequiredMember("seat", &contract.Shape{Kind: contract.String, Nullable: true, Pattern: slug.Pattern}),
		contract.RequiredMember("since", alertTime), contract.RequiredMember("held_until", alertTime)}}
	alertShape = sessionAwayChecked(storage.RecordShape(nil,
		contract.RequiredMember("rule", &contract.Shape{Kind: contract.String, Enum: []string{core.RuleDeliveryStalled, "handover_uncertain", core.RuleNotBegun, core.RuleInactive, core.RuleAssigneeGone, ruleSessionAway}}),
		contract.RequiredMember("subject", contract.PatternedString(`^[ds]-[0-9a-z]{26}$`)),
		contract.RequiredMember("episode", positive),
		contract.RequiredMember("raised_at", alertTime),
		contract.RequiredMember("message", &contract.Shape{Kind: contract.String, Nullable: true, Pattern: regexp.MustCompile(`^m-[0-9a-z]{26}$`)}),
		contract.Member{Name: "away", Shape: awayNoteShape},
	))
)

// A session_away record names the session and carries away; every other rule names a delivery.
func sessionAwayChecked(shape *contract.Shape) *contract.Shape {
	shape.Check = func(o *contract.Object) *contract.Refusal {
		rule, _ := o.Get("rule")
		subject, _ := o.Get("subject")
		id, _ := subject.(string)
		if sessionAway := rule == ruleSessionAway; o.Has("away") != sessionAway || strings.HasPrefix(id, "s-") != sessionAway {
			return contract.Refuse(contract.CodeRecordCorrupt)
		}
		return nil
	}
	return shape
}

func managerFamilies() []storage.Family {
	return slices.Concat([]storage.Family{{Name: "manager/" + alertsFamily, Kind: storage.Record, Shape: alertShape}}, commitmentFamilies(), waitFamilies(), signalFamilies())
}

type alertRecord struct {
	ID       string  `json:"id"`
	Rule     string  `json:"rule"`
	Subject  string  `json:"subject"`
	Episode  uint64  `json:"episode"`
	RaisedAt string  `json:"raised_at"`
	Message  *string `json:"message"`
	// Away is the session_away subject detail; no other rule has it.
	Away *core.AwayNote `json:"away,omitempty"`
}

func (alert alertRecord) key() []any { return []any{alert.Rule, alert.Subject, alert.Episode} }

type pendingAlert struct {
	record  alertRecord
	project string
	request *string
	at      time.Time
}

type alertQueue struct {
	pending []pendingAlert
}

type alertQueueKey struct{}

func (s *Service) Stalled(tx *storage.Tx, ref core.DeliveryRef, rule string, at time.Time) error {
	if rule == core.RuleHandoverUncertain {
		lead, ok, err := s.deps.Leads.LiveLeadAt(tx, ref.Project, tx.Now())
		if err != nil || !ok {
			return err
		}
		_, err = s.deps.Publisher.PublishAlert(tx, ref.Project, lead, core.AlertEvent{Rule: rule, Delivery: ref.ID, Request: ref.Request, Episode: ref.HandoverEpoch}, at)
		return err
	}
	return s.stall(tx, ref, rule, rule, at)
}

func (s *Service) stall(tx *storage.Tx, ref core.DeliveryRef, rule, change string, at time.Time) error {
	if rule != core.RuleNotBegun && rule != core.RuleDeliveryStalled && rule != core.RuleInactive && rule != core.RuleAssigneeGone {
		return errors.New("unsupported stall alert rule")
	}
	state, err := s.deps.Publisher.DeliveryState(tx, ref.ID)
	if err != nil {
		return err
	}
	episode, _, err := s.workStallState(tx, ref.ID, state, rule)
	if err != nil {
		return err
	}
	record := alertRecord{
		ID:   fmt.Sprintf("%s/%s/%d", rule, ref.ID, episode),
		Rule: rule, Subject: ref.ID, Episode: episode, RaisedAt: contract.FormatTime(at),
	}
	raw, exists, err := s.owned.In(tx).Get(alertsFamily, record.key())
	if err != nil || exists && rule != core.RuleNotBegun {
		return err
	}
	// An assignee return restarts not_begun without a new episode, so the
	// restarted deadline refreshes a never-published alert; a published one dedupes.
	var stored alertRecord
	if exists {
		if err := json.Unmarshal(raw, &stored); err != nil || stored.Message != nil {
			return err
		}
	}
	if err := s.putAlert(tx, record, change); err != nil {
		return err
	}
	s.queueAlert(tx, pendingAlert{record: record, project: ref.Project, request: ref.Request, at: at})
	return nil
}

// queueAlert defers a new alert's publication to the commit, or to the
// sweep's explicit publication of its instant.
func (s *Service) queueAlert(tx *storage.Tx, item pendingAlert) {
	scratch := tx.Scratch()
	key := alertQueueKey{}
	queue, _ := scratch[key].(*alertQueue)
	if queue == nil {
		queue = &alertQueue{}
		scratch[key] = queue
		tx.OnCommitting(func(tx *storage.Tx) error {
			defer delete(scratch, key)
			return s.publishQueued(tx, queue, nil)
		})
	}
	queue.pending = append(queue.pending, item)
}

// OpenAwayNote records the one session_away note of an away episode (D109)
// and queues it for the live lead. Membership calls it at the lapse with the
// lapse's effective time. A repeat for the same episode changes nothing, and
// nothing but its publication ever closes the record.
func (s *Service) OpenAwayNote(tx *storage.Tx, view core.SessionView, episode uint64, since, heldUntil time.Time) error {
	raised := contract.FormatTime(since)
	record := alertRecord{
		ID:   fmt.Sprintf("%s/%s/%d", ruleSessionAway, view.ID, episode),
		Rule: ruleSessionAway, Subject: view.ID, Episode: episode, RaisedAt: raised,
		Away: &core.AwayNote{Project: view.Project, Role: view.Role, Seat: view.Seat, Since: raised, HeldUntil: contract.FormatTime(heldUntil)},
	}
	if _, exists, err := s.owned.In(tx).Get(alertsFamily, record.key()); err != nil || exists {
		return err
	}
	if err := s.putAlert(tx, record, ruleSessionAway); err != nil {
		return err
	}
	s.queueAlert(tx, pendingAlert{record: record, project: view.Project, at: since})
	return nil
}

func (s *Service) putAlert(tx *storage.Tx, record alertRecord, change string) error {
	previous := tx.CurrentChange()
	defer tx.Change(previous)
	tx.Change(storage.Change{By: "rule", Name: change})
	return s.owned.In(tx).PutRecord(alertsFamily, record.key(), record)
}

func beginExplicitPublication(tx *storage.Tx) func() {
	scratch := tx.Scratch()
	key := alertQueueKey{}
	scratch[key] = &alertQueue{}
	return func() { delete(scratch, key) }
}

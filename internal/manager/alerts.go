package manager

import (
	"errors"
	"fmt"
	"regexp"
	"runtime"
	"sync"
	"time"
	"weak"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const alertsFamily = "alerts"

func required(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape, Required: true}
}

func textPattern(pattern string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(pattern)}
}

var (
	alertTime  = textPattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	positive   = &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}
	alertShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		required("id", &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 300}),
		required("revision", positive),
		required("generation", positive),
		required("created_at", alertTime),
		required("updated_at", alertTime),
		required("last_change", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			required("by", &contract.Shape{Kind: contract.String, Enum: []string{"command", "rule"}}),
			required("name", textPattern(`^[a-z][a-z0-9_.]{0,63}$`)),
			required("actor", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 64}),
		}}),
		required("rule", &contract.Shape{Kind: contract.String, Enum: []string{core.RuleDeliveryStalled, "handover_uncertain", core.RuleNotBegun}}),
		required("subject", textPattern(`^d-[0-9a-z]{26}$`)),
		required("episode", positive),
		required("raised_at", alertTime),
		required("message", &contract.Shape{Kind: contract.String, Nullable: true, Pattern: regexp.MustCompile(`^m-[0-9a-z]{26}$`)}),
	}}
)

func managerFamilies() []storage.Family {
	return []storage.Family{{Name: "manager/" + alertsFamily, Kind: storage.Record, Shape: alertShape}}
}

type alertRecord struct {
	ID       string  `json:"id"`
	Rule     string  `json:"rule"`
	Subject  string  `json:"subject"`
	Episode  uint64  `json:"episode"`
	RaisedAt string  `json:"raised_at"`
	Message  *string `json:"message"`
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

// The frozen transaction API has no place for owner-local state. Weak keys let
// rollback queues be reclaimed even when the store never sees another writer.
var alertQueues sync.Map // weak.Pointer[storage.Tx] -> *alertQueue

func clearQueue(key weak.Pointer[storage.Tx]) { alertQueues.Delete(key) }

func (s *Service) Stalled(tx *storage.Tx, ref core.DeliveryRef, rule string, at time.Time) error {
	return s.stall(tx, ref, rule, rule, at)
}

func (s *Service) stall(tx *storage.Tx, ref core.DeliveryRef, rule, change string, at time.Time) error {
	if rule != core.RuleNotBegun && rule != core.RuleDeliveryStalled {
		return errors.New("unsupported stall alert rule")
	}
	state, err := s.deps.Publisher.DeliveryState(tx, ref.ID)
	if err != nil {
		return err
	}
	record := alertRecord{
		ID:   fmt.Sprintf("%s/%s/%d", rule, ref.ID, state.Episode),
		Rule: rule, Subject: ref.ID, Episode: state.Episode, RaisedAt: contract.FormatTime(at),
	}
	_, exists, err := s.owned.In(tx).Get(alertsFamily, record.key())
	if err != nil || exists {
		return err
	}
	if err := s.putAlert(tx, record, change); err != nil {
		return err
	}
	key := weak.Make(tx)
	value, loaded := alertQueues.LoadOrStore(key, &alertQueue{})
	queue := value.(*alertQueue)
	if !loaded {
		runtime.AddCleanup(tx, clearQueue, key)
		tx.OnCommitting(func(tx *storage.Tx) error {
			defer clearQueue(key)
			return s.publishQueued(tx, queue, nil)
		})
	}
	queue.pending = append(queue.pending, pendingAlert{record: record, project: ref.Project, request: ref.Request, at: at})
	return nil
}

func (s *Service) putAlert(tx *storage.Tx, record alertRecord, change string) error {
	previous := tx.CurrentChange()
	defer tx.Change(previous)
	tx.Change(storage.Change{By: "rule", Name: change})
	return s.owned.In(tx).PutRecord(alertsFamily, record.key(), record)
}

func beginExplicitPublication(tx *storage.Tx) func() {
	key := weak.Make(tx)
	alertQueues.Store(key, &alertQueue{})
	return func() { clearQueue(key) }
}

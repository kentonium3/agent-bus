package status

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"regexp"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	observationReport  = "observation.report"
	observationsFamily = "observations"
	wakeReadiness      = "wake_readiness"
	wakeNotification   = "wake_notification"
	seatReport         = "seat_report"
)

func required(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape, Required: true}
}

func pattern(expr string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(expr)}
}

func enum(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}

var (
	timeShape     = pattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	launchIDShape = pattern(`^l-[0-9a-z]{26}$`)
	observationID = pattern(`^o-[0-9a-z]{26}$`)
	sessionID     = pattern(`^s-[0-9a-z]{26}$`)
	contentSHA256 = pattern(`^[0-9a-f]{64}$`)
	positive      = &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}
	nonnegative   = &contract.Shape{Kind: contract.Integer, HasMin: true}
	requestShape  = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		required("observation_id", observationID),
		required("subject", enum(wakeReadiness, wakeNotification)),
		required("value", enum("ready", "not_ready", "notified")),
		required("observed_at", timeShape),
		required("interval_seconds", &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1, HasMax: true, Max: 3600}),
	}, Check: checkObservationValue}
	readinessShape    = wakeRecordShape(wakeReadiness, enum("ready", "not_ready"), contract.Member{Name: "launch_id", Shape: launchIDShape})
	notificationShape = wakeRecordShape(wakeNotification, enum("notified"))
	seatReportShape   = recordShape(
		required("source", pattern(`^seat:[a-z][a-z0-9-]{0,47}$`)),
		required("subject", enum(seatReport)),
		required("received_at", timeShape),
		required("value", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			required("launch_id", launchIDShape),
			required("hold_epoch", nonnegative),
			required("dispatch", &contract.Shape{Kind: contract.String, Nullable: true, Enum: []string{"outstanding", "completed", "abandoned"}}),
			required("process", &contract.Shape{Kind: contract.String, Nullable: true, Enum: []string{"alive", "absent", "unknown"}}),
			required("applied", &contract.Shape{Kind: contract.Boolean}),
		}}),
		required("content_sha256", contentSHA256),
	)
	observationsShape = &contract.Shape{Kind: contract.ObjectKind, Open: true, Version: true, Check: checkObservationRecord}
	countersShape     = recordShape(required("value", nonnegative))
)

func recordShape(fields ...contract.Member) *contract.Shape {
	common := []contract.Member{
		required("id", &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 300}),
		required("revision", positive),
		required("generation", positive),
		required("created_at", timeShape),
		required("updated_at", timeShape),
		required("last_change", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			required("by", enum("command", "rule")),
			required("name", pattern(`^[a-z][a-z0-9_.]{0,63}$`)),
			required("actor", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 64}),
		}}),
	}
	return &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: append(common, fields...)}
}

func wakeRecordShape(subject string, value *contract.Shape, extra ...contract.Member) *contract.Shape {
	return recordShape(append([]contract.Member{
		required("source", sessionID),
		required("subject", enum(subject)),
		required("observation_id", observationID),
		required("observed_at", timeShape),
		required("received_at", timeShape),
		required("interval_seconds", positive),
		required("value", value),
		required("content_sha256", contentSHA256),
	}, extra...)...)
}

func checkObservationValue(obj *contract.Object) *contract.Refusal {
	subject, _ := obj.Get("subject")
	value, _ := obj.Get("value")
	if (subject == wakeNotification) != (value == "notified") {
		return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{
			"pointer": obj.Pointer("value"), "reason": "format",
		})
	}
	return nil
}

func checkObservationRecord(obj *contract.Object) *contract.Refusal {
	subject, _ := obj.Get("subject")
	var shape *contract.Shape
	switch subject {
	case wakeReadiness:
		shape = readinessShape
	case wakeNotification:
		shape = notificationShape
	case seatReport:
		shape = seatReportShape
	default:
		return contract.Refuse(contract.CodeRecordCorrupt)
	}
	raw, err := contract.Canonical(obj)
	if err != nil {
		return contract.Refuse(contract.CodeRecordCorrupt)
	}
	_, refusal := contract.Decode(raw, shape)
	return refusal
}

func statusFamilies() []storage.Family {
	return []storage.Family{
		{Name: "status/" + observationsFamily, Kind: storage.Record, Shape: observationsShape},
		{Name: "status/counters", Kind: storage.Record, Shape: countersShape},
	}
}

type wakeObservation struct {
	ObservationID   string `json:"observation_id"`
	Subject         string `json:"subject"`
	Value           string `json:"value"`
	ObservedAt      string `json:"observed_at"`
	IntervalSeconds int    `json:"interval_seconds"`
}

type observationRecord struct {
	wakeObservation
	LaunchID      string `json:"launch_id,omitempty"`
	ID            string `json:"id"`
	Source        string `json:"source"`
	ReceivedAt    string `json:"received_at"`
	ContentSHA256 string `json:"content_sha256"`
}

func (s *Service) observationOps() []op.Op {
	return []op.Op{{
		Name: observationReport, Method: http.MethodPost, Bearers: op.Session,
		Owner: "status", Grant: "observe", OK: http.StatusOK, Shape: requestShape, Handle: s.reportObservation,
		WriteQuery: &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			{Name: "launch_id", Shape: launchIDShape},
			{Name: "launch_confirmation", Shape: contentSHA256},
			{Name: "launch_nonce", Shape: pattern(`^[A-Za-z0-9_-]{43}$`)},
		}},
		Policy: func(json.RawMessage, op.Principal) op.Policy {
			return op.Policy{Header: op.HeaderForbidden, Key: op.KeyFromObservationID, Renew: op.RenewNever}
		},
	}}
}

func (s *Service) reportObservation(c *op.Call) (contract.Result, error) {
	var report wakeObservation
	if err := json.Unmarshal(c.Body, &report); err != nil {
		return contract.Result{}, err
	}
	source := c.Principal.SessionID
	previous, err := s.readObservation(c.Tx, source, report.Subject)
	if err != nil {
		return contract.Result{}, err
	}
	launchID := c.Query["launch_id"]
	positive := report.Subject == wakeReadiness && report.Value == "ready"
	allowed := true
	if report.Subject == wakeReadiness && (positive || launchID != "" || len(c.Query) != 0) && s.deps.ReadinessAllowed != nil {
		allowed, err = s.deps.ReadinessAllowed(c, positive)
		if err != nil {
			return contract.Result{}, err
		}
	}
	// The fixed-width UTC millisecond format sorts chronologically.
	applied := allowed && (previous == nil || report.ObservedAt > previous.ObservedAt)
	if applied {
		body, err := contract.Canonical(c.Body)
		if err != nil {
			return contract.Result{}, err
		}
		digest := sha256.Sum256(body)
		record := observationRecord{
			wakeObservation: report, ID: source + "/" + report.Subject, Source: source,
			ReceivedAt: contract.FormatTime(c.Now), ContentSHA256: hex.EncodeToString(digest[:]),
		}
		if positive && s.deps.ReadinessAllowed != nil {
			record.LaunchID = launchID
		}
		c.Tx.Change(storage.Change{By: "command", Name: observationReport, Actor: &source})
		if err := s.owned.In(c.Tx).PutRecord(observationsFamily, []any{source, report.Subject}, record); err != nil {
			return contract.Result{}, err
		}
	}
	if applied && positive && launchID != "" && s.deps.LaunchReadiness != nil {
		if err := s.deps.LaunchReadiness(c.Tx, source, launchID, c.Now); err != nil {
			return contract.Result{}, err
		}
	}
	readiness, err := s.Readiness(c.Tx, source, c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	var view *core.ReadinessView
	if readiness.Value != nil {
		view = &readiness
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{
		"observation": map[string]any{"id": report.ObservationID, "applied": applied},
		"readiness":   view,
	}}, nil
}

func (s *Service) RecordSeatEvidence(tx *storage.Tx, seat string, report core.SeatReport) error {
	source := "seat:" + seat
	canonical, err := contract.Canonical(report)
	if err != nil {
		return err
	}
	sha := sha256.Sum256(canonical)
	return s.owned.In(tx).PutRecord(observationsFamily, []any{source, seatReport}, map[string]any{
		"id": source + "/" + seatReport, "source": source, "subject": seatReport,
		"received_at": contract.FormatTime(tx.Now()), "value": report, "content_sha256": hex.EncodeToString(sha[:]),
	})
}

func (s *Service) ClearReadiness(tx *storage.Tx, session string) error {
	return s.owned.In(tx).Delete(observationsFamily, []any{session, wakeReadiness})
}

func (s *Service) SetLaunchReadiness(check func(*op.Call, bool) (bool, error), apply func(*storage.Tx, string, string, time.Time) error) {
	s.deps.ReadinessAllowed, s.deps.LaunchReadiness = check, apply
}

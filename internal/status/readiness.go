package status

import (
	"encoding/json"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) readObservation(tx *storage.Tx, source, subject string) (*observationRecord, error) {
	raw, found, err := s.owned.In(tx).Get(observationsFamily, []any{source, subject})
	if err != nil || !found {
		return nil, err
	}
	var record observationRecord
	if err := json.Unmarshal(raw, &record); err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *Service) Readiness(tx *storage.Tx, sessionID string, now time.Time) (core.ReadinessView, error) {
	return s.ReadinessForLaunch(tx, sessionID, "", now)
}

func (s *Service) ReadinessForLaunch(tx *storage.Tx, sessionID, launchID string, now time.Time) (core.ReadinessView, error) {
	record, err := s.readObservation(tx, sessionID, wakeReadiness)
	if err != nil || record == nil || launchID != "" && record.Value == "ready" && record.LaunchID != launchID {
		return core.ReadinessView{}, err
	}
	receivedAt, err := contract.ParseTime(record.ReceivedAt)
	if err != nil {
		return core.ReadinessView{}, err
	}
	// Stored intervals are positive integers. Compare whole seconds before
	// multiplying so a large interval cannot overflow a time.Duration.
	elapsedSeconds := now.Unix() - receivedAt.Unix()
	if now.Nanosecond() < receivedAt.Nanosecond() {
		elapsedSeconds--
	}
	fresh := elapsedSeconds/3 < int64(record.IntervalSeconds)
	return core.ReadinessView{
		Value: &record.Value, ObservedAt: &record.ObservedAt, ReceivedAt: &record.ReceivedAt, Fresh: fresh,
	}, nil
}

func (s *Service) LastNotified(tx *storage.Tx, sessionID string) (*time.Time, error) {
	record, err := s.readObservation(tx, sessionID, wakeNotification)
	if err != nil || record == nil {
		return nil, err
	}
	receivedAt, err := contract.ParseTime(record.ReceivedAt)
	if err != nil {
		return nil, err
	}
	return &receivedAt, nil
}

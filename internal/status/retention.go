package status

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	supersededObservation = "superseded_observation"
	replayReceipt         = "replay_receipt"
	settledReservation    = "settled_reservation"
	sessionRefresh        = "session.refresh"
	seatRenew             = "seat.renew"
)

func (s *Service) RetainRule(tx *storage.Tx, name string, now time.Time) (int, error) {
	for _, rule := range RetentionRules {
		if rule.Name == name {
			return s.retain(tx, rule, now)
		}
	}
	return 0, errors.New("unknown retention rule")
}

func (s *Service) retain(tx *storage.Tx, rule RetentionRule, now time.Time) (int, error) {
	ids, err := s.deps.Ended(tx)
	if err != nil {
		return 0, err
	}
	ended := make(map[string]bool, len(ids))
	for _, id := range ids {
		ended[id] = true
	}
	previous := tx.CurrentChange()
	tx.Change(storage.Change{By: "rule", Name: rule.Name})
	defer tx.Change(previous)

	var count int
	if len(ended) != 0 {
		cutoff := now.Add(-rule.Age)
		if rule.Name == supersededObservation {
			count, err = s.retainObservations(tx, ended, cutoff)
		} else {
			count, err = s.retainReceipts(tx, rule.Name, ended, cutoff)
		}
	}
	if err != nil {
		return 0, err
	}
	recordRun := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		view := s.retention[rule.Name]
		view.RetentionRule = rule
		view.LastRun = &now
		view.Deleted += uint64(count)
		s.retention[rule.Name] = view
	}
	if count != 0 {
		if err := addStoredCounter(s.owned.In(tx), "retention."+rule.Name, uint64(count)); err != nil {
			return 0, err
		}
	}
	// Storage also invokes the callback for successful updates with no writes.
	tx.OnCommitted(recordRun)
	return count, nil
}

func (s *Service) retainObservations(tx *storage.Tx, ended map[string]bool, cutoff time.Time) (int, error) {
	bucket := s.owned.In(tx)
	type observationKey struct{ source, subject string }
	var candidates []observationKey
	err := bucket.Scan(observationsFamily, nil, func(key []any, _ []byte) error {
		source := key[0].(string)
		if ended[source] && !strings.HasPrefix(source, "seat:") {
			candidates = append(candidates, observationKey{source, key[1].(string)})
		}
		return nil
	})
	if err != nil || len(candidates) == 0 {
		return 0, err
	}
	receipts, err := tx.Receipts(observationReport)
	if err != nil {
		return 0, err
	}
	committed := make(map[string]bool, len(receipts))
	for _, receipt := range receipts {
		committed[receipt.Hash] = receipt.State == "committed"
	}

	count := 0
	for _, key := range candidates {
		record, err := s.readObservation(tx, key.source, key.subject)
		if err != nil {
			return 0, err
		}
		if record == nil || record.Source != key.source || record.Subject != key.subject {
			continue
		}
		received, err := contract.ParseTime(record.ReceivedAt)
		if err != nil {
			return 0, err
		}
		if !received.Before(cutoff) {
			continue
		}
		hash, err := storage.ReceiptHash([]any{"session", record.Source}, record.ObservationID)
		if err != nil {
			return 0, err
		}
		if !committed[hash] {
			continue
		}
		if err := bucket.Delete(observationsFamily, []any{key.source, key.subject}); err != nil {
			return 0, err
		}
		if err := tx.DropReceipt(hash); err != nil {
			return 0, err
		}
		delete(committed, hash)
		count++
	}
	return count, nil
}

func (s *Service) retainReceipts(tx *storage.Tx, rule string, ended map[string]bool, cutoff time.Time) (int, error) {
	operation := observationReport
	if rule == settledReservation {
		operation = sessionRefresh
	}
	receipts, err := tx.Receipts(operation)
	if err != nil {
		return 0, err
	}
	if rule == settledReservation {
		renewals, err := tx.Receipts(seatRenew)
		if err != nil {
			return 0, err
		}
		receipts = append(receipts, renewals...)
	}
	count, skipped := 0, 0
	for _, receipt := range receipts {
		if receipt.State != "committed" || !receipt.CommittedAt.Before(cutoff) {
			continue
		}
		var data struct {
			Observation struct{ ID string }
			Session     struct{ ID string }
		}
		if err := json.Unmarshal(receipt.Data, &data); err != nil {
			skipped++
			continue
		}
		eligible := data.Session.ID != "" && ended[data.Session.ID]
		if rule == replayReceipt {
			eligible, err = s.isReplayReceipt(tx, ended, receipt.Hash, data.Observation.ID)
			if err != nil {
				return 0, err
			}
		}
		if eligible {
			if err := tx.DropReceipt(receipt.Hash); err != nil {
				return 0, err
			}
			count++
		}
	}
	if skipped != 0 {
		fields := platform.Fields{Rule: rule, Code: string(contract.CodeRecordCorrupt), Count: int64(skipped)}
		tx.OnCommitted(func() { s.deps.Logger.Log("warn", ComponentMaintenance, "retention_run", fields) })
	}
	return count, nil
}

func (s *Service) isReplayReceipt(tx *storage.Tx, ended map[string]bool, hash, id string) (bool, error) {
	if id == "" {
		return false, nil
	}
	for session := range ended {
		expected, err := storage.ReceiptHash([]any{"session", session}, id)
		if err != nil {
			return false, err
		}
		if expected != hash {
			continue
		}
		for _, subject := range []string{wakeReadiness, wakeNotification} {
			record, err := s.readObservation(tx, session, subject)
			if err != nil {
				return false, err
			}
			if record != nil && record.ObservationID == id {
				return false, nil
			}
		}
		return true, nil
	}
	return false, nil
}

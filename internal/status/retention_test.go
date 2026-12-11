package status

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
)

func observationFixtureID(n int) string { return fmt.Sprintf("o-%026d", n) }

func seedWake(s *Service, tx *storage.Tx, source, subject, id string, at time.Time) error {
	tx.SetNow(at)
	tx.Change(storage.Change{By: "command", Name: observationReport})
	value := "ready"
	if subject == wakeNotification {
		value = "notified"
	}
	return s.owned.In(tx).PutRecord(observationsFamily, []any{source, subject}, observationRecord{
		wakeObservation: wakeObservation{
			ObservationID: id, Subject: subject, Value: value, ObservedAt: contract.FormatTime(at), IntervalSeconds: 30,
		},
		ID: source + "/" + subject, Source: source, ReceivedAt: contract.FormatTime(at), ContentSHA256: strings.Repeat("0", 64),
	})
}

func seedReceipt(tx *storage.Tx, operation, session, key string, at time.Time) error {
	tx.SetNow(at)
	tx.Change(storage.Change{By: "command", Name: operation})
	owner, data := "status", fmt.Sprintf(`{"observation":{"id":%q,"applied":true},"readiness":null}`, key)
	switch operation {
	case sessionRefresh, "seat.renew":
		owner, data = "membership", fmt.Sprintf(`{"session":{"id":%q}}`, session)
	case "message.send":
		owner, data = "messaging", "{}"
	}
	return tx.Reserve([]any{"session", session}, key, storage.Reservation{
		Operation: operation, Owner: owner, IntentSHA256: strings.Repeat("0", 64),
		Result: storage.ReservedResult{Status: "ok", Code: "ok", HTTPStatus: 200, Data: json.RawMessage(data)},
	})
}

func checkReceipt(t *testing.T, tx *storage.Tx, session, key string, present bool) *storage.Reservation {
	t.Helper()
	receipt, found, err := tx.Reservation([]any{"session", session}, key)
	requireNoStatusError(t, err)
	if found != present {
		t.Errorf("reservation present = %t, want %t", found, present)
	}
	return receipt
}

func TestRetentionStrictAgeAndAtomicAccounting(t *testing.T) {
	for _, rule := range RetentionRules {
		t.Run(rule.Name, func(t *testing.T) {
			f := newStatusFixture(t)
			var logs bytes.Buffer
			clock := &statusClock{testTime}
			s := New(f.store.Owner("status"), clock, Deps{
				Ended: func(*storage.Tx) ([]string, error) { return []string{testSession}, nil },
				Logger: platform.NewLogger(&logs, clock, platform.Registry{
					Events: []string{"retention_run", "rule_applied"}, Components: []string{ComponentMaintenance}, Rules: []string{rule.Name},
				}),
			})
			seedTime := clock.Now()
			id := observationFixtureID(1)
			operation := observationReport
			if rule.Name == settledReservation {
				operation = sessionRefresh
			}
			requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error {
				if rule.Name == supersededObservation {
					requireNoStatusError(t, seedWake(s, tx, testSession, wakeReadiness, id, seedTime))
					requireNoStatusError(t, seedReceipt(tx, operation, testSession, observationFixtureID(2), seedTime))
				}
				return seedReceipt(tx, operation, testSession, id, seedTime)
			}))
			generation := storeGeneration(t, f.store)
			err := f.store.Update(func(tx *storage.Tx) error {
				requireNoStatusError(t, s.runRetentionRule(tx, rule.Name, clock.Now()))
				return abortStatusUpdate
			})
			if !errors.Is(err, abortStatusUpdate) || s.retention[rule.Name].LastRun != nil {
				t.Fatal("rolled back empty pass changed its LastRun")
			}
			for _, age := range []time.Duration{rule.Age - time.Millisecond, rule.Age} {
				clock.at = seedTime.Add(age)
				requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error {
					return s.runRetentionRule(tx, rule.Name, clock.Now())
				}))
				view := s.retention[rule.Name]
				if view.LastRun == nil || !view.LastRun.Equal(clock.Now()) || view.Deleted != 0 {
					t.Fatal("no-op pass did not update only LastRun")
				}
				if storeGeneration(t, f.store) != generation || logs.Len() != 0 {
					t.Fatal("a boundary pass wrote or logged a deletion")
				}
				requireNoStatusError(t, f.store.View(func(tx *storage.Tx) error {
					checkReceipt(t, tx, testSession, id, true)
					return nil
				}))
			}

			clock.at = seedTime.Add(rule.Age + time.Millisecond)
			checkEffects := func(tx *storage.Tx, present bool) {
				checkReceipt(t, tx, testSession, id, present)
				if rule.Name == supersededObservation {
					record, err := s.readObservation(tx, testSession, wakeReadiness)
					requireNoStatusError(t, err)
					if (record != nil) != present {
						t.Error("observation and receipt were not paired")
					}
					checkReceipt(t, tx, testSession, observationFixtureID(2), true)
				}
			}
			err = f.store.Update(func(tx *storage.Tx) error {
				requireNoStatusError(t, s.runRetentionRule(tx, rule.Name, clock.Now()))
				checkEffects(tx, false)
				if got := counterValue(t, s, tx, "retention."+rule.Name); got != 1 || logs.Len() != 0 {
					t.Error("deletion counter must be staged and logging must wait")
				}
				return abortStatusUpdate
			})
			if !errors.Is(err, abortStatusUpdate) {
				t.Fatalf("rollback error = %v", err)
			}
			if view := s.retention[rule.Name]; !view.LastRun.Equal(seedTime.Add(rule.Age)) || view.Deleted != 0 || logs.Len() != 0 {
				t.Fatal("rolled back deletion changed process state or logged")
			}
			requireNoStatusError(t, f.store.View(func(tx *storage.Tx) error {
				checkEffects(tx, true)
				return nil
			}))
			checkCounter(t, f.store, s, "retention."+rule.Name, 0)

			s.Count("requests.refused", 3)
			requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error {
				requireNoStatusError(t, s.runRetentionRule(tx, rule.Name, clock.Now()))
				if tx.CurrentChange() != (storage.Change{}) {
					t.Error("retention failed to restore the caller's change")
				}
				tx.OnCommitting(func(tx *storage.Tx) error {
					rules := tx.Rules()
					if len(rules) != 1 || rules[0] != rule.Name {
						t.Errorf("piggybacked counters changed the transaction rules: %v", rules)
					}
					return nil
				})
				return nil
			}))
			var line struct {
				Event, Rule string
				Count       int
				Generation  uint64
			}
			lines := bytes.Split(bytes.TrimSpace(logs.Bytes()), []byte("\n"))
			if len(lines) != 2 {
				t.Fatalf("got %d log lines, want retention_run and rule_applied", len(lines))
			}
			requireNoStatusError(t, json.Unmarshal(lines[0], &line))
			if line.Event != "retention_run" || line.Rule != rule.Name || line.Count != 1 || line.Generation != generation+1 {
				t.Fatalf("unexpected retention log = %+v", line)
			}
			requireNoStatusError(t, json.Unmarshal(lines[1], &line))
			if line.Event != "rule_applied" || line.Rule != rule.Name {
				t.Fatalf("unexpected rule log = %+v", line)
			}
			if s.retention[rule.Name].Deleted != 1 || storeGeneration(t, f.store) != generation+1 {
				t.Fatal("commit did not account for one deletion in one generation")
			}

			f.reopen()
			s = New(f.store.Owner("status"), clock, Deps{})
			requireNoStatusError(t, f.store.View(func(tx *storage.Tx) error {
				checkEffects(tx, false)
				return nil
			}))
			checkCounter(t, f.store, s, "retention."+rule.Name, 1)
			checkCounter(t, f.store, s, "requests.refused", 3)
		})
	}
}

func TestRetentionSettlesHostedRenewalReceipts(t *testing.T) {
	// Risk: recurring renewals could accumulate after a session ends or lose replay receipts while it lives.
	f := newStatusFixture(t)
	live := fmt.Sprintf("s-%026d", 2)
	clock := &statusClock{testTime.Add(8 * 24 * time.Hour)}
	s := New(f.store.Owner("status"), clock, Deps{
		Ended: func(*storage.Tx) ([]string, error) { return []string{testSession}, nil },
	})
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error {
		requireNoStatusError(t, seedReceipt(tx, "seat.renew", testSession, "ended-renewal", testTime))
		return seedReceipt(tx, "seat.renew", live, "live-renewal", testTime)
	}))
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(clock.Now())
		count, err := s.RetainRule(tx, settledReservation, clock.Now())
		requireNoStatusError(t, err)
		if count != 1 {
			t.Errorf("reclaimed %d renewal receipts, want 1", count)
		}
		return nil
	}))
	requireNoStatusError(t, f.store.View(func(tx *storage.Tx) error {
		checkReceipt(t, tx, testSession, "ended-renewal", false)
		checkReceipt(t, tx, live, "live-renewal", true)
		return nil
	}))
}

func TestRetentionPreservesProtectedObservationsAndReceipts(t *testing.T) {
	f := newStatusFixture(t)
	const seat = "seat:fixture"
	idle, gone := fmt.Sprintf("s-%026d", 2), fmt.Sprintf("s-%026d", 3)
	deps := Deps{Ended: func(*storage.Tx) ([]string, error) { return []string{testSession, seat}, nil }}
	clock := &statusClock{testTime.Add(8 * 24 * time.Hour)}
	s := New(f.store.Owner("status"), clock, deps)
	receipts := []struct{ operation, session, id string }{
		{observationReport, testSession, observationFixtureID(1)}, // Stored and too young for superseded_observation.
		{observationReport, idle, observationFixtureID(2)},
		{observationReport, gone, observationFixtureID(3)},
		{observationReport, testSession, observationFixtureID(4)}, // In progress.
		{"message.send", testSession, "example-send"},
		{sessionRefresh, gone, "example-refresh"},
	}
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error {
		requireNoStatusError(t, seedWake(s, tx, testSession, wakeNotification, receipts[0].id, clock.Now().Add(-48*time.Hour)))
		for _, rec := range receipts {
			requireNoStatusError(t, seedReceipt(tx, rec.operation, rec.session, rec.id, testTime))
		}
		return s.owned.In(tx).PutRecord(observationsFamily, []any{seat, seatReport}, map[string]any{
			"id": seat, "source": seat, "subject": seatReport, "received_at": contract.FormatTime(testTime),
			"value": map[string]any{
				"launch_id": fmt.Sprintf("l-%026d", 1), "hold_epoch": 0,
				"dispatch": nil, "process": nil, "applied": true,
			},
			"content_sha256": strings.Repeat("0", 64),
		})
	}))
	seedInProgress(t, f, testSession, receipts[3].id)
	s = New(f.store.Owner("status"), clock, deps)
	generation := storeGeneration(t, f.store)
	requireNoStatusError(t, s.runRetention(f.store))
	if storeGeneration(t, f.store) != generation {
		t.Fatal("protected-only pass wrote to the store")
	}
	f.reopen()
	s = New(f.store.Owner("status"), clock, deps)
	requireNoStatusError(t, f.store.View(func(tx *storage.Tx) error {
		for _, rec := range receipts {
			got := checkReceipt(t, tx, rec.session, rec.id, true)
			if rec.session == idle && got != nil && got.IntentSHA256 != strings.Repeat("0", 64) {
				t.Error("idle session lost its stored retry intent")
			}
		}
		_, found, err := s.owned.In(tx).Get(observationsFamily, []any{seat, seatReport})
		if !found {
			t.Error("seat observation was deleted")
		}
		return err
	}))
}

func TestSupersededObservationRequiresCommittedPair(t *testing.T) {
	for _, state := range []string{"missing", "in_progress", "other_operation"} {
		t.Run(state, func(t *testing.T) {
			f := newStatusFixture(t)
			clock := &statusClock{testTime.Add(8 * 24 * time.Hour)}
			deps := Deps{Ended: func(*storage.Tx) ([]string, error) { return []string{testSession}, nil }}
			s := New(f.store.Owner("status"), clock, deps)
			id := observationFixtureID(1)
			requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error {
				if err := seedWake(s, tx, testSession, wakeReadiness, id, testTime); err != nil {
					return err
				}
				switch state {
				case "in_progress":
					return seedReceipt(tx, observationReport, testSession, id, testTime)
				case "other_operation":
					return seedReceipt(tx, sessionRefresh, testSession, id, testTime)
				}
				return nil
			}))
			if state == "in_progress" {
				seedInProgress(t, f, testSession, id)
				s = New(f.store.Owner("status"), clock, deps)
			}
			generation := storeGeneration(t, f.store)
			requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error {
				tx.SetNow(clock.Now())
				count, err := s.RetainRule(tx, supersededObservation, clock.Now())
				if count != 0 {
					t.Errorf("reported %d deletions without a committed pair", count)
				}
				return err
			}))
			requireNoStatusError(t, f.store.View(func(tx *storage.Tx) error {
				checkReceipt(t, tx, testSession, id, state != "missing")
				record, err := s.readObservation(tx, testSession, wakeReadiness)
				if record == nil {
					t.Error("observation disappeared without a committed pair")
				}
				return err
			}))
			checkCounter(t, f.store, s, "retention."+supersededObservation, 0)
			if s.retention[supersededObservation].Deleted != 0 || storeGeneration(t, f.store) != generation {
				t.Error("ineligible pair changed retention accounting")
			}
		})
	}
}

func seedInProgress(t *testing.T, f *statusFixture, session, id string) {
	t.Helper()
	requireNoStatusError(t, f.store.Close())
	bolt, err := storage.OpenBolt(filepath.Join(f.root, "store.db"), time.Second)
	requireNoStatusError(t, err)
	tx, err := bolt.Begin(true)
	requireNoStatusError(t, err)
	hash, err := storage.ReceiptHash([]any{"session", session}, id)
	requireNoStatusError(t, err)
	key, err := keylayout.Encode("storage", "retry_keys", []any{hash})
	requireNoStatusError(t, err)
	raw, err := tx.Get("storage", "retry_keys", key)
	requireNoStatusError(t, err)
	requireNoStatusError(t, tx.Put("storage", "retry_keys", key, bytes.Replace(raw, []byte(`"state":"committed"`), []byte(`"state":"in_progress"`), 1)))
	requireNoStatusError(t, tx.Commit())
	requireNoStatusError(t, bolt.Close())
	f.store, err = storage.Open(f.root, Families(), storage.Options{})
	requireNoStatusError(t, err)
}

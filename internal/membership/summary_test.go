package membership

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestSessionSummaryAndScope(t *testing.T) {
	s, store := sessionStore(t)
	deadline := exampleTime.Add(time.Hour)
	left := seedSession(t, s, store, 5, "left", "worker", deadline)
	working := seedSession(t, s, store, 4, "working", "lead", deadline)
	seedSession(t, s, store, 3, "idle", "worker", deadline)
	seedSession(t, s, store, 2, "gone", "worker", deadline)
	retired := seedSession(t, s, store, 1, "retired", "worker", deadline)
	// Risk: an away session breaks every status read, or counts as ended and loses its receipts.
	seedSession(t, s, store, 6, "away", "worker", deadline)

	mustView(t, store, func(tx *storage.Tx) error {
		summary, err := s.Summary(tx)
		if err != nil || summary != (Summary{Idle: 1, Working: 1, Away: 1, Gone: 1, Left: 1, Retired: 1}) {
			t.Fatalf("summary = %+v, %v", summary, err)
		}
		ended, err := s.EndedSessions(tx)
		if err != nil || !slices.Equal(ended, []string{retired, left}) {
			t.Fatal("ended sessions differ from expected key order")
		}
		project, role, state, found, err := s.SessionScope(tx, working)
		if err != nil || !found || project != exampleProject || role != "lead" || state != "working" {
			t.Fatal("incorrect scope for existing session")
		}
		project, role, state, found, err = s.SessionScope(tx, exampleID('s', 7))
		if err != nil || found || project != "" || role != "" || state != "" {
			t.Fatal("missing session returned a scope or an error")
		}
		return nil
	})
}

func TestSummaryRejectsUnknownState(t *testing.T) {
	s, store := sessionStore(t)
	id := seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Hour))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		bucket := s.owned.In(tx)
		key := []any{id}
		raw, found, err := bucket.Get("sessions", key)
		if err != nil || !found {
			t.Fatal("could not read session fixture")
		}
		raw = bytes.Replace(raw, []byte(`"state":"idle"`), []byte(`"state":"unknown"`), 1)
		return bucket.Put("sessions", key, raw)
	})
	mustView(t, store, func(tx *storage.Tx) error {
		if _, err := s.Summary(tx); err == nil {
			t.Fatal("summary accepted an unknown state")
		}
		return nil
	})
}

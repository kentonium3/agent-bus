package membership

import (
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func seedRenewalSession(t *testing.T, s *Service, store *storage.Store, id string, deadline time.Time, change storage.Change) {
	t.Helper()
	r := sessionRecord{RecordMeta: storage.RecordMeta{ID: id}, Agent: exampleID('a', 1), ConversationRef: "example-conversation",
		Project: exampleProject, Role: "worker", State: "idle", Presence: "idle", Restriction: "none",
		LeaseDeadline: contract.FormatTime(deadline), Incarnation: 1}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		tx.Change(change)
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		return s.replaceLeaseDeadline(tx, id, nil, deadline)
	})
}

func checkRenewedLease(t *testing.T, s *Service, tx *storage.Tx, r sessionRecord, at time.Time, due ...core.Due) error {
	t.Helper()
	next := at.Add(90 * time.Second).Truncate(time.Millisecond)
	if r.LeaseDeadline != contract.FormatTime(next) || r.Revision != 2 ||
		r.Generation != tx.Generation() || r.UpdatedAt != contract.FormatTime(at) {
		t.Fatalf("renewed lease = %s, metadata = %+v", r.LeaseDeadline, r.RecordMeta)
	}
	idle, err := s.IdleSince(tx, r.ID)
	if err != nil || idle == nil || !idle.Equal(exampleTime) {
		t.Fatalf("idle since = %v, %v, want %v", idle, err, exampleTime)
	}
	due = append(due, core.Due{Deadline: next, Rule: core.RuleSessionLease, Subject: r.ID, Owner: "membership"})
	return checkDue(s, tx, next, due...)
}

func TestRenewReadKeepsLastChange(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('s', 1)
	old := exampleTime.Add(time.Minute)
	joined := storage.Change{By: "command", Name: "session.join", Actor: &id}
	seedRenewalSession(t, s, store, id, old, joined)
	other := seedSession(t, s, store, 2, "idle", "lead", old)
	before := generation(t, store)
	at := exampleTime.Add(2*time.Second + 990*time.Microsecond)
	change := storage.Change{By: "command", Name: "session.status", Actor: &id}
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		tx.Change(change)
		view, err := s.RenewRead(tx, id, at)
		if err != nil {
			return err
		}
		if want := contract.FormatTime(at.Add(90 * time.Second).Truncate(time.Millisecond)); view.LeaseDeadline != want {
			t.Fatalf("renewed view deadline = %s, want %s", view.LeaseDeadline, want)
		}
		r := readSession(t, s, tx, other)
		r.State, r.Presence = "working", "working"
		return s.saveSession(tx, &r)
	})
	mustView(t, store, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		if !reflect.DeepEqual(r.LastChange, joined) {
			t.Fatalf("renewed session last_change = %+v, want %+v", r.LastChange, joined)
		}
		updated := readSession(t, s, tx, other)
		if !reflect.DeepEqual(updated.LastChange, change) || updated.State != "working" {
			t.Fatalf("other session state = %q, last_change = %+v", updated.State, updated.LastChange)
		}
		if tx.Generation() != before+1 {
			t.Fatalf("generation = %d, want %d", tx.Generation(), before+1)
		}
		return checkRenewedLease(t, s, tx, r, at, core.Due{Deadline: old, Rule: core.RuleSessionLease, Subject: other, Owner: "membership"})
	})
}

func TestRenewKeepsWriteChange(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('s', 1)
	seedRenewalSession(t, s, store, id, exampleTime.Add(time.Minute),
		storage.Change{By: "command", Name: "session.join", Actor: &id})
	at := exampleTime.Add(2*time.Second + 990*time.Microsecond)
	change := storage.Change{By: "command", Name: "message.ack", Actor: &id}
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		tx.Change(change)
		_, err := s.Renew(tx, id, at)
		return err
	})
	mustView(t, store, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		if !reflect.DeepEqual(r.LastChange, change) {
			t.Fatalf("write renewal last_change = %+v, want %+v", r.LastChange, change)
		}
		return checkRenewedLease(t, s, tx, r, at)
	})
}

func TestRenewReadRefusesUnknownSessionWithoutWriting(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('s', 1)
	before := generation(t, store)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		_, err := s.RenewRead(tx, id, tx.Now())
		requireRefusal(t, err, contract.CodeNotMember, false)
		return nil
	})
	if got := generation(t, store); got != before {
		t.Fatalf("refused renewal changed generation from %d to %d", before, got)
	}
}

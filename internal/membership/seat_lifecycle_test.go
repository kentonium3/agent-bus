package membership

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestLoadSeatPartialDecode(t *testing.T) {
	s, store := sessionStore(t)
	const id = "example-seat"
	seedPartialRecord(t, s, store, "seats", []any{id}, `{"state":"idle","hold_epoch":"invalid"}`)
	mustView(t, store, func(tx *storage.Tx) error {
		// Catch loss of the partial seat, the found flag, or the type error before seat returns its pair.
		record, found, err := loadMembershipRecord[seatRecord](s, tx, "seats", id)
		if record.State != "idle" || record.HoldEpoch != 0 || !found {
			t.Fatalf("seat read = %+v, %t, %v; want a found partial seat", record, found, err)
		}
		requireDecodeTypeError(t, err, "hold_epoch")
		seat, err := s.seat(tx, id)
		if seat != record {
			t.Fatalf("seat = %+v, %v; want partial record %+v", seat, err, record)
		}
		requireDecodeTypeError(t, err, "hold_epoch")
		return nil
	})
}

func TestSeatDeadlineRetainsReservation(t *testing.T) {
	s, store, _ := joinStore(t)
	actor := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 1)}
	if _, err := callMembership(t, store, actor, exampleTime, s.configureSeat, map[string]any{
		"seat": "seat-a", "project": exampleProject, "role": "worker", "machine": "example-machine",
		"backend": "terminal", "provider": "claude_code", "workspace": "/example",
	}); err != nil {
		t.Fatal(err)
	}
	start := map[string]any{"seat": "seat-a", "mode": "new", "launch_proof_sha256": strings.Repeat("a", 64)}
	raw, err := json.Marshal(start)
	if err != nil {
		t.Fatal(err)
	}
	rollback := errors.New("fail before persisting retry receipt")
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(exampleTime)
		tx.Change(storage.Change{By: "command", Name: seatStartOp})
		c := &op.Call{Tx: tx, Body: raw, Now: exampleTime, Principal: actor}
		if _, err := s.startSeat(c); err != nil {
			return err
		}
		if !c.Pending {
			t.Error("reservation should require a pending receipt")
		}
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		r, err := s.seat(tx, "seat-a")
		if r.State != "vacant" || r.ConversationRef != nil {
			t.Fatalf("seat leaked from failed transaction: %+v", r)
		}
		due, err := s.Due(tx, exampleTime.Add(time.Hour))
		if len(due) != 0 {
			t.Fatalf("rollback left deadlines: %+v", due)
		}
		return err
	})
	result, err := callMembership(t, store, actor, exampleTime, s.startSeat, start)
	if err != nil {
		t.Fatal(err)
	}
	reservation := result.Data.(seatStartResult).Launch
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		due, err := s.Due(tx, exampleTime.Add(time.Hour))
		if err != nil {
			return err
		}
		if len(due) != 1 {
			t.Fatalf("due = %+v", due)
		}
		return s.Apply(tx, due[0])
	})
	mustView(t, store, func(tx *storage.Tx) error {
		r, err := s.seat(tx, "seat-a")
		if err != nil {
			return err
		}
		launch := r.Reservation
		if r.State != "uncertain" || launch == nil || launch.ID != reservation.ID ||
			launch.Conversation != reservation.Conversation || r.ConversationRef != nil {
			t.Fatalf("deadline lost reservation: %+v", r)
		}
		if r.LastChange != (storage.Change{By: "rule", Name: "join_deadline"}) {
			t.Fatalf("deadline change = %+v", r.LastChange)
		}
		return err
	})
	refuseMembership(t, store, actor, s.startSeat, start, contract.CodeCouldNotCheck, "agent-bus seat status --seat seat-a", false)
}

func TestSeatStatusSessionScope(t *testing.T) {
	s, store, _ := joinStore(t)
	bound := exampleID('s', 21)
	other := exampleID('s', 22)
	outside := exampleID('s', 23)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		for id, project := range map[string]string{bound: exampleProject, other: exampleProject, outside: "outside"} {
			row := validSessionRecord(id, exampleTime)
			row.Project = project
			if err := s.saveSession(tx, &row); err != nil {
				return err
			}
		}
		return s.saveSeat(tx, seatRecord{
			RecordMeta: storage.RecordMeta{ID: "example-seat"}, seatConfiguration: seatConfiguration{Project: exampleProject, Role: "worker", Machine: "example-machine",
				Backend: "terminal", Provider: "claude_code"}, State: "uncertain", BoundSession: &bound,
		})
	})
	for _, test := range []struct {
		name, id string
		grants   []string
		want     contract.Code
	}{
		{"bound", bound, nil, contract.CodeOK},
		{"roster", other, []string{"roster"}, contract.CodeOK},
		{"unrelated", other, nil, contract.CodeForbidden},
		{"cross-project", outside, []string{"roster"}, contract.CodeNotMember},
	} {
		t.Run(test.name, func(t *testing.T) {
			mustView(t, store, func(tx *storage.Tx) error {
				c := &op.Call{Tx: tx, Principal: op.Principal{Kind: op.Session, SessionID: test.id, Grants: test.grants},
					Now: exampleTime, Query: map[string]string{"seat": "example-seat"}}
				result, err := s.seatStatus(c)
				if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
					result.Code = refusal.Code
				}
				if result.Code != test.want {
					t.Fatalf("status = %s (%v), want %s", result.Code, err, test.want)
				}
				c.Query = map[string]string{"menu": "true"}
				_, err = s.seatStatus(c)
				if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeForbidden {
					t.Fatalf("session discovered menu: %v", err)
				}
				return nil
			})
		})
	}
}

func validSessionRecord(id string, now time.Time) sessionRecord {
	return sessionRecord{RecordMeta: storage.RecordMeta{ID: id}, Agent: exampleID('a', 1), ConversationRef: id,
		Project: exampleProject, Role: "worker", State: "idle", Presence: "idle", Restriction: "none",
		LeaseDeadline: contract.FormatTime(now.Add(time.Minute)), Incarnation: 1}
}

func TestSeatRecordKeepsFormat3Reservation(t *testing.T) {
	root := t.TempDir()
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, Families(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	owner := store.Owner("membership")
	s := New(owner, nil, Deps{})
	const oldLaunch = `{"launch_id":"l-00000000000000000000000001","conversation_ref":"00000000-0000-4000-8000-000000000001","mode":"new","reserved_at":"2026-01-01T00:00:00.000Z","join_deadline":"2026-01-01T00:00:30.000Z","dispatch":"outstanding","process":"unknown","launcher":"c-00000000000000000000000001","launch_proof_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`
	const oldConfig = `{"project":"example-project","role":"worker","machine":"example-machine","backend":"terminal","provider":"claude_code","workspace":"/example","hold":false,"hold_epoch":0,"bound_session":null,"autostart":false,"role_approval":null,"operator_profile":null`
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		for _, item := range []struct{ id, fields string }{
			{"vacant", `,"state":"vacant","conversation_ref":null,"reservation":null}`},
			{"occupied", `,"state":"starting","conversation_ref":"00000000-0000-4000-8000-000000000001","reservation":` + oldLaunch + `}`},
		} {
			raw := json.RawMessage(oldConfig + `,"id":` + "\"" + item.id + "\"" + item.fields)
			if err := owner.In(tx).PutRecord("seats", []any{item.id}, raw); err != nil {
				return err
			}
		}
		return nil
	})
	reopen := func() {
		t.Helper()
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		next, err := storage.Open(root, Families(), storage.Options{})
		if err != nil {
			t.Fatal(err)
		}
		store = next
		s = New(store.Owner("membership"), nil, Deps{})
	}
	reopen()
	mustView(t, store, func(tx *storage.Tx) error {
		vacant, err := s.seat(tx, "vacant")
		if err != nil {
			return err
		}
		if vacant.Reservation != nil || vacant.Workspace == nil || *vacant.Workspace != "/example" {
			t.Fatalf("legacy vacant record = %+v", vacant)
		}
		occupied, err := s.seat(tx, "occupied")
		if err != nil {
			return err
		}
		if occupied.Reservation == nil || occupied.Reservation.ReadinessChallenge != "" {
			t.Fatal("pre-challenge reservation did not reopen without a challenge")
		}
		return nil
	})
	actor := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 1)}
	if _, err := callMembership(t, store, actor, exampleTime, s.reportSeat, map[string]any{
		"seat": "occupied", "launch_id": "l-00000000000000000000000001", "hold_epoch": 0, "process": "alive",
	}); err != nil {
		t.Fatal(err)
	}
	reopen()
	mustView(t, store, func(tx *storage.Tx) error {
		raw, _, err := s.owned.In(tx).Get("seats", []any{"occupied"})
		if err != nil {
			return err
		}
		var row map[string]json.RawMessage
		if err := json.Unmarshal(raw, &row); err != nil {
			return err
		}
		want, err := contract.Canonical(json.RawMessage(strings.Replace(oldLaunch, `"unknown"`, `"alive"`, 1)))
		if err != nil {
			return err
		}
		if string(row["reservation"]) != string(want) || string(row["workspace"]) != `"/example"` {
			t.Fatalf("flat format-3 fields changed: %s", raw)
		}
		return nil
	})
	challenge, err := core.GenerateSecret()
	if err != nil {
		t.Fatal(err)
	}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r, err := s.seat(tx, "occupied")
		if err != nil {
			return err
		}
		r.Reservation.ReadinessChallenge = challenge
		return s.saveSeat(tx, r)
	})
	reopen()
	mustView(t, store, func(tx *storage.Tx) error {
		r, err := s.seat(tx, "occupied")
		if err == nil && r.Reservation.ReadinessChallenge != challenge {
			t.Error("the format-3 challenge did not round-trip")
		}
		return err
	})

	// Reconstruct the closed pre-change reservation shape for a strict open.
	old := Families()
	for i, family := range old {
		if family.Name != "membership/seats" {
			continue
		}
		shape := *family.Shape
		shape.Members = slices.Clone(shape.Members)
		for j, member := range shape.Members {
			if member.Name == "reservation" {
				reservation := *member.Shape
				reservation.Members = slices.DeleteFunc(slices.Clone(reservation.Members), func(m contract.Member) bool {
					return m.Name == "readiness_challenge"
				})
				shape.Members[j].Shape = &reservation
			}
		}
		old[i].Shape = &shape
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if legacy, err := storage.Open(root, old, storage.Options{}); err == nil {
		_ = legacy.Close()
		t.Fatal("pre-change strict reader accepted a reservation with a challenge")
	} else if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeRecordCorrupt {
		t.Fatalf("pre-change reader returned %v instead of record_corrupt", err)
	}
}

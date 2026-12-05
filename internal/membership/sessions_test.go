package membership

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

var exampleTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

const exampleProject = "example-project"

func exampleID(prefix byte, n int) string { return fmt.Sprintf("%c-example%019d", prefix, n) }

func sessionStore(t *testing.T, extraFamilies ...storage.Family) (*Service, *storage.Store) {
	t.Helper()
	store := storagetest.TempStore(t, append(Families(), extraFamilies...), nil)
	s := New(store.Owner("membership"), nil, Deps{
		Policies: &fakePolicies{
			CurrentFunc: func(*storage.Tx, string) (core.PolicyView, bool, error) { return core.PolicyView{}, false, nil },
			ProjectFunc: func(_ *storage.Tx, project string) (bool, error) {
				return project == exampleProject || project == "other-project", nil
			},
			RoleFunc: func(_ *storage.Tx, _, role string) (core.RoleEntry, bool, error) {
				return core.RoleEntry{Grants: []string{"remove"}}, role == "lead", nil
			},
		},
		Holds: &fakeHolds{
			HeldClaimsFunc:  func(*storage.Tx, string) ([]core.HeldClaim, error) { return nil, nil },
			StallHeldByFunc: func(*storage.Tx, string, time.Time) ([]contract.Effect, error) { return nil, nil },
		},
		Notifications: &fakeNotifications{LastNotifiedFunc: func(*storage.Tx, string) (*time.Time, error) { return nil, nil }},
	})
	return s, store
}

func runUpdate(store *storage.Store, at time.Time, fn func(*storage.Tx) error) error {
	return store.Update(func(tx *storage.Tx) error {
		tx.SetNow(at)
		tx.Change(storage.Change{By: "command", Name: "example.command"})
		return fn(tx)
	})
}

func mustUpdate(t *testing.T, store *storage.Store, at time.Time, fn func(*storage.Tx) error) {
	t.Helper()
	if err := runUpdate(store, at, fn); err != nil {
		t.Fatal(err)
	}
}

func mustView(t *testing.T, store *storage.Store, fn func(*storage.Tx) error) {
	t.Helper()
	if err := store.View(fn); err != nil {
		t.Fatal(err)
	}
}

func seedSession(t *testing.T, s *Service, store *storage.Store, n int, state, role string, deadline time.Time) string {
	t.Helper()
	id := exampleID('s', n)
	r := sessionRecord{RecordMeta: storage.RecordMeta{ID: id}, Agent: exampleID('a', 1), ConversationRef: "example-conversation",
		Project: exampleProject, Role: role, State: state, Presence: "idle", Restriction: "none",
		LeaseDeadline: contract.FormatTime(deadline), Incarnation: 1}
	if state == "working" {
		r.Presence = state
	}
	if state == "gone" {
		retirement := contract.FormatTime(deadline.Add(7 * 24 * time.Hour))
		r.RetireDeadline = &retirement
	}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		if err := s.putSessionByConversation(tx, r.Agent, r.ConversationRef, id); err != nil {
			return err
		}
		if r.live() {
			return s.replaceLeaseDeadline(tx, id, nil, deadline)
		}
		if r.RetireDeadline != nil {
			retirement, err := retirementDeadline(&r)
			if err != nil {
				return err
			}
			return s.replaceDeadline(tx, core.RuleRetirement, id, nil, &retirement)
		}
		return nil
	})
	return id
}

func readSession(t *testing.T, s *Service, tx *storage.Tx, id string) sessionRecord {
	t.Helper()
	r, found, err := s.loadSession(tx, id)
	if err != nil || !found {
		t.Fatalf("session lookup = %t, %v", found, err)
	}
	return r
}

func generation(t *testing.T, store *storage.Store) uint64 {
	t.Helper()
	var value uint64
	mustView(t, store, func(tx *storage.Tx) error { value = tx.Generation(); return nil })
	return value
}

func requireRefusal(t *testing.T, err error, code contract.Code, committing bool) *contract.Refusal {
	t.Helper()
	var r *contract.Refusal
	if !errors.As(err, &r) || r.Code != code || r.Commit != committing {
		t.Fatalf("refusal = %#v (%v), want %s (commit = %t)", r, err, code, committing)
	}
	return r
}

func TestLoadSessionPartialDecode(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('s', 1)
	raw := []byte(`{"project":"example-project","incarnation":"invalid"}`)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		return s.owned.In(tx).Put("sessions", []any{id}, raw)
	})
	mustView(t, store, func(tx *storage.Tx) error {
		record, found, err := s.loadSession(tx, id)
		var typeErr *json.UnmarshalTypeError
		if record.Project != exampleProject || record.Incarnation != 0 || !found ||
			!errors.As(err, &typeErr) || typeErr.Field != "incarnation" {
			t.Fatalf("loadSession = %+v, %t, %v; want partial project %q, found, and an incarnation type error",
				record, found, err, exampleProject)
		}
		return nil
	})
}

func seedPartialRecord(t *testing.T, s *Service, store *storage.Store, family string, key []any, raw string) {
	t.Helper()
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		return s.owned.In(tx).Put(family, key, []byte(raw))
	})
}

func requireDecodeTypeError(t *testing.T, err error, field string) {
	t.Helper()
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) || typeErr.Field != field {
		t.Fatalf("decode error = %v, want JSON type error for %q", err, field)
	}
}

func TestAuthorizeExpiredLeaseCommits(t *testing.T) {
	s, store := sessionStore(t)
	deadline := exampleTime.Add(time.Minute)
	id := seedSession(t, s, store, 1, "working", "worker", deadline)
	after := deadline.Add(12 * time.Second)
	var activeTx *storage.Tx
	calls := 0
	s.deps.Holds.(*fakeHolds).StallHeldByFunc = func(tx *storage.Tx, sessionID string, at time.Time) ([]contract.Effect, error) {
		calls++
		if tx != activeTx || sessionID != id || !at.Equal(deadline) {
			t.Fatalf("stall did not run in authorization at deadline: %s, %s", sessionID, at)
		}
		if state := readSession(t, s, tx, id).State; state != "gone" {
			t.Fatalf("stall saw %q session", state)
		}
		return []contract.Effect{{Kind: "work_claim", Target: exampleID('d', 1), Result: "applied"}}, nil
	}
	err := runUpdate(store, after, func(tx *storage.Tx) error {
		activeTx = tx
		_, err := s.Authorize(tx, id, after)
		if tx.CurrentChange().Name != "example.command" {
			t.Error("request change was not restored")
		}
		return err
	})
	r := requireRefusal(t, err, contract.CodeSessionExpired, true)
	if calls != 1 || r.Command != "agent-bus session join" || r.Header.Get("WWW-Authenticate") != "Bearer" {
		t.Fatalf("stall calls = %d, refusal = %#v", calls, r)
	}
	retirement := deadline.Add(7 * 24 * time.Hour)
	mustView(t, store, func(tx *storage.Tx) error {
		stored := readSession(t, s, tx, id)
		if stored.State != "gone" || stored.RetireDeadline == nil || *stored.RetireDeadline != contract.FormatTime(retirement) ||
			stored.LastChange != (storage.Change{By: "rule", Name: core.RuleSessionLease}) {
			t.Fatalf("expired session = %#v", stored)
		}
		return checkDue(s, tx, retirement, core.Due{Deadline: retirement, Rule: core.RuleRetirement, Subject: id, Owner: "membership"})
	})
	requireRefusal(t, runUpdate(store, retirement, func(tx *storage.Tx) error {
		_, err := s.Authorize(tx, id, retirement)
		return err
	}), contract.CodeNotMember, true)
	mustView(t, store, func(tx *storage.Tx) error {
		stored := readSession(t, s, tx, id)
		if stored.State != "retired" || stored.LastChange.Name != core.RuleRetirement || calls != 1 {
			t.Fatalf("retired session = %#v, stall calls = %d", stored, calls)
		}
		return checkDue(s, tx, retirement)
	})
}

func TestSessionReadsAndCommands(t *testing.T) {
	s, store := sessionStore(t)
	id := seedSession(t, s, store, 2, "idle", "worker", exampleTime.Add(time.Minute))
	lead := seedSession(t, s, store, 3, "gone", "lead", exampleTime)
	left := seedSession(t, s, store, 1, "left", "worker", exampleTime)
	g := generation(t, store)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		_, err := s.Authorize(tx, id, exampleTime)
		return err
	})
	if generation(t, store) != g {
		t.Fatal("live authorization wrote to store")
	}
	mustView(t, store, func(tx *storage.Tx) error {
		requireRefusal(t, func() error { _, err := s.Authorize(tx, left, exampleTime); return err }(), contract.CodeNotMember, true)
		requireRefusal(t, func() error { _, err := s.Authorize(tx, exampleID('s', 99), exampleTime); return err }(), contract.CodeNotMember, false)
		if state, ok, err := s.State(tx, id); err != nil || !ok || state != "idle" {
			t.Fatalf("State = %q, %t, %v", state, ok, err)
		}
		call := &op.Call{Tx: tx, Principal: op.Principal{Kind: op.Session, SessionID: id}, Query: map[string]string{"project": "missing-project"}}
		_, err := s.status(call)
		requireRefusal(t, err, contract.CodeNotFound, false)
		call.Query["project"] = "other-project"
		_, err = s.status(call)
		requireRefusal(t, err, contract.CodeNotMember, false)
		call.Query["project"] = exampleProject
		for _, ids := range [][]string{{lead, id}, {lead, left, id}, {left}} {
			result, err := s.status(call)
			if err != nil {
				return err
			}
			if result.Scope == nil || result.Scope.Project != exampleProject || result.Scope.Origin != "" {
				t.Fatalf("scope = %#v", result.Scope)
			}
			views := result.Data.(map[string]any)["sessions"].([]any)
			got := make([]string, 0, len(views))
			for _, view := range views {
				switch item := view.(type) {
				case core.SessionView:
					got = append(got, item.ID)
				case statusItem:
					got = append(got, item.ID)
				default:
					t.Fatalf("unexpected status item %T", view)
				}
			}
			if !slices.Equal(got, ids) {
				t.Fatalf("status got %v, want %v", got, ids)
			}
			if call.Query["include_departed"] == "" {
				call.Principal.Kind = op.Operator
				call.Query["include_departed"] = "true"
			} else {
				call.Query["session"] = left
			}
		}
		return nil
	})
	actor := op.Principal{Kind: op.Session, SessionID: id}
	for i, presence := range []string{"working", "", "idle"} {
		at := exampleTime.Add(time.Duration(i+1) * time.Second)
		body := map[string]any{"schema_version": 1}
		if presence != "" {
			body["presence"] = presence
		}
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		mustUpdate(t, store, at, func(tx *storage.Tx) error {
			call := &op.Call{Tx: tx, Now: at, Principal: actor, Body: raw}
			result, err := s.refresh(call)
			if err != nil {
				return err
			}
			view := result.Data.(map[string]any)["session"].(core.SessionView)
			want := "working"
			if i == 2 {
				want = "idle"
			}
			if call.Renewed == nil || *call.Renewed != view || view.State != want || view.Presence != want {
				t.Fatalf("refresh = %+v, renewed = %+v", view, call.Renewed)
			}
			deadline := at.Add(90 * time.Second)
			return checkDue(s, tx, deadline, core.Due{Deadline: deadline, Rule: core.RuleSessionLease, Subject: id, Owner: "membership"})
		})
	}
	claim := contract.Effect{Kind: "work_claim", Target: exampleID('d', 1), Result: "applied"}
	s.deps.Holds.(*fakeHolds).StallHeldByFunc = func(*storage.Tx, string, time.Time) ([]contract.Effect, error) {
		return []contract.Effect{claim}, nil
	}
	mustUpdate(t, store, exampleTime.Add(5*time.Second), func(tx *storage.Tx) error {
		result, err := s.leave(&op.Call{Tx: tx, Now: tx.Now(), Principal: actor})
		if err != nil {
			return err
		}
		data := result.Data.(map[string]any)
		if data["session"].(core.SessionView).State != "left" ||
			!slices.Equal(data["effects"].([]contract.Effect), append(departureEffects(id, "applied", "kept"), claim)) {
			t.Fatalf("leave = %#v", result)
		}
		raw, found, err := s.owned.In(tx).Get("session_by_conversation", []any{exampleID('a', 1), "example-conversation", exampleProject, "worker"})
		if err != nil || !found {
			t.Fatalf("conversation index = %s, %t, %v", raw, found, err)
		}
		var index sessionByConversationRecord
		if err := json.Unmarshal(raw, &index); err != nil || index.Target != left {
			t.Fatalf("conversation index replacement = %s, %v", raw, err)
		}
		_, err = s.Authorize(tx, id, tx.Now())
		requireRefusal(t, err, contract.CodeNotMember, true)
		return checkDue(s, tx, exampleTime.Add(time.Hour))
	})
}

func TestSessionRequestShapes(t *testing.T) {
	for _, descriptor := range (&Service{}).sessionOps() {
		t.Run(descriptor.Name, func(t *testing.T) {
			shapetest.AssertMatches(t, descriptor.Shape, "urn:agent-bus:contract:op."+descriptor.Name+".request:1")
		})
	}
	if _, refusal := contract.DecodeQuery("project="+exampleProject+"&include_departed=true", statusShape); refusal != nil {
		t.Fatal(refusal)
	}
	if _, refusal := contract.Decode([]byte(strings.TrimSpace(`{"schema_version":1}`)), refreshShape); refusal != nil {
		t.Fatal(refusal)
	}
}

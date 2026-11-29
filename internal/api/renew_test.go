package api

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestReadRenewalPreservesSessionLastChange(t *testing.T) {
	id := "s-example0000000000000000020"
	sentAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	deadline := sentAt.Add(90 * time.Second)
	send := storage.Change{By: "command", Name: "message.send", Actor: &id}
	store := tempStore(t, Families(), nil)
	bucket := store.Owner("membership")
	key := []any{id}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sentAt)
		tx.Change(send)
		err := bucket.In(tx).PutRecord("sessions", key, map[string]any{
			"id": id, "agent": "a-example0000000000000000005", "conversation_ref": "example-conversation",
			"project": "example-project", "role": "lead", "state": "idle", "presence": "idle",
			"restriction": "none", "lease_deadline": contract.FormatTime(deadline),
			"retire_deadline": nil, "incarnation": 1, "seat": nil,
		})
		if err != nil {
			return err
		}
		return bucket.In(tx).PutIndex("deadlines", []any{uint64(deadline.UnixMilli()), core.RuleSessionLease, id}, nil)
	}); err != nil {
		t.Fatal(err)
	}
	clock := fixedClock(sentAt.Add(10 * time.Second))
	members := membership.New(bucket, clock, membership.Deps{
		Policies:      governance.New(store.Owner("governance"), clock, governance.Deps{}),
		Notifications: status.New(store.Owner("status"), clock, status.Deps{}),
	})
	read := testOp("session.status", http.MethodGet, op.Session)
	write := testOp("message.ack", http.MethodPost, op.Session)
	write.Policy = func(json.RawMessage, op.Principal) op.Policy {
		return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewOnSuccess}
	}
	app := &components{
		Ops:         []op.Op{read, write},
		SessionGate: members,
		Authenticator: &fakeAuthenticator{LookupFunc: func(*storage.Tx, op.BearerKind, string) (op.Principal, error) {
			return op.Principal{Kind: op.Session, SessionID: id}, nil
		}},
	}

	before := generation(t, store)
	for i, tt := range []struct {
		method, path string
		body         string
		change       storage.Change
	}{
		{http.MethodGet, "/v1/session/status", "", send},
		{http.MethodPost, "/v1/message/ack", "{}", storage.Change{By: "command", Name: write.Name, Actor: &id}},
	} {
		at := time.Time(clock).Add(time.Duration(i) * time.Second)
		handler := newHandler(store, testOrigin, fixedClock(at), app)
		if w := respond(handler, request(tt.method, tt.path, tt.body, "example-session")); w.Code != http.StatusOK {
			t.Fatalf("%s returned HTTP %d: %s", tt.method, w.Code, w.Body)
		}
		if err := store.View(func(tx *storage.Tx) error {
			raw, _, err := bucket.In(tx).Get("sessions", key)
			if err != nil {
				return err
			}
			var record struct {
				storage.RecordMeta
				LeaseDeadline string `json:"lease_deadline"`
			}
			if err := json.Unmarshal(raw, &record); err != nil {
				return err
			}
			if !reflect.DeepEqual(record.LastChange, tt.change) {
				t.Fatalf("%s last_change = %+v, want %+v", tt.method, record.LastChange, tt.change)
			}
			next := at.Add(90 * time.Second)
			if record.Revision != uint64(i+2) || record.Generation != before+uint64(i+1) ||
				record.Generation != tx.Generation() || record.LeaseDeadline != contract.FormatTime(next) {
				t.Fatalf("%s stored lease = %s, revision = %d, generation = %d", tt.method,
					record.LeaseDeadline, record.Revision, record.Generation)
			}
			due, err := members.Due(tx, next)
			want := []core.Due{{Deadline: next, Rule: core.RuleSessionLease, Subject: id, Owner: "membership"}}
			if err == nil && !slices.Equal(due, want) {
				t.Fatalf("%s deadline entries = %v, want %v", tt.method, due, want)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWriteRenewalRules(t *testing.T) {
	for _, tt := range []struct {
		name          string
		rule          op.RenewRule
		state, bearer string
		want          int
	}{
		{"never", op.RenewNever, "working", "example-session", 0},
		{"success", op.RenewOnSuccess, "idle", "example-session", 1},
		{"handler", op.RenewByHandler, "idle", "example-session", 0},
		{"still live", op.RenewIfStillLive, "working", "example-session", 1},
		{"left", op.RenewIfStillLive, "left", "example-session", 0},
		{"operator", op.RenewOnSuccess, "idle", "example-operator", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			operation := testOp("session.remove", "POST", op.Session|op.Operator)
			operation.Policy = func(json.RawMessage, op.Principal) op.Policy {
				return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: tt.rule}
			}
			state := "idle"
			operation.Handle = func(*op.Call) (contract.Result, error) {
				state = tt.state
				return contract.Result{Code: contract.CodeOK}, nil
			}
			store, app := fixture(t, operation)
			gate := app.SessionGate.(*fakeSessionGate)
			gate.StateFunc = func(*storage.Tx, string) (string, bool, error) { return state, true, nil }
			var calls int
			gate.RenewFunc = func(tx *storage.Tx, _ string, now time.Time) (core.SessionView, error) {
				calls++
				if !now.Equal(tx.Now()) || now.IsZero() {
					t.Error("renewal used the wrong transaction time")
				}
				return core.SessionView{}, nil
			}
			req := request("POST", "/v1/session/remove", "{}", tt.bearer)
			if w := respond(testHandler(store, app), req); w.Code != http.StatusOK || calls != tt.want {
				t.Fatalf("HTTP %d, renewals %d, want %d", w.Code, calls, tt.want)
			}
		})
	}
}

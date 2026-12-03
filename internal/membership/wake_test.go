package membership

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestWakeConfigureMergeAndRenewal(t *testing.T) {
	s, store := sessionStore(t)
	id := seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Minute))
	var configure op.Op
	for _, operation := range s.Ops() {
		if operation.Name == "wake.configure" {
			configure = operation
			break
		}
	}
	principal := op.Principal{Kind: op.Session, SessionID: id}
	wantPolicy := op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewByHandler}
	if configure.Bearers != op.Session || configure.Policy == nil || configure.Policy(nil, principal) != wantPolicy {
		t.Fatal("wake.configure must use the keyed session write policy")
	}
	defaults := core.WakePreferences{Conduct: "headlines", Wake: "on", GroupProgress: true}
	mustView(t, store, func(tx *storage.Tx) error {
		view, found, err := s.Wake(tx, id)
		if err != nil || !found || view.Preferences != defaults || view.WakesFor.Source != "default" {
			t.Fatalf("default view = %+v, found=%t, error=%v", view, found, err)
		}
		return nil
	})
	all := []string{"blocker", "progress", "question", "request"}
	for i, tc := range []struct {
		name, body string
		code       contract.Code
		prefs      core.WakePreferences
		direct     any
		group      []string
	}{
		{"explicit defaults", `{"schema_version":1,"conduct":"headlines","wake":"on","wake_group_progress":true}`, contract.CodeOK, defaults, "every kind", all},
		{"identical", `{"schema_version":1,"wake_group_progress":true}`, contract.CodeUnchanged, defaults, "every kind", all},
		{"mute", `{"schema_version":1,"wake":"off","conduct":"commentary","wake_group_progress":false}`, contract.CodeOK,
			core.WakePreferences{Conduct: "commentary", Wake: "off"}, []string{}, []string{}},
		{"keep omitted", `{"schema_version":1,"wake":"on"}`, contract.CodeOK,
			core.WakePreferences{Conduct: "commentary", Wake: "on"}, "every kind", []string{"blocker", "question", "request"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			at := exampleTime.Add(time.Duration(i+1) * time.Second)
			mustUpdate(t, store, at, func(tx *storage.Tx) error {
				if _, refusal := contract.Decode([]byte(tc.body), configure.Shape); refusal != nil {
					t.Fatal(refusal)
				}
				call := &op.Call{Tx: tx, Now: at, Principal: principal, Body: json.RawMessage(tc.body)}
				result, err := configure.Handle(call)
				if err != nil {
					return err
				}
				got := result.Data.(core.WakeConfiguration)
				if result.Code != tc.code || got.Session != id || got.Preferences != tc.prefs ||
					got.WakesFor.Source != "membership" || got.WakesFor.Wake != tc.prefs.Wake ||
					got.WakesFor.Summary == "" || !reflect.DeepEqual(got.WakesFor.Direct, tc.direct) ||
					!reflect.DeepEqual(got.WakesFor.Group, tc.group) {
					t.Fatalf("result = %+v", result)
				}
				if call.Renewed == nil || call.Renewed.LeaseDeadline != contract.FormatTime(at.Add(90*time.Second)) {
					t.Fatalf("configure renewal = %+v", call.Renewed)
				}
				return nil
			})
		})
	}

	uncommitted := errors.New("discard transaction")
	err := runUpdate(store, exampleTime.Add(5*time.Second), func(tx *storage.Tx) error {
		_, err := configure.Handle(&op.Call{Tx: tx, Now: tx.Now(), Principal: principal,
			Body: json.RawMessage(`{"schema_version":1,"conduct":"silent","wake":"off","wake_group_progress":true}`)})
		if err != nil {
			return err
		}
		return uncommitted
	})
	if !errors.Is(err, uncommitted) {
		t.Fatal(err)
	}

	mustUpdate(t, store, exampleTime.Add(6*time.Second), func(tx *storage.Tx) error {
		before := readSession(t, s, tx, id)
		want := core.WakePreferences{Conduct: "commentary", Wake: "on"}
		if before.Wake == nil || *before.Wake != want {
			t.Fatalf("persisted merge after rollback = %+v", before.Wake)
		}
		if _, err := s.RenewRead(tx, id, tx.Now()); err != nil {
			return err
		}
		after := readSession(t, s, tx, id)
		if after.Wake == nil || *after.Wake != want || !reflect.DeepEqual(after.LastChange, before.LastChange) {
			t.Fatalf("read renewal changed preferences or last_change: %+v", after)
		}
		if _, err := s.Renew(tx, id, tx.Now()); err != nil {
			return err
		}
		after = readSession(t, s, tx, id)
		if after.Wake == nil || *after.Wake != want {
			t.Fatalf("write renewal changed preferences: %+v", after.Wake)
		}
		return nil
	})
}

func TestWakeConfigureRejectsEmptyAndNull(t *testing.T) {
	for _, tc := range []struct{ body, pointer, reason string }{
		{`{"schema_version":1}`, "", "missing"},
		{`{"schema_version":1,"conduct":null}`, "/conduct", "type"},
		{`{"schema_version":1,"wake":null}`, "/wake", "type"},
		{`{"schema_version":1,"wake_group_progress":null}`, "/wake_group_progress", "type"},
	} {
		_, refusal := contract.Decode([]byte(tc.body), wakeConfigureShape)
		want := map[string]string{"pointer": tc.pointer, "reason": tc.reason}
		if refusal == nil || refusal.Code != contract.CodeRequestInvalid {
			t.Fatalf("body %s: refusal = %v", tc.body, refusal)
		}
		raw, err := json.Marshal(refusal.Data)
		expected, _ := json.Marshal(want)
		if err != nil || string(raw) != string(expected) {
			t.Errorf("body %s: refusal data = %s, want %s", tc.body, raw, expected)
		}
	}
}

func TestWakeConfigureLeaseWindow(t *testing.T) {
	testLeaseWindows(t, func(t *testing.T, s *Service, tx *storage.Tx, id string, at time.Time) error {
		call := &op.Call{Tx: tx, Now: at, Principal: op.Principal{Kind: op.Session, SessionID: id},
			Body: json.RawMessage(`{"schema_version":1,"wake":"off"}`)}
		result, err := s.wakeConfigureOp().Handle(call)
		if err == nil && (result.Code != contract.CodeOK || call.Renewed == nil ||
			call.Renewed.LeaseDeadline != readSession(t, s, tx, id).LeaseDeadline) {
			t.Fatalf("wake configure result = %+v, renewed = %+v", result, call.Renewed)
		}
		return err
	}, "example.command")
}

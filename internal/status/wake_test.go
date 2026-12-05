package status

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
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestWakeStatusSelectors(t *testing.T) {
	const (
		project = "example-project"
		other   = "other-project"
		lead    = "s-00000000000000000000000002"
		removed = "s-00000000000000000000000003"
		worker  = "s-00000000000000000000000004"
		cross   = "s-00000000000000000000000005"
		left    = "s-00000000000000000000000006"
		absent  = "s-00000000000000000000000007"
	)
	session := func(id, project, role, state string) core.WakeSession {
		return core.WakeSession{Project: project, Role: role, State: state, Presence: "idle",
			WakeConfiguration: core.WakeConfiguration{Session: id}}
	}
	sessions := map[string]core.WakeSession{
		testSession: session(testSession, project, "worker", "idle"),
		lead:        session(lead, project, "lead", "idle"),
		removed:     session(removed, project, "lead", "idle"),
		worker:      session(worker, project, "worker", "idle"),
		cross:       session(cross, other, "worker", "idle"),
		left:        session(left, project, "worker", "left"),
	}
	store := storagetest.TempStore(t, Families(), nil)
	var active *storage.Tx
	checked := func(tx *storage.Tx) {
		if tx == nil || tx != active {
			t.Fatal("selection and authority must share the request transaction")
		}
	}
	s := New(store.Owner("status"), nil, Deps{
		Wake: func(tx *storage.Tx, id string) (core.WakeSession, bool, error) {
			checked(tx)
			view, found := sessions[id]
			return view, found, nil
		},
		WakeProject: func(tx *storage.Tx, project string) ([]core.WakeSession, error) {
			checked(tx)
			if project != "example-project" {
				t.Fatalf("unexpected listing of %s", project)
			}
			return []core.WakeSession{sessions[left], sessions[worker], sessions[removed], sessions[testSession], sessions[lead]}, nil
		},
		ProjectExists: func(tx *storage.Tx, project string) (bool, error) {
			checked(tx)
			return project == "example-project", nil
		},
		CurrentLead: func(tx *storage.Tx, id, project string, at time.Time) (bool, error) {
			checked(tx)
			return id == lead && project == "example-project" && at.Equal(testTime), nil
		},
	})
	report(t, store, s.Ops()[0], observationBody(1, wakeReadiness, "ready", testTime), testTime)
	report(t, store, s.Ops()[0], observationBody(2, wakeNotification, "notified", testTime), testTime)
	var operation op.Op
	for _, candidate := range s.Ops() {
		if candidate.Name == "wake.status" {
			operation = candidate
		}
	}
	if operation.Bearers != op.Session|op.Operator || operation.Method != "GET" ||
		operation.Policy(nil, op.Principal{Kind: op.Session}).Renew != op.RenewOnSuccess ||
		operation.Policy(nil, op.Principal{Kind: op.Operator}).Key != op.KeyNone {
		t.Fatal("wake.status must be an unkeyed, renewing session or operator read")
	}
	list := []string{lead, removed, testSession, worker}
	for _, tc := range []struct {
		name, caller, query string
		code                contract.Code
		data                map[string]string
		ids                 []string
	}{
		{"a own", worker, "", contract.CodeOK, nil, []string{worker}},
		{"b explicit own", worker, "session=" + worker, contract.CodeOK, nil, []string{worker}},
		{"b explicit own mismatch", worker, "session=" + worker + "&project=" + other, contract.CodeNotMember, nil, nil},
		{"c worker", worker, "session=" + testSession, contract.CodeForbidden, map[string]string{"capability": "lead"}, nil},
		{"c removed lead", removed, "session=" + worker, contract.CodeForbidden, map[string]string{"capability": "lead"}, nil},
		{"d cross-project", lead, "session=" + cross, contract.CodeNotFound, nil, nil},
		{"d nonexistent", lead, "session=" + absent, contract.CodeNotFound, nil, nil},
		{"e operator target", "", "session=" + testSession, contract.CodeOK, nil, []string{testSession}},
		{"e operator nonexistent", "", "session=" + absent, contract.CodeNotFound, nil, nil},
		{"e operator mismatched project", "", "session=" + testSession + "&project=" + other, contract.CodeNotFound, nil, nil},
		{"f current lead list", lead, "project=" + project, contract.CodeOK, nil, list},
		{"f current lead target", lead, "session=" + testSession, contract.CodeOK, nil, []string{testSession}},
		{"g worker project", worker, "project=" + project, contract.CodeForbidden, map[string]string{"capability": "lead"}, nil},
		{"g removed lead project", removed, "project=" + project, contract.CodeForbidden, map[string]string{"capability": "lead"}, nil},
		{"g other project", worker, "project=" + other, contract.CodeNotMember, nil, nil},
		{"h operator list", "", "project=" + project, contract.CodeOK, nil, list},
		{"h operator departed", "", "project=" + project + "&include_departed=true", contract.CodeOK, nil, append(append([]string{}, list...), left)},
		{"h operator missing project", "", "", contract.CodeRequestInvalid, map[string]string{"pointer": "/project", "reason": "missing"}, nil},
		{"h operator unknown project", "", "project=" + other, contract.CodeNotFound, nil, nil},
		{"i malformed project", worker, "project=!", contract.CodeRequestInvalid, map[string]string{"pointer": "/project", "reason": "format"}, nil},
		{"i malformed session", worker, "session=!", contract.CodeRequestInvalid, map[string]string{"pointer": "/session", "reason": "format"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			principal := op.Principal{Kind: op.Session, SessionID: tc.caller}
			if tc.caller == "" {
				principal.Kind = op.Operator
			}
			query, invalid := contract.DecodeQuery(tc.query, operation.Shape)
			var result contract.Result
			var failure error
			if invalid != nil {
				failure = invalid
			} else if err := store.View(func(tx *storage.Tx) error {
				active = tx
				result, failure = operation.Handle(&op.Call{Tx: tx, Now: testTime, Principal: principal, Query: query})
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if tc.code != contract.CodeOK {
				var refusal *contract.Refusal
				if !errors.As(failure, &refusal) || refusal.Code != tc.code {
					t.Fatalf("refusal = %v, want %s", failure, tc.code)
				}
				actual, _ := json.Marshal(refusal.Data)
				expected, _ := json.Marshal(tc.data)
				if string(actual) != string(expected) {
					t.Errorf("refusal data = %s, want %s", actual, expected)
				}
				return
			}
			if failure != nil || result.Code != contract.CodeOK || result.Scope == nil || result.Scope.Project != project {
				t.Fatalf("result = %+v, error = %v", result, failure)
			}
			items := result.Data.(map[string]any)["sessions"].([]wakeStatusItem)
			if len(items) != len(tc.ids) {
				t.Fatalf("sessions = %v, want %v", items, tc.ids)
			}
			for i, item := range items {
				if !reflect.DeepEqual(item.WakeSession, sessions[tc.ids[i]]) {
					t.Errorf("item %d = %+v, want %s", i, item, tc.ids[i])
				}
				if item.Session == testSession {
					if item.Readiness == nil || item.Readiness.Value == nil || *item.Readiness.Value != "ready" ||
						!item.Readiness.Fresh || item.LastNotifiedAt == nil || *item.LastNotifiedAt != contract.FormatTime(testTime) {
						t.Errorf("observations = %+v, %v", item.Readiness, item.LastNotifiedAt)
					}
				} else if item.Readiness != nil || item.LastNotifiedAt != nil {
					t.Errorf("unexpected observations for %s", item.Session)
				}
			}
		})
	}
}

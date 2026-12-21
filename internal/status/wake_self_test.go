package status

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// Risk guarded: the status line must see only its own presence and readiness,
// must be unable to select another session, and must never renew the lease
// (agent-bus#223, P1 and P2).
func TestWakeSelf(t *testing.T) {
	const (
		ready   = "s-00000000000000000000000002"
		foreign = "s-00000000000000000000000003"
		absent  = "s-00000000000000000000000004"
	)
	sessions := map[string]core.WakeSession{
		testSession: {Project: "example-project", Role: "worker", State: "working", Presence: "working",
			WakeConfiguration: core.WakeConfiguration{Session: testSession}},
		ready: {Project: "example-project", Role: "lead", State: "idle", Presence: "idle",
			WakeConfiguration: core.WakeConfiguration{Session: ready}},
		foreign: {Project: "other-project", Role: "lead", State: "idle", Presence: "idle",
			WakeConfiguration: core.WakeConfiguration{Session: foreign}},
	}
	var reads []string
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("status"), nil, Deps{Wake: func(_ *storage.Tx, id string) (core.WakeSession, bool, error) {
		reads = append(reads, id)
		view, found := sessions[id]
		return view, found, nil
	}})
	report(t, store, s.Ops()[0], observationBody(1, wakeReadiness, "ready", testTime), testTime)
	var operation op.Op
	for _, candidate := range s.Ops() {
		if candidate.Name == "wake.self" {
			operation = candidate
		}
	}
	if operation.Bearers != op.Session || operation.Method != "GET" || !operation.PureRead ||
		operation.Policy(nil, op.Principal{Kind: op.Session}).Renew != op.RenewNever {
		t.Fatal("wake.self must be a pure, non-renewing, session-only read")
	}
	call := func(caller, query string) (contract.Result, error) {
		t.Helper()
		values, invalid := contract.DecodeQuery(query, operation.Shape)
		if invalid != nil {
			return contract.Result{}, invalid
		}
		var result contract.Result
		var failure error
		reads = nil
		if err := store.View(func(tx *storage.Tx) error {
			result, failure = operation.Handle(&op.Call{Tx: tx, Now: testTime,
				Principal: op.Principal{Kind: op.Session, SessionID: caller}, Query: values})
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return result, failure
	}
	for _, tc := range []struct {
		caller, presence string
		readiness        bool
	}{{testSession, "working", true}, {ready, "idle", false}} {
		result, err := call(tc.caller, "")
		if err != nil || result.Scope == nil || result.Scope.Project != "example-project" {
			t.Fatalf("%s: result = %+v, error = %v", tc.caller, result, err)
		}
		raw, _ := json.Marshal(result.Data)
		var data struct {
			Presence  string
			Readiness *core.ReadinessView
		}
		if json.Unmarshal(raw, &data) != nil || data.Presence != tc.presence || (data.Readiness != nil) != tc.readiness ||
			len(reads) != 1 || reads[0] != tc.caller {
			t.Fatalf("%s: data = %s, reads = %v", tc.caller, raw, reads)
		}
	}
	// No selector exists: an existing foreign id and a missing id are refused
	// identically, before either can select a record.
	var refusals []string
	for _, id := range []string{foreign, absent} {
		_, err := call(testSession, "session="+id)
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != contract.CodeRequestInvalid {
			t.Fatalf("selector %s: error = %v", id, err)
		}
		raw, _ := json.Marshal(refusal.Data)
		refusals = append(refusals, string(raw))
	}
	if refusals[0] != refusals[1] {
		t.Fatalf("foreign and missing selectors differ: %v", refusals)
	}
	if _, err := call(absent, ""); err == nil {
		t.Fatal("a caller without a session record was served")
	}
}

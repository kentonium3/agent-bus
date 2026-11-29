package governance

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var sampleTime = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func invoke(t *testing.T, store *storage.Store, name string, handle func(*op.Call) (contract.Result, error), body any, want contract.Code, writes bool) contract.Result {
	t.Helper()
	var result contract.Result
	var tx *storage.Tx
	var before uint64
	err := store.Update(func(inner *storage.Tx) error {
		tx = inner
		before = tx.Generation()
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: name})
		var err error
		result, err = handle(&op.Call{Tx: tx, Now: sampleTime, Principal: op.Principal{CredentialID: "c-" + strings.Repeat("0", 26)}, Body: marshal(t, body)})
		if err != nil && tx.Generation() != before {
			t.Error("refusal followed a write")
		}
		return err
	})
	if err != nil {
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != want || refusal.Commit {
			t.Fatalf("%s: wanted %s, got %+v", name, want, err)
		}
		result.Data = refusal.Data
	} else if result.Code != want {
		t.Fatalf("%s: wanted %s, got %s", name, want, result.Code)
	}
	if tx.Wrote() != writes {
		t.Errorf("%s: committed writes = %v, want %v", name, tx.Wrote(), writes)
	}
	if err := store.View(func(tx *storage.Tx) error {
		expected := before
		if writes {
			expected++
		}
		if tx.Generation() != expected {
			t.Errorf("generation = %d, want %d", tx.Generation(), expected)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestPlanAndPublish(t *testing.T) {
	store := tempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	export := fixtureExport(t)
	compiled := compile(t, export)
	plan := map[string]any{"schema_version": 1, "export": export}
	request := map[string]any{"schema_version": 1, "export": export, "approved_digest": strings.Repeat("f", 64), "expected_revision": 1}
	var duplicate policyExport
	if err := json.Unmarshal(export, &duplicate); err != nil {
		t.Fatal(err)
	}
	duplicate.Roles[1].Role = duplicate.Roles[0].Role
	request["export"] = duplicate
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeRequestInvalid, false)
	request["export"] = export
	invoke(t, store, "governance.plan", service.plan, plan, contract.CodeNotFound, false)
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeNotFound, false)
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": compiled.Project}, contract.CodeOK, true)
	if got := invoke(t, store, "governance.plan", service.plan, plan, contract.CodeOK, false).Data.(map[string]any)["expected_revision"]; got != uint64(0) {
		t.Fatalf("initial expected revision = %v", got)
	}
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeApprovalStale, false)
	request["approved_digest"] = compiled.ProjectDigest
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeStateConflict, false)
	request["expected_revision"] = 0
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeOK, true)
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeStateConflict, false)
	request["expected_revision"] = 1
	got := invoke(t, store, "governance.publish", service.publish, request, contract.CodeUnsupported, false)
	if !reflect.DeepEqual(got.Data, map[string]any{"supported": []string{"first_publication"}}) {
		t.Fatalf("unsupported data = %#v", got.Data)
	}
	if got := invoke(t, store, "governance.plan", service.plan, plan, contract.CodeOK, false).Data.(map[string]any)["expected_revision"]; got != uint64(1) {
		t.Fatalf("published expected revision = %v", got)
	}
	if err := store.View(func(tx *storage.Tx) error {
		bucket := service.owned.In(tx)
		raw, _, err := bucket.Get("policy_current", []any{compiled.Project})
		if err != nil {
			return err
		}
		if string(raw) != `{"schema_version":1,"target":1}` {
			t.Errorf("index = %s", raw)
		}
		for family, want := range map[string]int{"projects": 1, "policy_current": 1, "policies": 1, "roles": len(compiled.Roles)} {
			count := 0
			if err := bucket.Scan(family, nil, func(_ []any, _ []byte) error { count++; return nil }); err != nil {
				return err
			}
			if count != want {
				t.Errorf("%s count = %d, want %d", family, count, want)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

package governance

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestConfigureAndConsumeApproval(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	const project = "example-project"
	intentID := "j-" + strings.Repeat("0", 26)
	intent := core.IntentView{ID: intentID, State: "awaiting_acknowledgement", Scope: &core.IntentScope{Project: project, Role: "lead"}}
	var present bool
	var moves int
	fake := &fakeIntents{
		IntentFunc: func(_ *storage.Tx, p, id string) (core.IntentView, bool, error) {
			return intent, present && p == project && id == intentID, nil
		},
		ApproveIntentFunc: func(_ *storage.Tx, p, id, approval string) (core.IntentView, error) {
			if p != project || id != intentID || !contract.ValidApprovalID(approval) {
				t.Fatal("unexpected approval arguments")
			}
			moves++
			intent.State = "awaiting_acknowledgement"
			intent = intent.WithApprovalReference(approval)
			return intent.WithApprovalReference(""), nil
		},
	}
	service := New(store.Owner("governance"), nil, Deps{Intents: fake})
	req := map[string]any{"schema_version": 1, "action": "create", "project": project}
	first := invoke(t, store, "project.configure", service.configure, req, contract.CodeOK, true)
	again := invoke(t, store, "project.configure", service.configure, req, contract.CodeUnchanged, false)
	if !reflect.DeepEqual(first.Data, again.Data) {
		t.Fatal("project data changed on retry")
	}
	req["action"] = "approve_intent"
	req["intent"] = intentID
	req["role"] = "lead"
	invoke(t, store, "project.configure", service.configure, req, contract.CodeNotFound, false)
	present = true
	invoke(t, store, "project.configure", service.configure, req, contract.CodeStateConflict, false)
	intent.State = "awaiting_approval"
	req["role"] = "worker"
	invoke(t, store, "project.configure", service.configure, req, contract.CodeStateConflict, false)
	req["role"] = "lead"
	first = invoke(t, store, "project.configure", service.configure, req, contract.CodeOK, true)
	again = invoke(t, store, "project.configure", service.configure, req, contract.CodeUnchanged, false)
	if moves != 1 || !reflect.DeepEqual(first.Data, again.Data) {
		t.Fatal("approval moved twice or the view changed")
	}
	// A delayed copy of the lead approval must also be refused when there is
	// already an approval and the intent's current role differs.
	intent.Scope = &core.IntentScope{Project: project, Role: "worker"}
	invoke(t, store, "project.configure", service.configure, req, contract.CodeStateConflict, false)
	approvalID := first.Data.(map[string]any)["approval"].(map[string]any)["id"].(string)
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "governance.acknowledge"})
		return service.ConsumeApproval(tx, approvalID)
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.View(func(tx *storage.Tx) error {
		got, exists, err := service.Approval(tx, intentID)
		if err == nil && (!exists || got.ID != approvalID || got.State != "consumed" || got.Project != project || got.Role != "lead" || got.ApprovedBy != "c-"+strings.Repeat("0", 26)) {
			t.Errorf("unexpected approval: %+v", got)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestApprovalScopeSurvivesStrictReopen(t *testing.T) {
	root := t.TempDir()
	families := Families()
	bearer := "c-" + strings.Repeat("0", 26)
	approvals := []struct{ state, project, role string }{
		{state: "approved"},
		{state: "approved", project: "example-project", role: "lead"},
		{state: "consumed", project: "example-project", role: "worker"},
		{state: "consumed"},
	}
	mapping := approvalRecord{
		ID: "p-" + strings.Repeat("5", 26), BoundTo: fmt.Sprintf("j-%026d", 1), Kind: "workspace_mapping",
		State: "approved", ApprovedBy: bearer, ApprovedAt: contract.FormatTime(sampleTime),
		Base: bearer, Project: "example-project", Reference: "example-workspace",
	}
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families,
		func(store *storage.Store, tx *storage.Tx) error {
			bucket := store.Owner("governance").In(tx)
			for i, fixture := range approvals {
				record := approvalRecord{ID: fmt.Sprintf("p-%026d", i+1), BoundTo: fmt.Sprintf("j-%026d", i+1), Kind: "intent",
					State: fixture.state, ApprovedBy: bearer, ApprovedAt: contract.FormatTime(sampleTime)}
				var scope map[string]string
				if fixture.project != "" {
					scope = map[string]string{"project": fixture.project, "role": fixture.role}
				}
				if err := seedApprovalForStrictReopen(t, bucket, record, scope); err != nil {
					return err
				}
			}
			return bucket.PutRecord("approvals", []any{mapping.ID}, mapping)
		})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(root, families, storage.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := reopened.Close(); err != nil {
			t.Error(err)
		}
	})
	owner := reopened.Owner("governance")
	if err := reopened.View(func(tx *storage.Tx) error {
		for i, want := range approvals {
			id := fmt.Sprintf("p-%026d", i+1)
			raw, exists, err := owner.In(tx).Get("approvals", []any{id})
			if err != nil {
				return err
			}
			var row struct{ ID, State, Project, Role string }
			if !exists || json.Unmarshal(raw, &row) != nil || row.ID != id ||
				row.State != want.state || row.Project != want.project || row.Role != want.role {
				t.Errorf("approval %s: got %+v, want state %s and scope %q/%q", id, row, want.state, want.project, want.role)
			}
		}
		raw, exists, err := owner.In(tx).Get("approvals", []any{mapping.ID})
		if err != nil {
			return err
		}
		var got approvalRecord
		if !exists || json.Unmarshal(raw, &got) != nil || got != mapping {
			t.Errorf("reopened workspace mapping = %+v, want %+v", got, mapping)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestStrictReopenRefusesHalfScopedApproval(t *testing.T) {
	for _, state := range []string{"approved", "consumed"} {
		for _, scope := range []struct{ field, value string }{{"project", "example-project"}, {"role", "lead"}} {
			t.Run(state+"/"+scope.field+" only", func(t *testing.T) {
				root := t.TempDir()
				families := Families()
				id := "p-" + strings.Repeat("1", 26)
				store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families,
					func(store *storage.Store, tx *storage.Tx) error {
						legacy := approvalRecord{ID: id, Kind: "intent", State: state, BoundTo: "j-" + strings.Repeat("1", 26),
							ApprovedBy: "c-" + strings.Repeat("1", 26), ApprovedAt: contract.FormatTime(sampleTime)}
						return seedApprovalForStrictReopen(t, store.Owner("governance").In(tx), legacy, map[string]string{scope.field: scope.value})
					})
				if err != nil {
					t.Fatal(err)
				}
				if err := store.Close(); err != nil {
					t.Fatal(err)
				}
				reopened, err := storage.Open(root, families, storage.Options{})
				if err == nil {
					reopened.Close()
					t.Fatal("strict reopen accepted a half-scoped approval")
				}
				var refusal *contract.Refusal
				want := map[string]any{"bucket": "governance", "family": "approvals"}
				if !errors.As(err, &refusal) || refusal.Code != contract.CodeRecordCorrupt || !reflect.DeepEqual(refusal.Data, want) {
					t.Fatalf("strict reopen = %v, want corrupt governance approvals", err)
				}
			})
		}
	}
}

// Seed a stamped row, then bypass write validation so strict open decides
// whether the persisted scope fields are valid.
func seedApprovalForStrictReopen(t *testing.T, bucket *storage.Bucket, record approvalRecord, scope map[string]string) error {
	t.Helper()
	key := []any{record.ID}
	if err := bucket.PutRecord("approvals", key, record); err != nil || len(scope) == 0 {
		return err
	}
	raw, _, err := bucket.Get("approvals", key)
	if err != nil {
		return err
	}
	var row map[string]any
	if err := json.Unmarshal(raw, &row); err != nil {
		return err
	}
	for field, value := range scope {
		row[field] = value
	}
	return bucket.Put("approvals", key, marshal(t, row))
}

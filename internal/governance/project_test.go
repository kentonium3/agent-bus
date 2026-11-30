package governance

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestConfigureAndConsumeApproval(t *testing.T) {
	store := tempStore(t, Families(), nil)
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
	approvals := []approvalRecord{
		{ID: "p-" + strings.Repeat("1", 26), BoundTo: "j-" + strings.Repeat("1", 26), State: "approved"},
		{ID: "p-" + strings.Repeat("2", 26), BoundTo: "j-" + strings.Repeat("2", 26), State: "approved", Project: "example-project", Role: "lead"},
		{ID: "p-" + strings.Repeat("3", 26), BoundTo: "j-" + strings.Repeat("3", 26), State: "consumed", Project: "example-project", Role: "worker"},
	}
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families,
		func(store *storage.Store, tx *storage.Tx) error {
			bucket := store.Owner("governance").In(tx)
			for _, record := range approvals {
				record.Kind, record.ApprovedBy, record.ApprovedAt = "intent", bearer, contract.FormatTime(sampleTime)
				if err := bucket.PutRecord("approvals", []any{record.ID}, record); err != nil {
					return err
				}
			}
			return nil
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
	service := New(reopened.Owner("governance"), nil, Deps{})
	if err := reopened.View(func(tx *storage.Tx) error {
		for _, want := range approvals {
			got, exists, err := service.Approval(tx, want.BoundTo)
			if err != nil {
				return err
			}
			if !exists || got.ID != want.ID || got.State != want.State || got.Project != want.Project || got.Role != want.Role {
				t.Errorf("approval %s: got %+v, want state %s and scope %q/%q", want.ID, got, want.State, want.Project, want.Role)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

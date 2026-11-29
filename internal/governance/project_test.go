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
	intent := core.IntentView{ID: intentID, State: "awaiting_acknowledgement"}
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
			return intent, nil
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
	invoke(t, store, "project.configure", service.configure, req, contract.CodeNotFound, false)
	present = true
	invoke(t, store, "project.configure", service.configure, req, contract.CodeStateConflict, false)
	intent.State = "awaiting_approval"
	first = invoke(t, store, "project.configure", service.configure, req, contract.CodeOK, true)
	again = invoke(t, store, "project.configure", service.configure, req, contract.CodeUnchanged, false)
	if moves != 1 || !reflect.DeepEqual(first.Data, again.Data) {
		t.Fatal("approval moved twice or the view changed")
	}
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
		if err == nil && (!exists || got.ID != approvalID || got.State != "consumed" || got.ApprovedBy != "c-"+strings.Repeat("0", 26)) {
			t.Errorf("unexpected approval: %+v", got)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

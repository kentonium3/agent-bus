package governance

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

type fakeWorkspaceIntents struct {
	intents map[string]WorkspaceIntent
	calls   int
}

func (f *fakeWorkspaceIntents) WorkspaceIntent(_ *storage.Tx, project, id string) (WorkspaceIntent, bool, error) {
	intent, ok := f.intents[id]
	return intent, ok && project == intent.Intent.Scope.Project, nil
}

func (f *fakeWorkspaceIntents) ApproveWorkspace(_ *storage.Tx, _, id, _ string) (core.IntentView, error) {
	f.calls++
	intent := f.intents[id]
	intent.Intent.State = "awaiting_acknowledgement"
	f.intents[id] = intent
	return intent.Intent, nil
}

func TestWorkspaceMappingBindsAuthenticatedBase(t *testing.T) {
	const project, ref = "example-project", "example-workspace"
	scope := &core.IntentScope{Project: project, Role: "worker"}
	id, other, missing := "j-"+strings.Repeat("1", 26), "j-"+strings.Repeat("2", 26), "j-"+strings.Repeat("3", 26)
	// Both base principals can present the same machine label. Membership's
	// intent view supplies only the authenticated base and workspace reference.
	base, peer := "c-"+strings.Repeat("1", 26), "c-"+strings.Repeat("2", 26)
	intents := &fakeWorkspaceIntents{intents: map[string]WorkspaceIntent{
		id:    {Intent: core.IntentView{ID: id, State: "choosing_workspace", Scope: scope}, Base: base, Reference: ref},
		other: {Intent: core.IntentView{ID: other, State: "choosing_workspace", Scope: scope}, Base: peer},
	}}
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{WorkspaceIntents: intents})
	approve := func(intent string, code contract.Code, writes bool) contract.Result {
		t.Helper()
		return invoke(t, store, "project.configure", service.configure,
			map[string]any{"action": "approve_workspace", "project": project, "intent": intent}, code, writes)
	}
	approve(missing, contract.CodeNotFound, false)
	approve(other, contract.CodeStateConflict, false)
	result := approve(id, contract.CodeOK, true).Data.(map[string]any)
	mapping := result["approval"].(map[string]any)["id"]
	if mapping == "" || result["intent"].(core.IntentView).State != "awaiting_acknowledgement" || intents.calls != 1 {
		t.Fatalf("workspace approval = %+v, calls=%d", result, intents.calls)
	}
	approve(id, contract.CodeStateConflict, false)

	if mapping, exists, err := service.ResolveWorkspace(nil, id, base, project, ""); err != nil || exists || mapping != "" {
		t.Fatalf("omitted-reference lookup = %q, %v, %v", mapping, exists, err)
	}
	err := store.Update(func(tx *storage.Tx) error {
		for _, tc := range []struct {
			reference string
			want      bool
		}{
			{ref, true},
			{"example-other", false},
			{"", false},
		} {
			got, exists, err := service.ResolveWorkspace(tx, other, base, project, tc.reference)
			if err != nil || exists != tc.want || exists && got != mapping {
				t.Fatalf("mapping for %+v: id=%q, exists=%v, err=%v", tc, got, exists, err)
			}
		}
		if _, exists, err := service.Approval(tx, id); err != nil || exists {
			t.Fatalf("workspace mapping was exposed as a mint approval: exists=%v, err=%v", exists, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, scope := range []struct{ base, project string }{
		{peer, project},
		{base, "other-project"},
	} {
		err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(sampleTime)
			tx.Change(storage.Change{By: "command", Name: "session.join"})
			got, exists, err := service.ResolveWorkspace(tx, other, scope.base, scope.project, ref)
			if err != nil || !exists || got == "" || got == mapping {
				t.Fatalf("first use for %+v: id=%q, exists=%v, err=%v", scope, got, exists, err)
			}
			raw, found, err := service.owned.In(tx).Get("approvals", []any{got})
			if err != nil {
				return err
			}
			if !found {
				t.Fatalf("first-use approval %q missing", got)
			}
			var record approvalRecord
			if err := json.Unmarshal(raw, &record); err != nil {
				return err
			}
			if record.Kind != "workspace_mapping" || record.ApprovedBy != "first_use" ||
				record.State != "approved" || record.BoundTo != other || record.Base != scope.base ||
				record.Project != scope.project || record.Reference != ref || record.ApprovedAt != contract.FormatTime(sampleTime) {
				t.Fatalf("first-use approval = %+v", record)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

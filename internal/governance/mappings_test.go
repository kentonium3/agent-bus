package governance

import (
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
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
	store := tempStore(t, Families(), nil)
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

	if mapping, exists, err := service.MappedWorkspace(nil, base, project, ""); err != nil || exists || mapping != "" {
		t.Fatalf("omitted-reference lookup = %q, %v, %v", mapping, exists, err)
	}
	err := store.View(func(tx *storage.Tx) error {
		for _, tc := range []struct {
			base, project, reference string
			want                     bool
		}{
			{base, project, ref, true},
			{base, project, ref, true},
			{base, project, "example-other", false},
			{peer, project, ref, false},
			{base, project, "", false},
			{base, "example-other", ref, false},
		} {
			got, exists, err := service.MappedWorkspace(tx, tc.base, tc.project, tc.reference)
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
}

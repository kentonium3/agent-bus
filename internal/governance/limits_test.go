package governance

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// Risk: the limits read sorts roles by name where the policy orders them,
// drops a project that has no policy yet, or shows a value without its real
// source (FR-009, post-plan r1 finding 13). The projects and roles a settings
// file alone names are left out: the settings check reports those.
func TestLimitsFollowThePolicyOrder(t *testing.T) {
	const bare = "example-bare"
	limit := 3
	settings := settingstest.Of(t, adminsettings.File{Projects: map[string]adminsettings.Project{
		settingsProject:     {SeatMaximum: &limit, RoleLimits: map[string]int{"worker": 7, "example-unpublished": 2}},
		"example-file-only": {SeatMaximum: &limit},
	}})
	store := storagetest.TempStore(t, Families(), nil)
	// The export compiler sorts roles by name today, so the stored policy is
	// reversed here: only then does policy order differ from the alphabet.
	source := &fakeSource{Source: SpecKittyExport{}, CompileFunc: func(export json.RawMessage) (Compiled, error) {
		compiled, err := SpecKittyExport{}.Compile(export)
		var policy map[string]any
		if err == nil {
			err = json.Unmarshal(compiled.Policy, &policy)
		}
		if err == nil {
			slices.Reverse(policy["roles"].([]any))
			compiled.Policy, err = contract.Canonical(policy)
		}
		return compiled, err
	}}
	service := New(store.Owner("governance"), nil, Deps{Source: source, Settings: settings})
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": settingsProject}, contract.CodeOK, true)
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": bare}, contract.CodeOK, true)
	export := map[string]any{"schema_version": 3, "source": map[string]string{"name": "spec-kitty", "revision": "1"}, "project": settingsProject,
		"roles": []PolicyRole{
			{Role: "lead", Instructions: "Example lead instructions.", Grants: []string{"send"}},
			{Role: "worker", Instructions: "Example worker instructions.", Grants: []string{"send"}},
		}}
	raw := marshal(t, export)
	invoke(t, store, "governance.publish", service.publish, map[string]any{"export": json.RawMessage(raw), "approved_digest": compile(t, raw).ProjectDigest, "expected_revision": 0}, contract.CodeOK, true)

	operation := service.limitsOp()
	if operation.Name != "project.limits" || operation.Method != http.MethodGet || operation.Bearers != op.Operator || !operation.PureRead || operation.Owner != "governance" {
		t.Fatalf("operation = %+v", operation)
	}
	shapetest.AssertMatches(t, operation.Shape, "urn:agent-bus:contract:op.project.limits.request:1")
	view(t, store, func(tx *storage.Tx) error {
		result, err := operation.Handle(&op.Call{Tx: tx, Now: sampleTime})
		if err != nil || result.Code != contract.CodeOK {
			t.Fatalf("limits = %+v, %v", result, err)
		}
		const want = `{"projects":[` +
			`{"project":"example-bare","seat_maximum":{"value":null,"source":"built_in"},"roles":[]},` +
			`{"project":"example-project","seat_maximum":{"value":3,"source":"projects"},"roles":[` +
			`{"role":"worker","limit":7,"source":"projects"},{"role":"lead","limit":1,"source":"built_in"}]}]}`
		if got := string(marshal(t, result.Data)); got != want {
			t.Errorf("limits:\n got %s\nwant %s", got, want)
		}
		return nil
	})
}

package governance

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestConfigureProgram(t *testing.T) {
	store := tempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{})
	var operation op.Op
	for _, candidate := range service.Ops() {
		if candidate.Name == "program.configure" {
			operation = candidate
			break
		}
	}
	if operation.Method != http.MethodPost || operation.Bearers != op.Operator || operation.Policy(nil, op.Principal{}).Key != op.KeyFromHeader {
		t.Fatalf("program.configure is not a keyed operator POST")
	}

	const project = "example-project"
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": project}, contract.CodeOK, true)
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": "example-other"}, contract.CodeOK, true)
	body := map[string]any{
		"schema_version": 1, "program": "project", "projects": []string{"example-other", project},
		"directives": []string{"Example directive."},
	}
	var calls int
	service.SetAcknowledgements(fakeAcknowledgements(func(tx *storage.Tx, gotProject, scope string, digests map[string]string, at time.Time) ([]string, error) {
		calls++
		if (gotProject != project && gotProject != "example-other") || scope != "program:project" || at != sampleTime {
			t.Fatalf("unexpected staleness scope %q for %q at %v", scope, gotProject, at)
		}
		view, ok, err := service.Program(tx, "project")
		if err != nil || !ok || view.Revision != 2 || digests[scope] != view.Digest {
			t.Fatalf("staleness digest=%v, program=%+v, exists=%v, err=%v", digests, view, ok, err)
		}
		return nil, nil
	}))
	run := func(want contract.Code, writes bool) contract.Result {
		t.Helper()
		if _, refusal := contract.Decode(marshal(t, body), operation.Shape); refusal != nil {
			t.Fatal(refusal)
		}
		return invoke(t, store, operation.Name, operation.Handle, body, want, writes)
	}

	first := run(contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	if first.Revision != 1 || first.Digest == "" || !reflect.DeepEqual(first.Projects, []string{"example-other", project}) {
		t.Fatalf("first program = %+v", first)
	}
	body["projects"] = []string{project, "example-other"}
	unchanged := run(contract.CodeUnchanged, false).Data.(map[string]any)["program"].(ProgramView)
	if !reflect.DeepEqual(unchanged, first) || calls != 0 {
		t.Fatalf("unchanged program = %+v, staleness calls = %d", unchanged, calls)
	}
	body["projects"] = []string{"example-missing"}
	run(contract.CodeNotFound, false)
	body["projects"] = []string{project, "example-other"}
	body["directives"] = []string{"Updated example directive."}
	changed := run(contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	if changed.Revision != 2 || changed.Digest == first.Digest || calls != 2 {
		t.Fatalf("updated program = %+v, staleness calls = %d", changed, calls)
	}
}

package governance

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func fixtureExport(t testing.TB) json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile("../../docs/design/slice-1-contracts/vectors/fixtures/project.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Steps []struct {
			HTTP struct {
				Path string
				Body struct{ Export json.RawMessage }
			}
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, step := range fixture.Steps {
		if step.HTTP.Path == "/v1/governance/plan" {
			return step.HTTP.Body.Export
		}
	}
	t.Fatal("fixture has no plan export")
	return nil
}

func TestCompileDuplicateRole(t *testing.T) {
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	policy.Roles[1].Role = policy.Roles[0].Role
	_, err := (SpecKittyExport{}).Compile(marshal(t, policy))
	refusal, ok := err.(*contract.Refusal)
	want := map[string]any{"pointer": "/export/roles/1/role", "reason": "format"}
	if !ok || refusal.Code != contract.CodeRequestInvalid || !reflect.DeepEqual(refusal.Data, want) {
		t.Fatalf("expected %v, got %+v", want, err)
	}
}

func marshal(t testing.TB, v any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func compile(t testing.TB, raw json.RawMessage) Compiled {
	t.Helper()
	compiled, err := (SpecKittyExport{}).Compile(raw)
	if err != nil {
		t.Fatal(err)
	}
	return compiled
}

func TestExportV2RoundTrip(t *testing.T) {
	raw := fixtureExport(t)
	v1 := compile(t, raw)
	var export map[string]any
	if err := json.Unmarshal(raw, &export); err != nil {
		t.Fatal(err)
	}
	export["schema_version"] = 2
	emptyV2 := compile(t, marshal(t, export))
	if emptyV2.ProjectDigest == v1.ProjectDigest {
		t.Fatal("schema version did not affect the digest")
	}
	exceptions := []any{map[string]any{
		"name": "example-exception", "scope": "role:worker", "valid_until": "2000-01-01T00:01:00.000Z",
		"rule": map[string]any{"effect": "allow", "grant": "assign"},
	}}
	export["exceptions"] = exceptions
	export["programs"] = []any{map[string]any{"program": "example-program", "directives": []string{"Example directive."}}}
	raw = marshal(t, export)
	compiled := compile(t, raw)
	if compiled.ProjectDigest == emptyV2.ProjectDigest {
		t.Fatal("exceptions and program directives did not affect the digest")
	}

	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": compiled.Project}, contract.CodeOK, true)
	invoke(t, store, "governance.publish", service.publish, publicationRequest{Export: raw, ApprovedDigest: compiled.ProjectDigest}, contract.CodeOK, true)
	if err := store.View(func(tx *storage.Tx) error {
		record, _, exists, err := service.currentPolicy(tx, compiled.Project)
		if err != nil || !exists || record.ProjectDigest != compiled.ProjectDigest || !bytes.Equal(record.Policy, compiled.Policy) {
			t.Fatalf("stored policy = %+v, exists=%v, err=%v", record, exists, err)
		}
		var stored map[string]any
		if err := json.Unmarshal(record.Policy, &stored); err != nil {
			return err
		}
		for _, field := range []string{"schema_version", "exceptions", "programs"} {
			if !bytes.Equal(marshal(t, stored[field]), marshal(t, export[field])) {
				t.Errorf("stored %s = %v, want %v", field, stored[field], export[field])
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func invalidExpiryExport(t *testing.T) policyExport {
	t.Helper()
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	policy.Version = 2
	policy.Exceptions = []policyException{
		{Name: "valid", Scope: "role:worker", Rule: exceptionRuleData{"send", "allow"}, ValidUntil: "2024-02-29T00:00:00.000Z"},
		{Name: "invalid", Scope: "role:worker", Rule: exceptionRuleData{"send", "deny"}, ValidUntil: "2026-02-30T00:00:00.000Z"},
	}
	return policy
}

func TestCompileInvalidExceptionExpiry(t *testing.T) {
	policy := invalidExpiryExport(t)
	_, err := (SpecKittyExport{}).Compile(marshal(t, policy))
	refusal, ok := err.(*contract.Refusal)
	want := map[string]any{"pointer": "/export/exceptions/1/valid_until", "reason": "format"}
	if !ok || refusal.Code != contract.CodeRequestInvalid || !reflect.DeepEqual(refusal.Data, want) {
		t.Fatalf("expected %v, got %+v", want, err)
	}
}

// handWrittenExport is a version-2 export written by hand: a free source name,
// no tool provenance, and the given repo pointers.
func handWrittenExport(t testing.TB, repos ...map[string]any) map[string]any {
	t.Helper()
	var export map[string]any
	if err := json.Unmarshal(fixtureExport(t), &export); err != nil {
		t.Fatal(err)
	}
	export["schema_version"] = 2
	export["source"] = map[string]any{"name": "written-by-hand", "revision": "1"}
	if repos != nil {
		export["repos"] = repos
	}
	return export
}

// Risk guarded (FR-012, C-8, quickstart 16): a hand-written repo list is
// dropped, stored unsorted, or admits an entry that would mislead `seat add`
// (a repeated repo, a path that leaves the repo, a copied repo fact).
func TestReposHandWrittenExport(t *testing.T) {
	alpha := map[string]any{"repo": "example-org/alpha", "agents_md": "docs/AGENTS.md", "charter": ".kittify/charter/charter.md"}
	zeta := map[string]any{"repo": "example-org/zeta", "agents_md": "AGENTS.md"}
	compiled := compile(t, marshal(t, handWrittenExport(t, zeta, alpha)))
	var stored struct {
		Source ExportSource
		Repos  json.RawMessage
	}
	if err := json.Unmarshal(compiled.Policy, &stored); err != nil {
		t.Fatal(err)
	}
	const want = `[{"agents_md":"docs/AGENTS.md","charter":".kittify/charter/charter.md","repo":"example-org/alpha"},{"agents_md":"AGENTS.md","repo":"example-org/zeta"}]`
	if string(stored.Repos) != want || stored.Source != (ExportSource{Name: "written-by-hand", Revision: "1"}) {
		t.Fatalf("compiled source %+v, repos %s, want %s", stored.Source, stored.Repos, want)
	}
	for _, tc := range []struct {
		name            string
		repos           []map[string]any
		pointer, reason string
	}{
		{"repeated repo", []map[string]any{zeta, {"repo": "example-org/zeta", "agents_md": "other/AGENTS.md"}}, "/export/repos/1/repo", "format"},
		// The shape's uniqueness rule answers first when the whole entry repeats.
		{"repeated entry", []map[string]any{zeta, zeta}, "/export/repos/1", "duplicate_item"},
		{"parent segment", []map[string]any{{"repo": "example-org/zeta", "agents_md": "../AGENTS.md"}}, "/export/repos/0/agents_md", "format"},
		{"parent segment in charter", []map[string]any{{"repo": "example-org/zeta", "agents_md": "AGENTS.md", "charter": "docs/../../charter.md"}}, "/export/repos/0/charter", "format"},
		{"copied repo fact", []map[string]any{{"repo": "example-org/zeta", "agents_md": "AGENTS.md", "default_branch": "main"}}, "/export/repos/0", "unknown_member"},
	} {
		_, err := (SpecKittyExport{}).Compile(marshal(t, handWrittenExport(t, tc.repos...)))
		refusal, ok := err.(*contract.Refusal)
		wantData := map[string]any{"pointer": tc.pointer, "reason": tc.reason}
		if !ok || refusal.Code != contract.CodeRequestInvalid || !reflect.DeepEqual(refusal.Data, wantData) {
			t.Errorf("%s: expected %v, got %+v", tc.name, wantData, err)
		}
	}
}

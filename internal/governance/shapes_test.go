package governance

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestProgramRoleFilterRejectsAmbiguousOrForeignProjects(t *testing.T) {
	for _, tc := range []struct {
		name, project, pointer string
	}{
		{"duplicate project could override the intended roles", "example-project", "/role_filter/1/project"},
		{"foreign project has no program membership", "example-other", "/role_filter/1/project"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := map[string]any{
				"schema_version": 1, "program": "example-program", "projects": []string{"example-project"}, "directives": []string{},
				"role_filter": []RoleFilterEntry{{Project: "example-project", Roles: []string{"lead"}}, {Project: tc.project, Roles: []string{"worker"}}},
			}
			_, refusal := contract.Decode(marshal(t, body), programConfigureShape)
			want := map[string]any{"pointer": tc.pointer, "reason": "format"}
			if refusal == nil || refusal.Code != contract.CodeRequestInvalid || !reflect.DeepEqual(refusal.Data, want) {
				t.Fatalf("refusal = %#v, want request_invalid with %v", refusal, want)
			}
		})
	}
}

func TestShapeConformance(t *testing.T) {
	shapes := map[string]*contract.Shape{
		"input.governance-export:1":       exportShape,
		"op.governance.plan.request:1":    planShape,
		"op.governance.publish.request:1": publishShape,
		"op.project.configure.request:1":  configureShape,
		"op.program.configure.request:1":  programConfigureShape,
		"op.governance.inspect.request:1": inspectShape,
		"op.governance.status.request:1":  statusShape,
	}
	for name, shape := range shapes {
		if name == "input.governance-export:1" {
			continue
		}
		t.Run(name, func(t *testing.T) { shapetest.AssertMatches(t, shape, "urn:agent-bus:contract:"+name) })
	}
	t.Run("export and store", func(t *testing.T) {
		const prefix = "urn:agent-bus:contract:"
		export := fixtureExport(t)
		compiled := compile(t, export)
		steps := []any{shapeExample(prefix+"input.governance-export:1", export)}
		var exportV2 map[string]any
		if err := json.Unmarshal(export, &exportV2); err != nil {
			t.Fatal(err)
		}
		stamp := contract.FormatTime(sampleTime)
		const configureSchema = prefix + "op.project.configure.request:1"
		approve := map[string]any{"schema_version": 1, "action": "approve_intent", "project": compiled.Project,
			"intent": "j-" + strings.Repeat("0", 26), "role": "lead"}
		steps = append(steps, shapeExample(configureSchema, approve))
		createWithRole := maps.Clone(approve)
		createWithRole["action"] = "create"
		delete(createWithRole, "intent")
		workspaceWithRole := maps.Clone(approve)
		workspaceWithRole["action"] = "approve_workspace"
		steps = append(steps, shapeExample(configureSchema, createWithRole), shapeExample(configureSchema, workspaceWithRole))
		exception := map[string]any{"scope": "role:lead", "name": "example-rule", "valid_until": stamp,
			"rule": map[string]string{"grant": "send", "effect": "deny"}}
		exportV2["schema_version"] = 2
		exportV2["exceptions"] = []any{exception}
		exportV2["programs"] = []any{map[string]any{"program": "example-program", "directives": []string{"Example directive."}}}
		steps = append(steps, shapeExample(prefix+"input.governance-export:2", exportV2))
		shapes["input.governance-export:2"] = exportShape
		fields := map[string]map[string]any{
			"projects":   {"enabled": true},
			"roles":      {"project": compiled.Project, "role": compiled.Roles[0]},
			"policies":   {"project": compiled.Project, "project_digest": compiled.ProjectDigest, "roles": compiled.RoleDigests, "policy": export},
			"approvals":  {"kind": "intent", "bound_to": "j-" + strings.Repeat("0", 26), "approved_by": "c-" + strings.Repeat("0", 26), "approved_at": contract.FormatTime(sampleTime), "state": "approved"},
			"programs":   {"projects": []string{compiled.Project}, "directives": []string{"Example directive."}, "digest": compiled.ProjectDigest},
			"exceptions": maps.Clone(exception),
		}
		for _, family := range Families() {
			name := strings.TrimPrefix(family.Name, "governance/")
			suffix := "store.governance." + name + ":1"
			shapes[suffix] = family.Shape
			example := fields[name]
			if family.Kind == storage.Index {
				example = map[string]any{"schema_version": 1, "target": 1}
			} else {
				example["schema_version"] = 1
				example["id"] = "example"
				example["revision"] = 1
				example["generation"] = 1
				example["created_at"] = contract.FormatTime(sampleTime)
				example["updated_at"] = contract.FormatTime(sampleTime)
				example["last_change"] = storage.Change{By: "command", Name: "project.configure"}
			}
			steps = append(steps, shapeExample(prefix+suffix, example))
			switch name {
			case "policies":
				policyV2 := maps.Clone(example)
				policyV2["policy"] = exportV2
				steps = append(steps, shapeExample(prefix+suffix, policyV2))
			case "approvals":
				steps = append(steps, approvalShapeExamples(t, family.Shape, prefix+suffix, example)...)
			}
		}
		useShapeExamples(t, steps)
		t.Run("scoped configure", func(t *testing.T) { shapetest.AssertMatches(t, configureShape, configureSchema) })
		for name, shape := range shapes {
			if strings.HasPrefix(name, "op.") {
				continue
			}
			t.Run(name, func(t *testing.T) { shapetest.AssertMatches(t, shape, prefix+name) })
		}
	})
}

func approvalShapeExamples(t *testing.T, shape *contract.Shape, schema string, legacy map[string]any) []any {
	t.Helper()
	var steps []any
	for _, state := range []string{"approved", "consumed"} {
		for _, form := range []struct {
			name    string
			fields  map[string]any
			invalid bool
		}{
			{name: "legacy"},
			{name: "scoped", fields: map[string]any{"project": "example-project", "role": "lead"}},
			{name: "project only", fields: map[string]any{"project": "example-project"}, invalid: true},
			{name: "role only", fields: map[string]any{"role": "lead"}, invalid: true},
			{name: "base on intent", fields: map[string]any{"base": "c-" + strings.Repeat("1", 26)}, invalid: true},
			{name: "workspace reference on intent", fields: map[string]any{"workspace_ref": "example-workspace"}, invalid: true},
		} {
			example := maps.Clone(legacy)
			example["state"] = state
			maps.Copy(example, form.fields)
			_, refusal := contract.Decode(marshal(t, example), shape)
			if (refusal != nil) != form.invalid || refusal != nil && refusal.Code != contract.CodeRequestInvalid {
				t.Errorf("%s %s: unexpected refusal %v", state, form.name, refusal)
			}
			steps = append(steps, shapeExample(schema, example))
		}
	}
	mapping := maps.Clone(legacy)
	mapping["kind"] = "workspace_mapping"
	mapping["base"] = "c-" + strings.Repeat("1", 26)
	mapping["project"] = "example-project"
	mapping["workspace_ref"] = "example-workspace"
	if _, refusal := contract.Decode(marshal(t, mapping), shape); refusal != nil {
		t.Errorf("workspace mapping: %v", refusal)
	}
	mappingWithRole := maps.Clone(mapping)
	mappingWithRole["role"] = "lead"
	if _, refusal := contract.Decode(marshal(t, mappingWithRole), shape); refusal == nil || refusal.Code != contract.CodeRequestInvalid {
		t.Errorf("expected workspace mapping with role to be refused, got %v", refusal)
	}
	return append(steps, shapeExample(schema, mapping), shapeExample(schema, mappingWithRole))
}

func TestConfigureBranchRefusals(t *testing.T) {
	intent := "j-" + strings.Repeat("0", 26)
	for _, tc := range []struct{ body, pointer, reason string }{
		{`{"schema_version":1,"action":"create","project":"example-project","intent":"` + intent + `"}`, "", "unknown_member"},
		{`{"schema_version":1,"action":"approve_intent","project":"example-project"}`, "/intent", "missing"},
		{`{"schema_version":1,"action":"approve_intent","project":"example-project","intent":"` + intent + `"}`, "/role", "missing"},
		{`{"schema_version":1,"action":"create","project":"example-project","role":"lead"}`, "", "unknown_member"},
		{`{"schema_version":1,"action":"approve_workspace","project":"example-project","intent":"` + intent + `","role":"lead"}`, "", "unknown_member"},
	} {
		_, refusal := contract.Decode([]byte(tc.body), configureShape)
		if refusal == nil || refusal.Code != contract.CodeRequestInvalid || !reflect.DeepEqual(refusal.Data, map[string]any{"pointer": tc.pointer, "reason": tc.reason}) {
			t.Fatalf("expected %q at %q, got %+v", tc.reason, tc.pointer, refusal)
		}
	}
	body := map[string]any{"schema_version": 1, "action": "approve_intent", "project": "example-project", "intent": intent, "role": "lead"}
	if _, refusal := contract.Decode(marshal(t, body), configureShape); refusal != nil {
		t.Fatalf("scoped approval refused: %v", refusal)
	}
}

// The matcher requires annotated examples. Supply the missing ones in a
// temporary module tree that uses the frozen schemas.
func useShapeExamples(t *testing.T, steps []any) {
	t.Helper()
	root := t.TempDir()
	contracts := filepath.Join(root, "docs", "design", "slice-1-contracts")
	if err := os.MkdirAll(filepath.Join(contracts, "vectors"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(contracts, "schemas"), os.DirFS("../../docs/design/slice-1-contracts/schemas")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.test"), 0600); err != nil {
		t.Fatal(err)
	}
	fixture := map[string]any{"fixture": "wp04-shapes", "steps": steps}
	if err := os.WriteFile(filepath.Join(contracts, "vectors", "examples.json"), marshal(t, fixture), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
}

func shapeExample(schema string, body any) any {
	return map[string]any{"expect": map[string]any{"schema": schema, "body": body}}
}

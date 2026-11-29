package governance

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestShapeConformance(t *testing.T) {
	shapes := map[string]*contract.Shape{
		"input.governance-export:1":       exportShape,
		"op.governance.plan.request:1":    planShape,
		"op.governance.publish.request:1": publishShape,
		"op.project.configure.request:1":  configureShape,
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
		fields := map[string]map[string]any{
			"projects":  {"enabled": true},
			"roles":     {"project": compiled.Project, "role": compiled.Roles[0]},
			"policies":  {"project": compiled.Project, "project_digest": compiled.ProjectDigest, "roles": compiled.RoleDigests, "policy": export},
			"approvals": {"kind": "intent", "bound_to": "j-" + strings.Repeat("0", 26), "approved_by": "c-" + strings.Repeat("0", 26), "approved_at": contract.FormatTime(sampleTime), "state": "approved"},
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
		}
		useShapeExamples(t, steps)
		for name, shape := range shapes {
			if strings.HasPrefix(name, "op.") {
				continue
			}
			t.Run(name, func(t *testing.T) { shapetest.AssertMatches(t, shape, prefix+name) })
		}
	})
}

func TestConfigureBranchRefusals(t *testing.T) {
	for _, tc := range []struct{ body, pointer, reason string }{
		{`{"schema_version":1,"action":"create","project":"example-project","intent":"j-` + strings.Repeat("0", 26) + `"}`, "", "unknown_member"},
		{`{"schema_version":1,"action":"approve_intent","project":"example-project"}`, "/intent", "missing"},
	} {
		_, refusal := contract.Decode([]byte(tc.body), configureShape)
		if refusal == nil || refusal.Code != contract.CodeRequestInvalid || !reflect.DeepEqual(refusal.Data, map[string]any{"pointer": tc.pointer, "reason": tc.reason}) {
			t.Fatalf("expected %q at %q, got %+v", tc.reason, tc.pointer, refusal)
		}
	}
}

// The matcher requires annotated examples. Supply the missing ones in a
// temporary module tree that uses the frozen schemas.
func useShapeExamples(t *testing.T, steps []any) {
	t.Helper()
	root := t.TempDir()
	contracts := filepath.Join(root, "docs", "design", "slice-1-contracts")
	fixtures := filepath.Join(contracts, "vectors", "fixtures")
	if err := os.MkdirAll(fixtures, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(contracts, "schemas"), os.DirFS("../../docs/design/slice-1-contracts/schemas")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.test"), 0600); err != nil {
		t.Fatal(err)
	}
	fixture := map[string]any{"fixture": "wp04-shapes", "steps": steps}
	if err := os.WriteFile(filepath.Join(fixtures, "examples.json"), marshal(t, fixture), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
}

func shapeExample(schema string, body any) any {
	return map[string]any{"store": map[string]any{"records": []map[string]any{
		{"schema": schema, "body": body},
	}}}
}

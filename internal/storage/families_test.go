package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
)

func projectFamily() Family {
	return Family{"governance/projects", Record, recordShape(member("enabled", &contract.Shape{Kind: contract.Boolean}))}
}

func indexShape(target *contract.Shape) *contract.Shape {
	shape := &contract.Shape{Kind: contract.ObjectKind, Version: true}
	if target != nil {
		shape.Members = []contract.Member{member("target", target)}
	}
	return shape
}

func TestFamilyRegistration(t *testing.T) {
	project := projectFamily()
	for _, tc := range []struct {
		name     string
		families []Family
	}{
		{"unknown owner", []Family{{"example/projects", Record, project.Shape}}},
		{"unknown layout", []Family{{"governance/example", Record, project.Shape}}},
		{"duplicate", []Family{project, project}},
		{"duplicate built-in", []Family{{"storage/meta", Record, metaShape}}},
		{"missing shape", []Family{{"governance/projects", Record, nil}}},
		{"unknown kind", []Family{{"governance/projects", FamilyKind(9), project.Shape}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := newStore(tc.families); err == nil {
				t.Fatal("invalid family registration accepted")
			}
		})
	}
}

func TestStorageShapesMatchSchemas(t *testing.T) {
	shapetest.AssertMatches(t, retryShape, "urn:agent-bus:contract:store.storage.retry_keys:1")

	common := `"schema_version":1,"id":"example","revision":1,"generation":1,` +
		`"created_at":"2000-01-01T00:00:00.000Z","updated_at":"2000-01-01T00:00:00.000Z",` +
		`"last_change":{"by":"command","name":"controller.configure","actor":null}`
	assertShapesWithExamples(t,
		shapeExample{"storage.meta", metaShape, `{` + common + `,"format_version":3,"identity_epoch":1,"hat":"example","bus_origin":"https://bus.example.test"}`},
		shapeExample{"storage.migrations", migrationShape, `{` + common +
			`,"from_version":0,"to_version":1,"snapshot":"example","generation_before":0,"generation_after":1,` +
			`"started_at":"2000-01-01T00:00:00.000Z","finished_at":null,"result":"applied"}`},
	)
}

type shapeExample struct {
	family string
	shape  *contract.Shape
	body   string
}

// AssertMatches requires vector instances. Supply test-local examples for
// schemas with no annotated records in the frozen vectors.
func assertShapesWithExamples(t *testing.T, examples ...shapeExample) {
	t.Helper()
	source := filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas")
	root := t.TempDir()
	dest := filepath.Join(root, "docs", "design", "slice-1-contracts")
	mustOK(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.test/storage-fixture\n"), 0600))
	mustOK(t, os.CopyFS(filepath.Join(dest, "schemas"), os.DirFS(source)))
	vectors := filepath.Join(dest, "vectors")
	mustOK(t, os.MkdirAll(vectors, 0700))

	type exampleRecord struct {
		Schema string          `json:"schema"`
		Body   json.RawMessage `json:"body"`
	}
	records := make([]exampleRecord, 0, len(examples))
	for _, example := range examples {
		records = append(records, exampleRecord{"urn:agent-bus:contract:store." + example.family + ":1", json.RawMessage(example.body)})
	}
	doc, err := json.Marshal(map[string]any{
		"fixture": "storage-shapes",
		"steps":   []any{map[string]any{"store": map[string]any{"records": records}}},
	})
	mustOK(t, err)
	mustOK(t, os.WriteFile(filepath.Join(vectors, "storage.json"), doc, 0600))
	t.Chdir(root)
	for i, example := range examples {
		t.Run(example.family, func(t *testing.T) {
			shapetest.AssertMatches(t, example.shape, records[i].Schema)
		})
	}
}

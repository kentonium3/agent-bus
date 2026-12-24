package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
)

func projectFamily() Family {
	return Family{"governance/projects", Record, recordShape(contract.RequiredMember("enabled", &contract.Shape{Kind: contract.Boolean})), false}
}

func indexShape(target *contract.Shape) *contract.Shape {
	shape := &contract.Shape{Kind: contract.ObjectKind, Version: true}
	if target != nil {
		shape.Members = []contract.Member{contract.RequiredMember("target", target)}
	}
	return shape
}

func TestFamilyRegistration(t *testing.T) {
	project := projectFamily()
	for _, tc := range []struct {
		name     string
		families []Family
	}{
		{"unknown owner", []Family{{"example/projects", Record, project.Shape, false}}},
		{"unknown layout", []Family{{"governance/example", Record, project.Shape, false}}},
		{"duplicate", []Family{project, project}},
		{"duplicate built-in", []Family{{"storage/meta", Record, metaShape, false}}},
		{"missing shape", []Family{{"governance/projects", Record, nil, false}}},
		{"unknown kind", []Family{{"governance/projects", FamilyKind(9), project.Shape, false}}},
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
		shapeExample{"storage.meta", metaShape, `{` + common + `,"format_version":` + strconv.Itoa(CurrentFormat) + `,"identity_epoch":1,"hat":"example","bus_origin":"https://bus.example.test"}`},
		shapeExample{"storage.migrations", migrationShape, `{` + common +
			`,"from_version":0,"to_version":1,"snapshot":"example","generation_before":0,"generation_after":1,` +
			`"started_at":"2000-01-01T00:00:00.000Z","finished_at":null,"result":"applied"}`},
	)
}

func TestStorageMigrationRecordEnvelope(t *testing.T) {
	_, families, err := newStore(nil)
	mustOK(t, err)
	var shape *contract.Shape
	for _, family := range families {
		if family.Name == "storage/migrations" && family.Kind == Record {
			shape = family.Shape
			break
		}
	}
	if shape == nil {
		t.Fatal("missing registered migration record shape")
	}
	const at = `"2000-01-01T00:00:00.000Z"`
	const base = `{"schema_version":1,"id":"example","revision":1,"generation":1,` +
		`"created_at":` + at + `,"updated_at":` + at + `,"last_change":{"by":"rule","name":"storage.migrate","actor":null},` +
		`"from_version":1,"to_version":2,"snapshot":"example","generation_before":1,"generation_after":2,` +
		`"started_at":` + at + `,"finished_at":null,"result":"applied"}`
	if _, refusal := contract.Decode([]byte(base), shape); refusal != nil {
		t.Fatalf("valid migration envelope refused: %v", refusal)
	}
	for _, tc := range []struct {
		name, old, replacement, pointer, reason string
	}{
		{"version before metadata", `"schema_version":1,"id":"example",`, "", "/schema_version", "missing"},
		{"id before revision", `"id":"example","revision":1,`, "", "/id", "missing"},
		{"generation before creation", `"generation":1,"created_at":` + at + `,`, "", "/generation", "missing"},
		{"metadata before family fields", `"last_change":{"by":"rule","name":"storage.migrate","actor":null},"from_version":1,`, "", "/last_change", "missing"},
		{"family field still required", `"finished_at":null,`, "", "/finished_at", "missing"},
		{"revision overflow", `"revision":1`, `"revision":9223372036854775808`, "/revision", "format"},
		{"generation overflow", `"generation":1`, `"generation":9223372036854775808`, "/generation", "format"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := strings.Replace(base, tc.old, tc.replacement, 1)
			_, refusal := contract.Decode([]byte(raw), shape)
			if refusal == nil {
				t.Fatalf("accepted record, want refusal at %q", tc.pointer)
			}
			data, _ := refusal.Data.(map[string]any)
			if refusal.Code != contract.CodeRequestInvalid || data["pointer"] != tc.pointer || data["reason"] != tc.reason {
				t.Fatalf("got %s with data %v, want request_invalid at %q (%s)", refusal.Code, data, tc.pointer, tc.reason)
			}
		})
	}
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

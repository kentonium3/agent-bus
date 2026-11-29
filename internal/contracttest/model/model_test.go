package model

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestCatalogueWire(t *testing.T) {
	var catalogue Catalogue
	if err := json.Unmarshal([]byte(`{"codes":[{"code":"local","http":null},{"code":"ok","http":[200,201]}]}`), &catalogue); err != nil {
		t.Fatal(err)
	}
	if duplicates := catalogue.IndexCodes(); len(duplicates) != 0 {
		t.Fatalf("duplicates: %v", duplicates)
	}
	local, ok := catalogue.Code("local")
	if !ok || local.HTTP != nil {
		t.Fatal("local code should have a nil HTTP slice")
	}
	success, ok := catalogue.Code("ok")
	if !ok || !slices.Equal(success.HTTP, []int{200, 201}) {
		t.Fatal("expected HTTP statuses 200 and 201")
	}
}

func TestStepWire(t *testing.T) {
	var step Step
	raw := `{"cli":{"actor":"example","argv":["example"]},"label":"local","omit_content_type":true,"expect":{"exit":2,"body":9007199254740993}}`
	if err := json.Unmarshal([]byte(raw), &step); err != nil {
		t.Fatal(err)
	}
	if step.Kind != "cli" || step.Label != "local" || !step.OmitContentType || string(step.Raw) != raw {
		t.Fatal("step kind, label or raw JSON lost during decoding")
	}
	if step.Expect.Exit == nil || *step.Expect.Exit != 2 || string(step.Expect.Body) != "9007199254740993" {
		t.Fatal("expected integer exit status and exact JSON body")
	}
	for _, raw := range []string{`{"cli":{},"http":null}`, `{"note":"example"}`} {
		if err := json.Unmarshal([]byte(raw), &step); err == nil || !strings.Contains(err.Error(), "exactly one kind") {
			t.Fatalf("expected a step kind error, got %v", err)
		}
	}
}

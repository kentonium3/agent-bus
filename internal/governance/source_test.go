package governance

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func fixtureExport(t *testing.T) json.RawMessage {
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

func marshal(t *testing.T, v any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func compile(t *testing.T, raw json.RawMessage) Compiled {
	t.Helper()
	compiled, err := (SpecKittyExport{}).Compile(raw)
	if err != nil {
		t.Fatal(err)
	}
	return compiled
}

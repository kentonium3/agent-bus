package validate

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

func TestSlice5OperatorRefusalShapes(t *testing.T) {
	pkg, findings := load.Load(filepath.Join("..", "..", "..", "docs", "design", "slice-5-contracts"))
	if len(findings) != 0 {
		t.Fatalf("load slice-5 contracts: %v", findings)
	}
	compiler := load.NewCompiler(pkg)
	// WP13 round 3 bounds status retries before busy. The slice-1 envelope
	// defines retry_after_seconds and both CLI connection failures.
	for _, operation := range []string{"controller.status", "controller.snapshot"} {
		for _, tc := range []struct {
			surface string
			code    contract.Code
		}{
			{"op", contract.CodeBusy},
			{"cli", contract.CodeBusy},
			{"cli", contract.CodeBusUnreachable},
			{"cli", contract.CodeCredentialMissing},
		} {
			t.Run(tc.surface+"/"+operation+"/"+string(tc.code), func(t *testing.T) {
				schema, err := compiler.Compile(contractSchema + tc.surface + "." + operation + ".response:1")
				if err != nil {
					t.Fatal(err)
				}
				refusal := contract.Refuse(tc.code)
				if tc.code == contract.CodeBusy {
					refusal.RetryAfter = 1
				}
				var body map[string]any
				if err := json.Unmarshal(contract.RefusalEnvelope(operation, refusal), &body); err != nil {
					t.Fatal(err)
				}
				if err := schema.Validate(body); err != nil {
					t.Errorf("product refusal fails its response schema: %v", err)
				}
				if tc.code == contract.CodeBusy {
					delete(body, "retry_after_seconds")
				} else {
					body["retry_after_seconds"] = 1
				}
				if err := schema.Validate(body); err == nil {
					t.Error("schema accepted invalid retry_after_seconds presence")
				}
			})
		}
	}
}

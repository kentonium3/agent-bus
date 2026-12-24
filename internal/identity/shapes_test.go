package identity

import (
	"encoding/json"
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
	for name, shape := range map[string]*contract.Shape{
		"issue": issueShape, "register": registerShape, "revoke": revokeShape, "renew": renewShape, "list": listShape,
	} {
		t.Run(name, func(t *testing.T) {
			shapetest.AssertMatches(t, shape, "urn:agent-bus:contract:op.identity."+name+".request:1")
		})
	}
	t.Run("store", func(t *testing.T) {
		const current = "2000-01-01T00:00:00.000Z"
		const expiry = "2000-01-01T00:01:00.000Z"
		digest := strings.Repeat("0", 64)
		credentialID := "c-" + strings.Repeat("0", 26)
		schemas := map[string]*contract.Shape{}
		fields := map[string]map[string]any{
			"credentials": {"id": credentialID, "kind": "operator", "subject": credentialID, "hash": digest, "epoch": 1, "capabilities": []string{},
				"audience": audience{Origin: "https://bus.example.test", Hat: "example"}, "issued_at": current, "expires_at": nil, "revoked_at": nil, "renewed_at": expiry},
			"registration_keys":  {"id": "r-" + strings.Repeat("0", 26), "hash": digest, "epoch": 1, "status": "active", "max_registrations": 1, "uses": 0, "expires_at": expiry},
			"credential_by_hash": {"target": credentialID},
			"lockouts":           {"failures": 5, "window_start": current, "until": expiry},
		}
		var steps []any
		for _, family := range Families() {
			schema := "urn:agent-bus:contract:store." + strings.Replace(family.Name, "/", ".", 1) + ":1"
			schemas[schema] = family.Shape
			name := strings.TrimPrefix(family.Name, "identity/")
			example := fields[name]
			example["schema_version"] = 1
			if family.Kind == storage.Record {
				example["revision"] = 1
				example["generation"] = 1
				example["created_at"] = current
				example["updated_at"] = current
				example["last_change"] = storage.Change{By: "command", Name: "identity.issue"}
			}
			steps = append(steps, map[string]any{"expect": map[string]any{"schema": schema, "body": example}})
		}
		useShapeExamples(t, steps)
		for schema, shape := range schemas {
			t.Run(schema, func(t *testing.T) { shapetest.AssertMatches(t, shape, schema) })
		}
	})
}

func TestRevokeBranchRefusals(t *testing.T) {
	for _, tc := range []struct{ body, pointer, reason string }{
		{`{"schema_version":1}`, "/agent", "missing"},
		{`{"schema_version":1,"agent":"a-` + strings.Repeat("0", 26) + `","registration_key":"r-` + strings.Repeat("0", 26) + `"}`, "/registration_key", "not_allowed"},
	} {
		_, refusal := contract.Decode([]byte(tc.body), revokeShape)
		want := map[string]any{"pointer": tc.pointer, "reason": tc.reason}
		if refusal == nil || refusal.Code != contract.CodeRequestInvalid || !reflect.DeepEqual(refusal.Data, want) {
			t.Fatalf("expected %v, got %+v", want, refusal)
		}
	}
}

// The matcher requires annotated examples for store schemas. Keep the
// additional examples local to this test and use the frozen schemas.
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
	raw, err := json.Marshal(map[string]any{"fixture": "wp04-shapes", "steps": steps})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contracts, "vectors", "examples.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
}

// Risk: the store refuses the producer credential the contract adds, so one
// can never be issued, or it admits a kind no reader knows.
func TestCredentialShapeAdmitsAProducer(t *testing.T) {
	const fields = `{"schema_version":1,"id":"c-00000000000000000000000001","revision":1,"generation":1,"created_at":"2000-01-01T00:00:00.000Z",` +
		`"updated_at":"2000-01-01T00:00:00.000Z","last_change":{"by":"command","name":"signal.issue","actor":null},"subject":"ups",` +
		`"hash":"0000000000000000000000000000000000000000000000000000000000000000","capabilities":["signal:power"],` +
		`"audience":{"origin":"https://bus.example.test","hat":"example"},"issued_at":"2000-01-01T00:00:00.000Z","expires_at":null,"revoked_at":null,"epoch":1,"kind":`
	shape := Families()[0].Shape
	for kind, valid := range map[string]bool{"producer": true, "base": true, "signal": false} {
		if _, refusal := contract.Decode([]byte(fields+`"`+kind+`"}`), shape); (refusal == nil) != valid {
			t.Errorf("kind %s: refusal = %v, want valid = %t", kind, refusal, valid)
		}
	}
}

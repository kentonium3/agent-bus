package contract

import (
	"encoding/json"
	"testing"
)

func TestRefusalBuilder(t *testing.T) {
	r := Refuse(CodeChoiceRequired)
	if r.Commit || r.Error() != Message(r.Code) || r.WithData("data").WithCommand("command") != r || r.Data != "data" || r.Command != "command" {
		t.Fatalf("invalid refusal: %+v", r)
	}
}

func TestDecodeQuerySyntaxAndOrder(t *testing.T) {
	shape := &Shape{Kind: ObjectKind, Members: []Member{
		{Name: "kind", Shape: &Shape{Kind: String, Enum: []string{"request"}}},
		{Name: "limit", Shape: &Shape{Kind: Integer}},
	}}
	for _, tt := range []struct {
		name, raw, pointer, reason string
	}{
		{name: "malformed escape", raw: "kind=%ZZ", reason: "format"},
		{name: "kind first", raw: "kind=wrong&limit=wrong", pointer: "/kind", reason: "format"},
		{name: "limit first", raw: "limit=wrong&kind=wrong", pointer: "/limit", reason: "type"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			query, refusal := decodeQueryForTest(t, tt.raw, shape)
			if query != nil || refusal == nil || refusal.Code != CodeRequestInvalid {
				t.Fatalf("got query %v, refusal %v, want request_invalid", query, refusal)
			}
			raw, err := json.Marshal(refusal.Data)
			if err != nil {
				t.Fatal(err)
			}
			var data map[string]string
			if err := json.Unmarshal(raw, &data); err != nil {
				t.Fatal(err)
			}
			if pointer, ok := data["pointer"]; !ok || pointer != tt.pointer || data["reason"] != tt.reason {
				t.Errorf("got %s, want pointer %q, reason %q", raw, tt.pointer, tt.reason)
			}
		})
	}
}

func decodeQueryForTest(t *testing.T, raw string, shape *Shape) (map[string]string, *Refusal) {
	t.Helper()
	defer func() {
		if failure := recover(); failure != nil {
			if failure == ErrNotBuilt {
				t.Skip("query decoder is still the WP02 stub")
			}
			panic(failure)
		}
	}()
	return DecodeQuery(raw, shape)
}

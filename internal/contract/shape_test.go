package contract

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

func TestShapeConstructors(t *testing.T) {
	const expr = `^[a-z]+$`
	first, second := PatternedString(expr), PatternedString(expr)
	if first == second || first.Pattern == second.Pattern {
		t.Fatal("patterned strings share a shape or regexp")
	}
	if first.Kind != String || first.Pattern.String() != expr ||
		!first.Pattern.MatchString("abc") || first.Pattern.MatchString("123") {
		t.Fatalf("unexpected patterned string: %+v", first)
	}
	member := RequiredMember("value", first)
	if member != (Member{Name: "value", Shape: first, Required: true}) {
		t.Fatalf("unexpected required member: %+v", member)
	}
}

func messageSendShape() *Shape {
	return &Shape{Kind: ObjectKind, Version: true, Members: []Member{
		{"schema_version", &Shape{Kind: Integer}, true},
		{"kind", &Shape{Kind: String, Enum: []string{"question", "progress", "blocker", "blocked", "request", "reply", "response", "note", "proposal", "decision", "alert", "instruction_changed"}}, true},
		{"to", &Shape{Kind: Array, Unique: true, Items: &Shape{Kind: String, Pattern: regexp.MustCompile(`^(s-[0-9a-z]{26}|role:[a-z][a-z0-9-]{0,47})$`)}, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 32}, true},
		{"subject", &Shape{Kind: String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 200}, false},
		{"body", &Shape{Kind: String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 65536}, true},
		{"session", &Shape{Kind: String, Pattern: regexp.MustCompile(`^s-[0-9a-z]{26}$`)}, true},
		{"project", &Shape{Kind: String, Pattern: regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)}, true},
	}}
}

func TestDecodeMessageSendVectors(t *testing.T) {
	data, err := os.ReadFile("../../docs/design/slice-1-contracts/vectors/http-common.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Vectors []struct {
			ID    string
			Steps []struct {
				HTTP struct{ Body json.RawMessage }
			}
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	want := map[string]struct {
		code         Code
		path, reason string
	}{
		"hc-unknown-member":     {CodeRequestInvalid, "", "unknown_member"},
		"hc-case-folded":        {CodeRequestInvalid, "", "case_folded"},
		"hc-missing-member":     {CodeRequestInvalid, "/body", "missing"},
		"hc-wrong-type-version": {CodeRequestInvalid, "/schema_version", "type"},
		"hc-version":            {CodeVersionUnsupported, "", ""},
		"hc-unknown-kind":       {CodeRequestInvalid, "/kind", "format"},
		"hc-duplicate-item":     {CodeRequestInvalid, "/to/1", "duplicate_item"},
	}
	for _, vector := range file.Vectors {
		if check, ok := want[vector.ID]; ok {
			t.Run(vector.ID, func(t *testing.T) {
				_, refusal := Decode(vector.Steps[0].HTTP.Body, messageSendShape())
				assertRefusal(t, refusal, check.code, check.path, check.reason)
			})
			delete(want, vector.ID)
		}
	}
	if len(want) != 0 {
		t.Fatalf("vectors missing: %v", want)
	}
}

func TestDecodeShapeOrderAndBounds(t *testing.T) {
	shape := &Shape{Kind: ObjectKind, Version: true, Members: []Member{
		{"a", &Shape{Kind: String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 1}, true},
		{"b", &Shape{Kind: Integer, HasMin: true, Min: 0, HasMax: true, Max: 2}, true},
		{"child", &Shape{Kind: ObjectKind}, false},
		{"items", &Shape{Kind: Array, Unique: true, HasMaxLen: true, MaxLen: 2}, false},
		{"maybe", &Shape{Kind: Boolean, Nullable: true}, false},
	}}
	for _, tt := range []struct{ body, path, reason string }{
		{`{"A":"x"}`, "/schema_version", "missing"},
		{`{"schema_version":1.0,"A":"x"}`, "/schema_version", "type"},
		{`{"schema_version":1,"A":"x","extra":0}`, "", "case_folded"},
		{`{"schema_version":1,"extra":0,"A":"x"}`, "", "unknown_member"},
		{`{"schema_version":1}`, "/a", "missing"},
		{`{"schema_version":1,"a":false,"child":{"extra":1}}`, "/b", "missing"},
		{`{"schema_version":1,"b":-1,"a":false}`, "/b", "format"},
		{`{"schema_version":1,"a":null,"b":-1}`, "/a", "type"},
		{`{"schema_version":1,"a":"xx","b":2}`, "/a", "format"},
		{`{"schema_version":1,"a":"x","b":3}`, "/b", "format"},
		{`{"schema_version":1,"a":"x","b":9223372036854775808}`, "/b", "format"},
		{`{"schema_version":1,"a":"x","b":1e0}`, "/b", "type"},
		{`{"schema_version":1,"a":"x","b":92233720368547758080.0}`, "/b", "type"},
		{`{"schema_version":1,"Schema_Version":1}`, "", "case_folded"},
		{`{"schema_version":1,"a":"x","b":1,"child":{"extra":0}}`, "/child", "unknown_member"},
		{`{"schema_version":1,"a":"x","b":1,"items":[0,1,2]}`, "/items", "format"},
		{`{"schema_version":1,"a":"x","b":1,"items":[{"x":1,"y":2},{"y":2,"x":1}]}`, "/items/1", "duplicate_item"},
		{`{"schema_version":1,"a":"😀","b":0,"maybe":null}`, "", ""},
	} {
		t.Run(tt.body, func(t *testing.T) {
			_, refusal := Decode([]byte(tt.body), shape)
			if tt.reason == "" {
				if refusal != nil {
					t.Fatal(refusal)
				}
				return
			}
			assertRefusal(t, refusal, CodeRequestInvalid, tt.path, tt.reason)
		})
	}
	_, refusal := Decode([]byte(`{"a":"x","A":false}`), &Shape{Kind: ObjectKind, Open: true})
	if refusal != nil {
		t.Fatal(refusal)
	}
}

func TestDecodeCheck(t *testing.T) {
	calls := 0
	join := &Shape{Kind: ObjectKind, Members: []Member{
		{"launch_proof", &Shape{Kind: String}, false},
		{"launch_id", &Shape{Kind: String}, false},
	}, Check: func(obj *Object) *Refusal {
		calls++
		if obj.Has("launch_proof") && !obj.Has("launch_id") {
			return invalid(obj.Pointer("launch_id"), "missing")
		}
		return nil
	}}
	_, refusal := Decode([]byte(`{"launch_proof":true}`), join)
	assertRefusal(t, refusal, CodeRequestInvalid, "/launch_proof", "type")
	if calls != 0 {
		t.Fatal("hook ran before member validation")
	}
	_, refusal = Decode([]byte(`{"launch_proof":"example"}`), join)
	assertRefusal(t, refusal, CodeRequestInvalid, "/launch_id", "missing")
	remove := &Shape{Kind: ObjectKind, Members: []Member{
		{"dry_run", &Shape{Kind: Boolean}, true},
		{"expected_effects_sha256", &Shape{Kind: String}, false},
	}, Check: func(obj *Object) *Refusal {
		dryRun, _ := obj.Get("dry_run")
		if dryRun == true && obj.Has("expected_effects_sha256") {
			return invalid(obj.Pointer("expected_effects_sha256"), "not_allowed")
		}
		return nil
	}}
	wrapped := &Shape{Kind: ObjectKind, Members: []Member{{"a/b", remove, true}}}
	_, refusal = Decode([]byte(`{"a/b":{"dry_run":true,"expected_effects_sha256":"example"}}`), wrapped)
	assertRefusal(t, refusal, CodeRequestInvalid, "/a~1b/expected_effects_sha256", "not_allowed")
	_, refusal = Decode([]byte(`{"dry_run":false,"expected_effects_sha256":"example"}`), remove)
	if refusal != nil {
		t.Fatal(refusal)
	}
}

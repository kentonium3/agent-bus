package shapetest

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const sendSchema = "urn:agent-bus:contract:op.message.send.request:1"

func sendShape() *contract.Shape {
	boundedText := func(max int64) *contract.Shape {
		return &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: max}
	}
	pattern := func(expr string) *contract.Shape {
		return &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(expr)}
	}
	return &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		{Name: "schema_version", Shape: &contract.Shape{Kind: contract.Integer}, Required: true},
		{Name: "kind", Shape: &contract.Shape{Kind: contract.String, Enum: []string{"question", "progress", "blocker", "blocked", "request", "reply", "response", "note", "proposal", "decision", "alert", "instruction_changed"}}, Required: true},
		{Name: "to", Shape: &contract.Shape{Kind: contract.Array, Unique: true, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 32, Items: pattern(`^(s-[0-9a-z]{26}|role:[a-z][a-z0-9-]{0,47})$`)}, Required: true},
		{Name: "subject", Shape: boundedText(200)},
		{Name: "body", Shape: boundedText(65536), Required: true},
		{Name: "session", Shape: pattern(`^s-[0-9a-z]{26}$`), Required: true},
		{Name: "project", Shape: pattern(`^[a-z][a-z0-9-]{0,47}$`), Required: true},
	}}
}

type recorder struct {
	testing.TB
	messages []string
}

func (r *recorder) Errorf(format string, args ...any) {
	r.messages = append(r.messages, fmt.Sprintf(format, args...))
}

func (r *recorder) Fatalf(format string, args ...any) { r.Errorf(format, args...) }

func TestAssertMatches(t *testing.T) {
	AssertMatches(t, sendShape(), sendSchema)
	deadline := &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		{Name: "schema_version", Shape: &contract.Shape{Kind: contract.Integer}, Required: true},
	}}
	AssertMatches(t, deadline, "urn:agent-bus:contract:store.membership.deadlines:1")
}

func TestAssertMatchesFindsDrift(t *testing.T) {
	for _, tt := range []struct {
		name, want string
		change     func(*contract.Shape)
	}{
		{"optional member", `pointer "/body" (drop member)`, func(s *contract.Shape) { s.Members[4].Required = false }},
		{"wrong pattern", "(base)", func(s *contract.Shape) { s.Members[6].Shape.Pattern = regexp.MustCompile(`^example-project$`) }},
		{"missing uniqueness", "(duplicate item)", func(s *contract.Shape) { s.Members[2].Shape.Unique = false }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			shape := sendShape()
			tt.change(shape)
			r := &recorder{TB: t}
			AssertMatches(r, shape, sendSchema)
			if !strings.Contains(strings.Join(r.messages, "\n"), tt.want) {
				t.Fatalf("wanted %q in diagnostics, got %v", tt.want, r.messages)
			}
		})
	}
}

func TestAssertMatchesUnusedSchema(t *testing.T) {
	for _, tt := range []struct{ id, want string }{
		{"urn:agent-bus:contract:op.health.ready.request:1", "no vector instances use"},
		{"urn:agent-bus:contract:example.nonexistent:1", "no local schema"},
	} {
		r := &recorder{TB: t}
		AssertMatches(r, &contract.Shape{Kind: contract.ObjectKind}, tt.id)
		if len(r.messages) != 1 || !strings.Contains(r.messages[0], tt.want) {
			t.Errorf("%s: wanted %q in diagnostics, got %v", tt.id, tt.want, r.messages)
		}
	}
}

func TestWalkSteps(t *testing.T) {
	const id = "urn:agent-bus:contract:store.example.record:1"
	get := map[string]any{"request_schema": id, "http": map[string]any{"method": "GET"}}
	raw := map[string]any{"request_schema": id, "http": map[string]any{"method": "POST", "body_text": "{}"}}
	invalidWrite := map[string]any{"store_write": map[string]any{
		"bucket": "example", "family": "record", "record": map[string]any{}, "schema_valid": false,
	}}
	step := map[string]any{
		"expect":      map[string]any{"schema": id, "body": nil},
		"store_write": map[string]any{"bucket": "example", "family": "record", "record": map[string]any{}},
		"harness":     map[string]any{"args": map[string]any{"steps": []any{get, raw, invalidWrite}}},
	}
	var locations []string
	walkSteps([]any{step}, "/steps", id, func(location string, value any, query bool) {
		locations = append(locations, location)
		if query && !reflect.DeepEqual(value, map[string]any{}) {
			t.Errorf("absent GET query = %#v, want an empty object", value)
		}
	})
	want := []string{"/steps/0/expect/body", "/steps/0/store_write/record", "/steps/0/harness/args/steps/0/http/query"}
	if !reflect.DeepEqual(locations, want) {
		t.Fatalf("located instances at %v, want %v", locations, want)
	}
}

func TestQueryRepeatVerdict(t *testing.T) {
	shape := &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
		{Name: "kind", Shape: &contract.Shape{Kind: contract.String}},
	}}
	if err := goVerdict(shape, map[string]any{"kind": "example"}, true); err != nil {
		t.Fatal(err)
	}
	if err := goVerdict(shape, map[string]any{"kind": []any{"example", "other"}}, true); err == nil {
		t.Fatal("decoder accepted a repeated query parameter")
	}
}

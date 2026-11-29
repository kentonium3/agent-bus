package contract

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func assertRefusal(t *testing.T, got *Refusal, code Code, path, reason string) {
	t.Helper()
	var data any
	if reason != "" {
		data = map[string]any{"pointer": path, "reason": reason}
	}
	if got == nil || got.Code != code || !reflect.DeepEqual(got.Data, data) || got.Scope != nil {
		t.Fatalf("refusal = %#v, want code %s and data %#v with nil scope", got, code, data)
	}
}

func TestDecodeRawBytes(t *testing.T) {
	for _, tt := range []struct{ name, body, path, reason string }{
		{"trailing value", "{} {}", "", "not_json"},
		{"trailing whitespace", "{} \t\r\n", "", ""},
		{"invalid key UTF-8", "{\"\xff\":1}", "", "not_json"},
		{"invalid value UTF-8", "{\"a\":\"\xff\"}", "", "not_json"},
		{"unclosed", "{", "", "not_json"},
		{"empty", "", "", "not_json"},
		{"top duplicate", `{"a":1,"a":2}`, "", "duplicate_member"},
		{"nested duplicate", `{"a":{"x":1,"x":2}}`, "/a", "duplicate_member"},
		{"array duplicate", `{"a":[{},{"x":1,"x":2}]}`, "/a/1", "duplicate_member"},
		{"escaped pointer and name", `{"a~/":{"x":1,"\u0078":2}}`, "/a~0~1", "duplicate_member"},
		{"first duplicate", `{"z":{"x":1,"x":2},"y":{"x":1,"x":2}}`, "/z", "duplicate_member"},
		{"syntax wins", `{"a":1,"a":2,"b":}`, "", "not_json"},
		{"illegal object key", `{"a":1,2:3}`, "", "not_json"},
		{"hc-not-json", "not json", "", "not_json"},
		{"hc-duplicate-member", `{"schema_version":1,"kind":"question","kind":"progress","to":["s-example0000000000000000001"],"body":"x","session":"s-example0000000000000000023","project":"example-project"}`, "", "duplicate_member"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, refusal := Decode([]byte(tt.body), &Shape{Kind: Any})
			if tt.reason == "" {
				if got == nil || refusal != nil {
					t.Fatalf("Decode = %v, %v", got, refusal)
				}
				return
			}
			assertRefusal(t, refusal, CodeRequestInvalid, tt.path, tt.reason)
		})
	}
}

func TestDecodeDocumentOrder(t *testing.T) {
	got, refusal := Decode([]byte(`{"z":123,"a":[true,null,{"x":false}]}`), nil)
	if refusal != nil {
		t.Fatal(refusal)
	}
	obj := got.(*Object)
	want := []Field{
		{"z", json.Number("123")},
		{"a", []any{true, nil, &Object{Fields: []Field{{"x", false}}, path: &jsonPath{&jsonPath{nil, "a"}, "2"}}}},
	}
	if !reflect.DeepEqual(obj.Fields, want) {
		t.Fatalf("fields = %#v, want %#v", obj.Fields, want)
	}
}

func TestDecodeQuery(t *testing.T) {
	shape := &Shape{Kind: ObjectKind, Version: true, Members: []Member{
		{"kind", &Shape{Kind: String, HasMinLen: true, MinLen: 1}, true},
		{"limit", &Shape{Kind: Integer, HasMin: true, Min: 1}, false},
		{"dry_run", &Shape{Kind: Boolean}, false},
	}}
	for _, tt := range []struct{ raw, path, reason string }{
		{"example_extra=1", "", "unknown_member"},
		{"kind=question&kind=progress", "/kind", "duplicate_member"},
		{"a%2Fb=x&a%2fb=y", "/a~1b", "duplicate_member"},
		{"", "/kind", "missing"},
		{"kind=", "/kind", "format"},
		{"kind=x&limit=1.5", "/limit", "type"},
		{"kind=x&limit=92233720368547758080x", "/limit", "type"},
		{"kind=x&limit=0", "/limit", "format"},
		{"kind=x&dry_run=TRUE", "/dry_run", "type"},
		{"kind=%", "", "format"},
	} {
		t.Run(tt.raw, func(t *testing.T) {
			_, refusal := DecodeQuery(tt.raw, shape)
			assertRefusal(t, refusal, CodeRequestInvalid, tt.path, tt.reason)
		})
	}
	got, refusal := DecodeQuery("kind=some+text&limit=2&dry_run=false", shape)
	want := map[string]string{"kind": "some text", "limit": "2", "dry_run": "false"}
	if refusal != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("DecodeQuery = %#v, %v", got, refusal)
	}
}

func TestDecodeReport(t *testing.T) {
	for _, want := range []*Refusal{
		Refuse(CodeRecordCorrupt).WithData(map[string]any{"bucket": "example", "family": "record"}),
		Refuse(CodeUnsafeLocation).WithData(map[string]any{"role": "bearer_store"}),
	} {
		t.Run(string(want.Code), func(t *testing.T) {
			value, got := DecodeWithReport([]byte(`{"unknown":false}`), &Shape{Kind: ObjectKind}, func(original *Refusal) *Refusal {
				assertRefusal(t, original, CodeRequestInvalid, "", "unknown_member")
				return want
			})
			if value != nil || got != want {
				t.Fatalf("DecodeWithReport = %v, %#v, want caller's refusal %#v", value, got, want)
			}
		})
	}
	_, refusal := DecodeWithReport([]byte("{}"), &Shape{Kind: ObjectKind}, func(*Refusal) *Refusal {
		t.Fatal("report called for valid document")
		return nil
	})
	if refusal != nil {
		t.Fatal(refusal)
	}
}

func TestDecodeBoundsNesting(t *testing.T) {
	for _, depth := range []int{64, 65} {
		body := strings.Repeat(`{"a~/":[`, depth/2) + strings.Repeat("[", depth%2) +
			"null" + strings.Repeat("]", depth%2) + strings.Repeat("]}", depth/2)
		_, refusal := Decode([]byte(body), nil)
		if depth == 64 && refusal != nil {
			t.Fatal(refusal)
		}
		if depth == 65 {
			assertRefusal(t, refusal, CodeRequestInvalid, "", "not_json")
		}
	}
}

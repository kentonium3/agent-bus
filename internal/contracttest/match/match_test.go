package match

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStrictJSON(t *testing.T) {
	for _, tc := range []struct {
		data, reason string
	}{
		{`{"a":{"field":1,"\u0066ield":2}}`, "duplicate object member"},
		{`{} {}`, "trailing data"},
		{`{} malformed`, "trailing data"},
		{`{"a":[0,]}`, "invalid JSON"},
		{`{"a":}`, "invalid JSON"},
		{`"unterminated`, "invalid JSON"},
		{`[1}`, "invalid JSON"},
		{`{"a":1]`, "invalid JSON"},
	} {
		t.Run(tc.data, func(t *testing.T) {
			for _, actual := range []bool{true, false} {
				exp := Expectation{Body: json.RawMessage(`{}`)}
				data := []byte(tc.data)
				side := "actual"
				if !actual {
					exp.Body, data = data, exp.Body
					side = "expected"
				}
				_, err := MatchBody(exp, data, nil, Options{})
				if err == nil || !strings.Contains(err.Error(), side+": "+tc.reason) {
					t.Fatalf("expected %s to reject malformed JSON, got %v", side, err)
				}
			}
		})
	}
}

func TestEqual(t *testing.T) {
	for _, tc := range []struct {
		want, got, pointer, reason string
	}{
		{"100", "1e2", "", ""},
		{"-0", "0.0", "", ""},
		{"9007199254740993", "9007199254740992", "", "number differs"},
		{"1e100000000000000000000", "10e99999999999999999999", "", ""},
		{"1e-100000000000000000000", "0", "", "number differs"},
		{`{"z":0,"a":0}`, `{"z":1,"a":1}`, "/a", "number differs"},
		{`{"z":0}`, `{"a":0}`, "/a", "extra member"},
		{`{"b":0,"a":0}`, `{}`, "/a", "member missing"},
		{`{}`, `{"b":0,"a":0}`, "/a", "extra member"},
		{`{"a":[0]}`, `{"a":[0,1]}`, "/a", "array length differs"},
		{`"\u00e9"`, `"e\u0301"`, "", "string differs"},
		{"false", "true", "", "boolean differs"},
		{"null", "null", "", ""},
	} {
		t.Run(tc.want+" vs "+tc.got, func(t *testing.T) {
			ok, diff := Equal(decode(t, tc.want), decode(t, tc.got))
			if ok != (tc.reason == "") || diff.Pointer != tc.pointer || !strings.Contains(diff.Reason, tc.reason) {
				t.Fatalf("unexpected comparison result %t, %v", ok, diff)
			}
		})
	}
}

func TestPointers(t *testing.T) {
	doc := decode(t, `{"a/b":[7],"~":false,"~1":null,"":{"child":true},"-":"member","%7E":"literal"}`)
	for ptr, want := range map[string]any{
		"": doc, "/a~1b/0": json.Number("7"), "/~0": false, "/~01": nil,
		"/": map[string]any{"child": true}, "//child": true, "/-": "member", "/%7E": "literal",
	} {
		got, err := Get(doc, ptr)
		if err != nil {
			t.Fatal(err)
		}
		assertEqual(t, want, got)
	}
	for _, tc := range []struct{ pointer, reason string }{
		{"no-slash", "invalid JSON pointer"},
		{"/~", "invalid JSON pointer escape"},
		{"/~2", "invalid JSON pointer escape"},
		{"/a~1b/", "invalid array index"},
		{"/a~1b/00", "invalid array index"},
		{"/a~1b/+0", "invalid array index"},
		{"/a~1b/-0", "invalid array index"},
		{"/a~1b/-", "invalid array index"},
		{"/a~1b/9", "member missing"},
		{"/a~1b/42949672960000000000", "member missing"},
		{"/missing", "member missing"},
		{"/a~1b/0/child", "member missing"},
	} {
		_, err := Get(doc, tc.pointer)
		var mismatch Mismatch
		if !errors.As(err, &mismatch) || mismatch.Pointer != tc.pointer || mismatch.Reason != tc.reason {
			t.Fatalf("Get(%q) = %v, want Mismatch with reason %q", tc.pointer, err, tc.reason)
		}
		if want := fmt.Sprintf("%q: %s", tc.pointer, tc.reason); err.Error() != want {
			t.Errorf("Get(%q) error = %q, want %q", tc.pointer, err, want)
		}
	}
	for _, ptr := range []string{"/a~1b/0", "/new"} {
		next, err := Set(doc, ptr, false)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Get(next, ptr)
		if err != nil || got != false {
			t.Fatalf("Set failed for %q: %v", ptr, err)
		}
	}
	if _, err := Set(doc, "/missing/child", false); err == nil {
		t.Fatal("Set inserted a missing parent")
	}
	next, err := Set(doc, "", nil)
	if err != nil || next != nil {
		t.Fatalf("Set at root failed: %v", err)
	}
}

func TestBindTemplateToken(t *testing.T) {
	const ref = "7c4634d1-6ace-4ea5-8cb6-78345f9d081f"
	exp := Expectation{
		Body:      json.RawMessage(`{"command":"join --conversation <conversation> --project example-project"}`),
		Bind:      map[string]string{"/command": "approval.conversation"},
		Templates: map[string]string{"/command": "join --conversation {approval.conversation} --project {project}"},
	}
	env := MapEnv{"project": {V: "example-project"}}
	for _, tc := range []struct {
		name, command, reason string
	}{
		{"valid", "join --conversation " + ref + " --project example-project", ""},
		{"reserved infix", "join --conversation example-ref --project example-project", "OI-44"},
		{"missing", "join --conversation  --project example-project", "single token"},
		{"extra argument", "join --conversation " + ref + " --extra --project example-project", "single token"},
		{"wrong project", "join --conversation " + ref + " --project other", "single token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]string{"command": tc.command})
			if err != nil {
				t.Fatal(err)
			}
			got, err := MatchBody(exp, body, env, Options{})
			if tc.reason != "" {
				var diff Mismatch
				if !errors.As(err, &diff) || diff.Pointer != "/command" || !strings.Contains(diff.Reason, tc.reason) {
					t.Fatalf("expected %q at /command, got %v", tc.reason, err)
				}
				return
			}
			if err != nil || got.Bound["approval.conversation"].V != ref {
				t.Fatalf("expected to bind the conversation argument, got %v (%v)", got.Bound, err)
			}
		})
	}
}

func TestSchemaHook(t *testing.T) {
	exp := Expectation{
		Schema: "urn:agent-bus:contract:sample:1",
		Body:   json.RawMessage(`{ "id": "placeholder" }`),
		Bind:   map[string]string{"/id": "id"},
	}
	actual := `{"id":"s-sample"}`
	for _, failAt := range []int{0, 1, 2} {
		t.Run(fmt.Sprint(failAt), func(t *testing.T) {
			var originals []string
			sentinel := "schema-diagnostic-value"
			result, err := MatchBody(exp, []byte(actual), nil, Options{
				ValidateSchema: func(schema string, document []byte) error {
					if schema != exp.Schema {
						t.Fatal("hook received the wrong schema")
					}
					originals = append(originals, string(document))
					document[0] = ' '
					if len(originals) == failAt {
						return errors.New(sentinel)
					}
					return nil
				},
			})
			want := []string{string(exp.Body), actual}
			if failAt == 1 {
				want = want[:1]
			}
			if !slices.Equal(originals, want) {
				t.Fatal("hook did not receive the original documents in order")
			}
			if failAt == 0 {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			side := "expected"
			if failAt == 2 {
				side = "actual"
			}
			if err == nil || !strings.Contains(err.Error(), side) || strings.Contains(err.Error(), sentinel) || len(result.Bound) != 0 {
				t.Fatal("schema failure leaked a value or returned a binding")
			}
		})
	}
	if _, err := MatchBody(exp, []byte(`{"id":"s-sample","extra":true}`), nil, Options{
		ValidateSchema: func(string, []byte) error {
			t.Fatal("hook ran before equality was checked")
			return nil
		},
	}); err == nil {
		t.Fatal("extra member matched after bind")
	}
}

func TestSubstitutionOrder(t *testing.T) {
	step := decode(t, `{"argv":["first","middle","second","--json"]}`)
	env := MapEnv{
		"first":  {V: "agent-bus session join --conversation C"},
		"second": {V: "agent-bus session join --role R"},
		"value":  {V: "replacement"},
	}
	actual, err := Substitute(step, map[string]string{
		"/argv/0": "argv:first", "/argv/1": "value", "/argv/2": "argv:second",
	}, env)
	if err != nil {
		t.Fatal(err)
	}
	assertEqual(t, decode(t, `{"argv":["agent-bus","session","join","--conversation","C","replacement","agent-bus","session","join","--role","R","--json"]}`), actual)
	assertEqual(t, decode(t, `{"argv":["first","middle","second","--json"]}`), step)
	if _, err := Substitute(step, map[string]string{
		"/argv/0": "argv:first", "/argv/4": "value",
	}, env); err == nil {
		t.Fatal("substitution accepted a pointer missing from the unexpanded step")
	}
}

func TestSecretDiagnostics(t *testing.T) {
	const name, sentinel = "worker.session_bearer", "sample-secret-sentinel"
	env := MapEnv{name: {V: sentinel}}
	exp := Expectation{Body: json.RawMessage(`{"value":null}`), Vars: map[string]string{"/value": name}}
	_, bodyErr := MatchBody(exp, []byte(`{"value":"wrong"}`), env, Options{})
	stderrErr := StderrNotContains([]byte(sentinel), []string{sentinel})
	_, argvErr := Substitute(decode(t, `["placeholder"]`), map[string]string{"/0": "argv:" + name}, env)
	for _, err := range []error{bodyErr, stderrErr, argvErr} {
		if err == nil || strings.Contains(err.Error(), sentinel) {
			t.Fatal("missing mismatch or secret leaked")
		}
	}

	exp.Vars = nil
	exp.Bind = map[string]string{"/value": name}
	result, err := MatchBody(exp, []byte(`{"value":"`+sentinel+`"}`), env, Options{})
	if err != nil || !result.Bound[name].Secret {
		t.Fatal("matcher did not mark the binding as secret")
	}
	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x"} {
		if got := fmt.Sprintf(format, result.Bound[name]); got != "<secret>" {
			t.Fatalf("secret formatted with %q was not redacted", format)
		}
	}
	if result.Bound[name].String() != "<secret>" {
		t.Fatal("secret String method was not redacted")
	}
}

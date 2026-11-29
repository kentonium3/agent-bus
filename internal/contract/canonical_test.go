package contract

import (
	"encoding/json"
	"testing"
)

func TestCanonical(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value any
		want  string
	}{
		{"RFC 8785 sort", json.RawMessage(`{"€":0,"\r":0,"דּ":0,"1":0,"😀":0,"\u0080":0,"ö":0}`), `{"\r":0,"1":0,"":0,"ö":0,"€":0,"😀":0,"דּ":0}`},
		{"RFC 8785 string", json.RawMessage(`{"string":"€$\u000F\u000aA'B\"\\\\\"\/","literals":[null,true,false]}`), `{"literals":[null,true,false],"string":"€$\u000f\nA'B\"\\\\\"/"}`},
		{"literal Unicode and HTML", map[string]string{"x": "<>&\u2028\u2029\b\t\f\r"}, "{\"x\":\"<>&\u2028\u2029\\b\\t\\f\\r\"}"},
		{"integers", json.RawMessage(`[-0,-9007199254740991,9007199254740991]`), `[0,-9007199254740991,9007199254740991]`},
		{"struct", struct{ Z, A int }{1, 2}, `{"A":2,"Z":1}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Canonical(tt.value)
			if err != nil || string(got) != tt.want {
				t.Fatalf("Canonical = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestCanonicalInvalid(t *testing.T) {
	for _, raw := range []string{
		`{"numbers":[333333333.33333329,1E30,4.50,2e-3,0.000000000000000000000000001]}`,
		`1.0`, `1e2`, `9007199254740992`, `-9007199254740992`, `{"a":1,"a":2}`,
		`"\ud800"`, `"\udc00"`,
	} {
		if _, err := Canonical(json.RawMessage(raw)); err == nil {
			t.Errorf("Canonical accepted %s", raw)
		}
	}
	cycle := make([]any, 1)
	cycle[0] = cycle
	if _, err := Canonical(cycle); err == nil {
		t.Error("Canonical accepted a cyclic array")
	}
	if _, err := Canonical("\xff"); err == nil {
		t.Error("Canonical accepted an invalid UTF-8 string")
	}
}

func TestCanonicalDecodedArray(t *testing.T) {
	root, refusal := Decode([]byte(`[{"b":1,"a":true},[]]`), nil)
	if refusal != nil {
		t.Fatal(refusal)
	}
	got, err := Canonical(root)
	if want := `[{"a":true,"b":1},[]]`; err != nil || string(got) != want {
		t.Fatalf("Canonical = %q, %v, want %q", got, err, want)
	}
}

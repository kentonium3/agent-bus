package match

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	Name           string
	Kind           string
	Expect         json.RawMessage
	Actual         json.RawMessage
	Vars           map[string]json.RawMessage
	Bound          map[string]json.RawMessage
	Subst          map[string]string
	NotMinted      []string `json:"not_minted"`
	Want           string
	ReasonContains string `json:"reason_contains"`
}

func TestCases(t *testing.T) {
	data, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []fixture
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			env := make(MapEnv)
			for name, raw := range tc.Vars {
				env[name] = Value{V: decode(t, string(raw)), Secret: IsSecretName(name)}
			}
			result, err := tc.run(t, env)
			switch tc.Want {
			case "fail":
				var mismatch Mismatch
				if !errors.As(err, &mismatch) || !strings.Contains(mismatch.Error(), tc.ReasonContains) {
					t.Fatalf("wanted mismatch containing %q, got %v", tc.ReasonContains, err)
				}
				if len(result.Bound) != 0 {
					t.Fatal("failed match returned bindings")
				}
			case "pass":
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Bound) != len(tc.Bound) {
					t.Fatalf("got %d bindings, want %d", len(result.Bound), len(tc.Bound))
				}
				for name, raw := range tc.Bound {
					bound, ok := result.Bound[name]
					if !ok {
						t.Fatalf("binding %q missing", name)
					}
					assertEqual(t, decode(t, string(raw)), bound.V)
				}
			default:
				t.Fatalf("unknown wanted outcome %q", tc.Want)
			}
		})
	}
}

func (tc fixture) run(t *testing.T, env Env) (Result, error) {
	t.Helper()
	if tc.Kind == "subst" {
		actual, err := Substitute(decode(t, string(tc.Actual)), tc.Subst, env)
		if err == nil {
			ok, diff := Equal(decode(t, string(tc.Expect)), actual)
			if !ok {
				return Result{}, diff
			}
		}
		return Result{}, err
	}
	var exp Expectation
	unmarshal(t, tc.Expect, &exp)
	opt := Options{NotMinted: func(name string) bool { return slices.Contains(tc.NotMinted, name) }}
	switch tc.Kind {
	case "body":
		return MatchBody(exp, tc.Actual, env, opt)
	case "http":
		var actual struct {
			Status  int
			Header  http.Header
			Body    json.RawMessage
			Elapsed time.Duration
		}
		unmarshal(t, tc.Actual, &actual)
		return MatchHTTP(exp, HTTPResponse{
			Status: actual.Status, Header: actual.Header, Body: actual.Body, Elapsed: actual.Elapsed,
		}, env, opt)
	case "cli":
		var actual struct {
			Exit         int
			Stdout       string
			Stderr       string
			Killed       bool
			StdoutClosed bool
			Elapsed      time.Duration
		}
		unmarshal(t, tc.Actual, &actual)
		return MatchCLI(exp, CLIResult{
			Exit: actual.Exit, Stdout: []byte(actual.Stdout), Stderr: []byte(actual.Stderr),
			Killed: actual.Killed, StdoutClosed: actual.StdoutClosed, Elapsed: actual.Elapsed,
		}, env, opt)
	default:
		t.Fatalf("unknown case kind %q", tc.Kind)
		return Result{}, nil
	}
}

func unmarshal(t *testing.T, data []byte, dest any) {
	t.Helper()
	if err := json.Unmarshal(data, dest); err != nil {
		t.Fatal(err)
	}
}

func decode(t *testing.T, data string) any {
	t.Helper()
	value, err := Decode([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func assertEqual(t *testing.T, want, got any) {
	t.Helper()
	if ok, diff := Equal(want, got); !ok {
		t.Fatal(diff)
	}
}

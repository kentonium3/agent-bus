package run

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
)

func TestVariables(t *testing.T) {
	var vars variables
	vars.seed(nil)
	secret, err := vars.Lookup("operator.bearer")
	if err != nil || !secret.Secret || len(secret.V.(string)) != 43 {
		t.Fatal("bearer did not resolve to a tagged 32-byte secret")
	}
	again, _ := vars.Lookup("operator.bearer")
	if secret.V != again.V {
		t.Fatal("bearer changed on repeated lookup")
	}
	if strings.Contains(vars.redact("key: "+secret.V.(string)), secret.V.(string)) {
		t.Fatal("redaction exposed a bearer")
	}
	id, err := vars.Lookup("o.demo")
	if err != nil || !regexp.MustCompile(`^o-[0-9a-z]{26}$`).MatchString(id.V.(string)) {
		t.Fatal("observation id has the wrong format")
	}
	if _, err := vars.Lookup("missing"); err == nil || err.Error() != "undefined variable" {
		t.Fatalf("unknown variable: %v", err)
	}
}

func TestBindingPublishesOnlyAfterMatch(t *testing.T) {
	x := &executor{}
	x.vars.seed(map[string]match.Value{"count": {V: json.Number("1")}})
	exp := match.Expectation{
		Body: []byte(`{"n":0,"ok":true}`), Differs: map[string]string{"/n": "count"},
		Bind: map[string]string{"/n": "next"},
	}
	got, err := match.MatchBody(exp, []byte(`{"n":9007199254740993,"ok":false}`), &x.vars, match.Options{})
	if err == nil || len(got.Bound) != 0 {
		t.Fatal("failed match exposed bindings")
	}
	got, err = match.MatchBody(exp, []byte(`{"n":9007199254740993,"ok":true}`), &x.vars, match.Options{})
	if err != nil {
		t.Fatal("differs did not match")
	}
	x.vars.commit(got.Bound)
	if value, _ := x.vars.Lookup("count"); value.V != json.Number("1") {
		t.Fatal("differs replaced the original binding")
	}
	if value, _ := x.vars.Lookup("next"); value.V != json.Number("9007199254740993") {
		t.Fatal("explicit bind did not preserve the exact JSON number")
	}
}

package run

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jsonResponse(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK,
		Header: http.Header{"Content-Type": {"application/json"}},
		Body:   io.NopCloser(strings.NewReader(body)),
	}
}

func TestWrongExpectedBody(t *testing.T) {
	pkg := selfTestPackage(t)
	x := &executor{schemas: newSchemaCheck(pkg), httpClient: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(`{"code":"ok"}`), nil
	})}}
	x.vars.seed(nil)
	v := &pkg.Suites[0].Vectors[1]
	if v.ID != "wrong-expected-body" {
		t.Fatal("negative control is missing")
	}
	err := x.runSteps(t.Context(), v.Steps, nil, v.Pointer)
	if err == nil || !strings.HasPrefix(err.Error(), "/vectors/1/steps/0: string differs") {
		t.Fatalf("negative control: expected step body mismatch, got %v", err)
	}
}

func TestHTTPBodyPadding(t *testing.T) {
	target := 60
	step := &model.HTTPStep{PadToBytes: &target, Body: []byte(`{"n":9007199254740993}`)}
	data, err := requestBody(step)
	if err != nil || len(data) != target || !strings.Contains(string(data), "9007199254740993") {
		t.Fatalf("padding: got %d bytes, error %v", len(data), err)
	}
	target = 4
	if _, err := requestBody(step); err == nil {
		t.Error("accepted a padding target smaller than the object")
	}
}

func TestNestedRequestQueryOrder(t *testing.T) {
	ctx, cancel := contextForTest(t)
	x := &executor{ctx: ctx, cancel: cancel, groups: make(map[string]*backgroundGroup)}
	var got string
	x.httpClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		got = r.URL.RawQuery
		return jsonResponse(`{"code":"ok"}`), nil
	})}
	x.vars.seed(nil)
	steps := testSteps(t, `[
	  {"harness":{"action":"background","args":{"name":"group","steps":[
	    {"http":{"method":"GET","path":"/","query":{"z":["one","two"],"a":3}},
	     "expect":{"status":200,"body":{"code":"ok"}}}
	  ]}}},
	  {"harness":{"action":"join_background","args":{"name":"group"}}}
	]`)
	err := x.runSteps(ctx, steps, nil, "")
	x.background.Wait()
	if err != nil || x.backgroundErr != nil || got != "z=one&z=two&a=3" {
		t.Fatalf("nested request: got query %q, foreground %v, background %v", got, err, x.backgroundErr)
	}
}

func TestMatchingChecksSchema(t *testing.T) {
	pkg := selfTestPackage(t)
	x := &executor{schemas: newSchemaCheck(pkg), httpClient: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(`{"code":7}`), nil
	})}}
	x.vars.seed(nil)
	steps := testSteps(t, `[
	  {"http":{"method":"GET","path":"/"},
	   "expect":{"status":200,"body":{"code":7},"schema":"urn:agent-bus:contract:example.ready:1"}}
	]`)
	err := x.runSteps(t.Context(), steps, nil, "/vectors/0")
	if err == nil || !strings.Contains(err.Error(), "expected body failed schema validation") {
		t.Fatalf("matching accepted an instance of the wrong schema: %v", err)
	}
}

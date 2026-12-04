package run

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/fixture"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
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
	data, err := fixture.RequestBody(step)
	if err != nil || len(data) != target || !strings.Contains(string(data), "9007199254740993") {
		t.Fatalf("padding: got %d bytes, error %v", len(data), err)
	}
	target = 4
	if _, err := fixture.RequestBody(step); err == nil {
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

func TestTransportPolicy(t *testing.T) {
	_, ca := testCertificates(t)
	dir := t.TempDir()
	x := workspaceExecutor(t, dir)
	data, err := os.ReadFile(ca)
	if err != nil {
		t.Fatal(err)
	}
	localCA := filepath.Join(dir, "ca.pem")
	if err := os.WriteFile(localCA, data, 0600); err != nil {
		t.Fatal(err)
	}
	x.vars.seed(map[string]match.Value{"trust_root_file": {V: localCA}})
	client, err := x.client()
	if err != nil {
		t.Fatal(err)
	}
	if !client.Transport.(*http.Transport).DisableKeepAlives {
		t.Error("the test transport must not pool idle connections")
	}
	if client.Timeout != 90*time.Second {
		t.Errorf("got timeout %v, want 60-second long poll plus 30-second response margin", client.Timeout)
	}
}

func TestJoinMenuCommandBinding(t *testing.T) {
	steps := testSteps(t, `[
	  {"http":{"method":"GET","path":"/"},
	   "expect":{"status":200,"body":{"id":"","command":""},
	             "bind":{"/id":"menu.intent","/command":"menu.choice"},
	             "templates":{"/command":"agent-bus session join --project example-project --from-intent {menu.intent}"}}}
	]`)
	for _, tc := range []struct{ name, body, want string }{
		{"echo accepted", `{"id":"j-live-1","command":"agent-bus session join --project example-project --from-intent j-live-1"}`, ""},
		{"wrong command", `{"id":"j-live-1","command":"agent-bus session join --project wrong-project --from-intent j-live-1"}`, "string differs"},
		{"placeholder intent", `{"id":"j-example-1","command":"agent-bus session join --project example-project --from-intent j-example-1"}`, "OI-44"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := &executor{httpClient: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
				return jsonResponse(tc.body), nil
			})}}
			x.vars.seed(nil)
			err := x.runSteps(t.Context(), steps, nil, "/vectors/0")
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("wanted %q, got %v", tc.want, err)
				}
			} else if err != nil || !strings.Contains(x.vars.storedString("menu.choice"), "example-project") {
				t.Fatalf("command was not bound: %v", err)
			}
		})
	}
}

func TestUndefinedBearerSelectorInRunReport(t *testing.T) {
	requireLoopback(t)
	_, ca := testCertificates(t)
	pkg := selfTestPackage(t)
	vector := &pkg.Suites[0].Vectors[0]
	vector.Steps = testSteps(t, `[
	  {"http":{"method":"GET","path":"/","auth":{"bearer":"synthetic-selector-marker"}},
	   "expect":{"status":200,"body":{"code":"ok"}}}
	]`)
	report := Run(t.Context(), pkg, Options{
		Server: "https://bus.example.test:8443", Only: []string{vector.ID},
		Preset: map[string]match.Value{"trust_root_file": {V: ca}},
	})
	assertResults(t, report, map[string]string{vector.ID: "failed"})
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/http/auth/bearer: undefined variable") ||
		strings.Contains(string(data), "synthetic-selector-marker") {
		t.Fatal("expected a value-free run report at the bearer selector")
	}
}

func TestUndefinedBearerSelectorStopsRequest(t *testing.T) {
	x := &executor{httpClient: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("an unresolved authorization selector must not send a request")
		return nil, nil
	})}}
	steps := testSteps(t, `[
	  {"http":{"method":"GET","path":"/","auth":{"bearer":"synthetic-selector-marker"}},
	   "expect":{"status":200,"body":{"code":"ok"}}}
	]`)
	err := x.runSteps(t.Context(), steps, nil, "/vectors/0")
	if err == nil || err.Error() != "/vectors/0/steps/0: /http/auth/bearer: undefined variable" {
		t.Fatal("expected a value-free diagnostic at the bearer selector")
	}
}

func TestStepOmitContentType(t *testing.T) {
	x := &executor{httpClient: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" || r.Header.Get("Content-Type") != "" {
			t.Error("top-level omit_content_type did not suppress Content-Type")
		}
		return jsonResponse(`{"code":"ok"}`), nil
	})}}
	steps := testSteps(t, `[
	  {"omit_content_type":true,
	   "http":{"method":"POST","path":"/","body":{},"headers":{"Content-Type":"application/json"}},
	   "expect":{"status":200,"body":{"code":"ok"}}}
	]`)
	if err := x.runSteps(t.Context(), steps, nil, "/vectors/0"); err != nil {
		t.Fatal(err)
	}
}

func TestExternalFixtureOmitsContentType(t *testing.T) {
	pkg := selfTestPackage(t)
	v := &pkg.Suites[0].Vectors[3]
	if v.ID != "omit-content-type" {
		t.Fatal("omit-content-type vector is missing")
	}
	x := &executor{httpClient: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/posted" {
			t.Errorf("got %s %s, want POST /posted", r.Method, r.URL.Path)
		}
		if _, present := r.Header["Content-Type"]; present {
			t.Error("Content-Type header is present on the omit-content-type request")
		}
		return jsonResponse(`{"content_type":false,"query":"z=3&z=4&a=9007199254740993"}`), nil
	})}}
	x.vars.seed(map[string]match.Value{"test.bearer": {V: "test-token", Secret: true}})
	if err := x.runSteps(t.Context(), v.Steps, nil, v.Pointer); err != nil {
		t.Fatal(err)
	}
}

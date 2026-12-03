package run

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func copySelfTestPackage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "pkg"))); err != nil {
		t.Fatal("cannot copy self-test package")
	}
	return dir
}

func httpSelfTestOptions(t *testing.T, ids []string) (*model.Package, Options) {
	t.Helper()
	dir := copySelfTestPackage(t)
	vectors := []map[string]any{
		{"id": "http-right-status", "steps": []any{leaseGet(http.StatusOK, false)}},
		{"id": "http-wrong-status", "steps": []any{leaseGet(http.StatusCreated, false)}},
		{"id": "http-no-redirect", "steps": []any{httpSelfStep("GET", "/v1/selftest/redirect", 307, map[string]any{"code": "ok"})}},
		{"id": "hb-held", "steps": leaseHeartbeatSteps(false)},
		{"id": "hb-stopped-still-live", "steps": leaseHeartbeatSteps(true)},
		{"id": "hb-none", "steps": []any{
			map[string]any{
				"http": map[string]any{"actor": "hb", "method": "POST", "path": "/v1/session/refresh",
					"auth": map[string]string{"bearer": "hb.session_bearer"}, "body": map[string]int{"schema_version": 1}},
				"expect": map[string]any{"status": 200, "body": map[string]string{"code": "ok"}},
			},
			leaseWait(), leaseGet(http.StatusOK, true),
		}},
	}
	var rows strings.Builder
	for _, vector := range vectors {
		vector["title"] = vector["id"]
		rows.WriteString("| `" + vector["id"].(string) + "` |\n")
	}
	suite, err := json.Marshal(map[string]any{
		"schema_version": 1, "suite": "httpself", "setup": "ext", "vectors": vectors,
	})
	if err != nil || os.WriteFile(filepath.Join(dir, "vectors", "httpself.json"), suite, 0600) != nil {
		t.Fatal("cannot write HTTP self-test suite")
	}
	index, err := os.OpenFile(filepath.Join(dir, "contract-tests.md"), os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		t.Fatal("cannot open self-test index")
	}
	_, err = index.WriteString(rows.String())
	if closeErr := index.Close(); err != nil || closeErr != nil {
		t.Fatal("cannot extend self-test index")
	}
	pkg, findings := load.Load(dir)
	if len(findings) != 0 {
		t.Fatalf("load HTTP self-test package: %+v", findings)
	}
	key := randomKey()
	server, ca := externalServer(t, leaseHandler(key))
	scratch := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, scratch)
	}
	return pkg, Options{Server: server.URL, Only: ids, Preset: map[string]match.Value{
		"trust_root_file": {V: ca}, "hb.session_bearer": {V: key, Secret: true},
	}}
}

func httpSelfStep(method, path string, status int, body map[string]any) map[string]any {
	return map[string]any{
		"http":   map[string]any{"actor": "hb", "method": method, "path": path},
		"expect": map[string]any{"status": status, "body": body},
	}
}

func leaseGet(status int, live bool) map[string]any {
	return httpSelfStep("GET", "/v1/selftest/lease", status, map[string]any{"code": "ok", "data": map[string]bool{"live": live}})
}

func leaseHarness(action string, args map[string]any) map[string]any {
	return map[string]any{"harness": map[string]any{"action": action, "args": args}}
}

func leaseWait() map[string]any { return leaseHarness("wait", map[string]any{"seconds": 3.5}) }

func leaseHeartbeatSteps(expectLiveAfterStop bool) []any {
	return []any{
		leaseHarness("heartbeat", map[string]any{"actor": "hb", "refresh": true, "readiness": nil, "every_seconds": 0.5}),
		leaseWait(), leaseGet(http.StatusOK, true),
		leaseHarness("heartbeat_stop", map[string]any{"actor": "hb"}),
		leaseWait(), leaseGet(http.StatusOK, expectLiveAfterStop),
	}
}

func leaseHandler(key string) http.Handler {
	var mu sync.Mutex
	var deadline time.Time
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/session/refresh", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mu.Lock()
		deadline = time.Now().Add(2 * time.Second)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":"ok"}`)
	})
	mux.HandleFunc("GET /v1/selftest/lease", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		live := time.Now().Before(deadline)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "ok", "data": map[string]bool{"live": live}})
	})
	mux.HandleFunc("GET /v1/selftest/redirect", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "/v1/selftest/lease")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTemporaryRedirect)
		_, _ = io.WriteString(w, `{"code":"ok"}`)
	})
	return mux
}

func TestHTTPStatusPair(t *testing.T) {
	pkg, opts := httpSelfTestOptions(t, []string{"http-right-status", "http-wrong-status", "http-no-redirect"})
	report := Run(t.Context(), pkg, opts)
	assertResults(t, report, map[string]string{
		"http-right-status": "passed", "http-wrong-status": "failed", "http-no-redirect": "passed",
	})
	for _, row := range report.Results {
		if row.ID == "http-wrong-status" {
			logStubFailure(t, row, "HTTP status differs (expected 201, actual 200; code=ok)", false)
		}
	}
}

func TestHTTPRejectsUntrustedPeer(t *testing.T) {
	pkg, opts := httpSelfTestOptions(t, []string{"http-right-status"})
	_, unrelatedCA := testCertificates(t)
	opts.Preset["trust_root_file"] = match.Value{V: unrelatedCA}
	report := Run(t.Context(), pkg, opts)
	assertResults(t, report, map[string]string{"http-right-status": "failed"})
	if len(report.Results) != 1 || !strings.HasSuffix(report.Results[0].Reason, ": HTTP request failed") {
		t.Fatal("expected TLS trust failure at the HTTP step")
	}
}

func TestHTTPStepWire(t *testing.T) {
	for _, tc := range []struct {
		name, request, body, auth, key string
	}{
		{"json with bearer", `"body":{"n":7},"auth":{"bearer":"hb.session_bearer"},"idempotency_key":"example-key"`,
			`{"n":7}`, "Bearer example-session", "example-key"},
		{"literal text without key", `"body_text":" { \"n\":7 } ","auth":{"literal":"example-literal"},"idempotency_key":null`,
			` { "n":7 } `, "Bearer example-literal", ""},
		{"null auth and key", `"body":{},"auth":null,"idempotency_key":null`, "{}", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := &executor{httpClient: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(r.Body)
				if err != nil || string(body) != tc.body {
					t.Error("wrong request body bytes")
				}
				if r.Host != "bus.example.test:8443" || r.Header.Get("Content-Type") != "application/json" ||
					r.Header.Get("X-Example") != "example-value" || r.Header.Get("Authorization") != tc.auth ||
					r.Header.Get("Idempotency-Key") != tc.key {
					t.Error("wrong request headers")
				}
				return jsonResponse(`{"code":"ok"}`), nil
			})}}
			x.vars.seed(map[string]match.Value{"hb.session_bearer": {V: "example-session", Secret: true}})
			steps := testSteps(t, `[{"http":{"method":"POST","path":"/",
				"headers":{"X-Example":"example-value","Idempotency-Key":"example-override"},`+tc.request+`},
				"expect":{"status":200,"body":{"code":"ok"}}}]`)
			if err := x.runSteps(t.Context(), steps, nil, "/vectors/0"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestHeartbeatLeasePair(t *testing.T) {
	pkg, opts := httpSelfTestOptions(t, []string{"hb-held", "hb-stopped-still-live", "hb-none"})
	report := Run(t.Context(), pkg, opts)
	assertResults(t, report, map[string]string{
		"hb-held": "passed", "hb-stopped-still-live": "failed", "hb-none": "failed",
	})
	for _, row := range report.Results {
		switch row.ID {
		case "hb-stopped-still-live":
			logStubFailure(t, row, "/steps/5:", false)
		case "hb-none":
			logStubFailure(t, row, "/steps/2:", false)
		}
	}
}

func TestHeartbeatRoundWire(t *testing.T) {
	type request struct {
		path, method, query, key string
		body                     map[string]any
	}
	var got []request
	x := &executor{ctx: t.Context(), httpClient: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "Bearer example-session" {
			t.Error("heartbeat did not use the current session")
		}
		var body map[string]any
		if r.Body != nil && r.Body != http.NoBody {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error("cannot decode heartbeat body")
			}
		}
		got = append(got, request{r.URL.Path, r.Method, r.URL.RawQuery, r.Header.Get("Idempotency-Key"), body})
		if r.URL.Path == "/v1/session/refresh" {
			return nil, errors.New("synthetic refresh failure")
		}
		return jsonResponse(`{"code":"ok"}`), nil
	})}}
	x.vars.seed(map[string]match.Value{"hb.session_bearer": {V: "example-session", Secret: true}})
	readiness := "ready"
	args := heartbeatArgs{Actor: "hb", Refresh: true, Read: true, Readiness: &readiness}
	_ = x.heartbeatRound(x.ctx, nil, args)
	_ = x.heartbeatRound(x.ctx, nil, args)
	if len(got) != 6 {
		t.Fatal("heartbeat did not continue after failed refresh")
	}
	for _, offset := range []int{0, 3} {
		refresh, observation, read := got[offset], got[offset+1], got[offset+2]
		if refresh.path != "/v1/session/refresh" || refresh.method != "POST" || refresh.key == "" ||
			len(refresh.body) != 1 || refresh.body["schema_version"] != float64(1) {
			t.Error("expected keyed refresh without presence")
		}
		if observation.path != "/v1/observation/report" || observation.method != "POST" || observation.key != "" ||
			observation.body["subject"] != "wake_readiness" || observation.body["value"] != readiness ||
			observation.body["interval_seconds"] != float64(2) || observation.body["observation_id"] == "" ||
			observation.body["observation_id"] == nil {
			t.Error("expected unkeyed wake-readiness observation")
		}
		if read.path != "/v1/message/read" || read.method != "GET" || read.query != "wait_seconds=0" ||
			read.key != "" || read.body != nil {
			t.Error("expected unkeyed message read with no wait")
		}
	}
	first, _ := got[1].body["observed_at"].(string)
	second, _ := got[4].body["observed_at"].(string)
	if _, err := time.Parse("2006-01-02T15:04:05.000Z", first); err != nil || first >= second ||
		x.clock.stamp(0) <= second {
		t.Error("heartbeat observations did not advance the harness clock")
	}
	if got[0].key == got[3].key || got[1].body["observation_id"] == got[4].body["observation_id"] {
		t.Error("heartbeat must use fresh request keys and observation IDs")
	}
}

func TestHeartbeatReplaceAndStopDrain(t *testing.T) {
	x := &executor{ctx: t.Context(), heartbeats: make(map[string]heartbeat)}
	x.vars.seed(map[string]match.Value{"hb.session_bearer": {V: "example-session", Secret: true}})
	started := make(chan string, 1)
	release := make(chan struct{})
	defer close(release)
	x.httpClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		select {
		case started <- r.URL.Path:
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
		select {
		case <-release:
			return jsonResponse(`{"code":"ok"}`), nil
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
	})}

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	await := func(ch <-chan struct{}, message string) {
		t.Helper()
		select {
		case <-ch:
		case <-ctx.Done():
			t.Fatal(message)
		}
	}
	assertCall := func(path string) {
		t.Helper()
		select {
		case actual := <-started:
			if actual != path {
				t.Fatalf("expected %s, got %s", path, actual)
			}
		case <-ctx.Done():
			t.Fatalf("expected a heartbeat request to %s", path)
		}
	}
	assertDraining := func(done <-chan struct{}) {
		t.Helper()
		select {
		case <-done:
			t.Fatal("heartbeat returned before its in-flight request finished")
		default:
		}
	}

	if err := x.startHeartbeat([]byte(`{"actor":"hb","refresh":true,"every_seconds":60}`)); err != nil {
		t.Fatal(err)
	}
	first := x.heartbeats["hb"]
	assertCall("/v1/session/refresh")
	replaced := make(chan struct{})
	go func() {
		defer close(replaced)
		if err := x.startHeartbeat([]byte(`{"actor":"hb","read":true,"every_seconds":60}`)); err != nil {
			t.Error(err)
		}
	}()
	await(first.stop, "replacement did not stop its predecessor")
	assertDraining(replaced)
	select {
	case release <- struct{}{}:
	case <-ctx.Done():
		t.Fatal("in-flight heartbeat request was not waiting")
	}
	await(replaced, "replacement did not start after the first request finished")

	second := x.heartbeats["hb"]
	assertCall("/v1/message/read")
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		x.stopHeartbeat("hb")
	}()
	await(second.stop, "heartbeat_stop did not signal its loop")
	assertDraining(stopped)
	select {
	case release <- struct{}{}:
	case <-ctx.Done():
		t.Fatal("in-flight heartbeat request was not waiting")
	}
	await(stopped, "heartbeat_stop did not return after the request finished")
	if _, running := x.heartbeats["hb"]; running {
		t.Error("stopped heartbeat remains registered")
	}
}

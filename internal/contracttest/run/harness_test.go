package run

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
)

func contextForTest(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	return ctx, cancel
}

func TestHarnessClock(t *testing.T) {
	var clock harnessClock
	format := regexp.MustCompile(`^.{19}\.[0-9]{3}Z$`)
	last := ""
	for range 40 {
		got := clock.stamp(0)
		if !format.MatchString(got) || got <= last {
			t.Fatalf("clock stamp must increase at millisecond precision: %q then %q", last, got)
		}
		last = got
	}
	future := clock.stamp(3 * time.Second)
	if future <= last || clock.stamp(0) <= future {
		t.Fatal("clock did not advance past its previous future time")
	}
}

func TestReadFileTrimsOneNewline(t *testing.T) {
	x := &executor{}
	x.vars.seed(nil)
	path := filepath.Join(t.TempDir(), "contents")
	if err := os.WriteFile(path, []byte("line\n\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := x.readFile(path, "file"); err != nil || x.vars.storedString("file") != "line\n" {
		t.Fatalf("read_file did not trim one newline: %v", err)
	}
}

func TestLabelTable(t *testing.T) {
	var labels labels
	key := scopedLabel(t.Context(), "demo")
	if err := labels.reserve(key); err != nil {
		t.Fatal(err)
	}
	if _, ok := labels.lookup(key); ok {
		t.Error("an unfinished label resolved")
	}
	labels.capture(key, []byte("diagnostic"))
	if _, ok := labels.lookup(key); !ok {
		t.Error("a finished label did not resolve")
	}
	fixture := context.WithValue(t.Context(), labelScopeKey{}, "root")
	if _, ok := labels.lookup(scopedLabel(fixture, "demo")); ok {
		t.Error("label resolved in another scope")
	}
	if err := labels.reserve(key); err == nil || err.Error() != "duplicate label demo" {
		t.Errorf("duplicate label: %v", err)
	}
}

func TestBackgroundFailure(t *testing.T) {
	ctx, cancel := contextForTest(t)
	x := &executor{ctx: ctx, cancel: cancel, groups: make(map[string]*backgroundGroup)}
	x.vars.seed(nil)
	steps := testSteps(t, `[
	  {"harness":{"action":"schedule","args":{"after_seconds":0,"steps":[
	    {"harness":{"action":"unknown","args":{}}}
	  ]}}}
	]`)
	_ = x.runSteps(ctx, steps, nil, "/vectors/0")
	x.background.Wait()
	if x.backgroundErr == nil || x.backgroundErr.Error() != "/vectors/0/steps/0/harness/args/steps/0: unknown harness action" {
		t.Fatalf("missing background error: %v", x.backgroundErr)
	}
}

func TestHeartbeatRound(t *testing.T) {
	key := randomKey()
	ctx, cancel := contextForTest(t)
	x := &executor{ctx: ctx, cancel: cancel, heartbeats: make(map[string]heartbeat)}
	x.vars.seed(map[string]match.Value{"worker.session_bearer": {V: key}})
	seen := make(chan string, 3)
	x.httpClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			t.Error("heartbeat did not authenticate as the actor")
		}
		idempotency := r.Header.Get("Idempotency-Key")
		if (idempotency != "") != (r.URL.Path == "/v1/session/refresh") {
			t.Error("unexpected heartbeat idempotency header")
		}
		if r.URL.Path == "/v1/observation/report" {
			var body struct {
				Value, Subject string
				ObservationID  string `json:"observation_id"`
				Interval       int    `json:"interval_seconds"`
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.Value != "ready" || body.Subject != "wake_readiness" ||
				!strings.HasPrefix(body.ObservationID, "o-") || body.Interval != 2 {
				t.Error("malformed observation heartbeat")
			}
		}
		seen <- r.URL.RequestURI()
		return jsonResponse(`{"code":"ok"}`), nil
	})}
	if err := x.startHeartbeat([]byte(`{"actor":"worker","refresh":true,"readiness":"ready","read":true,"every_seconds":3600}`)); err != nil {
		t.Fatal(err)
	}
	defer x.stopHeartbeats()
	for _, want := range []string{"/v1/session/refresh", "/v1/observation/report", "/v1/message/read?wait_seconds=0"} {
		select {
		case got := <-seen:
			if got != want {
				t.Errorf("heartbeat called %q, want %q", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("heartbeat did not call %s", want)
		}
	}
	x.stopHeartbeat("worker")
}

func TestWriteCLIState(t *testing.T) {
	root := t.TempDir()
	trust := filepath.Join(root, "ca.pem")
	if err := os.WriteFile(trust, []byte("placeholder CA bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	x := &executor{tmp: root, schemas: newSchemaCheck(selfTestPackage(t))}
	x.vars.seed(map[string]match.Value{
		"trust_root_file": {V: trust}, "relay.connect": {V: "localhost:1"},
		"worker.base": {V: "c-example0000000000000000001"}, "worker.agent": {V: "a-example0000000000000000001"},
		"worker.session": {V: "s-example0000000000000000001"}, "alternate.bearer": {V: randomKey()},
	})
	x.vars.commitSession(nil, []byte(`{"data":{"session":{"id":"s-example0000000000000000001","project":"example-project","role":"worker"}}}`))
	args := []byte(`{"actor":"worker","conversation":"example-conv-worker","session_bearer":"alternate.bearer"}`)
	if err := x.writeCLIState(args); err != nil {
		t.Fatal(err)
	}
	dirs, err := x.actor("worker")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"client.json", "bearers.json"} {
		info, err := os.Stat(filepath.Join(dirs.config, "agent-bus", file))
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
			t.Errorf("%s was written with mode %o", file, info.Mode().Perm())
		}
	}
	data, err := os.ReadFile(filepath.Join(dirs.config, "agent-bus", "bearers.json"))
	if err != nil {
		t.Fatal(err)
	}
	var store struct {
		Sessions []struct{ Bearer string }
	}
	if json.Unmarshal(data, &store) != nil || len(store.Sessions) != 1 || store.Sessions[0].Bearer != x.vars.storedString("alternate.bearer") {
		t.Error("bearer store did not use the requested session bearer")
	}
	if err := x.replaceTrustRoot("worker"); err != nil {
		t.Fatal(err)
	}
	if contents, err := os.ReadFile(trust); err != nil || string(contents) != "placeholder CA bytes" {
		t.Error("replace_trust_root changed the shared CA")
	}
}

func TestCLIStdinAndExit(t *testing.T) {
	x := &executor{tmp: t.TempDir(), cli: fakeCLI}
	x.vars.seed(nil)
	steps := testSteps(t, `[
	  {"cli":{"actor":"operator","argv":["agent-bus","stdin"],"stdin_text":"first\nsecond"},
	   "expect":{"exit":0,"body":{"input":"first\nsecond"}}},
	  {"cli":{"actor":"operator","argv":["agent-bus","exit","3"]},
	   "expect":{"exit":3,"body":{"code":"example-exit"}}}
	]`)
	if err := x.runSteps(t.Context(), steps, nil, "/vectors/0"); err != nil {
		t.Fatal(err)
	}
}

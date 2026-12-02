package run

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/platform"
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
	dir := t.TempDir()
	x := workspaceExecutor(t, dir)
	x.vars.seed(nil)
	path := filepath.Join(dir, "contents")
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
	x := workspaceExecutor(t, root)
	x.schemas = newSchemaCheck(selfTestPackage(t))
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
	configDir := filepath.Join(dirs.config, "agent-bus")
	for _, name := range []string{".", "client.json", "bearers.json"} {
		if err := platform.CheckOwnerOnly(filepath.Join(configDir, name)); err != nil {
			t.Fatalf("CLI state %s is not owner-only: %v", name, err)
		}
	}
	bearersPath := filepath.Join(configDir, "bearers.json")
	data, err := os.ReadFile(bearersPath)
	if err != nil {
		t.Fatal(err)
	}
	var store struct {
		Sessions []struct{ Bearer string }
	}
	if json.Unmarshal(data, &store) != nil || len(store.Sessions) != 1 || store.Sessions[0].Bearer != x.vars.storedString("alternate.bearer") {
		t.Error("bearer store did not use the requested session bearer")
	}
	reader, err := platform.OpenOwnerOnly(bearersPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := x.writeCLIState([]byte(`{"actor":"worker","include":[]}`)); err != nil {
		t.Fatal(err)
	}
	prior, err := io.ReadAll(reader)
	if err != nil || !bytes.Equal(prior, data) {
		t.Fatal("rewriting CLI state changed the file held by an existing reader")
	}
	current, err := platform.OpenOwnerOnly(bearersPath)
	if err != nil {
		t.Fatal(err)
	}
	defer current.Close()
	updated, err := io.ReadAll(current)
	if err != nil || json.Unmarshal(updated, &store) != nil || len(store.Sessions) != 0 {
		t.Fatal("rewriting CLI state did not publish the replacement bearer store")
	}
	if err := x.replaceTrustRoot("worker"); err != nil {
		t.Fatal(err)
	}
	if contents, err := os.ReadFile(trust); err != nil || string(contents) != "placeholder CA bytes" {
		t.Error("replace_trust_root changed the shared CA")
	}
}

func TestCLIStdinAndExit(t *testing.T) {
	x := workspaceExecutor(t, t.TempDir())
	x.cli = fakeCLI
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
	steps = testSteps(t, `[
	  {"cli":{"actor":"operator","argv":["agent-bus","exit","2"]},"expect":{"exit":3}}
	]`)
	const want = "/vectors/0/steps/0: CLI exit code differs (expected 3, actual 2; code=<redacted>)"
	if err := x.runSteps(t.Context(), steps, nil, "/vectors/0"); err == nil || err.Error() != want {
		t.Error("runner did not preserve the step location and safe exit mismatch details")
	}
}

func workspaceExecutor(t *testing.T, dir string) *executor {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return &executor{tmp: dir, workspace: root}
}

func TestHarnessWorkspaceConfinement(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	x := workspaceExecutor(t, dir)
	x.vars.seed(nil)
	target := filepath.Join(outside, "data")
	if err := os.WriteFile(target, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	parentLink, fileLink := filepath.Join(dir, "outside-dir"), filepath.Join(dir, "outside-file")
	if err := os.Symlink(outside, parentLink); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks are unavailable")
		}
		t.Fatal(err)
	}
	if err := os.Symlink(target, fileLink); err != nil {
		t.Fatal(err)
	}
	if err := x.writePrivateWorkspaceFile(filepath.Join("outside-dir", "data"), []byte("modified")); err == nil {
		t.Error("private file publication escaped the workspace")
	}
	for _, path := range []string{target, "../data", fileLink, filepath.Join(parentLink, "data")} {
		if err := x.readFile(path, "value"); err == nil {
			t.Errorf("read escaped the workspace for %q", filepath.Base(path))
		}
		if err := x.changeFile("write_file", "", path, "modified", "777"); err == nil {
			t.Errorf("write escaped the workspace for %q", filepath.Base(path))
		}
	}
	if err := x.changeFile("make_dir", "", parentLink, "", "0775"); err == nil {
		t.Error("make_dir accepted an escaping symlink")
	}
	dirs, err := x.actor("worker")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dirs.config, "agent-bus")); err != nil {
		t.Fatal(err)
	}
	if err := x.changeFile("loosen_config_dir", "worker", "", "", "0775"); err == nil {
		t.Error("chmod escaped the workspace")
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "outside" {
		t.Fatal("outside file was changed")
	}
	if err := x.changeFile("write_file", "", filepath.Join(dir, "inside"), "sample", "600"); err != nil {
		t.Fatal(err)
	}
	if err := x.readFile("inside", "value"); err != nil || x.vars.storedString("value") != "sample" {
		t.Fatal("workspace file was not written and read")
	}
}

func TestHarnessFixtureModes(t *testing.T) {
	dir := t.TempDir()
	x := workspaceExecutor(t, dir)
	if err := x.changeFile("make_dir", "", "private", "", "0700"); err != nil {
		t.Fatal(err)
	}
	if err := platform.CheckOwnerOnly(filepath.Join(dir, "private")); err != nil {
		t.Fatal(err)
	}
	if err := x.changeFile("make_dir", "", "loose", "", "0775"); err != nil {
		t.Fatal(err)
	}
	if err := platform.CheckOwnerOnly(filepath.Join(dir, "loose")); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("loose root should fail the product's owner check: %v", err)
	}
	if err := x.changeFile("write_file", "", "loose-file", "placeholder", "0640"); err != nil {
		t.Fatal(err)
	}
	if file, err := platform.OpenOwnerOnly(filepath.Join(dir, "loose-file")); !errors.Is(err, os.ErrPermission) {
		if file != nil {
			file.Close()
		}
		t.Fatalf("loose file should fail the product's owner check: %v", err)
	}
	dirs, err := x.actor("worker")
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dirs.config, "agent-bus")
	if err := platform.CreateOwnerOnlyDir(config); err != nil {
		t.Fatal(err)
	}
	if err := platform.CheckOwnerOnly(config); err != nil {
		t.Fatal(err)
	}
	if err := x.changeFile("write_file", "", filepath.Join(config, "sample"), "first", "0600"); err != nil {
		t.Fatal(err)
	}
	relative, err := x.workspacePath(filepath.Join(config, "sample"))
	if err != nil {
		t.Fatal(err)
	}
	if err := x.writePrivateWorkspaceFile(relative, []byte("updated")); err != nil {
		t.Fatal(err)
	}
	if err := x.changeFile("loosen_config_dir", "worker", "", "", "0775"); err != nil {
		t.Fatal(err)
	}
	if err := platform.CheckOwnerOnly(config); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("loose config should fail the product's owner check: %v", err)
	}
	file, err := platform.OpenOwnerOnly(filepath.Join(config, "sample"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil || string(data) != "updated" {
		t.Fatalf("private file after replacement and directory chmod: %q, %v", data, err)
	}
}

func TestHarnessFileError(t *testing.T) {
	x := workspaceExecutor(t, t.TempDir())
	path := filepath.Join(x.tmp, "missing", "fixture")
	const content = "fixture contents must stay private"
	err := x.changeFile("write_file", "", path, content, "0600")
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected a wrapped missing-parent error, got %v", err)
	}
	message := err.Error()
	if !strings.Contains(message, `write_file "missing/fixture"`) ||
		strings.Contains(message, x.tmp) || strings.Contains(message, content) {
		t.Fatal("expected the action and workspace-relative path without absolute paths or contents")
	}

	x.vars.seed(map[string]match.Value{"fixture.path": {V: path, Secret: true}})
	err = x.changeFile("write_file", "", path, content, "0600")
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), `write_file "<secret>"`) ||
		strings.Contains(err.Error(), "missing") {
		t.Fatal("expected the wrapped error with the bound path redacted")
	}
}

func TestCLIRequiresRequestedSignal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("timed CLI signals are unsupported on Windows")
	}
	x := workspaceExecutor(t, t.TempDir())
	x.cli = fakeCLI
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	steps := testSteps(t, `[
	  {"cli":{"actor":"operator","argv":["agent-bus","exit","0"],"signal":{"name":"SIGTERM","after_seconds":60}},
	   "expect":{"exit":0,"body":{"code":"example-exit"}}}
	]`)
	if err := x.runSteps(ctx, steps, nil, ""); err == nil || !strings.Contains(err.Error(), "signal was not delivered") {
		t.Fatalf("accepted early exit without signal delivery: %v", err)
	}
	steps = testSteps(t, `[
	  {"cli":{"actor":"operator","argv":["agent-bus","wait-for-signal"],"signal":{"name":"SIGTERM","after_seconds":1}},
	   "expect":{"exit":0,"body":{"code":"ok"}}}
	]`)
	if err := x.runSteps(ctx, steps, nil, ""); err != nil {
		t.Fatalf("rejected clean exit after signal delivery: %v", err)
	}
}

func TestHarnessRequiresNestedSteps(t *testing.T) {
	x := &executor{}
	for _, action := range []string{"background", "schedule"} {
		steps := testSteps(t, `[{"harness":{"action":"`+action+`","args":{}}}]`)
		if err := x.runSteps(t.Context(), steps, nil, ""); err == nil || !strings.Contains(err.Error(), "requires steps") {
			t.Fatalf("%s accepted missing steps: %v", action, err)
		}
	}
}

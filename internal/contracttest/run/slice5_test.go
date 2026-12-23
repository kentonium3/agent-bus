package run

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func slice5Package(t *testing.T, name string) *model.Package {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "docs", "design", name)
	pkg, findings := load.Load(dir)
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	return pkg
}

func TestSlice5RegistrationsAndPreflight(t *testing.T) {
	base := slice5Package(t, "slice-1-contracts")
	pkg := slice5Package(t, "slice-5-contracts")
	actions := func(pkg *model.Package) []any {
		schema := pkg.Schemas["urn:agent-bus:contract:vector:1"].Doc.(map[string]any)
		for _, key := range []string{"$defs", "harness_step", "properties", "harness", "properties", "action"} {
			schema = schema[key].(map[string]any)
		}
		return schema["enum"].([]any)
	}
	baseNames := make(map[any]bool)
	for _, name := range actions(base) {
		baseNames[name] = true
	}
	var added int
	for _, name := range actions(pkg) {
		if baseNames[name] {
			continue
		}
		added++
		if entry, ok := defaultRegistry().lookup(name.(string)); !ok || entry.handler == nil {
			t.Errorf("missing registration: %s", name)
		}
	}
	if added != 4 {
		t.Errorf("registrations required by schema: %d, want 4", added)
	}
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if vector.CI != nil && !*vector.CI {
				continue
			}
			setup := suite.Setup
			if vector.Setup != nil {
				setup = *vector.Setup
			}
			chain, ok := fixtureChain(pkg, setup)
			if !ok {
				t.Fatalf("%s: fixture chain unresolved", vector.ID)
			}
			for _, goos := range []string{"linux", "windows"} {
				if reason, pending := Preflight(chain, &vector, Managed, goos); pending &&
					!(goos == "windows" && reason == "os:windows") {
					t.Errorf("%s on %s: pending %s", vector.ID, goos, reason)
				}
			}
		}
	}
}

func slice5Executor(t *testing.T) *executor {
	t.Helper()
	tmp := t.TempDir()
	root := filepath.Join(tmp, "bus")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	workspace, err := os.OpenRoot(tmp)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = workspace.Close() })
	x := &executor{tmp: tmp, workspace: workspace}
	x.vars.values = make(map[string]match.Value)
	if err := x.bind("root", root); err != nil {
		t.Fatal(err)
	}
	return x
}

func runSlice5Step(t *testing.T, x *executor, raw string) error {
	t.Helper()
	step := testSteps(t, "["+raw+"]")[0]
	return x.runStep(t.Context(), step, step.Raw, "/steps/0")
}

func TestSlice5CounterWait(t *testing.T) {
	for _, tc := range []struct {
		name, arguments, want string
		polls                 int
	}{
		{"rises", `{"counter":"retention.test","at_least":3}`, "", 3},
		{"times out", `{"counter":"retention.test","at_least":10,"timeout_seconds":0.05}`, "counter_wait: counter did not reach its minimum in time", 1},
		{"strict args", `{"counter":"retention.test","at_least":1,"extra":true}`, "invalid counter_wait arguments", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := slice5Executor(t)
			x.bindSecret("operator.bearer", "fixture-marker")
			var polls int
			x.httpClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method != "GET" || r.URL.Path != "/v1/controller/status" || r.Header.Get("Authorization") != "Bearer fixture-marker" {
					t.Error("unexpected poll request")
				}
				polls++
				body := fmt.Sprintf(`{"data":{"counters":{"retention.test":%d}}}`, polls)
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			err := runSlice5Step(t, x, `{"harness":{"action":"counter_wait","args":`+tc.arguments+`}}`)
			if (err == nil && tc.want != "") || (err != nil && err.Error() != tc.want) || polls != tc.polls {
				t.Fatalf("polls = %d, error = %v", polls, err)
			}
		})
	}
}

func TestSlice5SnapshotInspect(t *testing.T) {
	x := slice5Executor(t)
	x.schemas = newSchemaCheck(slice5Package(t, "slice-5-contracts"))
	dir := filepath.Join(x.vars.storedString("root"), "snapshots")
	if err := platform.CreateOwnerOnlyDir(dir); err != nil {
		t.Fatal(err)
	}
	data := []byte("snapshot contents")
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	name := "store-f1-g3-" + digest[:12] + ".db"
	manifest := fmt.Sprintf(`{"format_version":1,"generation":3,"last_sequence":7,"sha256":%q,"taken_at":"2000-01-01T00:00:00.000Z","hat":"example","origin":"https://bus.example.test:8443"}`, digest)
	database, err := platform.CreateOwnerOnly(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, name+".manifest.json")
	if err := os.WriteFile(manifestPath, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	_ = x.bind("selected", name)
	step := fmt.Sprintf(`{"harness":{"action":"snapshot_inspect","args":{"snapshot":"selected","expect_manifest":%s,"into":"inspected"}}}`, manifest)
	if err := runSlice5Step(t, x, step); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]any{
		"inspected": name, "inspected.sha256_12": digest[:12], "inspected.sha256": digest,
		"inspected.generation": json.Number("3"), "inspected.last_sequence": json.Number("7"),
		"inspected.format_version": json.Number("1"), "inspected.taken_at": "2000-01-01T00:00:00.000Z",
		"inspected.hat": "example", "inspected.origin": "https://bus.example.test:8443",
	} {
		if got, _ := x.vars.Lookup(key); got.V != want {
			t.Errorf("incorrect snapshot binding %s", key)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := runSlice5Step(t, x, step); err == nil || !strings.Contains(err.Error(), "digest differs") {
		t.Fatalf("wanted database digest mismatch, got %v", err)
	}
}

// Risk: the runner accepts a format 7 snapshot named for its store alone, or
// one whose settings file is missing, shared, or not the declared bytes, so a
// candidate that drops either still passes every snapshot vector.
func TestSlice5SnapshotInspectChecksNameAndSettingsFile(t *testing.T) {
	x := slice5Executor(t)
	x.schemas = newSchemaCheck(slice5Package(t, "slice-5-contracts"))
	dir := filepath.Join(x.vars.storedString("root"), "snapshots")
	if err := platform.CreateOwnerOnlyDir(dir); err != nil {
		t.Fatal(err)
	}
	data, stored := []byte("snapshot contents"), []byte("{}")
	digest, settings := fmt.Sprintf("%x", sha256.Sum256(data)), fmt.Sprintf("%x", sha256.Sum256(stored))
	manifest := fmt.Sprintf(`{"format_version":7,"generation":3,"last_sequence":7,"sha256":%q,"taken_at":"2000-01-01T00:00:00.000Z","hat":"example","origin":"https://bus.example.test:8443","admin_settings":{"sha256":%q,"size":2}}`, digest, settings)
	both := fmt.Sprintf("%x", sha256.Sum256([]byte(digest+"\n"+settings)))[:12]
	member := filepath.Join(dir, "admin-settings-"+settings+".json")
	inspect := func(key string) error {
		t.Helper()
		name := "store-f7-g3-" + key + ".db"
		for file, content := range map[string][]byte{name: data, name + ".manifest.json": []byte(manifest)} {
			if err := platform.WriteAtomic(filepath.Join(dir, file), content, 0600); err != nil {
				t.Fatal(err)
			}
		}
		_ = x.bind("selected", name)
		return runSlice5Step(t, x, fmt.Sprintf(`{"harness":{"action":"snapshot_inspect","args":{"snapshot":"selected","expect_manifest":%s,"into":"inspected"}}}`, manifest))
	}
	// An owner-only file is published as the product does, so that it is
	// owner-only on every OS. Only the shared case uses a plain write.
	write := func(content []byte, mode os.FileMode) {
		t.Helper()
		_ = os.Remove(member)
		var err error
		if mode == 0600 {
			err = platform.WriteAtomic(member, content, mode)
		} else {
			err = os.WriteFile(member, content, mode)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	write(stored, 0600)
	if err := inspect(both); err != nil {
		t.Fatalf("a complete snapshot was refused: %v", err)
	}
	if got, _ := x.vars.Lookup("inspected.sha256_12"); got.V != both {
		t.Fatalf("bound %v, want the 12 characters in the name", got.V)
	}
	if err := inspect(digest[:12]); err == nil || !strings.Contains(err.Error(), "basename differs") {
		t.Fatalf("name for the store alone: %v", err)
	}
	for name, damage := range map[string]func(){
		"other bytes of the same size": func() { write([]byte("[]"), 0600) },
		"a longer file":                func() { write([]byte("{} "), 0600) },
		"a shared file":                func() { write(stored, 0644) },
		"no file":                      func() { _ = os.Remove(member) },
	} {
		damage()
		if err := inspect(both); err == nil || !strings.Contains(err.Error(), "settings") {
			t.Errorf("%s: snapshot_inspect returned %v, want a settings failure", name, err)
		}
	}
	// Only the declared size differs: the bytes, their digest and the name stay.
	write(stored, 0600)
	manifest = strings.Replace(manifest, `"size":2`, `"size":3`, 1)
	if err := inspect(both); err == nil || !strings.Contains(err.Error(), "settings") {
		t.Errorf("another declared size: snapshot_inspect returned %v, want a settings failure", err)
	}
}

func TestSlice5FileInspect(t *testing.T) {
	x := slice5Executor(t)
	dir := x.vars.storedString("root")
	path := filepath.Join(dir, "data")
	file, err := platform.CreateOwnerOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("data"); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	_ = x.bind("path", "data")
	_ = x.bind("size", json.Number("5"))
	step := `{"harness":{"action":"file_inspect","args":{"path_var":"path","expect":{"exists":true,"owner_only":true,"size_less_than_var":"size","sha256_var":"digest"}}}}`
	if err := runSlice5Step(t, x, step); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("%x", sha256.Sum256([]byte("data"))); x.vars.storedString("digest") != want {
		t.Fatal("incorrect digest binding")
	}
	_ = x.bind("digest", "different")
	if err := runSlice5Step(t, x, step); err == nil || err.Error() != "file digest differs" {
		t.Fatalf("wanted digest mismatch, got %v", err)
	}
	_ = x.bind("size", json.Number("4"))
	if err := runSlice5Step(t, x, step); err == nil || err.Error() != "file size is not below the bound size" {
		t.Fatalf("wanted equal size rejected, got %v", err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0640); err != nil {
			t.Fatal(err)
		}
		if err := runSlice5Step(t, x, step); err == nil || err.Error() != "file is not owner-only" {
			t.Fatalf("wanted group-readable file rejected, got %v", err)
		}
	}
	_ = x.bind("path", "missing")
	if err := runSlice5Step(t, x, `{"harness":{"action":"file_inspect","args":{"path_var":"path","expect":{"exists":false}}}}`); err != nil {
		t.Fatal(err)
	}
}

func TestSlice5FileMutate(t *testing.T) {
	for _, tc := range []struct {
		op, arguments, file, data string
		mode                      os.FileMode
		removeSource              bool
	}{
		{"copy", `"to":"other"`, "other", `{"field":10}`, 0, false},
		{"rename", `"to":"other"`, "other", `{"field":10}`, 0, true},
		{"delete", "", "", "", 0, true},
		{"flip_byte", `"offset":0`, "data", "\x84" + `"field":10}`, 0, false},
		{"set_json_member", `"pointer":"/field","value":1`, "data", `{"field":1}`, 0, false},
		{"chmod", `"mode":"0640"`, "data", `{"field":10}`, 0640, false},
	} {
		t.Run(tc.op, func(t *testing.T) {
			if tc.op == "chmod" && runtime.GOOS == "windows" {
				t.Skip("POSIX permissions")
			}
			x := slice5Executor(t)
			dir := x.vars.storedString("root")
			source := filepath.Join(dir, "data")
			if err := os.WriteFile(source, []byte(`{"field":10}`), 0600); err != nil {
				t.Fatal(err)
			}
			_ = x.bind("path", "data")
			arguments := fmt.Sprintf(`"op":%q,"path_var":"path"`, tc.op)
			if tc.arguments != "" {
				arguments += "," + tc.arguments
			}
			if err := runSlice5Step(t, x, `{"harness":{"action":"file_mutate","args":{`+arguments+`}}}`); err != nil {
				t.Fatal(err)
			}
			if tc.removeSource {
				if _, err := os.Stat(source); !os.IsNotExist(err) {
					t.Fatal("source was retained")
				}
			}
			if tc.file != "" {
				target := filepath.Join(dir, tc.file)
				data, err := os.ReadFile(target)
				if err != nil || string(data) != tc.data {
					t.Fatal("unexpected file contents")
				}
				if tc.mode != 0 {
					info, err := os.Stat(target)
					if err != nil || info.Mode().Perm() != tc.mode {
						t.Fatal("unexpected file mode")
					}
				}
			}
		})
	}
}

func TestSlice5FileMutateBoundary(t *testing.T) {
	x := slice5Executor(t)
	if err := x.workspace.WriteFile("outside", []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := x.workspace.WriteFile("bus/inside", []byte("inside"), 0600); err != nil {
		t.Fatal(err)
	}
	_ = x.bind("escaped", "../outside")
	_ = x.bind("absolute", filepath.Join(x.tmp, "outside"))
	for _, args := range []string{
		`{"op":"delete","path":"sub/../../outside"}`,
		`{"op":"delete","path_var":"absolute"}`,
		`{"op":"delete","path_var":"escaped"}`,
		`{"op":"rename","path":"inside","to":"../outside"}`,
	} {
		if err := runSlice5Step(t, x, `{"harness":{"action":"file_mutate","args":`+args+`}}`); err == nil {
			t.Fatal("accepted escaped path")
		}
	}
	if err := os.Symlink("..", filepath.Join(x.vars.storedString("root"), "link")); err == nil {
		if err := runSlice5Step(t, x, `{"harness":{"action":"file_mutate","args":{"op":"delete","path":"link/outside"}}}`); err == nil {
			t.Fatal("accepted symlink escape")
		}
	}
	x.server = &serverProcess{done: make(chan struct{})}
	if err := runSlice5Step(t, x, `{"harness":{"action":"file_mutate","args":{"op":"delete","path":"inside"}}}`); err == nil || err.Error() != "file_mutate: server is running" {
		t.Fatalf("wanted server-running error, got %v", err)
	}
	for _, name := range []string{"outside", "bus/inside"} {
		if _, err := x.workspace.Stat(name); err != nil {
			t.Fatal("unexpected file removal")
		}
	}
}

func TestSlice5LogCapture(t *testing.T) {
	const ready = `{"schema_version":1,"at":"2000-01-01T00:00:00.000Z","level":"info","component":"status","event":"ready"}`
	const shutdown = `{"schema_version":1,"at":"2000-01-01T00:00:00.000Z","level":"info","component":"status","event":"shutdown"}`
	schemas := newSchemaCheck(slice5Package(t, "slice-5-contracts"))
	for _, tc := range []struct {
		name, log, marker, want string
	}{
		{"ordered", ready + "\n\n" + shutdown + "\n", "fixture-marker", ""},
		{"invalid JSON", ready + "\ninvalid", "fixture-marker", "invalid log line 2"},
		{"schema violation", ready + "\n{}", "fixture-marker", "invalid log line 2"},
		{"forbidden marker", ready + "\n" + shutdown, "info", "forbidden stderr entry"},
		{"wrong order", shutdown + "\n" + ready, "fixture-marker", "did not occur in order"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := slice5Executor(t)
			x.schemas = schemas
			x.server = &serverProcess{stopped: true}
			_, _ = x.server.stderr.Write([]byte(tc.log))
			x.bindSecret("fixture.bearer", tc.marker)
			err := runSlice5Step(t, x, `{"harness":{"action":"log_capture","args":{"into":"log","validate_schema":"urn:agent-bus:contract:local.log-line:1","forbid_markers":["fixture.bearer"],"events_in_order":["ready","shutdown"]}}}`)
			if tc.want == "" {
				bound, _ := x.vars.Lookup("log")
				if lines, ok := bound.V.([]any); err != nil || !ok || len(lines) != 2 {
					t.Fatalf("could not bind log: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), tc.marker) {
				t.Fatal("missing value-free validation error")
			}
		})
	}
}

func TestSlice5StoreWriteAgeBeforeDispatch(t *testing.T) {
	x := slice5Executor(t)
	now := time.Date(2090, 1, 2, 3, 4, 5, 0, time.UTC)
	x.clock.last = now.Add(-time.Millisecond)
	x.reg = &registry{byName: make(map[string]registration)}
	called := false
	x.reg.add(registration{name: storeWriteKey, handler: func(_ context.Context, _ *executor, step model.Step, _ []byte, _ string) error {
		called = true
		var record map[string]string
		if err := json.Unmarshal(step.StoreWrite.Record, &record); err != nil {
			return err
		}
		stamp, err := time.Parse(time.RFC3339, record["committed_at"])
		if err != nil || !stamp.Equal(now.Add(-1500*time.Millisecond)) {
			t.Error("store_write did not receive a timestamp relative to the harness clock")
		}
		return nil
	}})
	const step = `{"store_write":{"record":{"committed_at":"placeholder"}},"subst":{"/store_write/record/committed_at":"ago:1.5"}}`
	if err := runSlice5Step(t, x, step); err != nil || !called {
		t.Fatalf("store_write was not dispatched: %v", err)
	}
	called = false
	if err := runSlice5Step(t, x, strings.Replace(step, "ago:1.5", "ago:-1.5", 1)); err == nil || called {
		t.Fatal("invalid age reached store_write")
	}
}

func TestSlice5RawHTML(t *testing.T) {
	x := slice5Executor(t)
	pkg := slice5Package(t, "slice-5-contracts")
	x.schemas = newSchemaCheck(pkg)
	x.bindSecret("operator.bearer", "fixture-marker")
	var step model.Step
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if vector.ID == "stat-page-html" {
				step = vector.Steps[len(vector.Steps)-1]
			}
		}
	}
	if step.HTTP == nil {
		t.Fatal("HTML vector step missing")
	}
	for _, tc := range []struct {
		body, contentType, want string
	}{
		{"<html><section>status</section></html>", "text/html; charset=utf-8", ""},
		{"<html>status</html>", "text/html; charset=utf-8", "HTML marker missing"},
		{"<section>Example status vector message.</section>", "text/html; charset=utf-8", "actual body failed schema validation"},
		{"<section>status</section>", "application/json", "header value differs"},
	} {
		x.httpClient = &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {tc.contentType}}, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}
		err := x.runStep(t.Context(), step, step.Raw, step.Pointer)
		if (tc.want == "" && err != nil) || (tc.want != "" && (err == nil || err.Error() != tc.want)) {
			t.Errorf("wanted %q, got %v", tc.want, err)
		}
	}
}

package run

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// recordVector runs one vector of the self-test package with extra steps.
func recordVector(t *testing.T, id, steps string) (VectorResult, []map[string]any, string) {
	t.Helper()
	requireLoopback(t)
	pkg := selfTestPackage(t)
	i := slices.IndexFunc(pkg.Suites[1].Vectors, func(v model.Vector) bool { return v.ID == id })
	vector := &pkg.Suites[1].Vectors[i]
	vector.Steps = append(vector.Steps, testSteps(t, steps)...)
	dir := filepath.Join(t.TempDir(), "recording")
	recorder, err := NewRecorder(dir, []string{id})
	if err != nil {
		t.Fatal(err)
	}
	report := Run(t.Context(), pkg, Options{CLI: fakeCLI, Only: []string{id}, Recorder: recorder})
	if len(report.Results) != 1 {
		t.Fatalf("report = %+v", report)
	}
	if err := recorder.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, id+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return report.Results[0], decodeLines(t, raw), string(raw)
}

func decodeLines(t *testing.T, raw []byte) []map[string]any {
	t.Helper()
	var docs []map[string]any
	for line := range bytes.Lines(raw) {
		var doc map[string]any
		if err := json.Unmarshal(line, &doc); err != nil {
			t.Fatalf("line %s: %v", line, err)
		}
		docs = append(docs, doc)
	}
	return docs
}

func kindOf(docs []map[string]any, kind string) []map[string]any {
	var found []map[string]any
	for _, doc := range docs {
		if doc["kind"] == kind {
			found = append(found, doc)
		}
	}
	return found
}

func stepAt(t *testing.T, docs []map[string]any, suffix string) map[string]any {
	t.Helper()
	for _, step := range kindOf(docs, "step") {
		if strings.HasSuffix(step["pointer"].(string), suffix) {
			return step
		}
	}
	t.Fatalf("no recorded step ends in %s", suffix)
	return nil
}

// at follows object names and list positions.
func at(value any, path ...any) any {
	for _, part := range path {
		switch p := part.(type) {
		case string:
			object, _ := value.(map[string]any)
			value = object[p]
		case int:
			list, _ := value.([]any)
			if p >= len(list) {
				return nil
			}
			value = list[p]
		}
	}
	return value
}

const recordedSteps = `[
  {"harness":{"action":"write_file","args":{"path":"placeholder","content":"{\"event\":\"synthetic\"}\nplain line\n"}},
   "subst":{"/harness/args/path":"template:{root}/shutdown-log"}},
  {"harness":{"action":"schedule","args":{"inline":true,"steps":[
    {"http":{"actor":"operator","method":"GET","path":"/v1/health/ready","auth":{"bearer":"operator.bearer"}},
     "expect":{"status":200,"body":{"code":"ok"},"elapsed_min_seconds":0}}]}}},
  {"harness":{"action":"background","args":{"name":"nested","steps":[
    {"cli":{"actor":"operator","argv":["agent-bus","echo-arg","example"]},"subst":{"/cli/argv/2":"operator.bearer"},
     "expect":{"exit":0,"body":{"value":"example"},"vars":{"/value":"operator.bearer"}}}]}}},
  {"harness":{"action":"join_background","args":{"name":"nested"}}},
  {"harness":{"action":"wait","args":{"seconds":0.02}}},
  {"harness":{"action":"server_stop","args":{}}},
  {"harness":{"action":"server_start","args":{}}},
  {"cli":{"actor":"operator","argv":["agent-bus","send","--json","--leak"]},"label":"leaky",
   "expect":{"exit":0,"body":{"code":"ok"}}},
  {"harness":{"action":"read_attempt","args":{"actor":"operator","into":"att","expect_state":"sent"}}},
  {"cli":{"actor":"operator","argv":["agent-bus","exit","2"]},"expect":{"exit":%d,"body":{"code":"example-exit"}}}
]`

func TestRecordingHoldsEveryPart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake controller needs SIGTERM to write its shutdown log")
	}
	for _, tc := range []struct {
		name, outcome string
		exit          int
	}{{"passing", "passed", 2}, {"failing", "failed", 3}} {
		t.Run(tc.name, func(t *testing.T) {
			result, docs, raw := recordVector(t, "managed-probe", fmt.Sprintf(recordedSteps, tc.exit))
			if result.Outcome != tc.outcome {
				t.Fatalf("outcome = %+v", result)
			}
			if docs[0]["kind"] != "vector" || docs[0]["id"] != "managed-probe" {
				t.Fatalf("first line = %v", docs[0])
			}
			end := docs[len(docs)-1]
			if end["kind"] != "end" || end["outcome"] != tc.outcome || end["reason"] != result.Reason ||
				end["complete"] != true || end["lines"] != float64(len(docs)) {
				t.Fatalf("last line = %v", end)
			}
			if failing := end["failing_step"]; tc.exit == 3 && failing != "/vectors/0/steps/10" || tc.exit == 2 && failing != nil {
				t.Errorf("failing step = %v", failing)
			}
			gaps, _ := end["not_recorded"].([]any)
			if len(gaps) != 1 || !strings.Contains(gaps[0].(string), "clean-up pass") {
				t.Errorf("not_recorded = %v", gaps)
			}

			fixture := stepAt(t, docs, "fixture root /steps/0")
			if at(fixture, "request", "argv", 0) != "agent-bus" || at(fixture, "answer", "exit") != 0.0 ||
				at(fixture, "answer", "stdout", "json", "code") != "ok" || at(fixture, "answer", "stdout", "newline") != true {
				t.Errorf("fixture step = %v", fixture)
			}
			nested := stepAt(t, docs, "/steps/2/harness/args/steps/0")
			if at(nested, "answer", "status") != 200.0 || at(nested, "answer", "body", "json", "code") != "ok" ||
				at(nested, "answer", "headers", "Content-Type", 0) != "application/json" || at(nested, "bearer") != "<bearer:operator>" {
				t.Errorf("inline step = %v", nested)
			}
			if at(nested, "matcher", "elapsed_min_seconds") != 0.0 || at(nested, "matcher", "elapsed_ms") == nil {
				t.Errorf("inline step matcher = %v", nested["matcher"])
			}
			background := stepAt(t, docs, "/steps/3/harness/args/steps/0")
			if at(background, "request", "argv", 2) != "<bearer:operator>" || at(background, "answer", "stdout", "json", "value") != "<bearer:operator>" ||
				at(background, "matcher", "killed") != false || at(background, "matcher", "stdout_closed") != false {
				t.Errorf("background step = %v", background)
			}
			last := stepAt(t, docs, "/steps/10")
			if at(last, "answer", "exit") != 2.0 || last["outcome"] != tc.outcome {
				t.Errorf("last step = %v", last)
			}
			if leaked := at(stepAt(t, docs, "/steps/8"), "answer", "stderr", "text"); leaked != "private diagnostic <retry:1>\n" {
				t.Errorf("leaked retry key = %v", leaked)
			}

			controllers := kindOf(docs, "controller")
			if len(controllers) != 2 {
				t.Fatalf("got %d controller starts, want 2", len(controllers))
			}
			for i, controller := range controllers {
				if controller["start"] != float64(i+1) || controller["exit"] != 0.0 ||
					at(controller, "log", 0, "event") != "synthetic" || at(controller, "log", 1) != "plain line" {
					t.Errorf("controller = %v", controller)
				}
				if at(controller, "store", "records", 0, "family") != "storage/meta" || at(controller, "store", "records", 0, "key", 0) != "meta" ||
					at(controller, "store", "records", 0, "value", "json", "format_version") != 3.0 || at(controller, "store", "counters_carry") != "absent" {
					t.Errorf("store at stop = %v", controller["store"])
				}
			}
			final := kindOf(docs, "store_at_end")
			if len(final) != 1 || at(final[0], "store", "records", 0, "family") != "storage/meta" {
				t.Errorf("store at the end = %v", final)
			}
			waits := kindOf(docs, "wait")
			if len(waits) != 1 || waits[0]["asked_ms"] != 20.0 || waits[0]["slept_ms"].(float64) < 20 || waits[0]["pointer"] != "/vectors/0/steps/5" {
				t.Errorf("waits = %v", waits)
			}
			if strings.Contains(raw, "unit-test-operator") {
				t.Error("the recording holds the operator credential")
			}
		})
	}
}

// Every way a controller can stop must leave its log and its store.
func TestRecordingOfEachControllerStop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake controller needs SIGTERM to write its shutdown log")
	}
	const log = `{"harness":{"action":"write_file","args":{"path":"placeholder","content":"last words\n"}},
	  "subst":{"/harness/args/path":"template:{root}/shutdown-log"}}`
	for name, tc := range map[string]struct {
		steps  string
		starts int
	}{
		"step": {`,{"harness":{"action":"server_stop","args":{}}}`, 1},
		"restart": {`,{"harness":{"action":"server_restart_after","args":{"seconds":0}}},{"harness":{"action":"wait","args":{"seconds":0.5}}},
		  {"harness":{"action":"wait_ready","args":{}}}`, 2},
		"failure":  {`,{"cli":{"actor":"operator","argv":["agent-bus","exit","2"]},"expect":{"exit":0,"body":{}}}`, 1},
		"teardown": {``, 1},
	} {
		t.Run(name, func(t *testing.T) {
			_, docs, _ := recordVector(t, "managed-probe", "["+log+tc.steps+"]")
			controllers := kindOf(docs, "controller")
			if len(controllers) != tc.starts {
				t.Fatalf("got %d controllers, want %d", len(controllers), tc.starts)
			}
			for _, controller := range controllers {
				if at(controller, "log", 0) != "last words" || at(controller, "store", "records", 0, "family") != "storage/meta" {
					t.Errorf("controller = %v", controller)
				}
			}
		})
	}
}

// A vector that never reaches its steps still has a recording.
func TestRecordingOfVectorWithoutRun(t *testing.T) {
	result, docs, _ := recordVector(t, "static-pending", `[]`)
	if result.Outcome != "pending" || len(docs) != 2 || docs[1]["outcome"] != "pending" || docs[1]["reason"] != result.Reason {
		t.Fatalf("recording = %v", docs)
	}
}

func TestRecordingShowsMissingEvidence(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "recording")
	recorder, err := NewRecorder(dir, []string{"never-ran", "no-store"})
	if err != nil {
		t.Fatal(err)
	}
	record := recorder.vector("no-store", "vectors/s.json")
	x := workspaceExecutor(t, t.TempDir())
	x.ctx = t.Context()
	x.vars.seed(map[string]match.Value{"root": {V: filepath.Join(x.tmp, "root")}})
	record.begin(x)
	if err := os.MkdirAll(filepath.Join(x.tmp, "root", "store.db"), 0o700); err != nil {
		t.Fatal(err)
	}
	record.atEnd(x)
	record.finish("passed", "")
	raw, err := os.ReadFile(filepath.Join(dir, "no-store.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	docs := decodeLines(t, raw)
	if end := docs[len(docs)-1]; end["complete"] != false || at(end, "problems", 0) == nil {
		t.Errorf("a store that cannot be read left the recording complete: %v", end)
	}
	err = recorder.Close()
	if err == nil || !strings.Contains(err.Error(), "never-ran") || !strings.Contains(err.Error(), "no-store") {
		t.Errorf("Close = %v, want both incomplete vectors", err)
	}
	inventory, err := os.ReadFile(filepath.Join(dir, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := decodeLines(t, inventory)[0]; got["complete"] != false || at(got, "vectors", 0) != "never-ran" {
		t.Errorf("inventory = %v", got)
	}
}

func TestRecorderDirectory(t *testing.T) {
	parent := t.TempDir()
	fresh := filepath.Join(parent, "fresh")
	if _, err := NewRecorder(fresh, nil); err != nil {
		t.Fatal(err)
	}
	if err := platform.CheckOwnerOnly(fresh); err != nil {
		t.Errorf("new directory: %v", err)
	}
	if _, err := NewRecorder(fresh, nil); err == nil {
		t.Error("a used directory was accepted")
	}
	if runtime.GOOS != "windows" {
		loose := filepath.Join(parent, "loose")
		if err := errors.Join(os.Mkdir(loose, 0o700), os.Chmod(loose, 0o755)); err != nil {
			t.Fatal(err)
		}
		if _, err := NewRecorder(loose, nil); err == nil {
			t.Error("a directory that others can read was accepted")
		}
	}
}

func TestRecordingOfJumpsAndWaits(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "recording")
	recorder, err := NewRecorder(dir, []string{"logical"})
	if err != nil {
		t.Fatal(err)
	}
	record := recorder.vector("logical", "vectors/s.json")
	synctest.Test(t, func(t *testing.T) {
		x := workspaceExecutor(t, t.TempDir())
		x.ctx, x.vectorID, x.heartbeats = t.Context(), "logical", make(map[string]heartbeat)
		x.vars.seed(map[string]match.Value{"lead.session_bearer": {V: "synthetic-session", Secret: true}})
		x.clock.logical, x.clock.at = true, time.Now()
		x.record = record
		record.begin(x)
		x.httpClient = &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
			time.Sleep(time.Second)
			return jsonResponse(`{"code":"ok"}`), nil
		})}
		steps := testSteps(t, `[
		  {"harness":{"action":"heartbeat","args":{"actor":"lead","refresh":true,"every_seconds":4}}},
		  {"harness":{"action":"wait","args":{"seconds":10}}}
		]`)
		if err := x.runSteps(x.ctx, steps, nil, "/vectors/0"); err != nil {
			t.Fatal(err)
		}
	})
	record.finish("passed", "")
	raw, err := os.ReadFile(filepath.Join(dir, "logical.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	docs := decodeLines(t, raw)
	beat := func(ms float64) any {
		return map[string]any{"actor": "lead", "at_ms": ms, "refresh": true, "read": false, "readiness": nil}
	}
	want := map[string]any{"kind": "jump", "pointer": "/vectors/0/steps/1", "from_ms": 2.0, "to_ms": 10002.0,
		"beats": []any{beat(4001), beat(8001)}, "path": "replay", "reason": "this harness has no other path", "error": nil}
	if got := kindOf(docs, "jump"); len(got) != 1 || fmt.Sprint(got[0]) != fmt.Sprint(want) {
		t.Errorf("jumps = %v, want %v", got, want)
	}
	// Two beats took two seconds of the ten.
	if got := kindOf(docs, "wait"); len(got) != 1 || got[0]["asked_ms"] != 10000.0 || got[0]["slept_ms"] != 8000.0 {
		t.Errorf("waits = %v", got)
	}
}

func testNamer(literal string, secrets ...namedValue) *namer {
	n := newNamer(time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC), secrets)
	n.keep([]byte(literal))
	return n
}

func TestNamesAreOneToOne(t *testing.T) {
	const lead, worker = "s-aaaaaaaaaaaaaaaaaaaaaaaaa1", "s-aaaaaaaaaaaaaaaaaaaaaaaaa2"
	secretA, secretB := randomKey(), randomKey()
	var r vectorRecord
	r.secret("lead.session_bearer", secretA)
	r.secret("lead.session_bearer", secretB) // The variable was bound again.
	r.secret("other.bearer", secretA)        // The same value under a second variable.
	r.secret("lead.base_bearer", "synthetic-base")
	r.secret("lead.base_bearer2", "synthetic-base-2")
	n := testNamer("m-example0000000000000000001 2026-01-01T00:00:00.000Z", r.secrets...)
	for _, tc := range []struct{ in, want string }{
		{"Bearer " + secretA, "Bearer <bearer:lead>"},
		{secretB, "<bearer:lead#2>"},
		{"synthetic-base-2 synthetic-base", "<bearer:lead.base-2> <bearer:lead.base>"},
		{worker + " " + lead + " " + worker, "<session:1> <session:2> <session:1>"},
		{fmt.Sprintf("%x", sha256.Sum256([]byte(secretA))), "<sha256:bearer:lead>"},
		{"2026-12-24T10:00:01.500Z", "<time:1500>"},
		{"2026-12-24T09:59:59.000Z", "<time:-1000>"},
		{"2026-12-24T10:00:01Z 2026-12-24T10:00:01.000Z", "<time:1000/0> <time:1000>"},
		{"2026-12-24T10:00:01.000000001Z", "<time:1000000001ns/9>"},
		{"9999-12-31T23:59:59.000Z", "9999-12-31T23:59:59.000Z"},
		{"m-example0000000000000000001 2026-01-01T00:00:00.000Z", "m-example0000000000000000001 2026-01-01T00:00:00.000Z"},
		{"3f2b8c1e-1111-4222-8333-444455556666", "<uuid:1>"},
	} {
		if got := n.text(tc.in); got != tc.want {
			t.Errorf("%q = %q, want %q", tc.in, got, tc.want)
		}
	}
	names := map[string]string{}
	for value, name := range n.assigned {
		if other, taken := names[name]; taken {
			t.Errorf("%s names both %s and %s", name, value, other)
		}
		names[name] = value
	}
}

// A port that is the start of a longer number is another value.
func TestNamesOfAddresses(t *testing.T) {
	n := testNamer("", namedValue{"localhost:4123", "<address:server.listen>"})
	if got := n.text("localhost:4123 localhost:41234"); got != "<address:server.listen> localhost:41234" {
		t.Errorf("got %q", got)
	}
}

func TestUnknownRandomValues(t *testing.T) {
	secret, digest := randomKey(), strings.Repeat("0123456789abcdef", 4)
	n := testNamer("")
	n.place = "step /vectors/0/steps/1"
	got := n.text("--channel-nonce " + secret + " digest " + digest)
	// It has the shape of a credential, so its value must not be written.
	if got != "--channel-nonce <opaque:1> digest "+digest {
		t.Errorf("got %q", got)
	}
	want := []unresolvedValue{{"<opaque:1>", n.place}, {digest, n.place}}
	if !slices.Equal(n.unresolved, want) {
		t.Errorf("unresolved = %v, want %v", n.unresolved, want)
	}
}

func TestReceiptNamesShowScopeAndKey(t *testing.T) {
	const session = "s-aaaaaaaaaaaaaaaaaaaaaaaaa1"
	known, err := storage.ReceiptHash([]any{"session", session}, "example-key-1")
	if err != nil {
		t.Fatal(err)
	}
	unknown, err := storage.ReceiptHash([]any{"session", session}, randomKey())
	if err != nil {
		t.Fatal(err)
	}
	n := testNamer("example-key-1")
	n.text(session)
	n.retryKeys["example-key-1"] = true
	n.receipts([]string{unknown, known})
	if got := n.text(known); got != "<receipt:session/session:1/example-key-1>" {
		t.Errorf("known receipt = %q", got)
	}
	if got := n.text(unknown); got != "<receipt:1>" {
		t.Errorf("unknown receipt = %q", got)
	}
	if !slices.Equal(n.unresolved, []unresolvedValue{{"<receipt:1>", "scope and retry key of a receipt"}}) {
		t.Errorf("unresolved = %v", n.unresolved)
	}
}

// The recorder lists the store families itself. A family that the product adds
// must be added here too, or its records would be missing without a trace.
func TestRecorderKnowsEveryStoreFamily(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "../../storage/keylayout/keylayout.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || spec.Names[0].Name != "layouts" {
			return true
		}
		for _, bucket := range spec.Values[0].(*ast.CompositeLit).Elts {
			owner, _ := strconv.Unquote(bucket.(*ast.KeyValueExpr).Key.(*ast.BasicLit).Value)
			for _, family := range bucket.(*ast.KeyValueExpr).Value.(*ast.CompositeLit).Elts {
				name, _ := strconv.Unquote(family.(*ast.KeyValueExpr).Key.(*ast.BasicLit).Value)
				want = append(want, owner+"/"+name)
			}
		}
		return false
	})
	slices.Sort(want)
	if len(want) == 0 || !slices.Equal(storeFamilies, want) {
		t.Errorf("storeFamilies = %v, want %v", storeFamilies, want)
	}
}

func TestStepsAreRecordedInDocumentOrder(t *testing.T) {
	r := &vectorRecord{}
	for _, pointer := range []string{"fixture root /steps/1", "fixture team /steps/0", "/vectors/3/steps/10",
		"/vectors/3/steps/2/harness/args/steps/0", "/vectors/3/steps/2", "fixture root /steps/0"} {
		r.steps = append(r.steps, &stepRecord{pointer: pointer})
	}
	var got []string
	for _, step := range r.orderedSteps() {
		got = append(got, step.pointer)
	}
	want := []string{"fixture root /steps/0", "fixture root /steps/1", "fixture team /steps/0", "/vectors/3/steps/2",
		"/vectors/3/steps/2/harness/args/steps/0", "/vectors/3/steps/10"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %q, want %q", got, want)
	}
}

func TestNilRecorder(t *testing.T) {
	var recorder *Recorder
	record := recorder.vector("any", "any")
	if record != nil {
		t.Fatal("a nil recorder made a record")
	}
	record.begin(nil)
	record.atEnd(nil)
	record.finish("passed", "")
	if step := record.step(context.Background(), nil, model.Step{}, nil, ""); step != nil {
		t.Fatal("a nil record made a step")
	}
}

// A variable can be bound again. The new address must not take the old name.
func TestReboundAddressGetsItsOwnName(t *testing.T) {
	r := &vectorRecord{}
	x := &executor{}
	for _, address := range []string{"127.0.0.1:4001", "127.0.0.1:4002"} {
		x.vars.seed(map[string]match.Value{"other.listen": {V: address}})
		r.variables(x)
	}
	n := testNamer("", r.places...)
	if got, want := n.text("127.0.0.1:4001 127.0.0.1:4002"), "<address:other.listen> <address:other.listen#2>"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// These two random values have no typical shape. They are found by their place.
func TestAttemptAndCounterBatchGetNames(t *testing.T) {
	const batch = "0123456789abcdef0123456789abcdef"
	r := &vectorRecord{origin: time.Now()}
	r.steps = []*stepRecord{{pointer: "/vectors/0/steps/0", step: model.Step{Kind: "cli"}, source: []byte(`{"cli":{}}`),
		cli: &match.CLIResult{Stdout: []byte(`{"attempt":"q7w2e9r4t1"}` + "\n")}}}
	r.controllers = []*controllerRecord{{start: 1, stopped: true, store: &storeCopy{carry: []byte(`{"version":1,"batch":"` + batch + `"}`), hasCarry: true}}}
	n := r.namer(nil)
	if got := n.text("--attempt q7w2e9r4t1 carry." + batch); got != "--attempt <attempt:1> carry.<batch:1>" {
		t.Errorf("got %q", got)
	}
}

// A vector that ran without a workspace shows no store. That is a gap.
func TestRecordingOfRunWithoutWorkspace(t *testing.T) {
	recorder, err := NewRecorder(filepath.Join(t.TempDir(), "recording"), []string{"early"})
	if err != nil {
		t.Fatal(err)
	}
	recorder.vector("early", "vectors/s.json").finish("failed", "cannot create vector workspace")
	if err := recorder.Close(); err == nil {
		t.Error("the recording counts as complete")
	}
}

// The last guard: a credential in a place that is not named stops the file.
func TestCredentialNeverReachesTheFile(t *testing.T) {
	dir, secret := filepath.Join(t.TempDir(), "recording"), randomKey()
	recorder, err := NewRecorder(dir, []string{"leak"})
	if err != nil {
		t.Fatal(err)
	}
	record := recorder.vector("leak", "vectors/"+secret)
	record.secret("lead.session_bearer", secret)
	record.finish("pending", "")
	raw, err := os.ReadFile(filepath.Join(dir, "leak.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), secret) || !strings.Contains(string(raw), "a credential was left in the recording") {
		t.Error("the file holds the credential or does not say what happened")
	}
	if recorder.Close() == nil {
		t.Error("the recording counts as complete")
	}
}

// Some vectors only start a hosted test and never create a bus root. That is
// an absent store. Once a controller has run, a missing root is a gap.
func TestMissingRootIsAGapOnlyAfterAController(t *testing.T) {
	for _, started := range []bool{false, true} {
		recorder, err := NewRecorder(filepath.Join(t.TempDir(), "recording"), []string{"hosted"})
		if err != nil {
			t.Fatal(err)
		}
		record := recorder.vector("hosted", "vectors/s.json")
		x := workspaceExecutor(t, t.TempDir())
		x.vars.seed(map[string]match.Value{"root": {V: filepath.Join(x.tmp, "root")}})
		record.begin(x)
		if started {
			record.controllers = []*controllerRecord{{start: 1, stopped: true, store: &storeCopy{absent: true}}}
		}
		record.atEnd(x)
		record.finish("passed", "")
		if err := recorder.Close(); (err != nil) != started {
			t.Errorf("controller started %t: Close = %v", started, err)
		}
		raw, err := os.ReadFile(filepath.Join(recorder.dir, "hosted.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		if says := strings.Contains(string(raw), "started no controller"); says == started {
			t.Errorf("controller started %t: the note is present: %t", started, says)
		}
	}
}

// productIDPrefixes finds the ID prefixes in the product source: the calls that
// make an ID, the places that give one another prefix, and the ID patterns.
func productIDPrefixes(t *testing.T) []string {
	t.Helper()
	word, pattern := regexp.MustCompile(`^[a-z]+-$`), regexp.MustCompile(`([a-z]+)-\[0-9a-z\]\{26\}`)
	found := map[string]bool{}
	for _, root := range []string{"../../../internal", "../../../cmd"} {
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && (entry.Name() == "contracttest" || entry.Name() == "testdata") {
				return filepath.SkipDir
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(node ast.Node) bool {
				switch node := node.(type) {
				case *ast.CallExpr:
					name, _ := node.Fun.(*ast.SelectorExpr)
					if name == nil || name.Sel.Name != "NewID" || len(node.Args) != 1 {
						break
					}
					letter, ok := node.Args[0].(*ast.BasicLit)
					if !ok {
						t.Errorf("%s: NewID without a literal prefix", path)
						break
					}
					prefix, _ := strconv.Unquote(letter.Value)
					found[prefix] = true
				case *ast.BinaryExpr:
					literal, _ := node.X.(*ast.BasicLit)
					if _, sliced := node.Y.(*ast.SliceExpr); literal == nil || !sliced {
						break
					}
					if text, _ := strconv.Unquote(literal.Value); word.MatchString(text) {
						found[strings.TrimSuffix(text, "-")] = true
					}
				case *ast.BasicLit:
					if node.Kind != token.STRING {
						break
					}
					text, _ := strconv.Unquote(node.Value)
					for _, match := range pattern.FindAllStringSubmatch(text, -1) {
						found[match[1]] = true
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return slices.Sorted(maps.Keys(found))
}

const idTail = "0a1b2c3d4e5f6g7h8i9j0k1l2m"

// A new kind of ID in the product needs a name here.
func TestEveryProductIDGetsAName(t *testing.T) {
	prefixes := productIDPrefixes(t)
	if len(prefixes) < 14 {
		t.Fatalf("found only the prefixes %q", prefixes)
	}
	for _, prefix := range prefixes {
		n := testNamer("")
		got := n.text("id " + prefix + "-" + idTail)
		if strings.Contains(got, idTail) || !strings.HasSuffix(got, ":1>") || len(n.unresolved) != 0 {
			t.Errorf("prefix %q: got %q, unresolved %v", prefix, got, n.unresolved)
		}
		if n.text(got); !n.lookalike {
			t.Errorf("%s is not known as a name of the recorder", got)
		}
	}
}

func TestIDWithUnknownPrefixIsReported(t *testing.T) {
	n := testNamer("yy-" + idTail)
	n.place = "controller 1"
	if got, want := n.text("zz-"+idTail+" yy-"+idTail), "zz-"+idTail+" yy-"+idTail; got != want {
		t.Errorf("got %q", got)
	}
	if want := []unresolvedValue{{"zz-" + idTail, "controller 1"}}; !slices.Equal(n.unresolved, want) {
		t.Errorf("unresolved = %v, want %v", n.unresolved, want)
	}
}

// recordedStore gives the records of one store as the recording shows them.
func recordedStore(t *testing.T, records ...familyRecord) (list []any, end map[string]any) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "recording")
	recorder, err := NewRecorder(dir, []string{"order"})
	if err != nil {
		t.Fatal(err)
	}
	r, store := recorder.vector("order", "vectors/s.json"), &storeCopy{}
	r.final = store
	slices.SortFunc(records, func(a, b familyRecord) int { return strings.Compare(fmt.Sprint(a.key), fmt.Sprint(b.key)) })
	stores := map[*storeCopy][]familyRecord{store: records}
	n := r.namer(stores)
	raw, err := encodeLines(append(r.lines(n, stores), r.end(n, "passed", "")))
	if err != nil {
		t.Fatal(err)
	}
	docs := decodeLines(t, raw)
	return at(kindOf(docs, "store_at_end")[0], "store", "records").([]any), docs[len(docs)-1]
}

func storedAs(family, id string, generation uint64, rest string) familyRecord {
	raw := fmt.Sprintf(`{"id":%q,"generation":%d%s}`, id, generation, rest)
	return familyRecord{family: family, generation: generation, storedRecord: storedRecord{key: []any{id}, raw: []byte(raw)}}
}

// Which random value sorts first is chance. It must not move a record.
func TestRandomValuesDoNotOrderTheStore(t *testing.T) {
	low, high := "0000000000000000000000000a", "zzzzzzzzzzzzzzzzzzzzzzzzzz"
	for _, prefix := range []string{"cm-", "zz-"} {
		for _, ids := range [][2]string{{low, high}, {high, low}} {
			list, end := recordedStore(t, storedAs("manager/commitments", prefix+ids[0], 5, ""), storedAs("manager/commitments", prefix+ids[1], 6, ""))
			if at(list, 0, "value", "json", "generation") != 5.0 || at(list, 1, "value", "json", "generation") != 6.0 {
				t.Errorf("%s: order = %v", prefix, list)
			}
			if ties, _ := end["ties"].([]any); len(ties) != 0 {
				t.Errorf("%s: ties = %v", prefix, ties)
			}
		}
	}
}

// Two new records of one commit are told apart by the records they refer to.
// If nothing tells them apart, the recording says so.
func TestTiesAreRecorded(t *testing.T) {
	low, high := "0000000000000000000000000a", "zzzzzzzzzzzzzzzzzzzzzzzzzz"
	for _, ids := range [][2]string{{low, high}, {high, low}} {
		list, end := recordedStore(t,
			storedAs("manager/commitments", "cm-"+high, 1, ""), storedAs("manager/commitments", "cm-"+low, 2, ""),
			storedAs("messaging/deliveries", "d-"+ids[0], 3, `,"about":"cm-`+high+`"`), storedAs("messaging/deliveries", "d-"+ids[1], 3, `,"about":"cm-`+low+`"`))
		if at(list, 2, "value", "json", "id") != "<delivery:1>" || at(list, 2, "value", "json", "about") != "<commitment:1>" {
			t.Errorf("deliveries = %v", list[2:])
		}
		if ties, _ := end["ties"].([]any); len(ties) != 0 {
			t.Errorf("ties = %v", ties)
		}
	}
	_, end := recordedStore(t, storedAs("messaging/deliveries", "d-"+low, 3, ""), storedAs("messaging/deliveries", "d-"+high, 3, ""))
	want := []any{map[string]any{"place": "store at the end", "family": "messaging/deliveries", "values": []any{"<delivery:1>", "<delivery:2>"}}}
	if fmt.Sprint(end["ties"]) != fmt.Sprint(want) {
		t.Errorf("ties = %v, want %v", end["ties"], want)
	}
}

// Another key layout must not stop the run. The recording shows the gap.
func TestUnexpectedStoreKeyIsAProblem(t *testing.T) {
	for _, family := range []string{"storage/retry_keys", "membership/seats", "governance/programs"} {
		for _, key := range [][]any{{uint64(7)}, {}, {true}} {
			_, end := recordedStore(t, familyRecord{family: family, storedRecord: storedRecord{key: key, raw: []byte(`{}`)}})
			if end["complete"] != false || !strings.Contains(fmt.Sprint(end["problems"]), family) {
				t.Errorf("%s with key %v: end = %v", family, key, end)
			}
		}
	}
}

// Without a recorder a wait uses the plain pause and reads no clock.
func TestPauseIsPlainWithoutRecorder(t *testing.T) {
	var none *vectorRecord
	timed, _ := none.timedPause()
	if reflect.ValueOf(timed).Pointer() != reflect.ValueOf(pause).Pointer() {
		t.Error("a run without a recorder does not use the plain pause")
	}
}

// The product numbers the messages of one commit. If only IDs tell them apart,
// chance can decide which one comes first.
func TestMessagesOfOneCommitAreATie(t *testing.T) {
	message := func(sequence uint64, id, commitment, body string) familyRecord {
		raw := fmt.Sprintf(`{"alert":{"commitment":"cm-%s"},"generation":3,"id":"m-%s","sequence":%d,"body":%q}`, commitment, id, sequence, body)
		return familyRecord{family: "messaging/messages", generation: 3, storedRecord: storedRecord{key: []any{sequence}, raw: []byte(raw)}}
	}
	low, high := "0000000000000000000000000a", "zzzzzzzzzzzzzzzzzzzzzzzzzz"
	first, second := storedAs("manager/commitments", "cm-"+high, 1, ""), storedAs("manager/commitments", "cm-"+low, 2, "")
	_, end := recordedStore(t, first, second, message(5, low, high, "quiet"), message(6, high, low, "quiet"))
	want := []any{map[string]any{"place": "store at the end", "family": "messaging/messages", "values": []any{"<message:1>", "<message:2>"}}}
	if fmt.Sprint(end["ties"]) != fmt.Sprint(want) {
		t.Errorf("ties = %v, want %v", end["ties"], want)
	}
	_, end = recordedStore(t, first, second, message(5, low, high, "quiet"), message(6, high, low, "another text"))
	if fmt.Sprint(end["ties"]) != "[]" {
		t.Errorf("ties = %v, want none", end["ties"])
	}
}

// The product orders what is due by time first. Only alerts that agree in all
// but IDs, time included, can change places by chance.
func TestOnlyAlertsOfTheSameTimeAreATie(t *testing.T) {
	low, high := "0000000000000000000000000a", "zzzzzzzzzzzzzzzzzzzzzzzzzz"
	const early, late = "2026-12-24T10:00:00.000Z", "2026-12-24T11:00:00.000Z"
	message := func(sequence uint64, id, session, alert string) familyRecord {
		raw := fmt.Sprintf(`{"alert":%s,"generation":3,"id":"m-%s","sequence":%d,"to":["s-%s"]}`, alert, id, sequence, session)
		return familyRecord{family: "messaging/messages", generation: 3, storedRecord: storedRecord{key: []any{sequence}, raw: []byte(raw)}}
	}
	away := func(session, at string) string {
		return fmt.Sprintf(`{"away_at":%q,"rule":"session_away","session":"s-%s"}`, at, session)
	}
	store := func(messages ...familyRecord) ([]any, any) {
		first, second := storedAs("membership/sessions", "s-"+high, 1, ""), storedAs("membership/sessions", "s-"+low, 2, "")
		list, end := recordedStore(t, append(messages, first, second)...)
		return list, end["ties"]
	}

	reference, ties := store(message(5, low, high, away(high, early)), message(6, high, low, away(low, late)))
	if fmt.Sprint(ties) != "[]" {
		t.Errorf("alerts with different times: ties = %v", ties)
	}
	reordered, ties := store(message(5, high, low, away(low, late)), message(6, low, high, away(high, early)))
	if fmt.Sprint(ties) != "[]" || fmt.Sprint(reordered) == fmt.Sprint(reference) {
		t.Errorf("reordered alerts: ties = %v, records %v", ties, reordered)
	}
	if _, ties = store(message(5, low, high, away(high, early)), message(6, high, low, away(low, early))); fmt.Sprint(ties) == "[]" {
		t.Error("alerts with the same time are not a tie")
	}
	if _, ties = store(message(5, low, high, "null"), message(6, high, low, "null")); fmt.Sprint(ties) != "[]" {
		t.Errorf("ordinary messages: ties = %v", ties)
	}
}

// Records that are equal without their times are ordered by time.
func TestTimeDecidesBeforeATie(t *testing.T) {
	low, high := "0000000000000000000000000a", "zzzzzzzzzzzzzzzzzzzzzzzzzz"
	at := func(second int) string {
		return fmt.Sprintf(`,"at":"%s"`, time.Now().UTC().Add(time.Duration(second)*time.Second).Format("2006-01-02T15:04:05.000Z"))
	}
	for _, prefix := range []string{"d-", "zz-"} { // numberStore names the first, storeLines orders the second.
		for _, ids := range [][2]string{{low, high}, {high, low}} {
			// Nine seconds come before ten, although "10" sorts before "9".
			nine, ten := at(9), at(10)
			list, end := recordedStore(t, storedAs("messaging/deliveries", prefix+ids[0], 3, nine), storedAs("messaging/deliveries", prefix+ids[1], 3, ten))
			if fmt.Sprint(end["ties"]) != "[]" {
				t.Errorf("%s: ties = %v", prefix, end["ties"])
			}
			first, _ := list[0].(map[string]any)["value"].(map[string]any)["json"].(map[string]any)["at"].(string)
			if !strings.HasPrefix(first, "<time:9") && !strings.HasPrefix(first, "<time:8") {
				t.Errorf("%s: first record is at %s", prefix, first)
			}
		}
	}
}

// A deadline has its time in the key. A shift of some milliseconds must not
// exchange the names of two records that something else tells apart.
func TestTimeInAKeyDoesNotOrderTheStore(t *testing.T) {
	deadline := func(after time.Duration, rule, id string) familyRecord {
		key := []any{uint64(time.Now().Add(time.Minute + after).UnixMilli()), rule, id}
		return familyRecord{family: "messaging/deadlines", generation: math.MaxUint64, storedRecord: storedRecord{key: key, raw: []byte(`{}`)}}
	}
	first, second := "d-0000000000000000000000000a", "d-zzzzzzzzzzzzzzzzzzzzzzzzzz"
	for _, shift := range []time.Duration{-time.Second, time.Second} {
		list, _ := recordedStore(t, deadline(0, "rule_a", first), deadline(shift, "rule_b", second))
		if at(list, 0, "key", 1) != "rule_a" || at(list, 0, "key", 2) != "<delivery:1>" {
			t.Errorf("shift %v: records = %v", shift, list)
		}
	}
}

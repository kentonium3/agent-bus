package run

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

type stubBuild struct {
	once sync.Once
	data []byte
	err  error
}

var stubBuilds sync.Map // mode -> *stubBuild

func buildStubTarget(t *testing.T, mode string) string {
	t.Helper()
	name := "agent-bus"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(t.TempDir(), name)
	entry, _ := stubBuilds.LoadOrStore(mode, &stubBuild{})
	build := entry.(*stubBuild)
	build.once.Do(func() {
		args := []string{"build", "-o", path}
		if mode != "" {
			args = append(args, "-ldflags=-X main.stubMode="+mode)
		}
		build.err = exec.Command("go", append(args, "."+string(filepath.Separator)+filepath.Join("testdata", "stubtarget"))...).Run()
		if build.err == nil {
			build.data, build.err = os.ReadFile(path)
		}
	})
	if build.err != nil {
		t.Fatal("cannot build stub target")
	}
	// The first test's temporary directory disappears after that test.
	if err := os.WriteFile(path, build.data, 0700); err != nil {
		t.Fatal("cannot install test binary")
	}
	return path
}

func gradeJSONReport(t *testing.T, report Report, want map[string]string) map[string]VectorResult {
	t.Helper()
	return checkJSONReport(t, report, want)
}

type reportCheck interface {
	Helper()
	Errorf(string, ...any)
}

func checkJSONReport(t reportCheck, report Report, want map[string]string) map[string]VectorResult {
	t.Helper()
	var wire bytes.Buffer
	if err := json.NewEncoder(&wire).Encode(report); err != nil {
		t.Errorf("cannot encode JSON report")
		return nil
	}
	var decoded struct {
		Results []struct{ ID, Outcome, Reason string }
	}
	if err := json.NewDecoder(&wire).Decode(&decoded); err != nil {
		t.Errorf("cannot decode JSON report")
		return nil
	}
	rows := make(map[string]VectorResult)
	counts := make(map[string]int)
	for _, row := range decoded.Results {
		counts[row.ID]++
		rows[row.ID] = VectorResult{ID: row.ID, Outcome: row.Outcome, Reason: row.Reason}
	}
	for id, outcome := range want {
		switch {
		case counts[id] != 1:
			t.Errorf("%s: expected exactly one JSON report row, got %d", id, counts[id])
		case rows[id].Outcome != outcome:
			t.Errorf("%s: got %s (%s), want %s", id, rows[id].Outcome, rows[id].Reason, outcome)
		}
	}
	return rows
}

type reportRecorder struct{ errors []string }

func (*reportRecorder) Helper() {}
func (r *reportRecorder) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func TestGradeJSONReportCoverage(t *testing.T) {
	recorder := &reportRecorder{}
	duplicate := VectorResult{ID: "duplicate-id", Outcome: "passed"}
	checkJSONReport(recorder, Report{Total: 2, Results: []VectorResult{duplicate, duplicate}},
		map[string]string{"missing-id": "passed", "duplicate-id": "passed"})
	slices.Sort(recorder.errors)
	want := []string{
		"duplicate-id: expected exactly one JSON report row, got 2",
		"missing-id: expected exactly one JSON report row, got 0",
	}
	if !slices.Equal(recorder.errors, want) {
		t.Fatalf("expected both report coverage failures, got %v", recorder.errors)
	}
}

func frozenStubPackage(t *testing.T) *model.Package {
	t.Helper()
	pkg, findings := load.Load(filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatalf("load frozen package: %+v", findings)
	}
	return pkg
}

func runStubVectors(t *testing.T, mode string, want map[string]string) map[string]VectorResult {
	t.Helper()
	requireLoopback(t)
	scratch := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, scratch)
	}
	if runtime.GOOS == "windows" {
		if _, hasRun := want["cl-run"]; hasRun {
			want["cl-run"] = "pending"
		}
	}
	var ids []string
	for id := range want {
		ids = append(ids, id)
	}
	report := Run(t.Context(), frozenStubPackage(t), Options{CLI: buildStubTarget(t, mode), Only: ids})
	if report.Total != len(want) {
		t.Errorf("got %d rows, want %d", report.Total, len(want))
	}
	rows := gradeJSONReport(t, report, want)
	if want["cl-run"] == "pending" && rows["cl-run"].Reason != "os:windows" {
		t.Errorf("unexpected Windows pending reason: %s", rows["cl-run"].Reason)
	}
	return rows
}

func TestStubPinnedVectors(t *testing.T) {
	// The fixture has no report row. Success is inferred from the named passes
	// because both vectors require the root fixture to complete first.
	runStubVectors(t, "", map[string]string{"cl-install-tuple": "passed", "cl-run": "passed"})
}

func TestStubBrokenTuple(t *testing.T) {
	rows := runStubVectors(t, "ignore-tuple", map[string]string{"cl-install-tuple": "failed"})
	logStubFailure(t, rows["cl-install-tuple"], "/steps/0:", false)
}

func TestStubBrokenStop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("cl-run is pending on Windows because it requires timed SIGTERM")
	}
	rows := runStubVectors(t, "no-stop-envelope", map[string]string{"cl-run": "failed"})
	logStubFailure(t, rows["cl-run"], "/steps/4:", false)
}

func TestStubBrokenHealth(t *testing.T) {
	rows := runStubVectors(t, "bad-health", map[string]string{"cl-install-tuple": "failed", "cl-run": "failed"})
	logStubFailure(t, rows["cl-install-tuple"], "fixture root /steps/3:", true)
	if runtime.GOOS != "windows" {
		logStubFailure(t, rows["cl-run"], "fixture root /steps/3:", true)
	}
}

func logStubFailure(t *testing.T, row VectorResult, reason string, prefix bool) {
	t.Helper()
	t.Logf("%s %s: %s", row.Outcome, row.ID, row.Reason)
	if (prefix && !strings.HasPrefix(row.Reason, reason)) || (!prefix && !strings.Contains(row.Reason, reason)) {
		t.Errorf("%s: failure did not identify %s", row.ID, reason)
	}
}

func TestStubUnknownCommand(t *testing.T) {
	// limit only guards against a hang; target is the old limit, kept to log slow runs.
	const (
		limit  = 15 * time.Second
		target = 2 * time.Second
	)
	for _, tc := range []struct {
		mode string
		exit int
	}{{"", 2}, {"undeclared", 98}} {
		bin := buildStubTarget(t, tc.mode)
		ctx, cancel := context.WithTimeout(t.Context(), limit)
		var stderr bytes.Buffer
		cmd := exec.CommandContext(ctx, bin, "nonexistent-command")
		cmd.Stderr = &stderr
		start := time.Now()
		out, err := cmd.Output()
		elapsed := time.Since(start).Round(time.Millisecond)
		ctxErr := ctx.Err()
		cancel()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != tc.exit {
			t.Fatalf("stub did not exit with code %d: %v after %s (context: %v, stderr: %q)", tc.exit, err, elapsed, ctxErr, stderr.String())
		}
		if elapsed > target {
			t.Logf("mode %q: stub took %s, over the %s target", tc.mode, elapsed, target)
		}
		if tc.exit == 98 {
			if string(stderr.Bytes()) != "unknown stub mode\n" || len(out) != 0 {
				t.Fatal("unexpected undeclared-mode response")
			}
			continue
		}
		var body struct{ Operation, Code string }
		if !bytes.HasSuffix(out, []byte("\n")) || bytes.Count(out, []byte("\n")) != 1 ||
			json.Unmarshal(out, &body) != nil || body.Operation != "cli.unresolved" || body.Code != "usage_invalid" {
			t.Fatal("expected one usage_invalid envelope")
		}
		if err := newSchemaCheck(frozenStubPackage(t))("urn:agent-bus:contract:cli.cli.unresolved.response:1", out); err != nil {
			t.Fatal(err)
		}
	}
}

func configuredStub(t *testing.T) *executor {
	t.Helper()
	bin := buildStubTarget(t, "")
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal("cannot reserve loopback address")
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal("cannot release loopback address")
	}
	x := workspaceExecutor(t, dir)
	x.cli, x.ctx = bin, t.Context()
	x.vars.seed(map[string]match.Value{
		"root": {V: root}, "server.listen": {V: addr},
		"trust_root_file": {V: filepath.Join(root, "trust-root.crt")},
	})
	cmd, err := x.command(t.Context(), "operator", []string{
		"controller", "configure", "--root", root, "--listen", addr,
		"--origin", origin, "--hat", "example-hat", "--json",
	}, nil)
	if err != nil || cmd.Run() != nil {
		t.Fatal("stub root configuration failed")
	}
	t.Cleanup(func() {
		if err := x.stopServer(); err != nil {
			t.Error(err)
		}
		x.closeHTTP()
	})
	return x
}

func TestStubRootFiles(t *testing.T) {
	x := configuredStub(t)
	root := x.vars.storedString("root")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal("cannot list stub root")
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	want := []string{"endpoint.json", "operator.bearer", "store.db", "tls-server.crt", "tls-server.private", "trust-root.crt"}
	if !slices.Equal(names, want) {
		t.Fatalf("got root files %v, want %v", names, want)
	}
	ca, err := os.ReadFile(filepath.Join(root, "trust-root.crt"))
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(ca) {
		t.Fatal("cannot load stub trust root")
	}
	raw, err := os.ReadFile(filepath.Join(root, "tls-server.crt"))
	leaf, _ := pem.Decode(raw)
	if err != nil || leaf == nil {
		t.Fatal("cannot read stub leaf")
	}
	cert, err := x509.ParseCertificate(leaf.Bytes)
	if err != nil {
		t.Fatal("cannot parse stub leaf")
	}
	if _, err := cert.Verify(x509.VerifyOptions{Roots: roots, DNSName: "bus.example.test"}); err != nil {
		t.Fatal("stub leaf does not verify for the fixed origin")
	}
}

func TestStubSeedRecord(t *testing.T) {
	x := configuredStub(t)
	root := x.vars.storedString("root")
	key := []any{"stub-seed"}
	const bucket, family = "governance", "projects"
	db, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	records, err := db.Scan(bucket, family)
	closeErr := db.Close()
	if err != nil || closeErr != nil || len(records) != 1 || !slices.Equal(records[0].Key, key) {
		t.Fatal("expected exactly one seeded project with the stub-seed key")
	}
	seed := records[0].Raw
	if err := newSchemaCheck(frozenStubPackage(t))("urn:agent-bus:contract:store.governance.projects:1", seed); err != nil {
		t.Fatal(err)
	}
	var value struct{ Enabled bool }
	if json.Unmarshal(seed, &value) != nil || !value.Enabled {
		t.Fatal("seeded project must start enabled")
	}
	checkObserved := func(want []byte) {
		t.Helper()
		if err := x.startServer(t.Context()); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(root, "stub-seed-observed.json"))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal("stub did not observe the current seeded bytes")
		}
		// The endpoint must expose the same record too.
		response, err := x.sendHTTP(t.Context(), &model.HTTPStep{Method: http.MethodGet, Path: "/v1/stub/seed"}, "", false)
		var body struct{ Data json.RawMessage }
		if err != nil || response.Status != http.StatusOK || json.Unmarshal(response.Body, &body) != nil || !bytes.Equal(body.Data, want) {
			t.Fatal("seed endpoint did not return the current record")
		}
		if err := x.stopServer(); err != nil {
			t.Fatal(err)
		}
	}
	checkObserved(seed)
	updated := bytes.Replace(seed, []byte(`"enabled":true`), []byte(`"enabled":false`), 1)
	updated = bytes.Replace(updated, []byte(`"revision":1`), []byte(`"revision":2`), 1)
	if bytes.Equal(seed, updated) {
		t.Fatal("seed replacement did not change the record")
	}
	db, err = stoppedstore.Open(root, stoppedstore.ReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(db.Put(bucket, family, key, updated), db.Close()); err != nil {
		t.Fatal(err)
	}
	checkObserved(updated)
}

func TestStubUnknownRoute(t *testing.T) {
	x := configuredStub(t)
	if err := x.startServer(t.Context()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	check := newSchemaCheck(frozenStubPackage(t))
	for _, route := range []string{"/unregistered", "//v1/health/ready"} {
		response, err := x.sendHTTP(ctx, &model.HTTPStep{Method: http.MethodGet, Path: route}, "", false)
		if err != nil || response.Status != http.StatusNotFound || response.Header.Get("Content-Type") != "application/json" {
			t.Fatal("unregistered route did not answer with JSON 404 within one second")
		}
		if err := check("urn:agent-bus:contract:op.http.unresolved.response:1", response.Body); err != nil {
			t.Fatal(err)
		}
	}
}

package run

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/fakeprovider"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

var fakeCLI string

func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == providerProgramName(runtime.GOOS) {
		os.Exit(fakeprovider.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}
	if isStoreChild() {
		// The live-child stand-in server needs no fake CLI, and its empty
		// environment cannot build one.
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "contract-test-double-")
	if err != nil {
		log.Print("cannot create fake CLI build directory")
		os.Exit(1)
	}
	fakeCLI = filepath.Join(dir, "agent-bus")
	if runtime.GOOS == "windows" {
		fakeCLI += ".exe"
	}
	build := exec.Command("go", "build", "-o", fakeCLI, "./testdata/fakecli")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		_ = os.RemoveAll(dir)
		log.Print("fake CLI build failed")
		os.Exit(1)
	}
	code := m.Run()
	if err := os.RemoveAll(dir); err != nil {
		log.Print("cannot remove fake CLI build directory")
		code = 1
	}
	os.Exit(code)
}

func selfTestPackage(t *testing.T) *model.Package {
	t.Helper()
	pkg, findings := load.Load("testdata/pkg")
	if len(findings) != 0 {
		t.Fatalf("load self-test package: %+v", findings)
	}
	return pkg
}

func requireLoopback(t *testing.T) {
	t.Helper()
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatalf("local test listener is unavailable: %v", err)
	}
	listener.Close()
}

func testCertificates(t *testing.T) (tls.Certificate, string) {
	t.Helper()
	root := t.TempDir()
	if err := exec.Command(fakeCLI, "controller", "configure", "--root", root, "--listen", "localhost:1").Run(); err != nil {
		t.Fatal("fake CLI certificate setup failed")
	}
	cert, err := tls.LoadX509KeyPair(filepath.Join(root, "leaf.pem"), filepath.Join(root, "leaf-key.pem"))
	if err != nil {
		t.Fatal("cannot load test certificate")
	}
	return cert, filepath.Join(root, "ca.pem")
}

func TestFakeCLICertificate(t *testing.T) {
	cert, ca := testCertificates(t)
	pem, err := os.ReadFile(ca)
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(pem) {
		t.Fatal("cannot load test root")
	}
	options := x509.VerifyOptions{DNSName: "bus.example.test", Roots: roots}
	chains, err := cert.Leaf.Verify(options)
	if err != nil || len(chains[0]) != 2 || cert.Leaf.IsCA ||
		chains[0][1].Subject.CommonName != "Runner test CA" || !chains[0][1].IsCA {
		t.Fatalf("fixture leaf did not verify under its separate runner CA: %v", err)
	}
	if lifetime := cert.Leaf.NotAfter.Sub(cert.Leaf.NotBefore); lifetime != 2*time.Hour {
		t.Fatalf("fixture certificate lifetime = %v", lifetime)
	}
	options.DNSName = "other.example.test"
	if _, err := cert.Leaf.Verify(options); !errors.As(err, new(x509.HostnameError)) {
		t.Fatalf("wrong hostname error = %v", err)
	}
}

func externalServer(t *testing.T, handler http.Handler) (*httptest.Server, string) {
	t.Helper()
	requireLoopback(t)
	cert, ca := testCertificates(t)
	server := httptest.NewUnstartedServer(handler)
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	server.StartTLS()
	t.Cleanup(server.Close)
	return server, ca
}

func assertResults(t *testing.T, report Report, outcomes map[string]string) {
	t.Helper()
	if report.Total != len(outcomes) || report.Total != report.Passed+report.Failed+report.Pending {
		t.Errorf("wrong result counts: %+v", report)
	}
	for _, result := range report.Results {
		if want := outcomes[result.ID]; want != result.Outcome {
			t.Errorf("%s: got %s (%s), want %s", result.ID, result.Outcome, result.Reason, want)
		}
	}
}

func TestExternalRun(t *testing.T) {
	key := randomKey()
	server, ca := externalServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "bus.example.test:8443" {
			t.Error("request used the wrong Host")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/number":
			_, _ = io.WriteString(w, `{"value":9007199254740993}`)
		case "/posted":
			if r.Header.Get("Authorization") != "Bearer "+key {
				t.Error("bearer did not reach the server")
			}
			data, _ := io.ReadAll(r.Body)
			if string(data) != `{"number":9007199254740993}` {
				t.Error("unexpected POST body")
			}
			_, present := r.Header["Content-Type"]
			_ = json.NewEncoder(w).Encode(map[string]any{"content_type": present, "query": r.URL.RawQuery})
		default:
			_, _ = io.WriteString(w, `{"code":"ok"}`)
		}
	}))
	report := Run(t.Context(), selfTestPackage(t), Options{
		Server: server.URL, Only: []string{"passing-get", "wrong-expected-body", "bind-vars", "omit-content-type", "fixture-managed-only"},
		Preset: map[string]match.Value{"trust_root_file": {V: ca}, "test.bearer": {V: key, Secret: true}},
	})
	assertResults(t, report, map[string]string{
		"passing-get": "passed", "wrong-expected-body": "failed", "bind-vars": "passed",
		"omit-content-type": "passed", "fixture-managed-only": "pending",
	})
	for _, result := range report.Results {
		if result.ID == "wrong-expected-body" && !strings.HasPrefix(result.Reason, "/vectors/1/steps/0: string differs") {
			t.Errorf("unexpected body mismatch: %s", result.Reason)
		}
		if result.ID == "fixture-managed-only" && result.Reason != "managed-only" {
			t.Errorf("unexpected managed-only reason: %s", result.Reason)
		}
	}
	data, _ := json.Marshal(report)
	if strings.Contains(string(data), key) {
		t.Error("report exposed the bearer")
	}
}

func TestManagedRun(t *testing.T) {
	requireLoopback(t)
	pkg := selfTestPackage(t)
	marker := filepath.Join(t.TempDir(), "observed-addresses")
	probe := &pkg.Suites[1].Vectors[0]
	probe.Steps = append(probe.Steps, testSteps(t, `[{
		"cli":{"actor":"operator","argv":["agent-bus","write-marker","/example/path","example"]},
		"subst":{"/cli/argv/2":"marker","/cli/argv/3":"template:{server.listen} {relay.connect} {root}"},
		"expect":{"exit":0,"body":{"code":"ok"}}
	}]`)...)
	report := Run(t.Context(), pkg, Options{
		CLI: fakeCLI, Only: []string{"managed-probe", "right-exit", "wrong-exit"},
		Preset: map[string]match.Value{"marker": {V: marker}},
	})
	assertResults(t, report, map[string]string{"managed-probe": "passed", "right-exit": "passed", "wrong-exit": "failed"})
	if report.Results[2].Reason != "/vectors/2/steps/0: CLI exit code differs (expected 3, actual 2; code=<redacted>)" {
		t.Errorf("wrong exit failed for an unexpected reason: %s", report.Results[2].Reason)
	}
	data, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal("vector did not record its addresses")
	}
	fields := strings.SplitN(string(data), " ", 3)
	if len(fields) != 3 {
		t.Fatal("vector recorded malformed addresses")
	}
	for _, address := range fields[:2] {
		conn, err := net.DialTimeout("tcp", address, time.Second)
		if err == nil {
			conn.Close()
			t.Error("vector left a listening process")
		}
	}
	if _, err := os.Stat(fields[2]); !os.IsNotExist(err) {
		t.Error("vector left its root behind")
	}
}

func TestPendingHasNoSideEffects(t *testing.T) {
	pkg := selfTestPackage(t)
	marker := filepath.Join(t.TempDir(), "side-effect")
	preset := map[string]match.Value{"touch.marker": {V: marker}}
	report := Run(context.Background(), pkg, Options{Preset: preset})
	if report.Total != 14 || report.Pending != report.Total {
		t.Fatalf("unexpected no-target counts: %+v", report)
	}
	for _, result := range report.Results {
		if result.Reason != "no-target" {
			t.Errorf("%s has reason %q", result.ID, result.Reason)
		}
	}
	report = Run(context.Background(), pkg, Options{
		CLI: fakeCLI, Only: []string{"static-pending", "rehearsal-pending"}, Preset: preset,
	})
	assertResults(t, report, map[string]string{"static-pending": "pending", "rehearsal-pending": "pending"})
	if report.Results[0].Reason != "harness:rule_sweep_hold" || report.Results[1].Reason != "harness:rule_sweep_hold" {
		t.Fatalf("unexpected pending reasons: %+v", report.Results)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Error("pending vector ran its first CLI step")
	}
}

func TestServerLogAssertionAtShutdown(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("managed server shutdown requires SIGTERM")
	}
	requireLoopback(t)
	pkg := selfTestPackage(t)
	probe := &pkg.Suites[1].Vectors[0]
	probe.Steps = append(probe.Steps, testSteps(t, `[
	  {"harness":{"action":"write_file","args":{"path":"placeholder","content":"synthetic-log-marker"}},
	   "subst":{"/harness/args/path":"template:{root}/shutdown-log"}},
	  {"harness":{"action":"server_log_assert","args":{"not_contains":["synthetic-log-marker"]}}}
	]`)...)
	report := Run(t.Context(), pkg, Options{CLI: fakeCLI, Only: []string{"managed-probe"}})
	assertResults(t, report, map[string]string{"managed-probe": "failed"})
	if reason := report.Results[0].Reason; !strings.Contains(reason, "/steps/") ||
		!strings.Contains(reason, "forbidden stderr entry") || strings.Contains(reason, "synthetic-log-marker") {
		t.Fatalf("expected a value-free shutdown-log failure at the assertion step, got %q", reason)
	}
}

func TestServerLogRechecksDrainedStderr(t *testing.T) {
	child := exec.Command(fakeCLI, "log-on-eof")
	input, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	server := &serverProcess{child: child, done: make(chan struct{})}
	child.Stderr = &server.stderr
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		_ = child.Wait()
		close(server.done)
	}()
	x := &executor{server: server}
	if err := x.assertServerLog("/steps/1", []string{"synthetic-log-marker"}, nil); err != nil {
		t.Fatal("live snapshot should pass")
	}
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-server.done:
	case <-time.After(5 * time.Second):
		_ = child.Process.Kill()
		t.Fatal("test process did not exit")
	}
	if err := x.stopServer(); err == nil || err.Error() != "/steps/1: forbidden stderr entry at index 0" {
		t.Fatalf("drained stderr assertion: %v", err)
	}
}

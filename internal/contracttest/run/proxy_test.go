package run

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const (
	proxyStartStep = `{"harness":{"action":"proxy_start","args":{"into":"proxy.url"}}}`
	proxyZeroStep  = `{"harness":{"action":"proxy_assert","args":{"connections":0}}}`
)

var (
	buildProxyOnce sync.Once
	proxyBinary    []byte
	proxyBuildErr  error
)

func buildProxyClient(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	name := "agent-bus"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(dir, name)
	// Cache the executable bytes because the first TempDir is removed even
	// when another test or a later -count iteration still needs the binary.
	buildProxyOnce.Do(func() {
		t.Setenv("GOTMPDIR", dir)
		build := exec.Command("go", "build", "-o", path, ".")
		build.Dir = filepath.Join("testdata", "proxypkg", "proxyclient")
		output, err := build.CombinedOutput()
		if err != nil {
			proxyBuildErr = fmt.Errorf("build proxy client: %w\n%s", err, output)
			return
		}
		proxyBinary, proxyBuildErr = os.ReadFile(path)
	})
	if proxyBuildErr != nil {
		t.Fatal(proxyBuildErr)
	}
	if err := os.WriteFile(path, proxyBinary, 0700); err != nil {
		t.Fatal(err)
	}
	return path
}

func proxyPackage(t *testing.T) *model.Package {
	t.Helper()
	pkg, findings := load.Load(filepath.Join("testdata", "proxypkg"))
	if len(findings) != 0 {
		t.Fatalf("load proxy package: %+v", findings)
	}
	return pkg
}

func runProxyPackage(t *testing.T, pkg *model.Package, only ...string) (Report, string) {
	t.Helper()
	cli := buildProxyClient(t)
	tmp := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, tmp)
	}
	marker := filepath.Join(tmp, "proxy-address")
	report := Run(t.Context(), pkg, Options{
		CLI: cli, ListenHost: "127.0.0.1", Only: only,
		Preset: map[string]match.Value{"marker": {V: marker}},
	})
	return report, marker
}

func TestProxyPackageLoads(t *testing.T) {
	proxyPackage(t)
}

func TestProxyPackage(t *testing.T) {
	requireLoopback(t)
	report, _ := runProxyPackage(t, proxyPackage(t))
	want := map[string][2]string{
		"proxy-connect-observed":     {"passed", ""},
		"proxy-connect-wrong-count":  {"failed", "/vectors/1/steps/2: proxy saw 1 connection(s), want 2"},
		"proxy-connect-zero-control": {"failed", "/vectors/2/steps/2: proxy saw 1 connection(s), want 0"},
		"proxy-env-honoured":         {"failed", "/vectors/3/steps/2: proxy saw 1 connection(s), want 0"},
		"proxy-env-ignored":          {"passed", ""},
		"proxy-assert-before-start":  {"failed", "/vectors/5/steps/0: proxy not started"},
		"proxy-url-recorded":         {"passed", ""},
	}
	if report.Total != len(want) || report.Passed != 3 || report.Failed != 4 || report.Pending != 0 {
		t.Errorf("unexpected totals: passed=%d failed=%d pending=%d total=%d",
			report.Passed, report.Failed, report.Pending, report.Total)
	}
	for _, result := range report.Results {
		t.Logf("%s %s %s", result.ID, result.Outcome, result.Reason)
		if got := [2]string{result.Outcome, result.Reason}; got != want[result.ID] {
			t.Errorf("%s: got %q, want %q", result.ID, got, want[result.ID])
		}
		delete(want, result.ID)
	}
	if len(want) != 0 {
		t.Errorf("results missing for %v", want)
	}
}

func TestProxyStartBindsLoopbackURL(t *testing.T) {
	requireLoopback(t)
	x := &executor{}
	x.vars.seed(nil)
	t.Cleanup(func() {
		for _, cleanup := range x.takeCleanups() {
			if err := cleanup(); err != nil {
				t.Error(err)
			}
		}
	})
	if err := runProxyAction(t, x, proxyStartStep); err != nil {
		t.Fatal(err)
	}
	value, err := x.vars.Lookup("proxy.url")
	if err != nil {
		t.Fatal(err)
	}
	address := proxyAddress(t, value.V.(string))
	conn := dialTestProxy(t, address)
	_ = conn.Close()
}

func proxyAddress(t *testing.T, raw string) string {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" {
		t.Fatal("expected an HTTP proxy URL on loopback")
	}
	if port, err := strconv.ParseUint(u.Port(), 10, 16); err != nil || port == 0 {
		t.Fatal("expected a non-zero proxy port")
	}
	return u.Host
}

func runProxyAction(t *testing.T, x *executor, raw string) error {
	t.Helper()
	step := testSteps(t, "["+raw+"]")[0]
	return x.runHarness(t.Context(), step, step.Raw, "/steps/0")
}

func newTestProxy(t *testing.T) *countingProxy {
	t.Helper()
	requireLoopback(t)
	p, err := startProxy()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := p.close(); err != nil {
			t.Error(err)
		}
	})
	return p
}

func dialTestProxy(t *testing.T, address string) net.Conn {
	t.Helper()
	conn, err := net.DialTimeout("tcp", address, proxyTimeout)
	if err != nil {
		t.Fatal("could not reach loopback proxy")
	}
	return conn
}

func proxyStatus(t *testing.T, p *countingProxy, request string) int {
	t.Helper()
	conn := dialTestProxy(t, p.listener.Addr().String())
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(proxyTimeout))
	if _, err := io.WriteString(conn, request); err != nil {
		t.Fatal("could not send proxy request")
	}
	response, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal("could not read proxy response")
	}
	defer response.Body.Close()
	return response.StatusCode
}

func TestProxyCountsRealConnect(t *testing.T) {
	p := newTestProxy(t)
	const request = "CONNECT bus.example.test:8443 HTTP/1.1\r\nHost: bus.example.test:8443\r\n\r\n"
	if status := proxyStatus(t, p, request); status != http.StatusBadGateway {
		t.Fatalf("CONNECT status = %d, want 502", status)
	}
	if err := p.assert(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{0, 2} {
		message := fmt.Sprintf("proxy saw 1 connection(s), want %d", want)
		if err := p.assert(t.Context(), want); err == nil || err.Error() != message {
			t.Errorf("assert %d: got %v, want %q", want, err, message)
		}
	}
}

func TestProxyCountsImmediateClose(t *testing.T) {
	p := newTestProxy(t)
	for i := 1; i <= 20; i++ {
		conn := dialTestProxy(t, p.listener.Addr().String())
		_ = conn.Close()
		if err := p.assert(t.Context(), i); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProxyBarrierNotCounted(t *testing.T) {
	p := newTestProxy(t)
	for range 3 {
		if err := p.assert(t.Context(), 0); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProxyBarrierCanceled(t *testing.T) {
	p := newTestProxy(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := p.assert(ctx, 0); err == nil || err.Error() != "proxy barrier timed out" {
		t.Fatalf("canceled assertion: %v", err)
	}
	if err := p.assert(t.Context(), 0); err != nil {
		t.Fatal(err)
	}
}

func TestProxyNeverDialsTarget(t *testing.T) {
	p := newTestProxy(t)
	target, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	address := target.Addr().String()
	requests := []string{
		fmt.Sprintf("CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", address, address),
		fmt.Sprintf("GET http://%s/ HTTP/1.1\r\nHost: %s\r\n\r\n", address, address),
	}
	for _, request := range requests {
		if status := proxyStatus(t, p, request); status != http.StatusBadGateway {
			t.Fatalf("proxy response status = %d, want 502", status)
		}
	}
	// A synchronous forward attempt would already be queued at the target.
	if err := target.SetDeadline(time.Now().Add(100 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if conn, err := target.Accept(); err == nil {
		conn.Close()
		t.Fatal("proxy dialed the target")
	} else if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("target accept did not time out: %v", err)
	}
}

func TestProxyAssertArguments(t *testing.T) {
	requireLoopback(t)
	const invalid = "invalid proxy arguments"
	for _, tc := range []struct{ step, want string }{
		{`{"harness":{"action":"proxy_start"}}`, "missing binding name"},
		{`{"harness":{"action":"proxy_start","args":{"into":42}}}`, invalid},
		{`{"harness":{"action":"proxy_assert","args":{}}}`, invalid},
		{`{"harness":{"action":"proxy_assert","args":{"connections":-1}}}`, invalid},
		{`{"harness":{"action":"proxy_assert","args":{"connections":"wrong"}}}`, invalid},
	} {
		x := &executor{}
		err := runProxyAction(t, x, tc.step)
		for _, cleanup := range x.takeCleanups() {
			if err := cleanup(); err != nil {
				t.Error(err)
			}
		}
		if err == nil || err.Error() != tc.want {
			t.Errorf("%s: got %v, want %q", tc.step, err, tc.want)
		}
	}
}

func TestProxyStartTwiceFails(t *testing.T) {
	requireLoopback(t)
	v := registryVector(t, "start-twice", proxyStartStep, proxyStartStep)
	report := runRegistryVectors(t, t.Context(), defaultRegistry(), v)
	if report.Failed != 1 || report.Results[0].Reason != "/vectors/0/steps/1: proxy already started" {
		t.Fatalf("starting twice: %+v", report)
	}
}

func TestProxyClosedAfterVector(t *testing.T) {
	requireLoopback(t)
	for _, tc := range []struct{ id, outcome, reason string }{
		{"proxy-url-recorded", "passed", ""},
		{"proxy-connect-wrong-count", "failed", "/vectors/1/steps/3: proxy saw 1 connection(s), want 2"},
	} {
		t.Run(tc.outcome, func(t *testing.T) {
			pkg := proxyPackage(t)
			if tc.outcome == "failed" {
				// Have the negative vector record its URL before its original
				// CONNECT and count assertion. Assign pointers in runSteps.
				vectors := pkg.Suites[0].Vectors
				record := vectors[6].Steps[1]
				wrong := &vectors[1]
				wrong.Steps = []model.Step{wrong.Steps[0], record, wrong.Steps[1], wrong.Steps[2]}
				for i := range wrong.Steps {
					wrong.Steps[i].Pointer = ""
				}
			}
			report, marker := runProxyPackage(t, pkg, tc.id)
			if report.Total != 1 || report.Results[0].Outcome != tc.outcome || report.Results[0].Reason != tc.reason {
				t.Fatalf("cleanup vector outcome: %+v", report)
			}
			raw, err := os.ReadFile(marker)
			if err != nil {
				t.Fatal("vector did not record its proxy URL")
			}
			conn, err := net.DialTimeout("tcp", proxyAddress(t, string(raw)), proxyTimeout)
			if err == nil {
				conn.Close()
				t.Fatal("vector left its proxy listening")
			}
		})
	}
}

func TestProxyPreflight(t *testing.T) {
	steps := proxyStartStep + "," + proxyZeroStep
	for _, v := range []model.Vector{
		registryVector(t, "top-level", proxyStartStep, proxyZeroStep),
		registryVector(t, "background", `{"harness":{"action":"background","args":{"name":"proxy","steps":[`+steps+`]}}}`),
		registryVector(t, "schedule", `{"harness":{"action":"schedule","args":{"steps":[`+steps+`]}}}`),
	} {
		for _, goos := range []string{"linux", "windows"} {
			for _, mode := range []Mode{Managed, External} {
				if reason, pending := preflightWith(defaultRegistry(), nil, &v, mode, goos); reason != "" || pending {
					t.Errorf("%s %s mode %d: got (%q, %t)", v.ID, goos, mode, reason, pending)
				}
				if reason, pending := preflightWith(builtinRegistry(), nil, &v, mode, goos); reason != "harness:proxy_start" || !pending {
					t.Errorf("%s %s mode %d with builtins: got (%q, %t)", v.ID, goos, mode, reason, pending)
				}
			}
		}
	}

	dir := filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts")
	pkg, findings := load.Load(dir)
	if len(findings) != 0 {
		t.Fatalf("load frozen package: %+v", findings)
	}
	for _, suite := range pkg.Suites {
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			if v.ID != "cli-proxy" {
				continue
			}
			setup := suite.Setup
			if v.Setup != nil {
				setup = *v.Setup
			}
			chain, ok := fixtureChain(pkg, setup)
			if !ok {
				t.Fatal("cli-proxy fixture chain unresolved")
			}
			if reason, pending := Preflight(chain, v, Managed, "linux"); reason != "" || pending {
				t.Fatalf("cli-proxy: got (%q, %t)", reason, pending)
			}
			return
		}
	}
	t.Fatal("cli-proxy vector missing")
}

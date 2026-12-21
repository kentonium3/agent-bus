package cli

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const statuslineRef = "example-conversation"

func statuslineInput(ref string) string { return `{"session_id":"` + ref + `","model":{"id":"x"}}` }

// statuslineServer answers wake.self with one fixed reply and counts requests.
type statuslineServer struct {
	tlsFixture
	requests atomic.Int32
}

func newStatuslineServer(t *testing.T, status int, body []byte) *statuslineServer {
	t.Helper()
	s := &statuslineServer{}
	s.tlsFixture = startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/v1/wake/self" || r.URL.RawQuery != "" ||
			!strings.HasPrefix(r.Header.Get("Authorization"), "Bearer example-session") {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	return s
}

func wakeSelfOK(t *testing.T, presence string, readiness any) []byte {
	t.Helper()
	return contract.Envelope("wake.self", contract.Result{Code: contract.CodeOK,
		Scope: &contract.Scope{Origin: "https://bus.example.test", Project: "project"},
		Data:  map[string]any{"presence": presence, "readiness": readiness}})
}

func readiness(value string, fresh bool) map[string]any {
	return map[string]any{"value": value, "observed_at": "2000-01-01T00:00:00.000Z",
		"received_at": "2000-01-01T00:00:00.000Z", "fresh": fresh}
}

// runStatusline runs the real command and enforces the hook contract: exit 0,
// nothing on stderr, no bearer in either stream, one line within the width.
func runStatusline(t *testing.T, stdin io.Reader, jsonMode bool) string {
	t.Helper()
	args := []string{"statusline"}
	if jsonMode {
		args = append(args, "--json")
	}
	var stdout, stderr bytes.Buffer
	handlers := LocalHandlers(nil, nil, nil, nil, nil, nil)
	if exit := MainWithHandlers(args, stdin, &stdout, &stderr, handlers); exit != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d, stderr %q", exit, stderr.String())
	}
	if strings.Contains(stdout.String()+stderr.String(), "example-session") {
		t.Fatal("the bearer reached the output")
	}
	line := strings.TrimSuffix(stdout.String(), "\n")
	if jsonMode {
		var envelope struct{ Data map[string]string }
		if json.Unmarshal(stdout.Bytes(), &envelope) != nil || len(envelope.Data) != 1 {
			t.Fatalf("json output %s", stdout.String())
		}
		line = envelope.Data["line"]
	}
	if strings.Contains(line, "\n") || utf8.RuneCountInString(line) > statuslineWidth {
		t.Fatalf("line %q is not one line within %d runes", line, statuslineWidth)
	}
	return line
}

// Risk guarded: the status line must say only what the bus said about the
// caller's own seat, never claim a live standing for a dead seat, and never
// send anything for input or local state it cannot trust (agent-bus#223).
func TestStatuslineLines(t *testing.T) {
	long := "a" + strings.Repeat("b", 47)
	for _, tc := range []struct {
		name, stdin string
		status      int
		body        func(*testing.T) []byte
		mutate      func(*bearerStore)
		want        string
		requests    int32
	}{
		{name: "unknown conversation", stdin: statuslineInput("other-conversation"), want: "agent-bus: not joined"},
		{name: "empty input", stdin: "", want: "agent-bus: not joined"},
		{name: "malformed", stdin: `{"session_id":`, want: "agent-bus: not joined"},
		{name: "not an object", stdin: `["example-conversation"]`, want: "agent-bus: not joined"},
		{name: "trailing data", stdin: statuslineInput(statuslineRef) + ` {}`, want: "agent-bus: not joined"},
		{name: "invalid ref", stdin: statuslineInput("bad ref"), want: "agent-bus: not joined"},
		{name: "key differs in case", stdin: `{"SESSION_ID":"example-conversation"}`, want: "agent-bus: not joined"},
		{name: "oversized", stdin: statuslineInput(statuslineRef) + strings.Repeat(" ", statuslineInputLimit), want: "agent-bus: not joined"},
		{name: "joining scoped", stdin: statuslineInput("joining-conversation"), want: "agent-bus: joining planned", mutate: func(st *bearerStore) {
			ref := "joining-conversation"
			st.Pending = append(st.Pending, pendingEntry{Attempt: "abcdef", Kind: "session", ConversationRef: &ref,
				Scope: &core.IntentScope{Project: "planned", Role: "worker"}, Bearer: "example-pending"})
		}},
		{name: "joining keeps the newest scoped entry", stdin: statuslineInput("joining-conversation"), want: "agent-bus: joining planned", mutate: func(st *bearerStore) {
			ref := "joining-conversation"
			st.Pending = append(st.Pending,
				pendingEntry{Attempt: "abcdef", Kind: "session", ConversationRef: &ref, Bearer: "example-pending"},
				pendingEntry{Attempt: "abcdeg", Kind: "session", ConversationRef: &ref,
					Scope: &core.IntentScope{Project: "planned", Role: "worker"}, Bearer: "example-pending"})
		}},
		{name: "joining unscoped", stdin: statuslineInput("joining-conversation"), want: "agent-bus: joining", mutate: func(st *bearerStore) {
			ref := "joining-conversation"
			st.Pending = append(st.Pending, pendingEntry{Attempt: "abcdef", Kind: "session", ConversationRef: &ref, Bearer: "example-pending"})
		}},
		{name: "session wins over a pending join", stdin: statuslineInput(statuslineRef), status: 200,
			body: func(t *testing.T) []byte { return wakeSelfOK(t, "idle", readiness("ready", true)) },
			want: "agent-bus: project worker · idle · wake ready", requests: 1, mutate: func(st *bearerStore) {
				ref := statuslineRef
				st.Pending = append(st.Pending, pendingEntry{Attempt: "abcdef", Kind: "session", ConversationRef: &ref, Bearer: "example-pending"})
			}},
		{name: "BOM and CRLF", stdin: "\uFEFF" + statuslineInput(statuslineRef) + "\r\n", status: 200,
			body: func(t *testing.T) []byte { return wakeSelfOK(t, "working", readiness("ready", true)) },
			want: "agent-bus: project worker · working · wake ready", requests: 1},
		{name: "stale readiness", stdin: statuslineInput(statuslineRef), status: 200,
			body: func(t *testing.T) []byte { return wakeSelfOK(t, "idle", readiness("ready", false)) },
			want: "agent-bus: project worker · idle · wake not ready", requests: 1},
		{name: "no readiness", stdin: statuslineInput(statuslineRef), status: 200,
			body: func(t *testing.T) []byte { return wakeSelfOK(t, "idle", nil) },
			want: "agent-bus: project worker · idle · wake not ready", requests: 1},
		{name: "unknown presence", stdin: statuslineInput(statuslineRef), status: 200,
			body: func(t *testing.T) []byte { return wakeSelfOK(t, "away", nil) },
			want: "agent-bus: project worker · bus unreachable", requests: 1},
		{name: "expired", stdin: statuslineInput(statuslineRef), status: 401,
			body: func(*testing.T) []byte { return wpRefused("wake.self", contract.CodeSessionExpired) },
			want: "agent-bus: project worker · not live", requests: 1},
		{name: "departed", stdin: statuslineInput(statuslineRef), status: 403,
			body: func(*testing.T) []byte { return wpRefused("wake.self", contract.CodeNotMember) },
			want: "agent-bus: project worker · not live", requests: 1},
		{name: "server error", stdin: statuslineInput(statuslineRef), status: 500,
			body: func(*testing.T) []byte { return wpRefused("wake.self", contract.CodeInternalError) },
			want: "agent-bus: project worker · bus unreachable", requests: 1},
		{name: "long labels keep the suffix", stdin: statuslineInput(statuslineRef), status: 200,
			body: func(t *testing.T) []byte { return wakeSelfOK(t, "working", nil) },
			want: "agent-bus: " + long[:20] + "… " + long[:19] + "… · working · wake not ready", requests: 1, // exactly 80 runes
			mutate: func(st *bearerStore) { st.Sessions[0].Project, st.Sessions[0].Role = long, long }},
		{name: "another hat sends nothing", stdin: statuslineInput(statuslineRef),
			want: "agent-bus: project worker · bus unreachable", mutate: func(st *bearerStore) { st.Hat = "other" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, body := 200, []byte(nil)
			if tc.body != nil {
				status, body = tc.status, tc.body(t)
			}
			server := newStatuslineServer(t, status, body)
			if tc.mutate != nil {
				if err := server.local.updateBearers(func(st *bearerStore) error { tc.mutate(st); return nil }); err != nil {
					t.Fatal(err)
				}
			}
			for _, jsonMode := range []bool{false, true} {
				if got := runStatusline(t, strings.NewReader(tc.stdin), jsonMode); got != tc.want {
					t.Errorf("json=%v line = %q, want %q", jsonMode, got, tc.want)
				}
			}
			if got := server.requests.Load(); got != tc.requests*2 {
				t.Errorf("requests = %d, want %d", got, tc.requests*2)
			}
		})
	}
	t.Run("closed port", func(t *testing.T) {
		server := newStatuslineServer(t, 200, nil)
		closed := listenLoopback(t)
		addr := closed.Addr().String()
		closed.Close()
		cfg := server.config
		cfg.Connect = &addr
		if err := server.local.WriteConfig(cfg, server.ca); err != nil {
			t.Fatal(err)
		}
		if got := runStatusline(t, strings.NewReader(statuslineInput(statuslineRef)), false); got != "agent-bus: project worker · bus unreachable" {
			t.Fatalf("line = %q", got)
		}
	})
}

// Risk guarded: a hung bus or an unclosed stdin must not hold the provider's
// status bar; the whole run is bounded by its 2 s deadline (NFR-002, NFR-004).
func TestStatuslineBounds(t *testing.T) {
	t.Run("slow TLS then silence", func(t *testing.T) {
		listener := &slowListener{Listener: listenLoopback(t), delay: 750 * time.Millisecond}
		ca, cert := testCertificates(t)
		release := make(chan struct{})
		server := &httptest.Server{Listener: listener, Config: &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			<-release
		})}, TLS: &tls.Config{Certificates: []tls.Certificate{cert}}}
		server.StartTLS()
		t.Cleanup(func() { close(release); server.Close() })
		addr := listener.Addr().String()
		cfg := configFixture()
		cfg.Connect = &addr
		cfg.Origin += fmt.Sprintf(":%d", listener.Addr().(*net.TCPAddr).Port)
		fileFixture(t, cfg, ca)
		start := time.Now()
		got := runStatusline(t, strings.NewReader(statuslineInput(statuslineRef)), false)
		if elapsed := time.Since(start); elapsed > 2500*time.Millisecond || got != "agent-bus: project worker · bus unreachable" {
			t.Fatalf("line %q after %v", got, elapsed)
		}
	})
	t.Run("spent budget does not wait for the lock", func(t *testing.T) {
		fixture := newStatuslineServer(t, 200, nil)
		lock, err := fixture.local.stateFile("statusline-lock", statuslineRef, ".lock", true)
		if err != nil {
			t.Fatal(err)
		}
		unlock, err := platform.LockWithin(lock, false, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer unlock()
		st, _ := fixture.local.loadBearers()
		entry, _ := st.sessionFor(statuslineRef)
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Millisecond))
		defer cancel()
		done := make(chan string, 1)
		go func() { done <- fixture.local.statuslineStanding(ctx, st, statuslineRef, entry) }()
		select {
		case got := <-done:
			if got != "bus unreachable" || fixture.requests.Load() != 0 {
				t.Fatalf("standing %q after %d requests", got, fixture.requests.Load())
			}
		case <-time.After(time.Second):
			t.Fatal("a spent budget waited for the held lock")
		}
	})
	t.Run("stdin never closed", func(t *testing.T) {
		reader, writer := io.Pipe()
		t.Cleanup(func() { writer.Close() })
		go func() { _, _ = writer.Write([]byte(statuslineInput(statuslineRef))) }()
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(100*time.Millisecond, cancel)
		start := time.Now()
		result, err := statusLine(ctx, nil, reader)
		if err != nil || result.Data.(statusLineData).Line != statuslineNotJoined || time.Since(start) > time.Second {
			t.Fatalf("result %+v, error %v after %v", result, err, time.Since(start))
		}
	})
}

type slowListener struct {
	net.Listener
	delay time.Duration
}

func (l *slowListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err == nil {
		time.Sleep(l.delay)
	}
	return conn, err
}

// Risk guarded: a bearer the bus no longer knows must not let the status line
// drive the agent lockout; one failure per session per 5 minutes (FR-010).
func TestStatuslineBackoff(t *testing.T) {
	server := newStatuslineServer(t, 401, wpRefused("wake.self", contract.CodeUnauthenticated))
	now := time.Now()
	previous := statuslineNow
	statuslineNow = func() time.Time { return now }
	t.Cleanup(func() { statuslineNow = previous })
	run := func(want int32) {
		t.Helper()
		before := server.requests.Load()
		if got := runStatusline(t, strings.NewReader(statuslineInput(statuslineRef)), false); got != "agent-bus: project worker · not live" {
			t.Fatalf("line = %q", got)
		}
		if got := server.requests.Load() - before; got != want {
			t.Fatalf("requests = %d, want %d", got, want)
		}
	}
	run(1)
	path, err := server.local.stateFile("statusline", statuslineRef, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm()&0077 != 0 && filepath.Separator == '/' {
		t.Fatalf("marker %v, %v", info, err)
	}
	if data, _ := os.ReadFile(path); bytes.Contains(data, []byte("example-session")) || !bytes.Contains(data, []byte(sha256Hex([]byte("example-session")))) {
		t.Fatal("the marker holds the bearer")
	}
	run(0)
	now = now.Add(statuslineBackoff - time.Second)
	run(0)
	now = now.Add(2 * time.Second)
	run(1)
	run(0)
	// An unrelated write to the credential store keeps the back-off.
	if err := server.local.updateBearers(func(*bearerStore) error { return nil }); err != nil {
		t.Fatal(err)
	}
	run(0)
	// A renewal stores a new bearer for the same session; the bus may know it.
	if err := server.local.updateBearers(func(st *bearerStore) error {
		st.Sessions[0].Bearer = "example-session-renewed"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	run(1)
	run(0)
	if err := server.local.updateBearers(func(st *bearerStore) error {
		st.Sessions[0].Session = "s-" + strings.Repeat("1", 26)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	run(1)
}

// Risk guarded: overlapping redraws must not each add a lockout failure
// before the first one records the back-off (FR-010).
func TestStatuslineOverlappingRuns(t *testing.T) {
	var requests atomic.Int32
	startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(401)
		_, _ = w.Write(wpRefused("wake.self", contract.CodeUnauthenticated))
	}))
	lines := make(chan string, 2)
	for range 2 {
		go func() {
			result, _ := statusLine(context.Background(), nil, strings.NewReader(statuslineInput(statuslineRef)))
			lines <- result.Data.(statusLineData).Line
		}()
	}
	for range 2 {
		if line := <-lines; line != "agent-bus: project worker · not live" {
			t.Fatalf("line = %q", line)
		}
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("requests = %d, want 1", got)
	}
}

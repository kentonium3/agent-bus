package run

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const relayPath = "/v1/message/send"

type relayProbe struct {
	x       *executor
	state   *relay
	addr    string
	tls     *tls.Config
	commits atomic.Int64
}

func newRelayProbe(t *testing.T, lateCert, badUpstream bool, handlers ...http.HandlerFunc) *relayProbe {
	t.Helper()
	p := &relayProbe{}
	pair, ca := testCertificates(t)
	root := t.TempDir()
	writePair := func() {
		for name, source := range map[string]string{
			"tls-server.crt": "leaf.pem", "tls-server.private": "leaf-key.pem",
			"trust-root.crt": "ca.pem",
		} {
			data, err := os.ReadFile(filepath.Join(filepath.Dir(ca), source))
			if err != nil {
				t.Fatal("cannot read generated certificate fixture")
			}
			if err := os.WriteFile(filepath.Join(root, name), data, 0600); err != nil {
				t.Fatal("cannot install generated certificate fixture")
			}
		}
	}
	pem, err := os.ReadFile(ca)
	pool := x509.NewCertPool()
	if err != nil || !pool.AppendCertsFromPEM(pem) {
		t.Fatal("cannot load generated CA")
	}
	p.tls = &tls.Config{RootCAs: pool, ServerName: "bus.example.test", NextProtos: []string{"http/1.1"}}
	if badUpstream {
		pair, _ = testCertificates(t)
	}
	up := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Host != "bus.example.test:8443" {
			t.Error("relay changed the origin Host")
		}
		if _, err := io.Copy(io.Discard, req.Body); err != nil {
			t.Error("upstream could not read request body")
			return
		}
		p.commits.Add(1)
		if len(handlers) != 0 {
			handlers[0](w, req)
			return
		}
		w.Header().Set("X-Upstream", "present")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, "upstream reply")
	}))
	up.Config.ErrorLog = log.New(io.Discard, "", 0)
	up.TLS = &tls.Config{Certificates: []tls.Certificate{pair}}
	up.StartTLS()
	t.Cleanup(up.Close)

	workspace, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = workspace.Close() })
	p.x = &executor{ctx: t.Context(), tmp: root, workspace: workspace}
	p.x.vars.seed(map[string]match.Value{
		"root": {V: root}, "server.listen": {V: up.Listener.Addr().String()},
		"trust_root_file": {V: filepath.Join(root, "trust-root.crt")},
	})
	listener := relayListener(t)
	p.addr = listener.Addr().String()
	p.x.startManagedRelay(listener)
	p.state = p.x.relayState()
	t.Cleanup(func() {
		for _, cleanup := range p.x.takeCleanups() {
			_ = cleanup()
		}
	})
	if lateCert {
		if conn, err := p.dial(); err == nil {
			conn.Close()
			t.Fatal("handshake succeeded before the fixture installed its leaf")
		}
	}
	writePair()
	return p
}

func relayListener(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	return listener
}

func (p *relayProbe) dial() (net.Conn, error) {
	d := tls.Dialer{NetDialer: &net.Dialer{Timeout: 2 * time.Second}, Config: p.tls}
	return d.DialContext(p.x.ctx, "tcp", p.addr)
}

func (p *relayProbe) rawClient(t *testing.T) net.Conn {
	t.Helper()
	conn, err := p.dial()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return conn
}

func (p *relayProbe) client(t *testing.T) *http.Client {
	t.Helper()
	transport := &http.Transport{
		TLSClientConfig: p.tls,
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, p.addr)
		},
	}
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: transport, Timeout: 2 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (p *relayProbe) action(t *testing.T, action, args string) error {
	t.Helper()
	step := testSteps(t, fmt.Sprintf(`[{"harness":{"action":%q,"args":%s}}]`, action, args))[0]
	return p.x.runHarness(t.Context(), step, nil, "")
}

func (p *relayProbe) arm(t *testing.T, mode, extra string) {
	t.Helper()
	args := fmt.Sprintf(`{"mode":%q,"times":1,"match":{"method":"POST","path":%q}%s}`, mode, relayPath, extra)
	if err := p.action(t, "relay", args); err != nil {
		t.Fatal(err)
	}
}

func writeRelayRequest(t *testing.T, conn net.Conn, size int, headers string) {
	t.Helper()
	if _, err := fmt.Fprintf(conn, "POST %s HTTP/1.1\r\nHost: bus.example.test:8443\r\nContent-Length: %d\r\n%s\r\n", relayPath, size, headers); err != nil {
		t.Fatal(err)
	}
}

func readRelayEOF(conn net.Conn) error {
	var b [1]byte
	n, err := conn.Read(b[:])
	if n != 0 {
		return errors.New("client received a response byte")
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) {
		return nil
	}
	return err
}

func postRelay(t *testing.T, client *http.Client, ctx context.Context) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, origin+relayPath+"?fixture=1", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	return res, data
}

func TestRelayLoadsCertificateOnFirstHandshake(t *testing.T) {
	p := newRelayProbe(t, true, false)
	conn := p.rawClient(t)
	if state := conn.(*tls.Conn).ConnectionState(); state.NegotiatedProtocol != "http/1.1" || len(state.VerifiedChains) == 0 {
		t.Fatal("handshake did not verify the origin over HTTP/1.1")
	}
}

func TestRelayVerifiesUpstream(t *testing.T) {
	p := newRelayProbe(t, false, true)
	conn := p.rawClient(t)
	writeRelayRequest(t, conn, 0, "")
	if err := readRelayEOF(conn); err != nil || p.commits.Load() != 0 {
		t.Fatalf("untrusted upstream received a request or returned a reply: %v", err)
	}
}

func TestRelayExternalModeIsTCPPassThrough(t *testing.T) {
	up := relayListener(t)
	root := t.TempDir()
	workspace, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer workspace.Close()
	x := &executor{ctx: t.Context(), tmp: root, workspace: workspace}
	closeRelay, err := x.setupTarget(Options{Server: "https://" + up.Addr().String(), ListenHost: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	defer closeRelay()
	up.(*net.TCPListener).SetDeadline(time.Now().Add(2 * time.Second))
	result := make(chan error, 1)
	go func() {
		conn, err := up.Accept()
		if err == nil {
			defer conn.Close()
			_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
			_, err = io.CopyN(conn, conn, 4)
		}
		result <- err
	}()
	client, err := net.DialTimeout("tcp", x.vars.storedString("relay.connect"), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(client, "test"); err != nil {
		t.Fatal(err)
	}
	var body [4]byte
	if _, err := io.ReadFull(client, body[:]); err != nil || string(body[:]) != "test" {
		t.Fatalf("raw relay round trip failed: %v", err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

func TestManagedTargetRequiresLoopback(t *testing.T) {
	for _, tc := range []struct {
		name, host, preset, want string
	}{
		{"wildcard host", "0.0.0.0", "", "cannot reserve target ports: managed listener must bind to loopback"},
		{"wildcard preset", "127.0.0.1", "0.0.0.0:0", "cannot listen for relay connections: managed listener must bind to loopback"},
		{"loopback", "127.0.0.1", "", ""},
		{"loopback preset", "127.0.0.1", "127.0.0.1:0", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			workspace, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer workspace.Close()
			x := &executor{ctx: t.Context(), tmp: dir, workspace: workspace, cli: "unused"}
			opts := Options{ListenHost: tc.host}
			if tc.preset != "" {
				opts.Preset = map[string]match.Value{"relay.connect": {V: tc.preset}}
			}
			_, err = x.setupTarget(opts)
			for _, cleanup := range x.takeCleanups() {
				if err := cleanup(); err != nil {
					t.Fatal(err)
				}
			}
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || err.Error() != tc.want {
				t.Fatalf("setupTarget error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestRelayDropReplyCommitsThenEOF(t *testing.T) {
	p := newRelayProbe(t, false, false)
	p.arm(t, "drop_reply", "")
	conn := p.rawClient(t)
	writeRelayRequest(t, conn, 0, "")
	if err := readRelayEOF(conn); err != nil || p.commits.Load() != 1 {
		t.Fatalf("dropped request should commit once and end at EOF: %v", err)
	}
	if pending := p.state.pendingFaults(); pending != 0 {
		t.Fatalf("completed drop left %d pending faults", pending)
	}
	drops := p.state.droppedReplies()
	if len(drops) != 1 || drops[0] != (relayDrop{http.MethodPost, relayPath, 1}) {
		t.Fatalf("unexpected drop evidence: %+v", drops)
	}
	res, data := postRelay(t, p.client(t), t.Context())
	if res.StatusCode != 201 || res.Header.Get("X-Upstream") != "present" || string(data) != "upstream reply" || p.commits.Load() != 2 {
		t.Fatal("the second request did not pass through after rule consumption")
	}
}

func TestRelayUncompletedDrops(t *testing.T) {
	for _, send := range []bool{false, true} {
		t.Run(map[bool]string{false: "unmatched", true: "matched with bad upstream"}[send], func(t *testing.T) {
			p := newRelayProbe(t, false, send)
			p.arm(t, "drop_reply", "")
			if send {
				conn := p.rawClient(t)
				writeRelayRequest(t, conn, 0, "")
				if err := readRelayEOF(conn); err != nil {
					t.Fatal(err)
				}
				p.state.mu.Lock()
				remaining := len(p.state.rules)
				p.state.mu.Unlock()
				if remaining != 0 {
					t.Fatal("failed upstream dial did not consume the matched rule")
				}
			}
			if pending := p.state.pendingFaults(); pending != 1 {
				t.Fatalf("pending faults = %d, want 1", pending)
			}
		})
	}
}

func TestRelayDroppedJoinRequiresCommittedJoin(t *testing.T) {
	const path = "/v1/session/join"
	const rotation = `{"operation":"session.join","status":"ok","code":"ok","data":{"intent":{"state":"joined"},"session":{"incarnation":2}}}`
	for _, tc := range []struct {
		name   string
		status int
		body   string
		fail   bool
	}{
		{"refused", http.StatusUnauthorized, `{"code":"unauthenticated"}`, true},
		{"refused body", http.StatusOK, strings.Replace(rotation, `"status":"ok"`, `"status":"refused"`, 1), true},
		{"ordinary join", http.StatusOK, `{"operation":"session.join","status":"ok","code":"ok","data":{"intent":{"state":"awaiting_acknowledgement"},"session":null}}`, false},
		{"replayed rotation", http.StatusOK, strings.TrimSuffix(rotation, "}") + `,"replayed":true}`, true},
		{"fresh rotation", http.StatusOK, rotation, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var attempt atomic.Int32
			p := newRelayProbe(t, false, false, func(w http.ResponseWriter, _ *http.Request) {
				if attempt.Add(1) == 1 {
					w.WriteHeader(tc.status)
					_, _ = io.WriteString(w, tc.body)
					return
				}
				_, _ = io.WriteString(w, rotation)
			})
			if err := p.action(t, "relay", `{"mode":"drop_reply","times":1,"match":{"method":"POST","path":"/v1/session/join"}}`); err != nil {
				t.Fatal(err)
			}
			conn := p.rawClient(t)
			if _, err := fmt.Fprintf(conn, "POST %s HTTP/1.1\r\nHost: bus.example.test:8443\r\nContent-Length: 0\r\n\r\n", path); err != nil {
				t.Fatal(err)
			}
			if err := readRelayEOF(conn); err != nil {
				t.Fatal(err)
			}
			res, err := p.client(t).Post(origin+path, "application/json", nil)
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(res.Body)
			_ = res.Body.Close()
			if err != nil || res.StatusCode != http.StatusOK || string(body) != rotation {
				t.Fatal("expected a successful second join after the drop")
			}
			p.checkCleanup(t, tc.fail)
		})
	}
}

func (p *relayProbe) checkCleanup(t *testing.T, wantIncomplete bool) {
	t.Helper()
	cleanups := p.x.takeCleanups()
	if len(cleanups) != 1 {
		t.Fatalf("expected one relay cleanup, got %d", len(cleanups))
	}
	err := cleanups[0]()
	if wantIncomplete {
		if err == nil || err.Error() != "relay: 1 armed faults did not complete" {
			t.Fatalf("expected one incomplete relay fault, got %v", err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
}

func TestRelayRespondDoesNotForward(t *testing.T) {
	p := newRelayProbe(t, false, false)
	p.arm(t, "respond", `,"response":{"status":403,"body":{"code":"denied"}}`)
	client := p.client(t)
	res, body := postRelay(t, client, t.Context())
	if res.StatusCode != 403 || res.ContentLength != int64(len(body)) || res.Header.Get("Content-Type") != "application/json" ||
		string(body) != `{"code":"denied"}` || p.commits.Load() != 0 {
		t.Fatal("the synthetic JSON response did not arrive intact without forwarding")
	}
	res, _ = postRelay(t, client, t.Context())
	if res.StatusCode != 201 || p.commits.Load() != 1 || p.state.accepted.Load() != 1 {
		t.Fatal("the synthetic response did not preserve client keep-alive")
	}
}

func TestRelayRespondBodyForms(t *testing.T) {
	p := newRelayProbe(t, false, false)
	p.arm(t, "respond", `,"response":{"status":302,"headers":{"Location":"/elsewhere"},"body_text":"text\n"}`)
	p.arm(t, "respond", `,"response":{"status":200,"body_bytes":4194305}`)
	client := p.client(t)
	res, body := postRelay(t, client, t.Context())
	if res.StatusCode != 302 || res.Header.Get("Location") != "/elsewhere" || string(body) != "text\n" {
		t.Fatal("the synthetic redirect did not arrive intact")
	}
	res, body = postRelay(t, client, t.Context())
	if res.StatusCode != 200 || res.ContentLength != 4194305 || len(body) != 4194305 ||
		bytes.Count(body, []byte{'x'}) != len(body) || p.commits.Load() != 0 {
		t.Fatal("the synthetic byte response differs or was forwarded")
	}
}

func TestRelayForwardThenRespond(t *testing.T) {
	p := newRelayProbe(t, false, false)
	p.arm(t, "forward_then_respond", `,"response":{"status":500,"body":{"code":"synthetic"}}`)
	res, body := postRelay(t, p.client(t), t.Context())
	if res.StatusCode != 500 || string(body) != `{"code":"synthetic"}` || p.commits.Load() != 1 {
		t.Fatal("expected one upstream commit followed by the synthetic response")
	}
}

func TestRelayOversizedResponseCompletesAtHeaders(t *testing.T) {
	for _, mode := range []string{"respond", "forward_then_respond"} {
		t.Run(mode, func(t *testing.T) {
			p := newRelayProbe(t, false, false)
			p.arm(t, mode, `,"response":{"status":200,"body_bytes":4194305}`)
			// An unbuffered pipe guarantees the response body write fails when
			// the client closes immediately after the headers.
			client, relayConn := net.Pipe()
			t.Cleanup(func() { _ = client.Close() })
			if err := client.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Fatal(err)
			}
			p.state.active.Go(func() { p.state.serve(t.Context(), p.x, relayConn) })
			writeRelayRequest(t, client, 0, "")
			reply, err := http.ReadResponse(bufio.NewReader(client), nil)
			if err != nil {
				t.Fatal(err)
			}
			if reply.StatusCode != 200 || reply.ContentLength != 4194305 {
				t.Fatalf("expected oversized response headers, got status %d length %d", reply.StatusCode, reply.ContentLength)
			}
			_ = client.Close()
			p.state.active.Wait()
			p.checkCleanup(t, false)
		})
	}
}

func TestRelayMatchIdempotencyKeyPresent(t *testing.T) {
	p := newRelayProbe(t, false, false)
	if err := p.action(t, "relay", `{"mode":"drop_reply","times":1,"match":{"method":"POST","path":"/v1/message/send","idempotency_key":"present"}}`); err != nil {
		t.Fatal(err)
	}
	res, _ := postRelay(t, p.client(t), t.Context())
	if res.StatusCode != 201 || len(p.state.droppedReplies()) != 0 {
		t.Fatal("request without an idempotency key was faulted")
	}
	conn := p.rawClient(t)
	writeRelayRequest(t, conn, 0, "Idempotency-Key: fixture-key\r\n")
	if err := readRelayEOF(conn); err != nil || p.commits.Load() != 2 || len(p.state.droppedReplies()) != 1 {
		t.Fatalf("expected the matched response to be dropped after forwarding: %v", err)
	}
}

func TestRelayHoldThenDrop(t *testing.T) {
	p := newRelayProbe(t, false, false)
	p.arm(t, "hold_then_drop", `,"release_after_seconds":0.2`)
	conn := p.rawClient(t)
	start := time.Now()
	writeRelayRequest(t, conn, 0, "")
	err := readRelayEOF(conn)
	if elapsed := time.Since(start); err != nil || elapsed < 200*time.Millisecond || elapsed > 2*time.Second || p.commits.Load() != 0 {
		t.Fatalf("expected a delayed close without forwarding: elapsed=%v err=%v", elapsed, err)
	}
	p.checkCleanup(t, false)
}

func TestRelayCleanupRejectsInterruptedHold(t *testing.T) {
	p := newRelayProbe(t, false, false)
	p.arm(t, "hold_then_drop", `,"release_after_seconds":3`)
	conn := p.rawClient(t)
	writeRelayRequest(t, conn, 0, "")
	p.waitForRequests(t, 1)
	p.checkCleanup(t, true)
}

func (p *relayProbe) waitForRequests(t *testing.T, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		p.state.mu.Lock()
		requests := p.state.requests
		p.state.mu.Unlock()
		if requests == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("relay decoded %d requests, want %d", requests, want)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestRelayHoldReplyNeverDelivers(t *testing.T) {
	p := newRelayProbe(t, false, false)
	p.arm(t, "hold_reply", "")
	event := p.state.replyGeneration()
	conn := p.rawClient(t)
	writeRelayRequest(t, conn, 0, "")
	select {
	case <-event:
	case <-time.After(2 * time.Second):
		t.Fatal("complete upstream reply did not trigger the held event")
	}
	_ = conn.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	if err := readRelayEOF(conn); !errors.Is(err, os.ErrDeadlineExceeded) || p.commits.Load() != 1 {
		t.Fatalf("held reply did not block the read after one upstream commit: %v", err)
	}
	_ = conn.Close()
	done := make(chan struct{})
	go func() {
		p.state.active.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("held connection survived client closure")
	}
}

func relayPartialBoundary(t *testing.T, conn net.Conn) error {
	t.Helper()
	writeRelayRequest(t, conn, 64, "")
	if err := conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if err := readRelayEOF(conn); !errors.Is(err, os.ErrDeadlineExceeded) {
		return fmt.Errorf("connection did not stay open before the boundary byte: %v", err)
	}
	if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(conn, "x"); err != nil {
		t.Fatal(err)
	}
	// The other 63 bytes remain unsent through this deadline.
	if err := readRelayEOF(conn); errors.Is(err, os.ErrDeadlineExceeded) {
		return errors.New("deadline reached without closure while the remaining 63 body bytes were withheld")
	} else {
		return err
	}
}

func TestRelayPartialWriteBoundary(t *testing.T) {
	p := newRelayProbe(t, false, false)
	p.arm(t, "partial_write", `,"after_bytes":1`)
	if err := relayPartialBoundary(t, p.rawClient(t)); err != nil || p.commits.Load() != 0 {
		t.Fatalf("partial write must close at the requested body offset without forwarding: %v", err)
	}
	t.Run("draining control", func(t *testing.T) {
		testRelayBoundaryControl(t, true, "deadline reached without closure while the remaining 63 body bytes were withheld")
	})
	t.Run("early close control", func(t *testing.T) {
		testRelayBoundaryControl(t, false, "connection did not stay open before the boundary byte: <nil>")
	})
}

func testRelayBoundaryControl(t *testing.T, drain bool, want string) {
	t.Helper()
	listener := relayListener(t)
	pair, ca := testCertificates(t)
	pem, err := os.ReadFile(ca)
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(pem) {
		t.Fatal("cannot load boundary control CA")
	}
	listener = tls.NewListener(listener, &tls.Config{Certificates: []tls.Certificate{pair}})
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(4 * time.Second))
		req, err := http.ReadRequest(bufio.NewReader(conn))
		if err == nil && drain {
			_, _ = io.Copy(io.Discard, req.Body)
		}
	}()
	d := tls.Dialer{NetDialer: &net.Dialer{Timeout: 2 * time.Second}, Config: &tls.Config{
		RootCAs: roots, ServerName: "bus.example.test",
	}}
	conn, err := d.DialContext(t.Context(), "tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = conn.Close()
		<-done
	}()
	err = relayPartialBoundary(t, conn)
	if err == nil || err.Error() != want {
		t.Fatalf("boundary control got %v, want %q", err, want)
	}
}

func TestRelayPartialWriteThenReplay(t *testing.T) {
	p := newRelayProbe(t, false, false)
	p.arm(t, "partial_write", "")
	if err := relayPartialBoundary(t, p.rawClient(t)); err != nil || p.commits.Load() != 0 {
		t.Fatalf("first attempt did not close without forwarding: %v", err)
	}
	res, _ := postRelay(t, p.client(t), t.Context())
	if res.StatusCode != 201 || p.commits.Load() != 1 {
		t.Fatal("replay should pass through once")
	}
}

func sendUnarmedRequests(t *testing.T, p *relayProbe) {
	t.Helper()
	client := p.client(t)
	if err := p.action(t, "relay_reset_count", "{}"); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		reused := make(chan bool, 1)
		ctx := httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{GotConn: func(info httptrace.GotConnInfo) {
			reused <- info.Reused
		}})
		res, _ := postRelay(t, client, ctx)
		if res.StatusCode != 201 || <-reused != (i > 0) {
			t.Fatalf("request %d did not follow the expected connection reuse", i+1)
		}
	}
	if p.state.accepted.Load() != 1 || p.commits.Load() != 3 {
		t.Fatal("three measured requests should pass through one relay connection")
	}
}

func TestRelayCountsUnarmedRequests(t *testing.T) {
	p := newRelayProbe(t, false, false)
	sendUnarmedRequests(t, p)
	for _, count := range []int{3, 0, 2} {
		err := p.action(t, "relay_assert", fmt.Sprintf(`{"requests":%d}`, count))
		if (err == nil) != (count == 3) {
			t.Errorf("unexpected assertion outcome for %d: %v", count, err)
		}
	}
	if err := p.action(t, "relay_reset_count", "{}"); err != nil {
		t.Fatal(err)
	}
	if err := p.action(t, "relay_assert", `{"requests":0}`); err != nil {
		t.Fatal(err)
	}
}

func TestRelayAssertWrongCountFails(t *testing.T) {
	p := newRelayProbe(t, false, false)
	sendUnarmedRequests(t, p)
	err := p.action(t, "relay_assert", `{"requests":2}`)
	if err == nil || err.Error() != "relay_assert: decoded 3 requests, expected 2" {
		t.Fatalf("unexpected mismatch reason: %v", err)
	}
	if err := p.action(t, "relay_assert", `{"requests":3}`); err != nil {
		t.Fatal(err)
	}
}

func TestRelayAssertCountsConnectionsWithoutRequests(t *testing.T) {
	p := newRelayProbe(t, false, false)
	_ = p.rawClient(t)
	if err := p.action(t, "relay_reset_count", "{}"); err != nil {
		t.Fatal(err)
	}
	if err := p.action(t, "relay_assert", `{"requests":0,"connections":0}`); err != nil {
		t.Fatalf("reset should baseline the existing connection: %v", err)
	}
	_ = p.rawClient(t)
	if err := p.action(t, "relay_assert", `{"requests":0}`); err != nil {
		t.Fatalf("a TLS handshake alone should leave zero decoded requests: %v", err)
	}
	err := p.action(t, "relay_assert", `{"requests":0,"connection":0}`)
	if err == nil || err.Error() != "relay_assert: unknown argument" {
		t.Fatalf("singular connection bypassed the no-connection check: %v", err)
	}
	err = p.action(t, "relay_assert", `{"requests":0,"connections":0}`)
	if err == nil || err.Error() != "relay_assert: accepted 1 connections, expected 0" {
		t.Fatalf("TLS handshake bypassed the no-connection check: %v", err)
	}
	if err := p.action(t, "relay_assert", `{"requests":0,"connections":1}`); err != nil {
		t.Fatal(err)
	}
	for _, count := range []string{"-1", "0.5", "null"} {
		err := p.action(t, "relay_assert", `{"requests":0,"connections":`+count+`}`)
		if err == nil || err.Error() != "relay_assert: invalid connection count" {
			t.Errorf("accepted invalid connection count %s: %v", count, err)
		}
	}
}

func TestRelayAssertSchemaRejectsUnknownArgument(t *testing.T) {
	pkg, findings := load.Load(filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatalf("load slice-1 package: %+v", findings)
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:vector:1#/$defs/harness_step")
	if err != nil {
		t.Fatal(err)
	}
	step := map[string]any{"harness": map[string]any{"action": "relay_assert"}}
	harness := step["harness"].(map[string]any)
	harness["args"] = map[string]any{"requests": 0, "connections": 0}
	if err := schema.Validate(step); err != nil {
		t.Fatalf("schema rejected valid relay_assert: %v", err)
	}
	harness["args"] = map[string]any{"requests": 0, "connection": 0}
	if err := schema.Validate(step); err == nil {
		t.Fatal("schema accepted singular connection")
	}
}

func TestRelayRejectsInvalidRules(t *testing.T) {
	p := newRelayProbe(t, false, false)
	for _, args := range []string{
		`{"mode":"unknown","times":1,"match":{"method":"POST","path":"/fixture"}}`,
		`{"mode":"drop_reply","times":1,"match":{"path":"/fixture"}}`,
		`{"mode":"drop_reply","times":1,"match":{"method":"POST"}}`,
		`{"mode":"drop_reply","times":0,"match":{"method":"POST","path":"/fixture"}}`,
	} {
		if err := p.action(t, "relay", args); err == nil {
			t.Errorf("expected invalid rule to fail")
		}
	}
}

func TestRelayPreflight(t *testing.T) {
	steps := map[string]string{
		"reset":  `{"harness":{"action":"relay_reset_count"}}`,
		"assert": `{"harness":{"action":"relay_assert","args":{"requests":3}}}`,
		"signal": `{"cli":{"signal":{"name":"SIGKILL","on":"relay_reply"}}}`,
	}
	for _, mode := range []string{"drop_reply", "respond", "forward_then_respond", "hold_then_drop", "hold_reply", "partial_write"} {
		steps[mode] = fmt.Sprintf(`{"harness":{"action":"relay","args":{"mode":%q}}}`, mode)
	}
	for name, step := range steps {
		t.Run(name, func(t *testing.T) {
			for _, action := range []string{"", "background", "schedule"} {
				raw := step
				if action != "" {
					raw = fmt.Sprintf(`{"harness":{"action":%q,"args":{"steps":[%s]}}}`, action, step)
				}
				v := &model.Vector{Steps: testSteps(t, "["+raw+"]")}
				windows, darwin := "", ""
				if name == "signal" {
					windows, darwin = "os:windows", "os:darwin"
				}
				for _, tc := range []struct {
					mode       Mode
					goos, want string
				}{
					{Managed, "linux", ""}, {Managed, "windows", windows}, {Managed, "darwin", darwin},
					{External, "linux", "managed-only"}, {External, "windows", "managed-only"}, {External, "darwin", "managed-only"},
				} {
					reason, pending := Preflight(nil, v, tc.mode, tc.goos)
					if reason != tc.want || pending != (tc.want != "") {
						t.Errorf("%s on %s, mode %d: got %q, want %q", action, tc.goos, tc.mode, reason, tc.want)
					}
				}
			}
		})
	}
}

func TestRelayLiftsFrozenPending(t *testing.T) {
	pkg, findings := load.Load(filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatalf("load frozen package: %+v", findings)
	}
	rehearsals := map[string]bool{"rh-power-loss": false, "rh-durable-publication": false}
	for _, suite := range pkg.Suites {
		for _, v := range suite.Vectors {
			setup := suite.Setup
			if v.Setup != nil {
				setup = *v.Setup
			}
			chain, ok := fixtureChain(pkg, setup)
			if !ok {
				t.Fatalf("%s has an unresolved fixture", v.ID)
			}
			reason, _ := Preflight(chain, &v, Managed, "linux")
			if strings.HasPrefix(reason, "harness:relay") {
				t.Errorf("%s is still pending on %s", v.ID, reason)
			}
			if _, ok := rehearsals[v.ID]; ok {
				rehearsals[v.ID] = reason == "harness:fault_injector"
			}
		}
	}
	for id, pending := range rehearsals {
		if !pending {
			t.Errorf("%s must be present and pending on harness:fault_injector", id)
		}
	}
}

func loadRelayPackage(t *testing.T) *model.Package {
	t.Helper()
	pkg, findings := load.Load(filepath.Join("testdata", "relaypkg"))
	if len(findings) != 0 {
		t.Fatalf("load relay package: %+v", findings)
	}
	return pkg
}

func TestRelayPackageLoads(t *testing.T) {
	loadRelayPackage(t)
}

var relayBuild struct {
	once           sync.Once
	target, runner []byte
	err            error
}

func relayTestBinaries(t *testing.T) (target, runner string) {
	t.Helper()
	dir := t.TempDir()
	target, runner = filepath.Join(dir, "agent-bus"), filepath.Join(dir, "contract-test")
	relayBuild.once.Do(func() {
		// Cache the built binaries across -count runs, whose temp directories
		// have independent lifetimes.
		for _, bin := range []struct {
			path, pkg string
			data      *[]byte
		}{
			{target, "." + string(filepath.Separator) + filepath.Join("testdata", "relaypkg", "relaytarget"), &relayBuild.target},
			{runner, filepath.Join("..", "..", "..", "cmd", "contract-test"), &relayBuild.runner},
		} {
			cmd := exec.CommandContext(t.Context(), "go", "build", "-o", bin.path, bin.pkg)
			out, err := cmd.CombinedOutput()
			if err != nil {
				relayBuild.err = fmt.Errorf("build relay test binary: %w: %s", err, out)
				return
			}
			*bin.data, relayBuild.err = os.ReadFile(bin.path)
			if relayBuild.err != nil {
				return
			}
		}
	})
	if relayBuild.err != nil {
		t.Fatal(relayBuild.err)
	}
	for path, data := range map[string][]byte{target: relayBuild.target, runner: relayBuild.runner} {
		if err := os.WriteFile(path, data, 0700); err != nil {
			t.Fatal(err)
		}
	}
	return target, runner
}

func TestRelayReplySignalsOnlyOwningCLI(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("relay_reply requires Linux")
	}
	target, _ := relayTestBinaries(t)
	p := newRelayProbe(t, false, false)
	p.x.cli = target
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	run := func(actor string) (match.CLIResult, error) {
		return p.x.runCLI(ctx, &model.CLIStep{
			Actor: actor,
			Argv: []string{"agent-bus", "send", "--connect", p.addr,
				"--trust", p.x.vars.storedString("trust_root_file")},
			Signal: json.RawMessage(`{"name":"SIGKILL","on":"relay_reply"}`),
		}, "")
	}
	p.arm(t, "hold_then_drop", `,"release_after_seconds":4`)
	type cliOutcome struct {
		result match.CLIResult
		err    error
	}
	bDone := make(chan cliOutcome, 1)
	go func() {
		result, err := run("client-b")
		bDone <- cliOutcome{result, err}
	}()
	p.waitForRequests(t, 1)
	p.arm(t, "hold_reply", "")
	a, err := run("client-a")
	if err != nil || !a.Killed {
		t.Errorf("client A should receive SIGKILL on its reply: killed=%t err=%v", a.Killed, err)
	}
	b := <-bDone
	if b.result.Killed || b.err == nil || b.err.Error() != "requested CLI signal was not delivered" {
		t.Errorf("client B received another client's signal: killed=%t err=%v", b.result.Killed, b.err)
	}
}

func TestRelayPackage(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("os:windows")
	}
	pkg := loadRelayPackage(t)
	target, runner := relayTestBinaries(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	report := Run(ctx, pkg, Options{CLI: target})
	outcomes := map[string]string{
		"drop-reply-commits": "passed", "partial-write-then-replay": "passed",
		"count-unarmed": "passed", "relay-reply-kill": "passed",
		"drop-reply-claims-success": "failed", "count-wrong": "failed", "count-stuck-zero-control": "failed",
		"relay-reply-never-held": "failed", "sentinel-redaction": "failed", "armed-rule-unused": "failed",
	}
	reasons := map[string]string{
		"drop-reply-claims-success": "/vectors/1/steps/1: CLI exit code differs",
		"count-wrong":               "/vectors/4/steps/2: relay_assert: decoded 3 requests, expected 2",
		"count-stuck-zero-control":  "/vectors/5/steps/2: relay_assert: decoded 3 requests, expected 0",
		"relay-reply-never-held":    "/vectors/7/steps/1: requested CLI signal was not delivered",
		"sentinel-redaction":        "/vectors/8/steps/1: string differs (len 8 vs 19)",
		"armed-rule-unused":         "part cleanup failed",
	}
	if runtime.GOOS != "linux" {
		outcomes["relay-reply-kill"], outcomes["relay-reply-never-held"] = "pending", "pending"
		reasons["relay-reply-kill"], reasons["relay-reply-never-held"] = "os:"+runtime.GOOS, "os:"+runtime.GOOS
	}
	assertResults(t, report, outcomes)
	for _, result := range report.Results {
		if want := reasons[result.ID]; want != "" {
			matches := result.Reason == want
			if result.ID == "drop-reply-claims-success" {
				matches = strings.HasPrefix(result.Reason, want+" (expected 0, actual 3")
			}
			if !matches {
				t.Errorf("%s: expected failure reason %q, got %q", result.ID, want, result.Reason)
			}
			t.Logf("%s %s %s", result.Outcome, result.ID, result.Reason)
		}
	}
	checkRelayReportRedaction(t, ctx, report, runner, target)
}

func checkRelayReportRedaction(t *testing.T, ctx context.Context, report Report, runner, target string) {
	t.Helper()
	data, err := json.Marshal(report)
	if err != nil || bytes.Contains(data, []byte("relay-sentinel-0000")) {
		t.Fatal("JSON report failed to encode or exposed the reply sentinel")
	}
	cmd := exec.CommandContext(ctx, runner, "run", "--cli", target, "--only", "sentinel-redaction", filepath.Join("testdata", "relaypkg"))
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 ||
		!bytes.Contains(out, []byte("failed sentinel-redaction /vectors/8/steps/1: string differs (len 8 vs 19)")) {
		t.Fatal("text reporter did not exercise the expected failure")
	}
	if bytes.Contains(out, []byte("relay-sentinel-0000")) {
		t.Fatal("text report exposed the reply sentinel")
	}
}

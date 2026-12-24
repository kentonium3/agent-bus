package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

type memoryConn struct {
	net.Conn
	reply io.Reader
	wrote bytes.Buffer
	write func([]byte) (int, error)
}

func (c *memoryConn) Write(p []byte) (int, error) {
	if c.write != nil {
		return c.write(p)
	}
	return c.wrote.Write(p)
}
func (c *memoryConn) Read(p []byte) (int, error)                     { return c.reply.Read(p) }
func (c *memoryConn) Close() error                                   { return nil }
func (c *memoryConn) SetReadDeadline(time.Time) error                { return nil }
func (c *memoryConn) SetWriteDeadline(time.Time) error               { return nil }
func (c *memoryConn) dial(context.Context, target) (net.Conn, error) { return c, nil }

func TestPartialWriteOutcome(t *testing.T) {
	attempts := 0
	conn := &memoryConn{write: func([]byte) (int, error) {
		attempts++
		return 1, io.ErrUnexpectedEOF
	}}
	req := request{method: post, path: "/v1/message/send", body: []byte("{}"), sent: func() error {
		t.Fatal("published sent on a partial write")
		return nil
	}}
	got := sendWithDial(context.Background(), target{host: "bus.example.test", timeout: time.Second}, req, conn.dial)
	if got.outcome != partial || got.written != 1 || attempts != 1 {
		t.Fatalf("partial write: outcome %v, %d bytes, %d writes", got.outcome, got.written, attempts)
	}
}

func TestTransportOutcomes(t *testing.T) {
	destination := target{host: "bus.example.test", timeout: time.Second}
	req := request{method: get, path: "/v1/message/read?limit=1"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := sendWithDial(ctx, destination, req, func(context.Context, target) (net.Conn, error) {
		t.Fatal("dialed with a canceled context")
		return nil, nil
	}); got.outcome != interruptedBeforeWrite || got.written != 0 {
		t.Fatalf("canceled transport returned %+v", got)
	}

	for _, tc := range []struct {
		name, wire string
		want       outcome
	}{
		{"redirect", "HTTP/1.1 302 Found\r\nContent-Length: 0\r\n\r\n", redirect},
		{"large header", fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n", responseLimit+1), tooLarge},
		{"large streamed body", "HTTP/1.1 200 OK\r\nConnection: close\r\n\r\n" + strings.Repeat("a", responseLimit+1), tooLarge},
		{"short body", "HTTP/1.1 200 OK\r\nContent-Length: 20\r\n\r\n{}", writtenNoReply},
		{"complete", "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\n{}", completeReply},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn := &memoryConn{reply: strings.NewReader(tc.wire)}
			sent := 0
			req.sent = func() error { sent = conn.wrote.Len(); return nil }
			got := sendWithDial(context.Background(), destination, req, conn.dial)
			if got.outcome != tc.want || got.written == 0 || sent != got.written {
				t.Fatalf("outcome %v, hook at %d bytes, wrote %d bytes", got.outcome, sent, got.written)
			}
		})
	}

	conn := &memoryConn{}
	req.sent = func() error { return errors.New("publish failed") }
	got := sendWithDial(context.Background(), destination, req, conn.dial)
	if got.outcome != writtenNoReply || got.written != conn.wrote.Len() || got.written == 0 {
		t.Fatal("a failed sent hook must report the full write")
	}
}

func TestProxyIgnored(t *testing.T) {
	listener := listenLoopback(t)
	var connections atomic.Int32
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			connections.Add(1)
			conn.Close()
		}
	}()
	t.Cleanup(func() { listener.Close(); <-done })
	for _, key := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		t.Setenv(key, "http://"+listener.Addr().String())
	}
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	var reached atomic.Bool
	f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached.Store(true)
		w.Write([]byte("{}"))
	}))
	destination, err := connectTarget(f.config, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := send(context.Background(), destination, request{method: get, path: "/"}); got.outcome != completeReply ||
		!reached.Load() || connections.Load() != 0 {
		t.Fatal("raw request did not reach the origin directly")
	}
}

func TestResponseDeadlineAndCancellation(t *testing.T) {
	for _, cancelEarly := range []bool{false, true} {
		client, server := net.Pipe()
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() {
			defer server.Close()
			_, err := http.ReadRequest(bufio.NewReader(server))
			if cancelEarly {
				cancel()
			}
			if err == nil {
				_, err = io.Copy(io.Discard, server)
			}
			done <- err
		}()
		timeout := 100 * time.Millisecond
		start := time.Now()
		got := sendWithDial(ctx, target{host: "bus.example.test", timeout: timeout}, request{
			method: get, path: "/v1/message/read",
		}, func(context.Context, target) (net.Conn, error) { return client, nil })
		cancel()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		elapsed := time.Since(start)
		if got.outcome != writtenNoReply || got.written == 0 || !cancelEarly && elapsed < timeout {
			t.Fatalf("cancel=%v: outcome %v after %v", cancelEarly, got.outcome, elapsed)
		}
	}
}

// Risk (C-003): the session subject proof is missing from the wire, or it
// reaches the request body, which attempt records and journals store.
func TestSessionBearerTravelsOnlyInItsHeader(t *testing.T) {
	const bearer, body = "example-session-bearer", `{"session":"s-example"}`
	conn := &memoryConn{reply: strings.NewReader("HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\n{}")}
	req := request{method: post, path: "/v1/seat/adopt", bearer: "example-operator", body: []byte(body), sessionBearer: bearer}
	if got := sendWithDial(context.Background(), target{host: "bus.example.test", timeout: time.Second}, req, conn.dial); got.outcome != completeReply {
		t.Fatalf("outcome %v", got.outcome)
	}
	sent, err := http.ReadRequest(bufio.NewReader(&conn.wrote))
	if err != nil {
		t.Fatal(err)
	}
	wire, err := io.ReadAll(sent.Body)
	if err != nil {
		t.Fatal(err)
	}
	if got := sent.Header.Values(contract.SessionAuthorizationHeader); len(got) != 1 || got[0] != "Bearer "+bearer {
		t.Fatal("the session header is not on the wire exactly once")
	}
	if sent.Header.Get("Authorization") != "Bearer example-operator" || string(wire) != body {
		t.Fatal("the session bearer displaced the operator credential or changed the body")
	}
}

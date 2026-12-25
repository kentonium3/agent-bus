package e2e

import (
	"bufio"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// stalledEndpoint is a pinned TLS endpoint that accepts connections, reads
// each request and then holds the connection open without answering, as a
// bus that has stalled does. It reports each request it read on the channel.
func (r *rehearsal) stalledEndpoint(t *testing.T) (string, <-chan struct{}) {
	t.Helper()
	pair, err := tls.LoadX509KeyPair(filepath.Join(r.root, "tls-server.crt"), filepath.Join(r.root, "tls-server.private"))
	if err != nil {
		t.Fatal("could not load TLS for the stalled endpoint")
	}
	listener, err := tls.Listen("tcp", freeLoopbackAddress(t), &tls.Config{
		Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		t.Fatal("could not start the stalled endpoint")
	}
	var (
		mu     sync.Mutex
		held   []net.Conn
		closed bool
	)
	t.Cleanup(func() {
		_ = listener.Close()
		mu.Lock()
		defer mu.Unlock()
		closed = true
		for _, conn := range held {
			_ = conn.Close()
		}
	})
	read := make(chan struct{}, 16)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			if closed {
				mu.Unlock()
				_ = conn.Close()
				return
			}
			held = append(held, conn)
			mu.Unlock()
			go func() {
				request, err := http.ReadRequest(bufio.NewReader(conn))
				if err != nil {
					return
				}
				_, _ = io.Copy(io.Discard, request.Body)
				_ = request.Body.Close()
				select {
				case read <- struct{}{}:
				default:
				}
			}()
		}
	}()
	return listener.Addr().String(), read
}

// A bus that takes the request and never answers: the client's own response
// timeout answers with an envelope, and the test's deadline, which sits above
// it, does not fire. A deadline below the client's timeout is reported as the
// test's kill, never as a client answer.
func TestClientDeadlineLeavesTheClientItsOwnTimeout(t *testing.T) {
	t.Parallel()
	bin, moduleRoot := buildBinarySuffixed(t)
	r := setupRehearsal(t, bin, moduleRoot, 1, 2)
	listen, read := r.stalledEndpoint(t)
	r.install(t, r.lead.actor, "example-lead", listen, "")
	args := []string{"message", "read", "--conversation", r.lead.ref}

	t.Run("the client answers before the test deadline", func(t *testing.T) {
		ran := r.lead.client(t.Context(), clientDeadline, args...)
		if !ran.started {
			t.Fatal("could not start the stalled read")
		}
		ran.requireAnswered(t, "stalled read", args)
		// This is what an operator sees when the bus stalls on a read.
		code := contract.CodeBusUnreachable
		checkReply(t, "stalled read", "message.read", args, ran.out, ran.exit, contract.ExitCode(code), code)
		select {
		case <-read:
		default:
			t.Fatal("the stalled endpoint never read the request")
		}
	})

	t.Run("a deadline below the client timeout is named as the test's kill", func(t *testing.T) {
		ran := r.lead.client(t.Context(), time.Second, args...)
		if !ran.started {
			t.Fatal("could not start the stalled read")
		}
		if !ran.killed {
			t.Fatal("a 1s deadline did not kill a client that waits 30s for its answer")
		}
		text := ran.killText("stalled read", args)
		if !strings.Contains(text, "killed by the test at its 1s client deadline after ") ||
			!strings.HasSuffix(text, "; the client had not answered") || strings.Contains(text, "no JSON envelope") {
			t.Fatalf("the kill is not named: %s", text)
		}
	})
	stopRehearsal(t, r.server)
}

// Risk: a raw request bounded below the client's response timeout fails as a
// test timeout when the store writer stalls, where the product would still answer.
func TestRawRequestBoundExceedsTheClientTimeout(t *testing.T) {
	t.Parallel()
	local := cli.NewLocal(filepath.Join(t.TempDir(), "config"), filepath.Join(t.TempDir(), "state"))
	if err := local.WriteConfig(cli.Config{SchemaVersion: 1, Origin: origin, Hat: "example-hat", Machine: "example-machine",
		TrustRootFile: "example-trust.pem", ProviderProgram: "example-provider"}, nil); err != nil {
		t.Fatalf("could not write a client config with no response timeout: %v", err)
	}
	cfg, err := local.ReadConfig()
	if err != nil {
		t.Fatalf("could not read the client config back: %v", err)
	}
	// The default is whatever the product fills in for a config that names none.
	if fallback := time.Duration(cfg.ResponseTimeoutSeconds) * time.Second; rawRequestBound <= fallback {
		t.Fatalf("the raw request bound is %s, which does not exceed the client's default response timeout of %s", rawRequestBound, fallback)
	}
}

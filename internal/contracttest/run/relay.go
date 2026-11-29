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
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const relayStateKey = "relay"

type relay struct {
	active   sync.WaitGroup
	accepted atomic.Int64

	tlsMu sync.Mutex
	cert  *tls.Certificate
	roots *x509.CertPool

	mu       sync.Mutex
	rules    []relayRule
	requests int
	drops    []relayDrop
	held     chan struct{}
}

type relayDrop struct {
	Method, Path string
	Sequence     int
}

type relayRule struct {
	Mode  string
	Match struct {
		Method, Path   string
		IdempotencyKey string `json:"idempotency_key"`
	}
	Times        int
	AfterBytes   *int64   `json:"after_bytes"`
	ReleaseAfter *float64 `json:"release_after_seconds"`
	Response     relayResponse
	delay        time.Duration
}

type relayResponse struct {
	Status    int
	Headers   map[string]string
	Body      json.RawMessage
	BodyText  *string `json:"body_text"`
	BodyBytes *int64  `json:"body_bytes"`
}

func init() {
	register(registration{relayStateKey, handleRelayRule, managedOnly})
	register(registration{"relay_reset_count", handleRelayReset, managedOnly})
	register(registration{"relay_assert", handleRelayAssert, managedOnly})
	register(registration{name: cliRelayReplyKey, supported: func(step model.Step, mode Mode, goos string) string {
		if reason := managedOnly(step, mode, goos); reason != "" {
			return reason
		}
		return nonWindows(step, mode, goos)
	}})
}

func (x *executor) relayState() *relay {
	return x.state(relayStateKey, func() any {
		return &relay{held: make(chan struct{})}
	}).(*relay)
}

func handleRelayRule(_ context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	rule := relayRule{}
	if json.Unmarshal(step.Harness.Args, &rule) != nil || rule.Match.Method == "" || rule.Match.Path == "" ||
		rule.Times < 1 || (rule.Match.IdempotencyKey != "" && rule.Match.IdempotencyKey != "present") {
		return errors.New("relay: invalid rule")
	}
	switch rule.Mode {
	case "drop_reply", "hold_reply":
	case "respond", "forward_then_respond":
		if !rule.Response.valid() {
			return errors.New("relay: invalid response")
		}
	case "hold_then_drop":
		if rule.ReleaseAfter == nil || *rule.ReleaseAfter < 0 {
			return errors.New("relay: invalid release delay")
		}
		delay, err := seconds(*rule.ReleaseAfter)
		if err != nil {
			return errors.New("relay: invalid release delay")
		}
		rule.delay = delay
	case "partial_write":
		if rule.AfterBytes == nil {
			rule.AfterBytes = new(int64(1))
		}
		if *rule.AfterBytes < 1 {
			return errors.New("relay: invalid partial write boundary")
		}
	default:
		return errors.New("relay: unknown mode")
	}
	r := x.relayState()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rules = append(r.rules, rule)
	return nil
}

func handleRelayReset(_ context.Context, x *executor, _ model.Step, _ []byte, _ string) error {
	r := x.relayState()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = 0
	return nil
}

func handleRelayAssert(_ context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	var args struct{ Requests *int }
	if json.Unmarshal(step.Harness.Args, &args) != nil || args.Requests == nil || *args.Requests < 0 {
		return errors.New("relay_assert: invalid request count")
	}
	r := x.relayState()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.requests != *args.Requests {
		return fmt.Errorf("relay_assert: decoded %d requests, expected %d", r.requests, *args.Requests)
	}
	return nil
}

func (r *relay) match(req *http.Request) relayRule {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests++
	for i, rule := range r.rules {
		if rule.Match.Method != req.Method || rule.Match.Path != req.URL.Path ||
			(rule.Match.IdempotencyKey == "present" && req.Header.Get("Idempotency-Key") == "") {
			continue
		}
		if rule.Times == 1 {
			r.rules = slices.Delete(r.rules, i, i+1)
		} else {
			r.rules[i].Times--
		}
		return rule
	}
	return relayRule{}
}

// Each channel is one reply generation. A snapshot stays readable if a reply
// arrives before its waiter starts.
func (r *relay) replyGeneration() <-chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.held
}

func (r *relay) replyHeld(req *http.Request, dropped bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if dropped {
		r.drops = append(r.drops, relayDrop{req.Method, req.URL.Path, len(r.drops) + 1})
	}
	close(r.held)
	r.held = make(chan struct{})
}

// droppedReplies exposes per-vector drop evidence without payloads for conformance tests.
func (r *relay) droppedReplies() []relayDrop {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.drops)
}

func (x *executor) startManagedRelay(listener net.Listener) {
	r := x.relayState()
	ctx, cancel := context.WithCancel(x.ctx)
	listener = tls.NewListener(listener, &tls.Config{
		NextProtos: []string{"http/1.1"},
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			return r.certificate(x)
		},
	})
	acceptDone := make(chan struct{})
	go func() {
		defer close(acceptDone)
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			r.accepted.Add(1)
			r.active.Go(func() { r.serve(ctx, x, conn) })
		}
	}()
	x.cleanup(func() error {
		cancel()
		_ = listener.Close()
		<-acceptDone
		r.active.Wait()
		return nil
	})
}

func (r *relay) certificate(x *executor) (*tls.Certificate, error) {
	r.tlsMu.Lock()
	defer r.tlsMu.Unlock()
	if r.cert == nil {
		root := x.vars.storedString("root")
		cert, certErr := x.workspaceRead(filepath.Join(root, "tls-server.crt"))
		key, keyErr := x.workspaceRead(filepath.Join(root, "tls-server.private"))
		pair, err := tls.X509KeyPair(cert, key)
		if certErr != nil || keyErr != nil || err != nil {
			return nil, errors.New("relay: cannot load server certificate")
		}
		r.cert = &pair
	}
	return r.cert, nil
}

func (r *relay) trustRoots(x *executor) *x509.CertPool {
	r.tlsMu.Lock()
	defer r.tlsMu.Unlock()
	if r.roots == nil {
		pem, err := x.workspaceRead(x.vars.storedString("trust_root_file"))
		roots := x509.NewCertPool()
		if err == nil && roots.AppendCertsFromPEM(pem) {
			r.roots = roots
		}
	}
	return r.roots
}

func (r *relay) dial(ctx context.Context, x *executor) (net.Conn, error) {
	roots := r.trustRoots(x)
	if roots == nil {
		return nil, errors.New("relay: cannot load trust root")
	}
	dialer := tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 5 * time.Second},
		Config: &tls.Config{
			RootCAs: roots, ServerName: "bus.example.test", NextProtos: []string{"http/1.1"},
		},
	}
	conn, err := dialer.DialContext(ctx, "tcp", x.vars.storedString("server.listen"))
	if err != nil {
		return nil, errors.New("relay: upstream TLS connection failed")
	}
	return conn, nil
}

// Interrupt TLS reads and writes promptly when the vector ends.
func relayCloseOnCancel(ctx context.Context, conn net.Conn) func() {
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	return func() {
		stop()
		_ = conn.Close()
	}
}

func (r *relay) serve(ctx context.Context, x *executor, client net.Conn) {
	defer relayCloseOnCancel(ctx, client)()
	reader := bufio.NewReader(client)
	var upstream net.Conn
	var upstreamReader *bufio.Reader
	for {
		req, err := http.ReadRequest(reader)
		if err != nil {
			return
		}
		rule := r.match(req)
		switch rule.Mode {
		case "partial_write":
			readRelayPrefix(req.Body, *rule.AfterBytes)
			return
		case "hold_then_drop":
			_ = pause(ctx, rule.delay)
			return
		case "respond":
			if !drainRelayBody(req.Body) || rule.Response.write(client, req) != nil || req.Close {
				return
			}
			continue
		}
		if upstream == nil {
			upstream, err = r.dial(ctx, x)
			if err != nil {
				return
			}
			defer relayCloseOnCancel(ctx, upstream)()
			upstreamReader = bufio.NewReader(upstream)
		}
		if req.Write(upstream) != nil {
			return
		}
		// Neither the held event nor a substituted response can precede the
		// upstream response body reaching EOF.
		reply, err := http.ReadResponse(upstreamReader, req)
		if err != nil {
			return
		}
		if rule.Mode == "" {
			if reply.Write(client) != nil || reply.Body.Close() != nil {
				return
			}
		} else {
			if !drainRelayBody(reply.Body) {
				return
			}
			switch rule.Mode {
			case "drop_reply", "hold_reply":
				r.replyHeld(req, rule.Mode == "drop_reply")
				if rule.Mode == "hold_reply" {
					_, _ = io.Copy(io.Discard, reader)
				}
				return
			case "forward_then_respond":
				if rule.Response.write(client, req) != nil {
					return
				}
			}
		}
		if req.Close || reply.Close {
			return
		}
	}
}

func drainRelayBody(body io.ReadCloser) bool {
	_, err := io.Copy(io.Discard, body)
	return body.Close() == nil && err == nil
}

func readRelayPrefix(body io.Reader, n int64) {
	var buf [4096]byte
	for n > 0 {
		size := min(n, int64(len(buf)))
		if _, err := io.ReadFull(body, buf[:size]); err != nil {
			return
		}
		n -= size
	}
}

func (response relayResponse) valid() bool {
	if response.Status < 200 || response.Status > 599 {
		return false
	}
	forms := 0
	for _, present := range []bool{response.Body != nil, response.BodyText != nil, response.BodyBytes != nil} {
		if present {
			forms++
		}
	}
	return forms == 1 && (response.BodyBytes == nil || *response.BodyBytes >= 0)
}

func (response relayResponse) write(client io.Writer, req *http.Request) error {
	header := make(http.Header)
	for name, value := range response.Headers {
		header.Set(name, value)
	}
	var body io.Reader
	var size int64
	switch {
	case response.Body != nil:
		body, size = bytes.NewReader(response.Body), int64(len(response.Body))
		if header["Content-Type"] == nil {
			header.Set("Content-Type", "application/json")
		}
	case response.BodyText != nil:
		data := []byte(*response.BodyText)
		body, size = bytes.NewReader(data), int64(len(data))
	default:
		size = *response.BodyBytes
		body = io.LimitReader(relayXReader{}, size)
	}
	header.Del("Content-Length")
	reply := http.Response{
		StatusCode: response.Status, ProtoMajor: 1, ProtoMinor: 1, Header: header,
		ContentLength: size, Body: io.NopCloser(body), Request: req, Close: req.Close,
	}
	if err := reply.Write(client); err != nil {
		return errors.New("relay: cannot write response")
	}
	return nil
}

type relayXReader struct{}

func (relayXReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}

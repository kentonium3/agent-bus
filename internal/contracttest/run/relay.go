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

	"github.com/kentonium3/agent-bus/internal/contracttest/fixture"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const relayStateKey = "relay"
const relayCLIReadLimit = 4 << 20

type relay struct {
	active   sync.WaitGroup
	accepted atomic.Int64

	tlsMu sync.Mutex
	cert  *tls.Certificate
	roots *x509.CertPool

	mu               sync.Mutex
	rules            []relayRule
	requests         int
	acceptedBaseline int64
	armed, completed int
	drops            []relayDrop
	held             *relayReply
	requestBarrier   *relayRequestBarrier
	beforeTLS        func() error
}

// Closing ready publishes the connection and the next event in order.
type relayReply struct {
	ready         chan struct{}
	local, remote net.Addr
	next          *relayReply
}

type relayDrop struct {
	Method, Path string
	Sequence     int
}

type relayRule struct {
	Mode    string
	Barrier *relayRequestBarrier
	Match   struct {
		Method, Path   string
		IdempotencyKey string `json:"idempotency_key"`
		Request        *model.HTTPStep
	}
	Times        int
	AfterBytes   *int64   `json:"after_bytes"`
	ReleaseAfter *float64 `json:"release_after_seconds"`
	Response     relayResponse
	inspect      func(*http.Request, *http.Response)
	delay        time.Duration
}

type relayResponse struct {
	Status    int
	Headers   map[string]string
	Body      json.RawMessage
	BodyText  *string `json:"body_text"`
	BodyBytes *int64  `json:"body_bytes"`
}

type relayRequestBarrier struct {
	entered, released chan struct{}
}

func init() {
	register(registration{"relay_wait_request", waitRelayRequest, managedOnly})
	register(registration{"relay_release_request", releaseRelayRequest, managedOnly})
	register(registration{relayStateKey, handleRelayRule, managedOnly})
	register(registration{"relay_reset_count", handleRelayReset, managedOnly})
	register(registration{"relay_assert", handleRelayAssert, managedOnly})
	register(registration{name: cliRelayReplyKey, supported: func(step model.Step, mode Mode, goos string) string {
		if reason := managedOnly(step, mode, goos); reason != "" {
			return reason
		}
		if goos != "linux" {
			return "os:" + goos
		}
		return ""
	}})
}

func (x *executor) relayState() *relay {
	return x.state(relayStateKey, func() any {
		return &relay{held: &relayReply{ready: make(chan struct{})}}
	}).(*relay)
}

func handleRelayRule(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	rule := relayRule{}
	if json.Unmarshal(step.Harness.Args, &rule) != nil || rule.Match.Method == "" || rule.Match.Path == "" ||
		rule.Times < 1 || (rule.Match.IdempotencyKey != "" && rule.Match.IdempotencyKey != "present") {
		return errors.New("relay: invalid rule")
	}
	switch rule.Mode {
	case "hold_request":
		if rule.Times != 1 {
			return errors.New("relay: held request must match once")
		}
		rule.Barrier = &relayRequestBarrier{entered: make(chan struct{}), released: make(chan struct{})}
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
	request := rule.Match.Request
	rule.Match.Request = nil
	if request != nil && (rule.Mode != "drop_reply" || rule.Times != 1) {
		return errors.New("relay: inline request requires a single dropped reply")
	}
	r := x.relayState()
	r.mu.Lock()
	if rule.Barrier != nil {
		if r.requestBarrier != nil {
			r.mu.Unlock()
			return errors.New("relay: a request barrier is already armed")
		}
		r.requestBarrier = rule.Barrier
	}
	r.rules = append(r.rules, rule)
	r.armed += rule.Times
	r.mu.Unlock()
	if request != nil {
		request.Method, request.Path = rule.Match.Method, rule.Match.Path
		before := len(r.droppedReplies())
		_, err := x.sendHTTP(context.WithValue(ctx, relayHTTPKey{}, true), request, "", false)
		if err == nil || !slices.ContainsFunc(r.droppedReplies()[before:], func(drop relayDrop) bool {
			return drop.Path == request.Path && drop.Method == request.Method
		}) {
			return errors.New("relay: reply was not dropped")
		}
	}
	return nil
}

func waitRelayRequest(ctx context.Context, x *executor, _ model.Step, _ []byte, _ string) error {
	r := x.relayState()
	r.mu.Lock()
	barrier := r.requestBarrier
	r.mu.Unlock()
	if barrier == nil {
		return errors.New("relay: no request barrier is armed")
	}
	select {
	case <-barrier.entered:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func releaseRelayRequest(_ context.Context, x *executor, _ model.Step, _ []byte, _ string) error {
	r := x.relayState()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.requestBarrier == nil {
		return errors.New("relay: no request barrier is armed")
	}
	select {
	case <-r.requestBarrier.entered:
		close(r.requestBarrier.released)
		r.requestBarrier = nil
		return nil
	default:
		return errors.New("relay: the held request has not reached the barrier")
	}
}

func handleRelayReset(_ context.Context, x *executor, _ model.Step, _ []byte, _ string) error {
	r := x.relayState()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = 0
	r.acceptedBaseline = r.accepted.Load()
	return nil
}

func handleRelayAssert(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	var args map[string]json.RawMessage
	if json.Unmarshal(step.Harness.Args, &args) != nil {
		return errors.New("relay_assert: invalid request count")
	}
	for name := range args {
		if name != "requests" && name != "connections" {
			return errors.New("relay_assert: unknown argument")
		}
	}
	var requests *int
	if json.Unmarshal(args["requests"], &requests) != nil || requests == nil || *requests < 0 {
		return errors.New("relay_assert: invalid request count")
	}
	var connections *int64
	if raw := args["connections"]; raw != nil {
		if json.Unmarshal(raw, &connections) != nil || connections == nil || *connections < 0 {
			return errors.New("relay_assert: invalid connection count")
		}
		// Give the listener time to accept a connection that has already dialed.
		if *connections == 0 {
			if err := pause(ctx, 100*time.Millisecond); err != nil {
				return err
			}
		}
	}
	r := x.relayState()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.requests != *requests {
		return fmt.Errorf("relay_assert: decoded %d requests, expected %d", r.requests, *requests)
	}
	if connections != nil {
		if accepted := r.accepted.Load() - r.acceptedBaseline; accepted != *connections {
			return fmt.Errorf("relay_assert: accepted %d connections, expected %d", accepted, *connections)
		}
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

func (r *relay) replyGeneration() <-chan struct{} {
	return r.replyCursor().ready
}

func (r *relay) replyCursor() *relayReply {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.held
}

func (r *relay) replyHeld(client net.Conn, req *http.Request, dropped bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.completed++
	if dropped {
		r.drops = append(r.drops, relayDrop{req.Method, req.URL.Path, len(r.drops) + 1})
	}
	event := r.held
	event.local, event.remote = client.LocalAddr(), client.RemoteAddr()
	r.held = &relayReply{ready: make(chan struct{})}
	event.next = r.held
	close(event.ready)
}

func (r *relay) completeFault() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.completed++
}

func (r *relay) pendingFaults() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.armed - r.completed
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
			r.mu.Lock()
			beforeTLS := r.beforeTLS
			r.mu.Unlock()
			if beforeTLS != nil {
				return nil, beforeTLS()
			}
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
		if pending := r.pendingFaults(); x.ctx.Err() == nil && pending > 0 {
			return fmt.Errorf("relay: %d armed faults did not complete", pending)
		}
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
		case "hold_request":
			close(rule.Barrier.entered)
			select {
			case <-rule.Barrier.released:
				r.completeFault()
				rule.Mode = ""
			case <-ctx.Done():
				return
			}
		case "partial_write":
			if readRelayPrefix(req.Body, *rule.AfterBytes) {
				r.completeFault()
			}
			return
		case "hold_then_drop":
			if pause(ctx, rule.delay) == nil && ctx.Err() == nil {
				_ = client.Close()
				r.completeFault()
			}
			return
		case "respond":
			if !drainRelayBody(req.Body) || r.writeResponse(client, req, rule.Response) != nil {
				return
			}
			if req.Close {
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
		if rule.inspect != nil {
			rule.inspect(req, reply)
		}
		if rule.Mode == "" {
			if reply.Write(client) != nil || reply.Body.Close() != nil {
				return
			}
		} else {
			if rule.Mode == "drop_reply" && req.Method == http.MethodPost && req.URL.Path == "/v1/session/join" {
				if !drainCommittedJoin(reply) {
					return
				}
			} else if !drainRelayBody(reply.Body) {
				return
			}
			switch rule.Mode {
			case "drop_reply", "hold_reply":
				r.replyHeld(client, req, rule.Mode == "drop_reply")
				if rule.Mode == "hold_reply" {
					_, _ = io.Copy(io.Discard, reader)
				}
				return
			case "forward_then_respond":
				if r.writeResponse(client, req, rule.Response) != nil {
					return
				}
			}
		}
		if req.Close || reply.Close {
			return
		}
	}
}

// drainCommittedJoin drains the reply and confirms that upstream accepted a
// fresh join, including a first join awaiting acknowledgement.
func drainCommittedJoin(reply *http.Response) bool {
	if reply.StatusCode != http.StatusOK {
		_ = drainRelayBody(reply.Body)
		return false
	}
	data, err := io.ReadAll(io.LimitReader(reply.Body, fixture.MaxHTTPBody+1))
	if !drainRelayBody(reply.Body) || err != nil || len(data) > fixture.MaxHTTPBody {
		return false
	}
	var result struct {
		Operation, Status, Code string
		Replayed                bool
	}
	return json.Unmarshal(data, &result) == nil &&
		result.Operation == "session.join" && result.Status == "ok" && result.Code == "ok" && !result.Replayed
}

func drainRelayBody(body io.ReadCloser) bool {
	_, err := io.Copy(io.Discard, body)
	return body.Close() == nil && err == nil
}

func readRelayPrefix(body io.Reader, n int64) bool {
	var buf [4096]byte
	for n > 0 {
		size := min(n, int64(len(buf)))
		if _, err := io.ReadFull(body, buf[:size]); err != nil {
			return false
		}
		n -= size
	}
	return true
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

func (r *relay) writeResponse(client io.Writer, req *http.Request, response relayResponse) error {
	header := make(http.Header)
	for name, value := range response.Headers {
		header.Set(name, value)
	}
	var body io.Reader
	var size int64
	complete := sync.OnceFunc(r.completeFault)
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
		generated := &relayXReader{}
		if size > relayCLIReadLimit {
			// With a positive Content-Length, Response.Write sends the headers
			// before reading the body. The CLI may close as soon as it sees them.
			generated.onFirstRead = complete
		}
		body = io.LimitReader(generated, size)
	}
	header.Del("Content-Length")
	reply := http.Response{
		StatusCode: response.Status, ProtoMajor: 1, ProtoMinor: 1, Header: header,
		ContentLength: size, Body: io.NopCloser(body), Request: req, Close: req.Close,
	}
	if err := reply.Write(client); err != nil {
		return errors.New("relay: cannot write response")
	}
	complete()
	return nil
}

type relayXReader struct{ onFirstRead func() }

func (r *relayXReader) Read(p []byte) (int, error) {
	if r.onFirstRead != nil {
		r.onFirstRead()
		r.onFirstRead = nil
	}
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}

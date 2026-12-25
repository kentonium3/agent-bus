package wake

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/certs"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	conversation       = "example-conversation"
	zeroID             = "00000000000000000000000001"
	sessionID          = "s-" + zeroID
	agentID            = "a-" + zeroID
	intentID           = "j-" + zeroID
	scopedIntent       = "j-00000000000000000000000002"
	deliveryID         = "d-" + zeroID
	anotherDelivery    = "d-00000000000000000000000002"
	baseBearer         = "example-base-bearer-value"
	sessionBearer      = "example-session-bearer-value"
	registrationSecret = "example-registration-secret-value"
	wireTime           = "2026-01-01T00:00:00.000Z"
	digest             = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	instructionsText   = "Read the policy.\nKeep its formatting."
)

const defaultBusResponseTimeoutSeconds = 2

// Each CLI request has separate dial/TLS, write and response-read budgets.
const transportPhases = 3

// In-memory fixtures use the runner's deadline when set, or a finite fallback.
func testContext(t *testing.T, parent context.Context) (context.Context, context.CancelFunc) {
	if deadline, ok := t.Deadline(); ok {
		return context.WithDeadline(parent, deadline)
	}
	return context.WithTimeout(parent, 30*time.Second)
}

func awaitEvent[T any](t *testing.T, ctx context.Context, events <-chan T, what string) T {
	t.Helper()
	select {
	case event := <-events:
		return event
	case <-ctx.Done():
		t.Fatalf("waiting for %s: %v", what, ctx.Err())
		var zero T
		return zero
	}
}

func startLocal(t *testing.T) (*cli.Local, string, string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stateRoot := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateRoot)
	local, err := cli.DefaultLocal()
	must(t, err)
	return local, filepath.Dir(local.ConfigFile()), filepath.Join(stateRoot, "agent-bus")
}

// wakeTestClock advances one server second per timer unit in wake.
type wakeTestClock struct {
	start  time.Time
	second time.Duration
}

func (c wakeTestClock) Now() time.Time {
	return c.start.Add(time.Duration(float64(time.Since(c.start)) * (float64(time.Second) / float64(c.second))))
}

type fakeBus struct {
	transport, second      time.Duration
	heartbeat, observation int
	local                  *cli.Local
	state                  string
	handler                func(http.ResponseWriter, *http.Request, busRequest)
	mu                     sync.Mutex
	requests               []busRequest
	changed                chan struct{}
	schemas                map[string]*jsonschema.Schema
	t                      *testing.T
}

type busRequest struct {
	Method, Operation, Bearer, Key string
	Query                          url.Values
	Body                           map[string]any
	At                             time.Time
}

func startBus(t *testing.T, withSession bool) *fakeBus {
	t.Helper()
	return startBusWithResponseTimeout(t, withSession, defaultBusResponseTimeoutSeconds)
}

func startBusWithResponseTimeout(t *testing.T, withSession bool, responseTimeoutSeconds int) *fakeBus {
	t.Helper()
	loopbackAvailable(t)
	local, configDir, state := startLocal(t)
	f := &fakeBus{local: local, state: state, t: t, changed: make(chan struct{}, 1), schemas: replySchemas(t),
		transport: time.Duration(responseTimeoutSeconds) * time.Second,
		heartbeat: defaultSeconds, observation: defaultSeconds}
	server := httptest.NewUnstartedServer(http.HandlerFunc(f.serve))
	t.Cleanup(server.Close)
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	root, cert := testCertificate(t)
	server.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	server.StartTLS()
	address := server.Listener.Addr().String()
	_, port, err := net.SplitHostPort(address)
	must(t, err)
	cfg := cli.Config{SchemaVersion: 1, Origin: "https://bus.example.test:" + port, Hat: "example", Machine: "example",
		Connect: &address, TrustRootFile: filepath.Join(t.TempDir(), "test-ca.pem"), ProviderProgram: "claude", ResponseTimeoutSeconds: responseTimeoutSeconds}
	must(t, os.WriteFile(cfg.TrustRootFile, root, 0600))
	must(t, local.WriteConfig(cfg, root))
	writeBusBearers(t, configDir, cfg.Origin, root, withSession)
	return f
}

func writeBusBearers(t *testing.T, configDir, origin string, root []byte, withSession bool) {
	t.Helper()
	sessions := []object{}
	if withSession {
		sessions = append(sessions, object{"conversation_ref": conversation, "session": sessionID, "project": "example", "role": "worker", "bearer": sessionBearer})
	}
	bearers := object{"schema_version": 1, "origin": origin, "hat": "example", "trust_root_sha256": fmt.Sprintf("%x", sha256.Sum256(root)),
		"operator": nil, "base": object{"id": "c-" + zeroID, "agent": agentID, "bearer": baseBearer}, "sessions": sessions, "pending": []object{{
			"attempt": "example123", "kind": "registration", "intent": nil, "conversation_ref": nil,
			"scope": nil, "replaces_session": nil, "bearer": registrationSecret,
		}}}
	raw, err := json.Marshal(bearers)
	must(t, err)
	must(t, platform.WriteAtomic(filepath.Join(configDir, "bearers.json"), raw, 0600))
}

func (f *fakeBus) setHandler(handler func(http.ResponseWriter, *http.Request, busRequest)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handler = handler
}

func (f *fakeBus) serve(w http.ResponseWriter, r *http.Request) {
	req := busRequest{Method: r.Method, Operation: strings.ReplaceAll(strings.TrimPrefix(r.URL.Path, "/v1/"), "/", "."),
		Bearer: strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), Key: r.Header.Get("Idempotency-Key"),
		Query: r.URL.Query(), At: time.Now()}
	if r.Method == http.MethodPost {
		if err := json.NewDecoder(r.Body).Decode(&req.Body); err != nil {
			f.t.Error("invalid request body")
			w.WriteHeader(400)
			return
		}
	}
	f.mu.Lock()
	f.requests = append(f.requests, req)
	handler := f.handler
	f.mu.Unlock()
	select {
	case f.changed <- struct{}{}:
	default:
	}
	if handler != nil {
		handler(w, r, req)
	} else {
		f.normal(w, r, req)
	}
}

func (f *fakeBus) normal(w http.ResponseWriter, r *http.Request, req busRequest) {
	switch req.Operation {
	case "session.refresh":
		f.reply(w, req, contract.CodeOK, object{"session": sessionFixture(), "expiry": policyFixture(f.heartbeat, f.observation)})
	case "message.read":
		<-r.Context().Done()
	case "wake.status":
		f.reply(w, req, contract.CodeOK, wakeStatusFixture("headlines", "on", true, object{
			"wake": "on", "direct": "every kind", "group": []string{"blocker", "progress", "question", "request"},
			"source": "default", "summary": "Example wake summary.",
		}))
	case "observation.report":
		f.reply(w, req, contract.CodeOK, object{"observation": object{"id": req.Body["observation_id"], "applied": true}, "readiness": nil})
	default:
		f.t.Errorf("unexpected operation %s", req.Operation)
		w.WriteHeader(400)
	}
}

func (f *fakeBus) reply(w http.ResponseWriter, req busRequest, code contract.Code, data any) {
	f.receipt(w, req, contract.Result{Code: code, Data: data})
}

func (f *fakeBus) receipt(w http.ResponseWriter, req busRequest, result contract.Result) {
	f.t.Helper()
	code := result.Code
	if (req.Operation == "message.read" || req.Operation == "wake.status") && code == contract.CodeOK {
		result.Scope = &contract.Scope{Origin: "https://bus.example.test", Project: "example", Session: sessionID}
	}
	f.send(w, req, code, contract.Envelope(req.Operation, result))
}

// refuse answers with a refusal that carries its own next-step command.
func (f *fakeBus) refuse(w http.ResponseWriter, req busRequest, refusal *contract.Refusal) {
	f.t.Helper()
	f.send(w, req, refusal.Code, contract.RefusalEnvelope(req.Operation, refusal))
}

func (f *fakeBus) send(w http.ResponseWriter, req busRequest, code contract.Code, raw []byte) {
	f.t.Helper()
	if schema := f.schemas[req.Operation]; schema != nil {
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			f.t.Errorf("invalid fake JSON for %s (%s)", req.Operation, code)
		} else if err := schema.Validate(decoded); err != nil {
			f.t.Errorf("invalid fake response for %s (%s): %v", req.Operation, code, err)
		}
	}
	w.WriteHeader(contract.HTTPStatus(code, 200))
	_, _ = w.Write(raw)
}

func replySchemas(t *testing.T) map[string]*jsonschema.Schema {
	t.Helper()
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(localSchemasOnly{})
	root := filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".schema.json") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			return err
		}
		return compiler.AddResource(doc["$id"].(string), doc)
	})
	must(t, err)
	schemas := map[string]*jsonschema.Schema{}
	for _, op := range []string{"session.join", "session.refresh", "governance.acknowledge", "observation.report", "message.read"} {
		schema, err := compiler.Compile("urn:agent-bus:contract:op." + op + ".response:1")
		must(t, err)
		schemas[op] = schema
	}
	ack, err := compiler.Compile("urn:agent-bus:contract:cli.governance.acknowledge.response:1")
	must(t, err)
	schemas["cli.governance.acknowledge"] = ack
	return schemas
}

type localSchemasOnly struct{}

func (localSchemasOnly) Load(string) (any, error) {
	return nil, errors.New("schema resource must be registered locally")
}

func TestFixtureCertificateTrust(t *testing.T) {
	pem, cert := testCertificate(t)
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		t.Fatal("fixture trust root did not parse")
	}
	options := x509.VerifyOptions{Roots: roots, DNSName: "bus.example.test"}
	chains, err := leaf.Verify(options)
	if err != nil || len(chains[0]) != 1 || !leaf.IsCA || leaf.KeyUsage != x509.KeyUsageCertSign|x509.KeyUsageDigitalSignature {
		t.Fatalf("fixture trust shape changed: %v", err)
	}
	if lifetime := leaf.NotAfter.Sub(leaf.NotBefore); lifetime < 119*time.Minute || lifetime > 121*time.Minute {
		t.Fatalf("fixture certificate lifetime = %v", lifetime)
	}
	options.DNSName = "other.example.test"
	if _, err := leaf.Verify(options); !errors.As(err, new(x509.HostnameError)) {
		t.Fatalf("wrong hostname error = %v", err)
	}
}

func testCertificate(t *testing.T) ([]byte, tls.Certificate) {
	t.Helper()
	key, err := certs.Key()
	must(t, err)
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"bus.example.test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := certs.Issue(cert, cert, key, key)
	must(t, err)
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func (f *fakeBus) snapshot() []busRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]busRequest(nil), f.requests...)
}

func (f *fakeBus) requestsFor(op, subject string) []busRequest {
	var out []busRequest
	for _, req := range f.snapshot() {
		if req.Operation == op && (subject == "" || req.Body["subject"] == subject) {
			out = append(out, req)
		}
	}
	return out
}

func (f *fakeBus) await(op, subject string, count int) []busRequest {
	f.t.Helper()
	missing := count - len(f.requestsFor(op, subject))
	cadence := f.heartbeat
	if subject == "wake_readiness" {
		cadence = f.observation
	}
	budget := time.Duration(max(1, missing)) * (transportPhases*f.transport + time.Duration(cadence)*f.second)
	ctx, cancel := context.WithTimeout(f.t.Context(), budget)
	defer cancel()
	what := fmt.Sprintf("%d %s requests (%s)", count, op, subject)
	for {
		if matching := f.requestsFor(op, subject); len(matching) >= count {
			return matching
		}
		awaitEvent(f.t, ctx, f.changed, what)
	}
}

type object = map[string]any

func policyFixture(heartbeat, interval int) object {
	return object{"heartbeat_seconds": heartbeat, "observation_interval_seconds": interval, "session_lease_seconds": 90,
		"retirement_seconds": 300, "handover_lease_seconds": 30, "join_intent_seconds": 90, "launch_join_seconds": 90, "stall_not_begun_seconds": 180}
}

func (f *fakeBus) policy(heartbeat, interval int) {
	f.t.Helper()
	f.heartbeat, f.observation = heartbeat, interval
	dir := filepath.Join(f.state, "policy")
	raw, err := json.Marshal(policyFixture(heartbeat, interval))
	must(f.t, err)
	writeOwnerFile(f.t, filepath.Join(dir, conversation+".json"), raw)
}

// writeOwnerFile publishes a fixture the way the product does: parents are
// created owner-only and the file carries an owner-only DACL on Windows.
func writeOwnerFile(t testing.TB, path string, data []byte) {
	t.Helper()
	makeOwnerDirs(t, filepath.Dir(path))
	must(t, platform.WriteAtomic(path, data, 0600))
}

func makeOwnerDirs(t testing.TB, dir string) {
	t.Helper()
	if _, err := os.Stat(dir); err == nil {
		return
	}
	makeOwnerDirs(t, filepath.Dir(dir))
	must(t, platform.CreateOwnerOnlyDir(dir))
}

func sessionFixture() object {
	return object{"id": sessionID, "agent": agentID, "conversation_ref": conversation, "project": "example", "role": "worker",
		"state": "idle", "presence": "idle", "lease_deadline": wireTime, "retire_deadline": nil, "incarnation": 1, "seat": nil, "last_notified_at": nil}
}

func intentFixture(id, state string, scope any) object {
	return object{"id": id, "state": state, "scope": scope, "deadline": "2099-01-01T00:00:00.000Z", "launch_id": nil}
}

var scopeFixture = object{"project": "example", "role": "worker"}

func joinFixture(id, state string, scope any, choices []object, policy, session any) object {
	data := object{"intent": intentFixture(id, state, scope), "choices": choices, "policy": policy, "session": session}
	if session != nil {
		data["expiry"] = policyFixture(defaultSeconds, defaultSeconds) // D103: a joined session carries expiry.
	}
	return data
}

func itemFixture(id, consumption string, sequence int) object {
	return object{
		"delivery": object{"id": id, "consumption": consumption, "handover": "not_handed"},
		"message": object{"id": "m-" + zeroID, "sequence": sequence, "conversation": "r-" + zeroID, "kind": "note",
			"sender": object{"kind": "session", "agent": agentID, "session": sessionID, "role": "worker"}, "to": []string{sessionID},
			"subject": nil, "body": "Example message.", "reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil, "created_at": wireTime},
	}
}

func (f *fakeBus) page(w http.ResponseWriter, req busRequest, more bool, items ...object) {
	if items == nil {
		items = []object{}
	}
	f.reply(w, req, contract.CodeOK, object{"cursor": 0, "items": items, "more": more})
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type peerMessage struct {
	Version string `json:"jsonrpc"`
	ID      json.RawMessage
	Method  string
	Result  json.RawMessage
	Error   *rpcError
	Params  struct {
		Content string
		Meta    map[string]any
	}
}

type testPeer struct {
	bus      *fakeBus
	t        *testing.T
	input    *io.PipeWriter
	output   *io.PipeReader
	messages chan peerMessage
	result   chan int
	stdout   bytes.Buffer
	scanned  chan struct{}
	stderr   bytes.Buffer
	exited   bool
	nonces   []string
}

func startPeer(t *testing.T, second time.Duration) *testPeer {
	t.Helper()
	return newTestPeer(t, second, nil)
}

func (f *fakeBus) startPeer(t *testing.T, second time.Duration) *testPeer {
	t.Helper()
	f.second = second
	return newTestPeer(t, second, f)
}

// startWaitingPeer starts attach as the launcher configures it (agent-bus#428).
func (f *fakeBus) startWaitingPeer(t *testing.T, second time.Duration) *testPeer {
	t.Helper()
	f.second = second
	return newTestPeer(t, second, f, "--wait-for-join")
}

func newTestPeer(t *testing.T, second time.Duration, f *fakeBus, extra ...string) *testPeer {
	t.Helper()
	in, input := io.Pipe()
	output, out := io.Pipe()
	p := &testPeer{bus: f, t: t, input: input, output: output, messages: make(chan peerMessage, 256), result: make(chan int, 1), scanned: make(chan struct{})}
	t.Cleanup(func() {
		p.input.Close()
		p.output.Close()
		if !p.exited {
			ctx, cancel := p.shutdownContext()
			defer cancel()
			awaitEvent(t, ctx, p.result, "attach shutdown during cleanup")
			awaitEvent(t, ctx, p.scanned, "MCP stdout drain during cleanup")
		}
	})
	go func() {
		args := append([]string{"attach", "--conversation", conversation}, extra...)
		var code int
		if second == time.Second {
			code = Main(args, in, out, &p.stderr)
		} else {
			code = attachWithTiming(args, in, out, &p.stderr, second, AttachTiming{})
		}
		out.Close()
		p.result <- code
	}()
	go func() {
		scanner := newPeerScanner(output)
		defer close(p.scanned)
		defer close(p.messages)
		defer func() {
			if errors.Is(scanner.Err(), bufio.ErrTooLong) {
				t.Errorf("an attach stdout line exceeded the test peer cap of %d bytes", peerMaxLine)
			}
		}()
		for scanner.Scan() {
			p.stdout.Write(scanner.Bytes())
			p.stdout.WriteByte('\n')
			var msg peerMessage
			if json.Unmarshal(scanner.Bytes(), &msg) != nil || msg.Version != "2.0" {
				t.Error("stdout contained an invalid MCP line")
				return
			}
			if bytes.Contains(scanner.Bytes(), []byte(baseBearer)) || bytes.Contains(scanner.Bytes(), []byte(sessionBearer)) {
				t.Error("a bearer escaped to stdout")
			}
			select {
			case p.messages <- msg:
			case <-t.Context().Done():
				return
			}
		}
	}()
	return p
}

// peerMaxLine is the test peer's cap on one line of attach stdout. It is a test
// limit, separate from maxLine, the production bound on lines read from the
// client, and it stays above toolsListBudget (agent-bus#297).
const peerMaxLine = 4 << 20

func newPeerScanner(r io.Reader) *bufio.Scanner {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), peerMaxLine)
	return scanner
}

func (p *testPeer) send(line string) {
	p.t.Helper()
	done := make(chan error, 1)
	go func() { _, err := fmt.Fprintln(p.input, line); done <- err }()
	ctx, cancel := testContext(p.t, p.t.Context())
	defer cancel()
	must(p.t, awaitEvent(p.t, ctx, done, "peer stdin write"))
}

// Most attach notifications follow a short chain of requests: recovery or a
// poll, a join or refresh, and inbox/preference reads. Explicit scenarios can
// supply their own context, such as the continuity confirmation below.
func (p *testPeer) outputContext(calls int, delay time.Duration) (context.Context, context.CancelFunc) {
	if p.bus == nil {
		return testContext(p.t, p.t.Context())
	}
	return context.WithTimeout(p.t.Context(), time.Duration(calls*transportPhases)*p.bus.transport+delay)
}

func (p *testPeer) shutdownContext() (context.Context, context.CancelFunc) {
	ctx := context.WithoutCancel(p.t.Context())
	if p.bus == nil {
		return testContext(p.t, ctx)
	}
	return context.WithTimeout(ctx, transportPhases*p.bus.transport)
}

func (p *testPeer) next() peerMessage {
	p.t.Helper()
	var cadence time.Duration
	if p.bus != nil {
		cadence = time.Duration(max(p.bus.heartbeat, p.bus.observation)) * p.bus.second
	}
	ctx, cancel := p.outputContext(4, cadence)
	defer cancel()
	return p.nextEvent(ctx, "next MCP message")
}

func (p *testPeer) nextEvent(ctx context.Context, what string) peerMessage {
	p.t.Helper()
	msg := awaitEvent(p.t, ctx, p.messages, what)
	if msg.Version == "" {
		p.t.Fatalf("peer stdout closed while waiting for %s", what)
	}
	if nonce, ok := msg.Params.Meta["channel_nonce"].(string); ok {
		p.nonces = append(p.nonces, nonce)
	}
	return msg
}

func (p *testPeer) handshake() {
	p.t.Helper()
	p.send(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	if string(p.next().ID) != "1" {
		p.t.Fatal("initialize was not answered")
	}
	p.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
}

func (p *testPeer) finish(code int, buses ...*fakeBus) string {
	p.t.Helper()
	ctx, cancel := p.shutdownContext()
	defer cancel()
	got := awaitEvent(p.t, ctx, p.result, "attach exit")
	p.exited = true
	if got != code {
		p.t.Fatalf("attach exit %d, want %d", got, code)
	}
	awaitEvent(p.t, ctx, p.scanned, "MCP stdout drain")
	stderr, stdout := p.stderr.String(), p.stdout.String()
	for _, nonce := range p.nonces {
		if strings.Contains(stderr, nonce) {
			p.t.Fatal("a channel nonce escaped to stderr")
		}
	}
	private := []string{baseBearer, sessionBearer, registrationSecret}
	for _, bus := range buses {
		for _, req := range bus.snapshot() {
			private = append(private, req.Bearer, req.Key)
		}
	}
	for _, value := range private {
		if value != "" && (strings.Contains(stderr, value) || strings.Contains(stdout, value)) {
			p.t.Fatal("a credential or retry key escaped to output")
		}
	}
	return stderr
}

type expectedAnswer struct {
	exit   int
	stderr string
}

var (
	accepted         = expectedAnswer{0, ""}
	alreadyConfirmed = expectedAnswer{0, "agent-bus: this wake channel is already confirmed; nothing to do.\n"}
	stale            = expectedAnswer{2, "agent-bus: channel_answer_stale: This answer does not match the listener's outstanding confirmation prompt. Next: If a different, newer confirm prompt is visible, answer that one; otherwise stop and report it.\n"}
	notSaved         = expectedAnswer{2, "agent-bus: busy: Another operation holds this resource. Next: The answer was not saved. Run the same command once more; if it is still busy, stop and report it.\n"}
	notConsumed      = expectedAnswer{2, "agent-bus: channel_answer_not_consumed: No listener reported on this answer within 2 seconds; it may still be processed. Next: agent-bus wake status --conversation " + conversation + "\n"}
)

func runCandidate(t *testing.T, nonce string, want expectedAnswer) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := Main([]string{"attach", "--conversation", conversation, "--channel-nonce", nonce}, nil, &stdout, &stderr)
	if exit != want.exit || stdout.Len() != 0 || stderr.String() != want.stderr {
		t.Fatalf("candidate returned exit %d (want %d) or incorrect output", exit, want.exit)
	}
}

func loopbackAvailable(t *testing.T) {
	t.Helper()
	listener, err := net.Listen("tcp", "localhost:0")
	if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
		t.Skip("sandbox denies loopback sockets")
	}
	must(t, err)
	must(t, listener.Close())
}

func TestFakeReplySchemas(t *testing.T) {
	f := fakeBus{t: t, schemas: replySchemas(t)}
	for _, tc := range []struct {
		op   string
		code contract.Code
		data any
	}{
		{"session.join", contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, []object{}, nil, sessionFixture())},
		{"session.join", contract.CodeForbidden, object{"capability": "base"}},
		{"session.refresh", contract.CodeOK, object{"session": sessionFixture(), "expiry": policyFixture(defaultSeconds, defaultSeconds)}},
		{"session.refresh", contract.CodeSessionExpired, nil},
		{"session.refresh", contract.CodeNotMember, nil},
		{"session.refresh", contract.CodeUnauthenticated, nil},
		{"message.read", contract.CodeNotMember, nil},
	} {
		f.reply(httptest.NewRecorder(), busRequest{Operation: tc.op}, tc.code, tc.data)
	}
	f.page(httptest.NewRecorder(), busRequest{Operation: "message.read"}, false, itemFixture(deliveryID, "pending", 1))
}

// ownerOnly checks the POSIX mode, or the owner-only DACL where modes do not exist.
func ownerOnly(path string, mode os.FileMode) error {
	if runtime.GOOS == "windows" {
		return platform.CheckOwnerOnly(path)
	}
	info, err := os.Stat(path)
	if err == nil && info.Mode().Perm() != mode {
		err = os.ErrPermission
	}
	return err
}

func fakeJoinReply(code contract.Code, data object) (cli.Reply, error) {
	if data == nil {
		return cli.Reply{Code: code}, nil
	}
	raw, err := json.Marshal(data)
	return cli.Reply{Code: code, Data: raw}, err
}

func isRoleSelection(req busRequest) bool {
	return req.Operation == "session.join" && req.Body["from_intent"] == intentID &&
		req.Body["project"] == "example" && req.Body["role"] == "worker" && req.Body["choice"] == nil
}

func menuFixture() []object {
	return []object{
		{"number": 1, "label": "Join example as worker", "command": choiceCommand, "approver": "agent"},
		{"number": 2, "label": "Wait to be assigned", "command": nil, "approver": "agent"},
	}
}

func acknowledgementFixture(id string) []object {
	return []object{{"number": 1, "label": "Acknowledge the presented instructions", "approver": "agent",
		"command": "agent-bus governance acknowledge --conversation " + conversation + " --intent " + id + " --digest " + digest}}
}

func staleAcknowledgementFixture(id string) []object {
	acknowledgement := acknowledgementFixture(id)[0]
	acknowledgement["number"] = 2
	return []object{
		{"number": 1, "label": "Read the presented instructions", "command": scopedJoinCommand, "approver": "agent"},
		acknowledgement,
	}
}

func approvalFixture(id string) []object {
	return []object{
		{"number": 1, "label": "Operator approves this join", "approver": "operator",
			"command": "agent-bus project configure --project example --approve-intent " + id + " --role worker"},
		{"number": 2, "label": "Wait for approval", "command": nil, "approver": "agent"},
	}
}

// quiet fails if the attach process sends any MCP message within window. It
// guards negative claims ("no new confirmation prompt") without ever blocking
// past the window, so a regression fails fast instead of hanging the package.
func (p *testPeer) quiet(window time.Duration) {
	p.t.Helper()
	select {
	case msg, ok := <-p.messages:
		if !ok {
			p.t.Fatal("peer stdout closed while expecting no message")
		}
		p.t.Fatalf("unexpected MCP message %q", msg.Method)
	case <-time.After(window):
	}
}

// quietWindow covers two confirmation checks (a quarter attach-second each),
// one heartbeat and a scheduling allowance. A prompt for a session without a
// launch binding is a local notification with no bus round-trip, so a prompt
// the old rule would send has time to appear.
func (p *testPeer) quietWindow() time.Duration {
	p.t.Helper()
	return p.bus.second/2 + time.Duration(p.bus.heartbeat)*p.bus.second + 250*time.Millisecond
}

// awaitCandidateConsumed waits, with a local deadline, until the attach process
// has read (and so removed) the confirmation answer file. Successive answers
// overwrite one file, so a test must wait for each to be compared.
func awaitCandidateConsumed(t *testing.T, state string, within time.Duration) {
	t.Helper()
	path := filepath.Join(state, "channel", conversation+".nonce")
	deadline := time.Now().Add(within)
	for {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return
		}
		if !time.Now().Before(deadline) {
			t.Fatal("the attach process did not consume the confirmation answer")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

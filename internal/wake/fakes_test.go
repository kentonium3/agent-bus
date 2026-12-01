package wake

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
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
	local    *cli.Local
	state    string
	handler  func(http.ResponseWriter, *http.Request, busRequest)
	mu       sync.Mutex
	requests []busRequest
	changed  chan struct{}
	schemas  map[string]*jsonschema.Schema
	t        *testing.T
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
	f := &fakeBus{local: local, state: state, t: t, changed: make(chan struct{}, 1), schemas: replySchemas(t)}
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
		f.reply(w, req, contract.CodeOK, object{"session": sessionFixture()})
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
	raw := contract.Envelope(req.Operation, result)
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

func testCertificate(t *testing.T) ([]byte, tls.Certificate) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	must(t, err)
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"bus.example.test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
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

func (f *fakeBus) await(op, subject string, count int, timeout time.Duration) []busRequest {
	f.t.Helper()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		if matching := f.requestsFor(op, subject); len(matching) >= count {
			return matching
		}
		select {
		case <-f.changed:
		case <-timer.C:
			f.t.Fatalf("timed out waiting for %d %s requests (%s)", count, op, subject)
		}
	}
}

type object = map[string]any

func policyFixture(heartbeat, interval int) object {
	return object{"heartbeat_seconds": heartbeat, "observation_interval_seconds": interval, "session_lease_seconds": 90,
		"retirement_seconds": 300, "handover_lease_seconds": 30, "join_intent_seconds": 90, "launch_join_seconds": 90, "stall_not_begun_seconds": 180}
}

func (f *fakeBus) policy(heartbeat, interval int) {
	f.t.Helper()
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
	return object{"intent": intentFixture(id, state, scope), "choices": choices, "policy": policy, "session": session}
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
	in, input := io.Pipe()
	output, out := io.Pipe()
	p := &testPeer{t: t, input: input, output: output, messages: make(chan peerMessage, 256), result: make(chan int, 1), scanned: make(chan struct{})}
	t.Cleanup(func() {
		p.input.Close()
		p.output.Close()
		if !p.exited {
			select {
			case <-p.result:
			case <-time.After(3 * time.Second):
				t.Error("attach did not shut down during cleanup")
			}
		}
	})
	go func() {
		args := []string{"attach", "--conversation", conversation}
		var code int
		if second == time.Second {
			code = Main(args, in, out, &p.stderr)
		} else {
			code = attach(args, in, out, &p.stderr, second)
		}
		out.Close()
		p.result <- code
	}()
	go func() {
		scanner := bufio.NewScanner(output)
		scanner.Buffer(make([]byte, 4096), maxLine)
		defer close(p.scanned)
		defer close(p.messages)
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

func (p *testPeer) send(line string) {
	p.t.Helper()
	done := make(chan error, 1)
	go func() { _, err := fmt.Fprintln(p.input, line); done <- err }()
	select {
	case err := <-done:
		must(p.t, err)
	case <-time.After(3 * time.Second):
		p.t.Fatal("peer stdin stalled")
	}
}

func (p *testPeer) next() peerMessage {
	p.t.Helper()
	ctx, cancel := context.WithTimeout(p.t.Context(), 3*time.Second)
	defer cancel()
	return p.nextWithContext(ctx)
}

func (p *testPeer) nextWithContext(ctx context.Context) peerMessage {
	p.t.Helper()
	select {
	case msg, ok := <-p.messages:
		if !ok {
			p.t.Fatal("peer stdout closed early")
		}
		if nonce, ok := msg.Params.Meta["channel_nonce"].(string); ok {
			p.nonces = append(p.nonces, nonce)
		}
		return msg
	case <-ctx.Done():
		p.t.Fatal("timed out waiting for MCP output")
	}
	return peerMessage{}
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
	select {
	case got := <-p.result:
		p.exited = true
		if got != code {
			p.t.Fatalf("attach exit %d, want %d", got, code)
		}
	case <-time.After(2 * time.Second):
		p.t.Fatal("attach did not exit promptly")
	}
	awaitSignal(p.t, p.scanned)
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

func runCandidate(t *testing.T, nonce string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if Main([]string{"attach", "--conversation", conversation, "--channel-nonce", nonce}, nil, &stdout, &stderr) != 0 ||
		stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatal("writing the candidate did not succeed silently")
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
		{"session.refresh", contract.CodeOK, object{"session": sessionFixture()}},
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

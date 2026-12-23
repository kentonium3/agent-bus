package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"github.com/kentonium3/agent-bus/internal/governance"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/wake"
)

const (
	attachConversation = "example-attach"
	attachRole         = "worker"
	attachAgentKey     = "example-attach-agent-"
	attachTimeout      = 8 * time.Second

	wakeStatusPath  = "/v1/wake/status"
	observationPath = "/v1/observation/report"
)

var attachExpiry = core.Expiry{
	SessionLeaseSeconds: 60, HeartbeatSeconds: 1, RetirementSeconds: 120,
	ObservationIntervalSeconds: 1, HandoverLeaseSeconds: 30, JoinIntentSeconds: 60,
	LaunchJoinSeconds: 30, StallNotBegunSeconds: 20,
}

type attachClock struct {
	start     time.Time
	step      atomic.Int64
	wallStart atomic.Pointer[time.Time]
}

func (c *attachClock) Now() time.Time {
	elapsed := time.Duration(c.step.Load()) * time.Second
	if start := c.wallStart.Load(); start != nil {
		elapsed += time.Since(*start)
	}
	return c.start.Add(elapsed)
}

type attachResult struct {
	Intent  core.IntentView
	Session core.SessionView
	Policy  *struct{ Digest string }
}

type attachRequest struct {
	method, path, key string
	bearerHash        string
	body              struct {
		Pin          string `json:"from_intent"`
		Hash         string `json:"bearer_sha256"`
		Choice       string
		Project      string
		Role         string
		Subject      string
		Value        string
		Interval     int             `json:"interval_seconds"`
		WorkspaceRef json.RawMessage `json:"workspace_ref"`
	}
	status      int
	code        contract.Code
	data        attachResult
	raw         json.RawMessage
	response    []byte // the full response body, for interceptors
	replay      bool
	seq         int // the request's place in the recorder's history
	arrivedAt   time.Time
	completedAt time.Time
	elapsed     time.Duration // spent in the handler
	contextErr  error         // the request context's state when the handler returned
}

func (r attachRequest) read() bool {
	return r.method == http.MethodPost && r.path == "/v1/session/join" && !strings.HasPrefix(r.key, attachAgentKey)
}

type attachMessage struct {
	raw     string // the line as attach wrote it
	ID      json.RawMessage
	Version string `json:"jsonrpc"`
	Method  string
	Error   json.RawMessage
	Result  struct {
		IsError           bool `json:"isError"`
		StructuredContent struct {
			Code contract.Code
			Data json.RawMessage
		} `json:"structuredContent"`
	}
	Params struct {
		Content string
		Meta    struct {
			Intent, Digest string
			Nonce          string `json:"channel_nonce"`
			// The terminal report (D100) and the acknowledgement wait notice (D113).
			Code, Message, Conversation, Deadline, Command string
			NextStep                                       string `json:"next_step"`
		}
	}
}

type attachAcceptance struct {
	wiringFixture
	clock                  *attachClock
	local                  *cli.Local
	client                 *cli.Client
	responseTimeoutSeconds int
	expiry                 core.Expiry          // the timers the next publishRole needs in force
	inForce                core.Expiry          // the timers the settings state now
	roles                  map[[2]string][2]int // by project and role: the limit and capacity a publish set otherwise
	storeSeed              map[string]any
	intercept              func(http.ResponseWriter, *http.Request, attachRequest) bool
	unreceived             func(attachRequest) bool // requests the server never sees

	mu       sync.Mutex
	changed  chan struct{}
	requests []attachRequest
	gates    []*attachGate
	secrets  map[string][]string // every secret the fixture held at any time, by kind
	attaches []*runningAttach    // every attach this fixture started
}

// attachGate holds the requests it matches at one point of the recorder until
// it is released. A gate before the handler holds a request the bus has not
// seen yet, so the bus can change first and then answer it. A gate after the
// handler holds a reply the bus has already committed, as intercept does.
type attachGate struct {
	before  bool
	match   func(attachRequest) bool
	held    []attachRequest // every request the gate held, in order; guarded by f.mu
	open    chan struct{}
	release func()
	// lose makes the recorder drop the connection of each request it held, in
	// place of an answer: a request lost before the handler, or a lost reply.
	lose atomic.Bool
}

func (f *attachAcceptance) gate(before bool, match func(attachRequest) bool) *attachGate {
	f.t.Helper()
	g := &attachGate{before: before, match: match, open: make(chan struct{})}
	g.release = sync.OnceFunc(func() { close(g.open) })
	// Registered after the server's cleanup, so it runs first: no handler outlives the test.
	f.t.Cleanup(g.release)
	f.mu.Lock()
	f.gates = append(f.gates, g)
	f.mu.Unlock()
	return g
}

// pass holds request at every closed gate of this point that matches it. A
// client that gave up, or died, releases its own request: held before the
// handler, that request is dropped and the bus never sees it. A gate that
// loses its requests does so whether it is closed or open.
func (f *attachAcceptance) pass(before bool, r *http.Request, request attachRequest) {
	f.mu.Lock()
	gates := slices.Clone(f.gates)
	f.mu.Unlock()
	for _, g := range gates {
		if g.before != before || !g.match(request) {
			continue
		}
		select {
		case <-g.open:
		default:
			f.mu.Lock()
			g.held = append(g.held, request)
			f.mu.Unlock()
			f.signal()
			select {
			case <-g.open:
			case <-r.Context().Done():
			}
		}
		// A request its client gave up, here or at an earlier point, never
		// reaches the handler through a gate that is there to hold it back.
		if before && r.Context().Err() != nil {
			panic(http.ErrAbortHandler)
		}
		if g.lose.Load() {
			panic(http.ErrAbortHandler)
		}
	}
}

func attachMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newAttachAcceptance(t *testing.T) *attachAcceptance {
	t.Helper()
	return newAttachAcceptanceWithIntercept(t, nil)
}

func newAttachAcceptanceWithIntercept(t *testing.T, intercept func(http.ResponseWriter, *http.Request, attachRequest) bool) *attachAcceptance {
	t.Helper()
	return newAttachAcceptanceWithTimeout(t, 4, intercept)
}

func newAttachAcceptanceWithTimeout(t *testing.T, responseTimeoutSeconds int, intercept func(http.ResponseWriter, *http.Request, attachRequest) bool) *attachAcceptance {
	t.Helper()
	return newAttachAcceptanceWithLimit(t, responseTimeoutSeconds, intercept, 4)
}

// attachSettings is the admin settings value of the exports the attach tests
// publish: the attach timers and the attach role's limit, then change.
func attachSettings(t *testing.T, limit int, change func(*adminsettings.File)) *adminsettings.Settings {
	t.Helper()
	return settingsWith(t, func(file *adminsettings.File) {
		file.Defaults["heartbeat_seconds"], file.Defaults["observation_interval_seconds"] = attachExpiry.HeartbeatSeconds, attachExpiry.ObservationIntervalSeconds
		roles := file.Projects[wiringProject]
		roles.RoleLimits[attachRole], roles.RoleLimits["lead"], roles.RoleCapacity[attachRole] = limit, 2, 1
		if change != nil {
			change(file)
		}
	})
}

// attachWiring is the shared fixture on the attach settings, on a store it
// can reopen.
func attachWiring(t *testing.T, limit int) wiringFixture {
	t.Helper()
	root := t.TempDir()
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), nil)
	attachMust(t, err)
	t.Cleanup(func() { _ = store.Close() })
	f := newWiringFixtureWithConfig(t, store, Config{
		Root: root, Clock: fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)), settings: attachSettings(t, limit, nil),
	})
	f.root, f.limit = root, limit
	return f
}

// expiryValues is expiry as the settings file names its timers.
func expiryValues(t *testing.T, expiry core.Expiry) map[string]int {
	t.Helper()
	raw, err := json.Marshal(expiry)
	attachMust(t, err)
	values := map[string]int{}
	attachMust(t, json.Unmarshal(raw, &values))
	return values
}

// restart reopens the store with the attach settings after change has edited
// them: an admin edit followed by the restart that applies it. No request may
// be in flight.
func (f *attachAcceptance) restart(change func(*adminsettings.File)) {
	f.t.Helper()
	attachMust(f.t, f.store.Close())
	store, err := storage.Open(f.root, Families(), storage.Options{})
	attachMust(f.t, err)
	f.t.Cleanup(func() { _ = store.Close() })
	f.store = store
	settings := attachSettings(f.t, f.limit, func(file *adminsettings.File) {
		// Only what a test set differently from the attach timers.
		for name, value := range expiryValues(f.t, f.expiry) {
			if f.expiry != (core.Expiry{}) && value != expiryValues(f.t, attachExpiry)[name] {
				file.Defaults[name] = value
			}
		}
		for key, values := range f.roles {
			roles, ok := file.Projects[key[0]]
			if !ok {
				roles = adminsettings.Project{RoleLimits: map[string]int{}, RoleCapacity: map[string]int{}}
				file.Projects[key[0]] = roles
			}
			roles.RoleLimits[key[1]], roles.RoleCapacity[key[1]] = values[0], values[1]
		}
		if change != nil {
			change(file)
		}
	})
	f.inForce = f.expiry
	app := wire(store, store.Owner("membership"), f.clock, testOrigin, "example", nil, f.root, Config{settings: settings})
	f.h = (Config{Clock: f.clock}).newHandler(store, testOrigin, app)
}

func newAttachAcceptanceWithLimit(t *testing.T, responseTimeoutSeconds int, intercept func(http.ResponseWriter, *http.Request, attachRequest) bool, limit int) *attachAcceptance {
	t.Helper()
	f := &attachAcceptance{
		wiringFixture: attachWiring(t, limit), changed: make(chan struct{}, 1), intercept: intercept,
		responseTimeoutSeconds: responseTimeoutSeconds, expiry: attachExpiry, inForce: attachExpiry,
	}
	f.clock = &attachClock{start: f.h.clock.Now()}
	f.h.clock = f.clock
	dir := physicalTempDir(t)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	t.Chdir(physicalTempDir(t))

	local, err := cli.DefaultLocal()
	attachMust(t, err)
	if !f.startClient(dir, local) {
		t.Fatal("loopback listen unavailable for the real CLI TLS client")
	}
	attachMust(t, f.local.WritePolicy(attachConversation, attachExpiry))
	return f
}

func (f *attachAcceptance) startClient(dir string, local *cli.Local) bool {
	t := f.t
	t.Helper()
	cert := testCertificate(t)
	_, address, _, _ := startServer(t, http.HandlerFunc(f.record), cert)
	_, port, err := net.SplitHostPort(address)
	attachMust(t, err)
	if port == "0" {
		return false
	}

	f.local = local
	root := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
	cfg := cli.Config{SchemaVersion: 1, Origin: testOrigin, Hat: "example", Machine: "example",
		Connect: &address, TrustRootFile: filepath.Join(dir, "attach-ca.pem"), ProviderProgram: "claude",
		ResponseTimeoutSeconds: f.responseTimeoutSeconds}
	attachMust(t, platform.WriteAtomic(cfg.TrustRootFile, root, 0600))
	attachMust(t, f.local.WriteConfig(cfg, root))
	// A zero override is omitted from the file. Budgets follow what the client reads.
	effective, err := f.local.ReadConfig()
	attachMust(t, err)
	f.responseTimeoutSeconds = effective.ResponseTimeoutSeconds
	var base op.Principal
	attachMust(t, f.store.View(func(tx *storage.Tx) error {
		var err error
		base, err = f.h.app.Authenticator.Lookup(tx, op.Base, wiringBase)
		return err
	}))
	f.storeSeed = map[string]any{
		"schema_version": 1, "origin": cfg.Origin, "hat": cfg.Hat, "trust_root_sha256": wiringHash(string(root)),
		"operator": nil, "base": map[string]string{"id": base.CredentialID, "agent": base.AgentID, "bearer": wiringBase},
		"sessions": []any{},
	}
	f.seedPending()
	f.client = cli.NewClient(f.local, nil)
	return true
}

func (f *attachAcceptance) seedPending(entries ...map[string]any) {
	f.t.Helper()
	if entries == nil {
		entries = []map[string]any{}
	}
	f.storeSeed["pending"] = entries
	raw, err := json.Marshal(f.storeSeed)
	attachMust(f.t, err)
	attachMust(f.t, platform.WriteAtomic(filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json"), raw, 0600))
}

func (f *attachAcceptance) signal() {
	select {
	case f.changed <- struct{}{}:
	default:
	}
}

func (f *attachAcceptance) record(w http.ResponseWriter, r *http.Request) {
	request := attachRequest{method: r.Method, path: r.URL.Path, key: r.Header.Get("Idempotency-Key"), arrivedAt: time.Now()}
	bearer, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	request.bearerHash = wiringHash(bearer)
	tracked := request.path == "/v1/session/join" || request.path == observationPath ||
		request.path == "/v1/governance/acknowledge" || request.path == "/v1/session/refresh" || request.path == "/v1/session/cancel"
	if tracked {
		raw, err := io.ReadAll(r.Body)
		if err != nil || json.Unmarshal(raw, &request.body) != nil {
			f.t.Error("could not record attach HTTP request")
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
	}
	f.mu.Lock()
	index := len(f.requests)
	request.seq = index
	f.requests = append(f.requests, request)
	f.mu.Unlock()
	if f.unreceived != nil && f.unreceived(request) {
		_, _ = w.Write([]byte("{"))
		return
	}
	if !tracked && request.path != wakeStatusPath {
		f.h.ServeHTTP(w, r)
		return
	}

	f.pass(true, r, request)
	result := httptest.NewRecorder()
	started := time.Now()
	f.h.ServeHTTP(result, r)
	request.elapsed, request.contextErr = time.Since(started), r.Context().Err()
	request.status = result.Code
	var envelope struct {
		Code     contract.Code
		Data     json.RawMessage
		Replayed bool
	}
	if result.Body.Len() > 0 && (json.Unmarshal(result.Body.Bytes(), &envelope) != nil ||
		len(envelope.Data) > 0 && json.Unmarshal(envelope.Data, &request.data) != nil) {
		f.t.Error("could not decode attach HTTP response")
	}
	request.code, request.raw, request.replay = envelope.Code, envelope.Data, envelope.Replayed
	request.response = result.Body.Bytes()
	complete := func() {
		f.mu.Lock()
		request.completedAt = time.Now()
		f.requests[index] = request
		f.mu.Unlock()
		f.signal()
	}
	if request.path == wakeStatusPath || request.path == observationPath {
		// Readiness depends on both responses. Record completion after any
		// transport delay, while keeping join outcomes visible to interceptors.
		defer complete()
	} else {
		complete()
	}
	f.pass(false, r, request)
	if f.intercept != nil && f.intercept(w, r, request) {
		return
	}
	for key, values := range result.Header() {
		w.Header()[key] = values
	}
	w.WriteHeader(result.Code)
	_, _ = w.Write(result.Body.Bytes())
}

func (f *attachAcceptance) publishRole(previous int, approval bool) string {
	f.t.Helper()
	f.digest = f.publishRoles(previous, approval, attachRole)[attachRole]
	return f.digest
}

// useLimit gives the attach roles another limit: an admin edit and the
// restart that applies it. No request may be in flight.
func (f *attachAcceptance) useLimit(limit int) {
	f.t.Helper()
	f.limit = limit
	f.restart(nil)
}

// settingsExport returns the version 3 export of the given roles. Such an
// export states no timer, limit or capacity: f.expiry and each role's limit
// and capacity are admin settings. Where they are not in force yet they are
// applied first, as an admin edit and a restart. No request may be in flight
// then.
func (f *attachAcceptance) settingsExport(previous int, entries ...core.RoleEntry) map[string]any {
	f.t.Helper()
	return f.projectExport(wiringProject, previous, entries...)
}

func (f *attachAcceptance) projectExport(project string, previous int, entries ...core.RoleEntry) map[string]any {
	f.t.Helper()
	pending := f.expiry != f.inForce
	var roles []governance.PolicyRole
	for _, entry := range entries {
		roles = append(roles, governance.PolicyRole{Role: entry.Role, NeedsApproval: entry.NeedsApproval,
			Instructions: entry.Instructions, Grants: entry.Grants})
		key, want := [2]string{project, entry.Role}, [2]int{entry.Limit, entry.Capacity}
		switch has, set := f.roles[key]; {
		case set && has == want, !set && key == [2]string{wiringProject, attachRole} && want == [2]int{f.limit, 1},
			!set && key == [2]string{wiringProject, "lead"} && want == [2]int{2, 1}:
			continue
		case f.roles == nil:
			f.roles = map[[2]string][2]int{}
		}
		f.roles[key], pending = want, true
	}
	if pending {
		f.restart(nil)
	}
	return map[string]any{
		"schema_version": 3, "source": map[string]string{"name": "spec-kitty", "revision": fmt.Sprint(previous + 1)},
		"project": project, "roles": roles,
	}
}

// publishRoles publishes the named roles alike and returns each role's digest.
func (f *attachAcceptance) publishRoles(previous int, approval bool, names ...string) map[string]string {
	f.t.Helper()
	var roles []core.RoleEntry
	for _, name := range names {
		roles = append(roles, core.RoleEntry{Role: name, Limit: f.limit, Capacity: 1, NeedsApproval: approval,
			Instructions: fmt.Sprintf("Attach instructions for revision %d.", previous+1), Grants: []string{"send", "observe"}})
	}
	export := f.settingsExport(previous, roles...)
	var plan struct {
		Digest string `json:"project_digest"`
		Roles  []struct{ Role, Digest string }
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	digests := make(map[string]string)
	for _, role := range plan.Roles {
		digests[role.Role] = role.Digest
	}
	for _, name := range names {
		if len(plan.Roles) != len(names) || digests[name] == "" {
			f.t.Fatalf("fixture publication did not plan the %s role", name)
		}
	}
	f.ok(f.post("governance/publish", wiringOperator, fmt.Sprintf("attach-publish-%d", previous),
		map[string]any{"export": export, "approved_digest": plan.Digest, "expected_revision": previous}), 200, nil)
	return digests
}

func (f *attachAcceptance) approve(id string) string {
	f.t.Helper()
	var data struct{ Approval struct{ ID string } }
	f.ok(f.post("project/configure", wiringOperator, "attach-approve-"+id,
		map[string]any{"action": "approve_intent", "project": wiringProject, "role": attachRole, "intent": id}), 200, &data)
	if data.Approval.ID == "" {
		f.t.Fatal("fixture did not create an approval grant")
	}
	return data.Approval.ID
}

func (f *attachAcceptance) joinRequest(pin string) (cli.Request, map[string]any) {
	f.t.Helper()
	req, err := cli.AttachPollRequest(attachConversation, pin)
	attachMust(f.t, err)
	var body map[string]any
	attachMust(f.t, json.Unmarshal(req.Body, &body))
	return req, body
}

func (f *attachAcceptance) agentJoin(key, pin, choice string) core.IntentView {
	f.t.Helper()
	req, body := f.joinRequest(pin)
	body["project"], body["role"] = wiringProject, attachRole
	if choice != "" {
		body["choice"] = choice
	}
	var err error
	req.Body, err = json.Marshal(body)
	attachMust(f.t, err)
	req.RetryKey = attachAgentKey + key
	ctx, cancel := context.WithTimeout(f.t.Context(), f.transportBudget())
	defer cancel()
	reply, err := f.client.Call(ctx, req)
	attachMust(f.t, err)
	if reply.Code != contract.CodeOK {
		f.t.Fatalf("agent %s join returned %s", key, reply.Code)
	}
	var result attachResult
	attachMust(f.t, json.Unmarshal(reply.Data, &result))
	return result.Intent
}

type runningAttach struct {
	f        *attachAcceptance
	first    int
	last     int
	input    *io.PipeWriter
	exited   chan struct{}
	exitedAt time.Time // set before exited is closed
	drained  chan struct{}
	code     int
	stop     func()
	messages []attachMessage // guarded by f.mu
	stderr   strings.Builder // guarded by f.mu

	readinessInterval int // Zero keeps the single-channel first-report assertion unfiltered.
}

func (f *attachAcceptance) start() *runningAttach {
	f.t.Helper()
	return f.startAttach(true, wake.AttachTiming{})
}

func (f *attachAcceptance) startAttach(checkShutdown bool, timing wake.AttachTiming) *runningAttach {
	f.t.Helper()
	timing.Now = f.clock.Now
	input, stdin := io.Pipe()
	stdout, output := io.Pipe()
	p := &runningAttach{f: f, input: stdin, exited: make(chan struct{}), drained: make(chan struct{})}
	f.mu.Lock()
	p.first = len(f.requests)
	f.attaches = append(f.attaches, p)
	f.mu.Unlock()
	go func() {
		p.code = wake.MainWithTiming([]string{"attach", "--conversation", attachConversation}, input, output, p, timing)
		p.exitedAt = time.Now()
		_ = output.Close()
		close(p.exited)
	}()
	go func() {
		defer close(p.drained)
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			message := attachMessage{raw: scanner.Text()}
			if json.Unmarshal(scanner.Bytes(), &message) != nil || message.Version != "2.0" {
				f.t.Error("invalid MCP output from attach")
				continue
			}
			f.mu.Lock()
			p.messages = append(p.messages, message)
			f.mu.Unlock()
			f.signal()
		}
	}()
	p.stop = sync.OnceFunc(func() {
		defer func() {
			f.mu.Lock()
			p.last = len(f.requests)
			f.mu.Unlock()
		}()
		_ = stdin.Close() // EOF cancels wake.Main's context.
		defer stdout.Close()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(f.t.Context()), f.transportBudget())
		defer cancel()
		for _, done := range []<-chan struct{}{p.exited, p.drained} {
			select {
			case <-done:
			case <-ctx.Done():
				f.t.Error("timed out stopping attach and draining MCP")
				return
			}
		}
		if checkShutdown && p.code != 0 {
			f.t.Errorf("wake.Main exited with code %d, want 0\nstderr: %s", p.code, f.redacted(p.stderrText()))
		}
	})
	f.t.Cleanup(p.stop)

	p.send(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	p.await("MCP initialize response", func() bool {
		return len(p.messages) > 0 && string(p.messages[0].ID) == "1" && len(p.messages[0].Error) == 0
	})
	p.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	return p
}

func (p *runningAttach) Write(data []byte) (int, error) {
	p.f.mu.Lock()
	n, err := p.stderr.Write(data)
	p.f.mu.Unlock()
	p.f.signal()
	return n, err
}

func (p *runningAttach) send(line string) {
	p.f.t.Helper()
	done := make(chan error, 1)
	go func() { _, err := fmt.Fprintln(p.input, line); done <- err }()
	ctx, cancel := context.WithTimeout(p.f.t.Context(), p.f.transportBudget())
	defer cancel()
	select {
	case err := <-done:
		attachMust(p.f.t, err)
	case <-ctx.Done():
		p.f.t.Fatal("timed out writing to attach MCP input")
	}
}

// ready inspects the recorder while its mutex is held. Signals can coalesce
// because the complete request and notification history remains available.
func (p *runningAttach) await(what string, ready func() bool) {
	p.f.t.Helper()
	p.awaitWithin(p.f.transportBudget(), what, ready)
}

func (p *runningAttach) awaitWithin(budget time.Duration, what string, ready func() bool) {
	p.f.t.Helper()
	ctx, cancel := context.WithTimeout(p.f.t.Context(), budget)
	defer cancel()
	if p.awaitContext(ctx, ready) {
		return
	}
	select {
	case <-p.exited:
		p.f.t.Fatalf("wake.Main exited with code %d while waiting for %s\nstderr: %s", p.code, what, p.f.redacted(p.stderrText()))
	default:
		p.f.t.Fatalf("timed out waiting for %s", what)
	}
}

func (p *runningAttach) awaitContext(ctx context.Context, ready func() bool) bool {
	// The scanner can still publish a parsed event after wake.Main exits.
	drained := p.drained
	for {
		p.f.mu.Lock()
		ok := ready()
		p.f.mu.Unlock()
		if ok {
			return true
		}
		if drained == nil {
			return false
		}
		select {
		case <-p.f.changed:
		case <-drained:
			drained = nil
		case <-ctx.Done():
			return false
		}
	}
}

func (p *runningAttach) joinRead(n int) attachRequest {
	p.f.t.Helper()
	var got attachRequest
	p.awaitWithin(p.joinPollBudget(), fmt.Sprintf("completed attach join read %d", n), func() bool {
		count := 0
		for _, req := range p.f.requests[p.first:] {
			if req.read() {
				count++
				if count == n {
					got = req
					return req.status != 0
				}
			}
		}
		return false
	})
	return got
}

// joinReadAfter returns the nth join read that arrived after the request at
// place seq of the recorder's history, once it is completed.
func (p *runningAttach) joinReadAfter(seq, n int) attachRequest {
	p.f.t.Helper()
	var got attachRequest
	p.awaitWithin(p.joinPollBudget(), fmt.Sprintf("completed attach join read %d after the selection", n), func() bool {
		count := 0
		for _, req := range p.f.requests[seq+1:] {
			if req.read() {
				count++
				if count == n {
					got = req
					return req.status != 0
				}
			}
		}
		return false
	})
	return got
}

// Two HTTP commands can overlap. Wait for a completed read of the new
// state, allowing older responses already in flight to arrive first.
func (p *runningAttach) joinState(start int, id, state string) int {
	p.f.t.Helper()
	var found int
	p.awaitWithin(p.joinPollBudget(), state+" on attach intent "+id, func() bool {
		n := 0
		for _, req := range p.f.requests[p.first:] {
			if req.read() {
				n++
				if n >= start && req.data.Intent.ID == id && req.data.Intent.State == state {
					found = n
					return true
				}
			}
		}
		return false
	})
	return found
}

func (p *runningAttach) notification(id, digest, text string) attachMessage {
	p.f.t.Helper()
	return p.nthNotification(id, digest, text, 1)
}

func (p *runningAttach) nthNotification(id, digest, text string, occurrence int) attachMessage {
	p.f.t.Helper()
	var got attachMessage
	p.awaitWithin(p.joinPollBudget(), fmt.Sprintf("notification %d with %q for %s", occurrence, text, id), func() bool {
		count := 0
		for _, msg := range p.messages {
			if msg.Method == launcher.ClaudeChannelMethod && msg.Params.Meta.Intent == id &&
				msg.Params.Meta.Digest == digest && strings.Contains(msg.Params.Content, text) {
				count++
				if count == occurrence {
					got = msg
					return true
				}
			}
		}
		return false
	})
	return got
}

func (p *runningAttach) instructions(id, digest string) string {
	p.f.t.Helper()
	return p.nthInstructions(id, digest, 1)
}

func (p *runningAttach) nthInstructions(id, digest string, occurrence int) string {
	p.f.t.Helper()
	msg := p.nthNotification(id, digest, "your instructions", occurrence)
	nonce := msg.Params.Meta.Nonce
	if nonce == "" || !strings.Contains(msg.Params.Content, "--channel-nonce "+nonce) {
		p.f.t.Fatal("instructions did not display their acknowledgement nonce")
	}
	return nonce
}

func (p *runningAttach) acknowledge(id, digest, nonce string) cli.Reply {
	p.f.t.Helper()
	ctx, cancel := context.WithTimeout(p.f.t.Context(), p.f.transportBudget())
	defer cancel()
	reply, err := p.f.client.Acknowledge(ctx, attachConversation, id, digest, &nonce)
	attachMust(p.f.t, err)
	return reply
}

func (p *runningAttach) mintReady(id, digest, nonce, candidateHash string) {
	p.f.t.Helper()
	before := requestCount(p.f)
	cutoff := p.readinessCutoff(time.Now())
	reply := p.acknowledge(id, digest, nonce)
	if reply.Code != contract.CodeOK {
		p.f.t.Fatalf("acknowledging the displayed instructions returned %s", reply.Code)
	}
	p.checkReady(before, cutoff, id, candidateHash, reply.Data)
}

func (p *runningAttach) acknowledgeTool(callID int, id, digest, nonce string) attachMessage {
	p.f.t.Helper()
	p.callAcknowledgeTool(callID, id, digest, nonce)
	return p.toolReply(callID)
}

// callAcknowledgeTool sends the acknowledgement through attach's own tool and
// does not wait for the answer.
func (p *runningAttach) callAcknowledgeTool(callID int, id, digest, nonce string) {
	p.f.t.Helper()
	p.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":"governance_acknowledge","arguments":{"intent":%q,"digest":%q,"channel_nonce":%q}}}`,
		callID, id, digest, nonce))
}

func (p *runningAttach) toolReply(callID int) attachMessage {
	p.f.t.Helper()
	var reply attachMessage
	responseID := fmt.Sprint(callID)
	p.await("MCP acknowledgement response "+responseID, func() bool {
		for _, msg := range p.messages {
			if string(msg.ID) == responseID {
				reply = msg
				return true
			}
		}
		return false
	})
	if len(reply.Error) != 0 {
		p.f.t.Fatalf("MCP acknowledgement returned a JSON-RPC error: %s", p.f.redacted(string(reply.Error)))
	}
	return reply
}

// Each call has individual budgets for dial/TLS, write and response read.
func (f *attachAcceptance) transportBudget() time.Duration {
	const phasesPerCall = 3
	return phasesPerCall * time.Duration(f.responseTimeoutSeconds) * time.Second
}

func (p *runningAttach) joinPollBudget() time.Duration {
	// A poll for the old state may be in flight when the policy changes.
	return 2 * (p.f.transportBudget() + time.Duration(attachExpiry.HeartbeatSeconds)*time.Second)
}

func (p *runningAttach) readinessCutoff(confirmation time.Time) time.Time {
	// Confirmation is sampled every quarter second. wake.status and the first
	// report each have their own transport budget.
	const nonceCadence = time.Second / 4
	observationCadence := time.Duration(attachExpiry.ObservationIntervalSeconds) * time.Second
	return confirmation.Add(nonceCadence + 2*p.f.transportBudget() + observationCadence)
}

func (p *runningAttach) waitForFirstReadiness(start int, cutoff time.Time) (attachRequest, bool) {
	var observation attachRequest
	ctx, cancel := context.WithDeadline(p.f.t.Context(), cutoff)
	defer cancel()
	find := func() bool {
		for _, req := range p.f.requests[start:] {
			if req.path == observationPath && req.body.Subject == "wake_readiness" &&
				(p.readinessInterval == 0 || req.body.Interval == p.readinessInterval) {
				observation = req
				return !req.completedAt.IsZero()
			}
		}
		return false
	}
	if !p.awaitContext(ctx, find) {
		// A timely report can be recorded just before ctx.Done wins the
		// select. Resolve the race using the completion time in the history.
		p.f.mu.Lock()
		find()
		p.f.mu.Unlock()
	}
	return observation, !observation.completedAt.IsZero() && !observation.completedAt.After(cutoff)
}

func (p *runningAttach) firstReadiness(start int, cutoff time.Time) attachRequest {
	p.f.t.Helper()
	observation, timely := p.waitForFirstReadiness(start, cutoff)
	if !timely {
		p.f.mu.Lock()
		defer p.f.mu.Unlock()
		var outcomes []string
		for _, req := range p.f.requests[start:] {
			if req.path == wakeStatusPath || req.path == observationPath && req.body.Subject == "wake_readiness" {
				outcomes = append(outcomes, fmt.Sprintf("%s interval=%d HTTP %d %s", req.path, req.body.Interval, req.status, req.code))
			}
		}
		log := p.stderr.String()
		p.f.t.Fatalf("no wake_readiness report completed by cutoff %s (first completed at %v); expected interval=%d (0=unfiltered); responses=%v; nonce_read_error=%t wake_status_error=%t report_error=%t",
			cutoff, observation.completedAt, p.readinessInterval, outcomes, strings.Contains(log, "could not read the channel confirmation candidate"),
			strings.Contains(log, "could not read wake.status"), strings.Contains(log, "could not report wake_readiness"))
	}
	return observation
}

func (p *runningAttach) assertReady(start int, cutoff time.Time, session, candidateHash string) attachRequest {
	p.f.t.Helper()
	report := p.firstReadiness(start, cutoff)
	if candidateHash == "" || report.bearerHash != candidateHash || report.body.Value != "ready" ||
		report.status != http.StatusOK || report.code != contract.CodeOK {
		p.f.t.Fatal(p.readinessMismatch(report, candidateHash))
	}
	attachMust(p.f.t, p.f.store.View(func(tx *storage.Tx) error {
		ready, err := p.f.h.app.Status.Readiness(tx, session, p.f.clock.Now())
		if err != nil {
			return err
		}
		if ready.Value == nil || *ready.Value != "ready" || !ready.Fresh {
			return fmt.Errorf("session %s did not reach fresh wake_readiness=ready", session)
		}
		return nil
	}))
	return report
}

// readinessMismatch states what the recorder saw and leaves the cause to the
// reader. A response without an envelope code gets the handler-side facts.
func (p *runningAttach) readinessMismatch(report attachRequest, candidateHash string) string {
	text := fmt.Sprintf("first wake_readiness report: matching bearer=%t value=%q HTTP %d %s",
		candidateHash != "" && report.bearerHash == candidateHash, report.body.Value, report.status, report.code)
	if report.code == "" {
		text += fmt.Sprintf("; no envelope code: handler_elapsed=%s response_bytes=%d request_context_error=%v response_timeout=%ds",
			report.elapsed, len(report.response), report.contextErr, p.f.responseTimeoutSeconds)
	}
	return text
}

// handlerDelay spends delay on the fake clock at each handler clock read.
type handlerDelay struct {
	platform.Clock
	delay time.Duration
}

func (c handlerDelay) Now() time.Time {
	time.Sleep(c.delay)
	return c.Clock.Now()
}

func TestReadinessMismatchStatesRecordedFacts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &attachAcceptance{
			wiringFixture: newWiringFixture(t), changed: make(chan struct{}, 1), responseTimeoutSeconds: 4,
		}
		f.h.clock = handlerDelay{f.h.clock, 3 * time.Second}
		p := &runningAttach{f: f, drained: make(chan struct{})}
		// The handler reads its clock once, then writes nothing because its
		// request context has ended.
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		f.record(httptest.NewRecorder(), request(http.MethodPost, observationPath,
			`{"subject":"wake_readiness","value":"ready"}`, "").WithContext(ctx))
		report := p.firstReadiness(0, time.Now().Add(time.Second))
		got := p.readinessMismatch(report, "")
		for _, want := range []string{
			"matching bearer=false value=\"ready\" HTTP 200 ;", "handler_elapsed=3s ", "response_bytes=0",
			"request_context_error=context canceled", "response_timeout=4s",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("readiness failure text %q lacks %q", got, want)
			}
		}
	})
}

const readinessPhaseDelay = 4500 * time.Millisecond

func TestFirstAttachReadinessWaitsForBothResponses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &attachAcceptance{
			wiringFixture: attachWiring(t, 4), changed: make(chan struct{}, 1), responseTimeoutSeconds: 6,
			intercept: func(http.ResponseWriter, *http.Request, attachRequest) bool {
				time.Sleep(readinessPhaseDelay)
				return false
			},
		}
		p := &runningAttach{f: f, drained: make(chan struct{})}
		started := time.Now()
		cutoff := p.readinessCutoff(started)
		done := make(chan struct{})
		defer func() { <-done }()
		go func() {
			defer close(done)
			f.record(httptest.NewRecorder(), request(http.MethodGet, wakeStatusPath, "", ""))
			f.record(httptest.NewRecorder(), request(http.MethodPost, observationPath,
				`{"subject":"wake_readiness","value":"ready"}`, ""))
		}()
		first := p.firstReadiness(0, cutoff)
		if elapsed := time.Since(started); elapsed < 2*readinessPhaseDelay {
			t.Fatalf("readiness returned after %s, before both response delays completed", elapsed)
		}
		if first.status == http.StatusOK || first.code == "" {
			t.Fatalf("expected the first refusal, got HTTP %d %s", first.status, first.code)
		}
		<-done
		success := first
		success.status, success.code, success.bearerHash = http.StatusOK, contract.CodeOK, wiringHash("example-candidate")
		f.requests = append(f.requests, success)
		if got := p.firstReadiness(0, cutoff); got.status != first.status || got.code != first.code || got.bearerHash != first.bearerHash {
			t.Fatal("a later success masked the first report")
		}
	})
}

func TestFirstAttachReadinessUsesCompletionCutoff(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset time.Duration
		timely bool
	}{
		{"before cutoff", -time.Millisecond, true},
		{"at cutoff", 0, true},
		{"after cutoff", time.Millisecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := &attachAcceptance{
					wiringFixture: attachWiring(t, 4), changed: make(chan struct{}, 1), responseTimeoutSeconds: 4,
				}
				p := &runningAttach{f: f, drained: make(chan struct{})}
				cutoff := p.readinessCutoff(time.Now())
				// The report starts before confirmation's watchdog expires.
				// Delay its completion across the boundary inside the recorder.
				f.intercept = func(http.ResponseWriter, *http.Request, attachRequest) bool {
					time.Sleep(time.Until(cutoff.Add(tc.offset)))
					return false
				}
				f.record(httptest.NewRecorder(), request(http.MethodPost, observationPath,
					`{"subject":"wake_readiness","value":"ready"}`, ""))

				// Resume the waiter with both a completed report and an expired
				// watchdog. Only the recorded completion time decides the result.
				time.Sleep(time.Until(cutoff.Add(2 * time.Millisecond)))
				report, timely := p.waitForFirstReadiness(0, cutoff)
				if want := cutoff.Add(tc.offset); !report.completedAt.Equal(want) || timely != tc.timely {
					t.Fatalf("report completed at %v, timely=%t, want completion %v and timely=%t",
						report.completedAt, timely, want, tc.timely)
				}
			})
		})
	}
}

func (p *runningAttach) checkReady(start int, cutoff time.Time, id, candidateHash string, data json.RawMessage) {
	p.f.t.Helper()
	var result attachResult
	attachMust(p.f.t, json.Unmarshal(data, &result))
	if result.Intent.ID != id || result.Session.ID == "" {
		p.f.t.Fatal("acknowledgement did not mint the displayed intent")
	}
	p.assertReady(start, cutoff, result.Session.ID, candidateHash)
}

func (p *runningAttach) check(known bool, expected ...[2]string) {
	p.f.t.Helper()
	p.stop()
	p.f.mu.Lock()
	defer p.f.mu.Unlock()
	for _, req := range p.f.requests[p.first:p.last] {
		if req.read() {
			if known && req.body.Pin == "" {
				p.f.t.Error("unpinned attach read after the intent was known")
			}
			known = known || req.data.Intent.ID != "" || req.body.Pin != ""
		}
	}
	counts := map[[2]string]int{}
	for _, msg := range p.messages {
		if msg.Method != launcher.ClaudeChannelMethod {
			continue
		}
		meta := msg.Params.Meta
		if meta.Digest != "" || strings.Contains(msg.Params.Content, "your instructions") {
			counts[[2]string{meta.Intent, meta.Digest}]++
		}
		if meta.Intent == "" && meta.Nonce != "" {
			p.f.t.Error("attach issued a separate confirmation instead of using the displayed nonce")
		}
	}
	wantCounts := map[[2]string]int{}
	for _, key := range expected {
		wantCounts[key]++
	}
	for key, want := range wantCounts {
		if counts[key] != want {
			p.f.t.Errorf("presentations for intent %s and digest %s = %d, want %d", key[0], key[1], counts[key], want)
		}
		delete(counts, key)
	}
	if len(counts) != 0 {
		p.f.t.Errorf("unexpected instruction presentations: %v", counts)
	}
}

func (f *attachAcceptance) workspace() string {
	f.t.Helper()
	_, body := f.joinRequest("")
	return body["workspace_ref"].(string)
}

func (f *attachAcceptance) mapWorkspace() {
	f.t.Helper()
	// The first clone for this project is mapped automatically.
	if got := f.wiringFixture.join("example-attach-workspace-seed", f.workspace()); got.State != "awaiting_acknowledgement" {
		f.t.Fatalf("fixture did not map the CLI workspace, got %s", got.State)
	}
}

func (f *attachAcceptance) agentRequest(key string) attachRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, req := range f.requests {
		if req.key == attachAgentKey+key {
			return req
		}
	}
	return attachRequest{}
}

// attachMint is a running attach that is one acknowledgement away from its session.
type attachMint struct {
	p             *runningAttach
	intent        string
	digest, nonce string
	candidate     string // SHA-256 of the pending credential the session will use
	tool          int    // the MCP call ID, when the scenario acknowledges through attach's own tool
	known         bool
	presentations [][2]string
	verify        func() // the scenario's own checks on the finished run
}

// mint acknowledges as the scenario does and requires readiness.
func (m attachMint) mint() {
	p := m.p
	p.f.t.Helper()
	if m.tool == 0 {
		p.mintReady(m.intent, m.digest, m.nonce, m.candidate)
		return
	}
	before := requestCount(p.f)
	cutoff := p.readinessCutoff(time.Now())
	minted := p.acknowledgeTool(m.tool, m.intent, m.digest, m.nonce)
	if minted.Result.IsError || minted.Result.StructuredContent.Code != contract.CodeOK {
		p.f.t.Fatalf("MCP acknowledgement with the fresh nonce returned %s, want ok", minted.Result.StructuredContent.Code)
	}
	p.checkReady(before, cutoff, m.intent, m.candidate, minted.Result.StructuredContent.Data)
}

func (m attachMint) finish() {
	m.p.f.t.Helper()
	m.p.check(m.known, m.presentations...)
	if m.verify != nil {
		m.verify()
	}
}

// attachScenarios are the ways this fixture brings a running attach to the
// acknowledgement that mints its session. start begins the attach. The
// acknowledgement wait tests (D113) run the same scenarios with a slow
// acknowledgement.
var attachScenarios = []struct {
	name  string
	reach func(t *testing.T, f *attachAcceptance, start func() *runningAttach) attachMint
}{
	{"approval_after_demotion", func(t *testing.T, f *attachAcceptance, start func() *runningAttach) attachMint {
		f.mapWorkspace()
		before := f.publishRole(1, false)
		intent := f.agentJoin("seed", "", "")
		p := start()
		p.instructions(intent.ID, before)

		after := f.publishRole(2, true)
		read := p.joinRead(p.joinState(2, intent.ID, "awaiting_approval"))
		if read.code != contract.CodeOK || read.data.Policy != nil {
			t.Fatalf("pinned attach read did not expose demotion without policy, got %s", read.code)
		}
		f.approve(intent.ID)
		nonce := p.instructions(intent.ID, after)
		return attachMint{p: p, intent: intent.ID, digest: after, nonce: nonce, candidate: f.agentRequest("seed").body.Hash,
			known: true, presentations: [][2]string{{intent.ID, before}, {intent.ID, after}}}
	}},

	{"requirement_drop", func(t *testing.T, f *attachAcceptance, start func() *runningAttach) attachMint {
		f.mapWorkspace()
		f.publishRole(1, true)
		intent := f.agentJoin("seed", "", "")
		p := start()
		keys := map[string]bool{}
		checkRead := func(read attachRequest) {
			t.Helper()
			if read.body.Pin != intent.ID || read.key == "" || keys[read.key] {
				t.Fatal("requirement-drop heartbeat must pin the original intent with a fresh idempotency key")
			}
			if read.code != contract.CodeOK || read.data.Intent.ID != intent.ID {
				t.Fatalf("pinned heartbeat returned %s for %s", read.code, read.data.Intent.ID)
			}
			keys[read.key] = true
		}
		for n := 1; n <= 2; n++ {
			read := p.joinRead(n)
			if read.data.Intent.State != "awaiting_approval" || read.data.Policy != nil {
				t.Fatal("intent was not waiting for approval before republication")
			}
		}

		digest := f.publishRole(2, false)
		firstCurrent := p.joinState(3, intent.ID, "awaiting_acknowledgement")
		for n := 1; n <= firstCurrent+1; n++ {
			read := p.joinRead(n)
			checkRead(read)
			if n >= firstCurrent && (read.data.Intent.State != "awaiting_acknowledgement" ||
				read.data.Policy == nil || read.data.Policy.Digest != digest) {
				t.Fatal("pinned reads did not return the republished policy on the original intent")
			}
		}
		nonce := p.instructions(intent.ID, digest)
		return attachMint{p: p, intent: intent.ID, digest: digest, nonce: nonce, candidate: f.agentRequest("seed").body.Hash,
			known: true, presentations: [][2]string{{intent.ID, digest}}}
	}},

	{"slot_loss_and_same_scope_offer", func(t *testing.T, f *attachAcceptance, start func() *runningAttach) attachMint {
		f.useLimit(1)
		f.mapWorkspace()
		digest := f.publishRole(1, true)
		intent := f.agentJoin("seed", "", "")
		grantID := f.approve(intent.ID)
		p := start()
		nonce := p.instructions(intent.ID, digest)

		const blocker = "example-attach-slot-blocker"
		other := f.wiringFixture.join(blocker, f.workspace())
		f.approve(other.ID)
		f.mint(other, blocker)
		refusal := p.acknowledge(intent.ID, digest, nonce)
		var lost attachResult
		attachMust(t, json.Unmarshal(refusal.Data, &lost))
		if refusal.Code != contract.CodeChoiceRequired || lost.Intent.ID != intent.ID || lost.Intent.State != "available" {
			t.Fatalf("slot loss did not return the original intent to the menu, got %s and %s", refusal.Code, lost.Intent.State)
		}
		p.notification(intent.ID, "", "join choices")
		f.ok(f.post("session/leave", blocker, "attach-blocker-leave", map[string]any{}), 200, nil)

		var selection string
		attachMust(t, f.store.View(func(tx *storage.Tx) error {
			waiting, err := f.h.app.Membership.Waiting(tx, wiringProject)
			if err == nil && len(waiting) == 1 {
				selection = waiting[0].Handle
			}
			return err
		}))
		if selection == "" {
			t.Fatal("original intent did not appear in the offerable menu")
		}
		f.ok(f.post("session/offer", wiringOperator, "attach-offer", map[string]any{
			"selection": selection, "project": wiringProject, "role": attachRole,
		}), 200, nil)
		p.notification(intent.ID, "", "--project "+wiringProject+" --role "+attachRole+" --from-intent "+intent.ID+" --choice accept_offer")
		offered := p.joinState(2, intent.ID, "offered")
		if got := f.agentJoin("offer", intent.ID, "accept_offer"); got.ID != intent.ID || got.State != "awaiting_acknowledgement" {
			t.Fatalf("offer acceptance did not resume the original intent, got %s and %s", got.ID, got.State)
		}
		if accepted := f.agentRequest("offer"); accepted.body.Pin != intent.ID || accepted.body.Choice != "accept_offer" {
			t.Fatal("agent did not accept the displayed offer on the original intent")
		}
		p.joinState(offered+1, intent.ID, "awaiting_acknowledgement")
		fresh := p.nthInstructions(intent.ID, digest, 2)
		if fresh == nonce {
			t.Fatal("re-offer reused the previous channel nonce")
		}
		stale := p.acknowledgeTool(2, intent.ID, digest, nonce)
		if !stale.Result.IsError || stale.Result.StructuredContent.Code != contract.CodeForbidden {
			t.Fatalf("MCP acknowledgement with the stale nonce returned %s, want forbidden", stale.Result.StructuredContent.Code)
		}
		presentation := [2]string{intent.ID, digest}
		return attachMint{p: p, intent: intent.ID, digest: digest, nonce: fresh, candidate: f.agentRequest("offer").body.Hash,
			tool: 3, known: true, presentations: [][2]string{presentation, presentation}, verify: func() {
				t.Helper()
				attachMust(t, f.store.View(func(tx *storage.Tx) error {
					grant, exists, err := f.h.app.Governance.Approval(tx, intent.ID)
					if err != nil {
						return err
					}
					if !exists || grant.ID != grantID || grant.State != "consumed" {
						return fmt.Errorf("original grant was not consumed for intent %s", intent.ID)
					}
					var ids []string
					for after := ""; ; {
						page, err := tx.InspectRecords("membership/join_intents", after, 100)
						if err != nil {
							return err
						}
						for _, row := range page.Items {
							_, conversation, found, err := f.h.app.Membership.ConversationOfIntent(tx, row.ID)
							if err != nil {
								return err
							}
							if !found {
								return fmt.Errorf("listed join intent %s could not be loaded", row.ID)
							}
							if conversation == attachConversation {
								ids = append(ids, row.ID)
							}
						}
						if page.Next == "" {
							break
						}
						after = page.Next
					}
					if len(ids) != 1 || ids[0] != intent.ID {
						return fmt.Errorf("slot loss and offer created another intent: %v", ids)
					}
					return nil
				}))
			}}
	}},

	{"role_selection_hands_off_pin", func(t *testing.T, f *attachAcceptance, start func() *runningAttach) attachMint {
		f.mapWorkspace()
		digest := f.publishRole(1, false)
		p := start()
		first := p.joinRead(1)
		a := first.data.Intent.ID
		if first.code != contract.CodeOK || a == "" || first.data.Intent.State != "available" {
			t.Fatal("unscoped attach did not create intent A and return its role menu")
		}
		p.notification(a, "", "--role "+attachRole+" --from-intent "+a)
		f.clock.step.Add(1) // The server orders newer intents by creation time, then ID.
		b := f.agentJoin("select", a, "")
		// The selecting command has ended, so B is saved on this machine.
		f.mu.Lock()
		saved := len(f.requests) - 1
		f.mu.Unlock()
		if b.ID == a || b.State != "awaiting_acknowledgement" {
			t.Fatalf("role selection did not create waiting intent B, got %s and %s", b.ID, b.State)
		}
		selection := f.agentRequest("select")
		if selection.body.Pin != a || selection.body.Project != wiringProject || selection.body.Role != attachRole ||
			selection.data.Intent.ID != b.ID || selection.body.Hash == "" {
			t.Fatal("recorder did not identify the agent's A-to-B role selection")
		}

		// However many reads a slow run let through before the selection, each
		// is the first, unpinned one or is pinned to A.
		f.mu.Lock()
		earlier := 0
		for _, req := range f.requests[p.first:selection.seq] {
			if req.read() {
				if earlier++; req.body.Pin != a && (earlier != 1 || req.body.Pin != "") {
					f.mu.Unlock()
					t.Fatal("a read before the role selection was not for A")
				}
			}
		}
		adopted := 0
		handsOff := func(read attachRequest) {
			if adopted == 0 && read.body.Pin == a {
				return // A can be read until wake learns about B.
			}
			if read.body.Pin != b.ID || read.body.Hash != selection.body.Hash {
				t.Fatalf("attach did not hand the pin and candidate to B, got from_intent=%q", read.body.Pin)
			}
			adopted++
		}
		// A slow run can let any number of reads through between the selection's
		// arrival and B's save. The bound of eight starts once B is saved.
		between := append([]attachRequest(nil), f.requests[selection.seq+1:saved+1]...)
		f.mu.Unlock()
		for _, req := range between {
			if req.read() {
				handsOff(req)
			}
		}
		for n := 1; n <= 8 && adopted < 2; n++ {
			handsOff(p.joinReadAfter(saved, n))
		}
		if adopted < 2 {
			t.Fatal("attach did not settle on B across two reads after role selection")
		}
		nonce := p.instructions(b.ID, digest)
		return attachMint{p: p, intent: b.ID, digest: digest, nonce: nonce, candidate: selection.body.Hash,
			presentations: [][2]string{{b.ID, digest}}, verify: func() {
				t.Helper()
				f.mu.Lock()
				defer f.mu.Unlock()
				seenB := false
				for _, req := range f.requests[p.first:p.last] {
					if req.read() {
						seenB = seenB || req.body.Pin == b.ID
						if seenB && req.body.Pin != b.ID {
							t.Error("attach changed its pin after adopting B")
						}
					}
				}
			}}
	}},
}

func TestRunningAttachAcceptance(t *testing.T) {
	for _, scenario := range attachScenarios {
		t.Run(scenario.name, func(t *testing.T) {
			f := newAttachAcceptance(t)
			m := scenario.reach(t, f, f.start)
			m.mint()
			m.finish()
		})
	}

	t.Run("restart_pins_despite_stale_scope", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.mapWorkspace()
		digest := f.publishRole(1, true)
		candidate, err := cli.GenerateSecret()
		attachMust(t, err)
		var seeded attachResult
		f.ok(f.post("session/join", wiringBase, "attach-restart-seed", map[string]any{
			"conversation_ref": attachConversation, "project": wiringProject, "role": attachRole,
			"workspace_ref": f.workspace(), "bearer_sha256": wiringHash(candidate),
		}), 200, &seeded)
		id := seeded.Intent.ID
		if id == "" || seeded.Intent.State != "awaiting_approval" {
			t.Fatal("restart fixture did not create a waiting intent")
		}
		pending := map[string]any{"attempt": "examplerestart", "kind": "session", "intent": id,
			"conversation_ref": attachConversation, "scope": map[string]string{"project": wiringProject, "role": attachRole},
			"bearer": candidate, "replaces_session": nil}
		f.seedPending(pending)
		first := f.start()
		first.joinRead(1)
		first.stop()

		pending["scope"] = map[string]string{"project": "stale-project", "role": "stale-role"}
		f.seedPending(pending)
		state, err := f.local.ReadConversation(attachConversation)
		attachMust(t, err)
		if state.Intent != id || state.Project != "stale-project" || state.Role != "stale-role" {
			t.Fatal("restart fixture did not persist the intent and nonempty stale scope")
		}
		p := f.start()
		read := p.joinRead(1)
		if read.body.Pin != id || read.body.Hash != wiringHash(candidate) {
			t.Fatalf("first attach read after restart did not pin the stored intent and candidate, got from_intent=%q", read.body.Pin)
		}
		f.approve(id)
		nonce := p.instructions(id, digest)
		p.mintReady(id, digest, nonce, wiringHash(candidate))
		p.check(true, [2]string{id, digest})
		first.check(true)
	})
}

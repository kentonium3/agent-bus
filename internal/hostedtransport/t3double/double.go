//go:build hostedintegration && (linux || darwin)

package t3double

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

const (
	environment = "fixture-environment"
	scope       = "orchestration:read orchestration:operate"
	accessType  = "urn:ietf:params:oauth:token-type:access_token"
	descriptor  = `{"environmentId":"` + environment + `"}`
	config      = `{"environment":` + descriptor + `,"providers":[
	{"driver":"claudeAgent","instanceId":"claude-instance","enabled":true,"installed":true,"status":"ready","models":[{"slug":"claude-model"}],"auth":{"status":"authenticated"}},
	{"driver":"codex","instanceId":"codex-instance","enabled":true,"installed":true,"status":"warning","availability":"available","models":[{"slug":"codex-model"}],"auth":{"status":"authenticated"}}
	]}`
)

type Action struct {
	Mode   string // Wire fault, interrupt run status, or force_stop outcome.
	Status int
	Body   string // Optional override for a response.
}

type Counts struct {
	Descriptor, Exchange, Upgrade, Protocol2, Config, Launch, Projection, Threads, Turns, Dispatch int
	Interrupt, ForceStop                                                                           int
}

type run struct {
	ID            string `json:"id"`
	UserMessageID string `json:"userMessageId"`
	Status        string `json:"status"`
	QueueHeld     bool   `json:"queueHeld,omitempty"`
}

func (r *run) stop(state string) {
	switch r.Status {
	case "completed", "interrupted", "failed", "cancelled", "rolled_back":
	default:
		r.Status = state
	}
}

type turn struct {
	commandID, threadID string
	run                 run
	sequence            int
}

type Project struct {
	ID            string `json:"id"`
	WorkspaceRoot string `json:"workspaceRoot"`
}

type Fixture struct {
	server       *httptest.Server
	code, bearer string
	fault        func(stage string) Action

	mu                 sync.Mutex
	counts             Counts
	providerConfig     string
	projects           []Project
	used               bool
	threads            map[string]string // command ID to committed thread ID
	lastLaunch         [32]byte
	turns              []turn
	turnTexts          []string
	interruptPayloads  []string
	sequence           int
	credentialRequests int
}

func New(fault func(stage string) Action) *Fixture {
	const alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	var seed [32]byte
	rand.Read(seed[:])
	var code [12]byte
	for i := range code {
		code[i] = alphabet[int(seed[i])%len(alphabet)]
	}
	f := &Fixture{code: string(code[:]), bearer: base64.RawURLEncoding.EncodeToString(seed[12:]) + "+", fault: fault, threads: make(map[string]string)}
	f.server = httptest.NewUnstartedServer(http.HandlerFunc(f.serve))
	f.server.Config.ErrorLog = log.Default()
	f.server.Start()
	return f
}

func (f *Fixture) Close()                { f.server.Close() }
func (f *Fixture) Code() string          { return f.code }
func (f *Fixture) Bearer() string        { return f.bearer }
func (f *Fixture) Origin() string        { return f.server.URL }
func (f *Fixture) EnvironmentID() string { return environment }

func (f *Fixture) Counts() Counts {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.counts
	out.Threads = len(f.threads)
	return out
}

func (f *Fixture) SetProjects(projects ...Project) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.projects = slices.Clone(projects)
}

// SetClaudeInstance adds a second Claude instance with the ordinary model.
func (f *Fixture) SetClaudeInstance(id, launchArgs string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.providerConfig = strings.TrimSuffix(config, `]}`) + `,{"driver":"claudeAgent","instanceId":` + jsonString(id) +
		`,"enabled":true,"installed":true,"status":"ready","models":[{"slug":"claude-model"}],"auth":{"status":"authenticated"}}],"settings":{"providerInstances":{` +
		jsonString(id) + `:{"driver":"claudeAgent","config":{"launchArgs":` + jsonString(launchArgs) + `}}}}}`
}

// Base publishes the fixture runtime in a new disposable test directory.
func (f *Fixture) Base(t testing.TB) string {
	t.Helper()
	t.Cleanup(f.Close)
	base := t.TempDir()
	if f.WriteRuntime(base, "userdata") != nil {
		t.Fatal("fixture runtime publication failed")
	}
	return base
}

// RequestLog contains only surface counters.
func (f *Fixture) RequestLog() string { return fmt.Sprintf("%+v", f.Counts()) }

func (f *Fixture) CredentialRequests() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.credentialRequests
}

func (f *Fixture) TurnTexts() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.turnTexts)
}

func (f *Fixture) InterruptPayloads() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.interruptPayloads)
}

// SeedQueuedRun appends queued work without recording a dispatch.
func (f *Fixture) SeedQueuedRun(threadID, messageID string, held bool) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := "run-" + strconv.Itoa(len(f.turns)+1)
	f.turns = append(f.turns, turn{threadID: threadID, run: run{id, messageID, "queued", held}})
	return id
}

func (f *Fixture) SetRunState(runID, state string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.turns {
		if f.turns[i].run.ID == runID {
			f.turns[i].run.Status = state
			return true
		}
	}
	return false
}

func (f *Fixture) CleanText(capture string) bool { return CleanText(capture, f.code, f.bearer) }

// CleanText reports whether capture is free of every non-empty secret in each scanned form.
func CleanText(capture string, secrets ...string) bool {
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		for _, encoded := range []string{secret, fmt.Sprintf(`\u%04x%s`, secret[0], secret[1:]),
			url.QueryEscape(secret), fmt.Sprintf("%%%02X%s", secret[0], secret[1:]),
			base64.StdEncoding.EncodeToString([]byte(secret))} {
			if strings.Contains(capture, encoded) {
				return false
			}
		}
	}
	return true
}

func (f *Fixture) LastLaunchMatches(payload []byte) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastLaunch == sha256.Sum256(payload)
}

func (f *Fixture) WriteRuntime(base, variant string) error {
	dir := filepath.Join(base, variant)
	body := fmt.Appendf(nil, `{"version":1,"pid":%d,"origin":%q}`, os.Getpid(), f.server.URL)
	if os.MkdirAll(dir, 0700) != nil || os.WriteFile(filepath.Join(dir, "server-runtime.json"), body, 0600) != nil {
		return errors.New("fixture runtime could not be written")
	}
	return nil
}

func (f *Fixture) action(stage string) Action {
	if f.fault != nil {
		return f.fault(stage)
	}
	return Action{}
}

func writeHTTP(ctx context.Context, w http.ResponseWriter, a Action, body string) {
	if a.Mode == "redirect" {
		w.Header().Set("Location", "/.well-known/t3/environment?redirected")
		a.Status = http.StatusFound
	}
	if a.Mode == "stall" {
		<-ctx.Done()
		return
	}
	if a.Status != 0 {
		w.WriteHeader(a.Status)
	}
	if a.Body != "" {
		body = a.Body
	}
	_, _ = w.Write([]byte(body))
}

func (f *Fixture) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	if len(r.Header.Values("Authorization")) > 0 || (r.Method == "POST" && r.Body != http.NoBody) {
		f.credentialRequests++
	}
	f.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	switch r.Method + " " + r.URL.Path {
	case "GET /.well-known/t3/environment":
		f.mu.Lock()
		f.counts.Descriptor++
		f.mu.Unlock()
		writeHTTP(r.Context(), w, f.action("descriptor"), descriptor)
	case "POST /oauth/token":
		f.exchange(w, r)
	case "GET /ws":
		f.upgrade(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *Fixture) exchange(w http.ResponseWriter, r *http.Request) {
	a := f.action("exchange")
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	err := r.ParseForm()
	form := r.PostForm
	f.mu.Lock()
	f.counts.Exchange++
	ok := err == nil && r.URL.RawQuery == "" && r.Header.Get("Authorization") == "" && len(form) == 5 &&
		form.Get("grant_type") == "urn:ietf:params:oauth:grant-type:token-exchange" &&
		form.Get("subject_token_type") == "urn:t3:params:oauth:token-type:environment-bootstrap" &&
		form.Get("requested_token_type") == accessType && form.Get("scope") == scope &&
		form.Get("subject_token") == f.code && !f.used && a.Mode != "expired"
	for _, v := range form {
		ok = ok && len(v) == 1
	}
	if ok {
		f.used = true
	}
	f.mu.Unlock()
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	writeHTTP(r.Context(), w, a, fmt.Sprintf(`{"access_token":%q,"issued_token_type":%q,"token_type":"Bearer","expires_in":3600,"scope":%q}`, f.bearer, accessType, scope))
}

func (f *Fixture) upgrade(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.counts.Upgrade++
	authorized := f.used && len(r.Header.Values("Authorization")) == 1 &&
		r.Header.Get("Authorization") == "Bearer "+f.bearer && r.Header.Get("Cookie") == ""
	f.mu.Unlock()
	if !authorized {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.URL.RawQuery != "orchestrationProtocol=2" {
		w.WriteHeader(http.StatusUpgradeRequired)
		return
	}
	f.mu.Lock()
	f.counts.Protocol2++
	f.mu.Unlock()
	a := f.action("upgrade")
	if a.Status != 0 || a.Mode == "stall" {
		writeHTTP(r.Context(), w, a, "")
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx := r.Context()
	conn.SetReadLimit(16 << 20)
	typ, data, err := conn.Read(ctx)
	var req struct {
		Type    string `json:"_tag"`
		ID, Tag string
		Headers []json.RawMessage
		Payload json.RawMessage
	}
	if err != nil || typ != websocket.MessageText || json.Unmarshal(data, &req) != nil ||
		req.Type != "Request" || !decimalID.MatchString(req.ID) || req.Headers == nil || len(req.Headers) != 0 {
		return
	}
	exit, fault := f.dispatch(req.Tag, req.Payload)
	switch fault.Mode {
	case "stall":
		<-ctx.Done()
		return
	case "drop":
		return
	case "wrong_id":
		req.ID += "0"
	}
	if fault.Body != "" {
		exit = fault.Body
	}
	if exit != "" {
		_ = conn.Write(ctx, websocket.MessageText, fmt.Appendf(nil, `{"_tag":"Exit","requestId":%q,"exit":%s}`, req.ID, exit))
	}
}

var decimalID = regexp.MustCompile(`^[0-9]+$`)

func success(value string) string { return `{"_tag":"Success","value":` + value + `}` }

func projection(id string, runs ...run) string {
	if runs == nil {
		runs = []run{}
	}
	data, _ := json.Marshal(runs)
	return `{"thread":{"id":` + jsonString(id) + `,"archivedAt":null},"messages":[],"runs":` + string(data) + `}`
}

func jsonString(value string) string {
	b, _ := json.Marshal(value)
	return string(b)
}

func (f *Fixture) dispatch(method string, payload []byte) (string, Action) {
	switch method {
	case "server.getConfig":
		if !bytes.Equal(payload, []byte("{}")) {
			break
		}
		f.mu.Lock()
		f.counts.Config++
		response := cmp.Or(f.providerConfig, config)
		f.mu.Unlock()
		return success(response), f.action("config")
	case "orchestration.getArchivedShellSnapshot":
		f.mu.Lock()
		body, _ := json.Marshal(struct {
			Projects []Project `json:"projects"`
		}{append([]Project{}, f.projects...)})
		f.mu.Unlock()
		return success(string(body)), Action{}
	case "orchestration.launchThread":
		return f.launch(payload)
	case "orchestration.dispatchCommand":
		f.mu.Lock()
		f.counts.Dispatch++
		f.mu.Unlock()
		var command struct{ Type string }
		if json.Unmarshal(payload, &command) == nil && command.Type == "run.interrupt" {
			return f.interrupt(payload)
		}
		if sequence := f.recordTurn(payload); sequence != 0 {
			return success(`{"sequence":` + strconv.Itoa(sequence) + `}`), f.action("dispatch-after-commit")
		}
	case "orchestration.getThreadProjection":
		return f.lookup(payload)
	case "orchestration.forceStopThread":
		return f.forceStop(payload)
	}
	return "", Action{}
}

func (f *Fixture) interrupt(payload []byte) (string, Action) {
	var fields map[string]string
	if json.Unmarshal(payload, &fields) != nil || len(fields) != 4 || fields["type"] != "run.interrupt" ||
		fields["commandId"] == "" || fields["threadId"] == "" || fields["runId"] == "" {
		return "", Action{}
	}
	a := f.action("interrupt")
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts.Interrupt++
	f.interruptPayloads = append(f.interruptPayloads, string(payload))
	for i := range f.turns {
		turn := &f.turns[i]
		if turn.threadID != fields["threadId"] || turn.run.ID != fields["runId"] {
			continue
		}
		state := a.Mode
		switch state {
		case "", "drop", "stall", "wrong_id":
			state = "interrupted"
		}
		turn.run.stop(state)
		f.sequence++
		return success(`{"sequence":` + strconv.Itoa(f.sequence) + `}`), a
	}
	return `{"_tag":"Failure","cause":[{"_tag":"Fail","error":{"_tag":"OrchestrationV2DispatchCommandError","commandId":` +
		jsonString(fields["commandId"]) + `,"commandType":"run.interrupt","message":` +
		jsonString("Run "+fields["runId"]+" is not interruptible.") + `}}]}`, Action{}
}

func (f *Fixture) forceStop(payload []byte) (string, Action) {
	var fields map[string]string
	if json.Unmarshal(payload, &fields) != nil || len(fields) != 2 || fields["threadId"] == "" || fields["runId"] == "" {
		return "", Action{}
	}
	a := f.action("force_stop")
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts.ForceStop++
	for i := len(f.turns) - 1; i >= 0; i-- {
		turn := &f.turns[i]
		// Queued runs have not started and do not supersede the target.
		if turn.threadID != fields["threadId"] || turn.run.Status == "queued" {
			continue
		}
		if turn.run.ID != fields["runId"] {
			break
		}
		outcome := a.Mode
		switch outcome {
		case "", "drop", "stall", "wrong_id":
			turn.run.stop("interrupted")
			outcome = "killed"
		}
		return success(`{"outcome":` + jsonString(outcome) + `,"sharedWithThreadIds":[]}`), a
	}
	return `{"_tag":"Failure","cause":[{"_tag":"Fail","error":{"_tag":"OrchestrationV2ForceStopThreadError","threadId":` +
		jsonString(fields["threadId"]) + `,"reason":"superseded"}}]}`, Action{}
}

func (f *Fixture) recordTurn(payload []byte) int {
	var fields map[string]json.RawMessage
	var attachments []json.RawMessage
	var mode map[string]string
	if json.Unmarshal(payload, &fields) != nil || len(fields) != 9 ||
		json.Unmarshal(fields["attachments"], &attachments) != nil || attachments == nil || len(attachments) != 0 ||
		json.Unmarshal(fields["dispatchMode"], &mode) != nil || len(mode) != 1 || mode["type"] != "start_immediately" {
		return 0
	}
	values := make(map[string]string, 7)
	for _, key := range []string{"type", "commandId", "threadId", "messageId", "text", "createdBy", "creationSource"} {
		var value *string
		if json.Unmarshal(fields[key], &value) != nil || value == nil || *value == "" && key != "text" {
			return 0
		}
		values[key] = *value
	}
	if values["type"] != "message.dispatch" || values["createdBy"] != "user" || values["creationSource"] != "web" {
		return 0
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.turnTexts = append(f.turnTexts, values["text"])
	for _, turn := range f.turns {
		if turn.commandID == values["commandId"] {
			return turn.sequence
		}
	}
	thread := values["threadId"]
	if !f.hasThread(thread) {
		return 0
	}
	f.sequence++
	f.counts.Turns++
	f.turns = append(f.turns, turn{values["commandId"], thread,
		run{"run-" + strconv.Itoa(len(f.turns)+1), values["messageId"], "running", false}, f.sequence})
	return f.sequence
}

func (f *Fixture) launch(payload []byte) (string, Action) {
	var req struct {
		CommandID, ThreadID, ProjectID, Title, RuntimeMode, InteractionMode string
		ModelSelection                                                      struct{ InstanceID, Model string }
		WorkspaceStrategy                                                   struct{ Type string }
	}
	d := json.NewDecoder(bytes.NewReader(payload))
	d.DisallowUnknownFields()
	if d.Decode(&req) != nil || req.CommandID == "" || req.ThreadID == "" || req.ProjectID == "" || req.Title == "" ||
		req.RuntimeMode != "approval-required" || req.InteractionMode != "default" || req.WorkspaceStrategy.Type != "root" ||
		req.ModelSelection.InstanceID == "" || req.ModelSelection.Model == "" {
		return "", Action{}
	}
	f.mu.Lock()
	f.counts.Launch++
	f.lastLaunch = sha256.Sum256(payload)
	f.mu.Unlock()
	if a := f.action("launch-before-commit"); a.Mode != "" || a.Body != "" {
		return "", a
	}

	f.mu.Lock()
	id, replay := f.threads[req.CommandID]
	if !replay {
		id = req.ThreadID
		f.threads[req.CommandID] = id
	}
	f.mu.Unlock()
	return success(`{"threadId":` + jsonString(id) + `,"projection":` + projection(id) + `,"resumed":` + strconv.FormatBool(replay) + `}`), f.action("launch-after-commit")
}

func (f *Fixture) lookup(payload []byte) (string, Action) {
	var req struct{ ThreadID string }
	if json.Unmarshal(payload, &req) != nil || req.ThreadID == "" {
		return "", Action{}
	}
	f.mu.Lock()
	f.counts.Projection++
	found := f.hasThread(req.ThreadID)
	var runs []run
	for _, turn := range f.turns {
		if turn.threadID == req.ThreadID {
			runs = append(runs, turn.run)
		}
	}
	f.mu.Unlock()
	a := f.action("projection")
	if !found || a.Mode == "miss" {
		return `{"_tag":"Failure","cause":[{"_tag":"Fail","error":{"_tag":"OrchestrationV2GetThreadProjectionError","threadId":` +
			jsonString(req.ThreadID) + `,"message":"thread missing"}}]}`, a
	}
	body := projection(req.ThreadID, runs...)
	if a.Mode == "archived" {
		body = strings.Replace(body, `"archivedAt":null`, `"archivedAt":"2026-01-01T00:00:00.000Z"`, 1)
	}
	return success(body), a
}

func (f *Fixture) hasThread(threadID string) bool {
	for _, id := range f.threads {
		if id == threadID {
			return true
		}
	}
	return false
}

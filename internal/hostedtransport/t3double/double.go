//go:build hostedintegration && (linux || darwin)

package t3double

import (
	"bytes"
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
	Mode   string // drop, stall, wrong_id, miss, expired, or redirect
	Status int
	Body   string // Optional override for a response.
}

type Counts struct {
	Descriptor, Exchange, Upgrade, Protocol2, Config, Launch, Projection, Threads int
}

type Fixture struct {
	server       *httptest.Server
	code, bearer string
	fault        func(stage string) Action

	mu         sync.Mutex
	counts     Counts
	used       bool
	threads    map[string]string // command ID to committed thread ID
	lastLaunch [32]byte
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

// RequestLog contains only surface counters. The private oracle retains only a payload digest.
func (f *Fixture) RequestLog() string { return fmt.Sprintf("%+v", f.Counts()) }

// CleanCapture scans a privately rendered test capture and the symbolic request log.
func (f *Fixture) CleanCapture(values ...any) bool {
	return f.CleanText(fmt.Sprintf("%#v", values) + f.RequestLog())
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

func projection(id string) string {
	return `{"thread":{"id":` + jsonString(id) + `},"messages":[],"runs":[]}`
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
		f.mu.Unlock()
		return success(config), f.action("config")
	case "orchestration.launchThread":
		return f.launch(payload)
	case "orchestration.getThreadProjection":
		return f.lookup(payload)
	}
	return "", Action{}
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
	found := false
	for _, id := range f.threads {
		if id == req.ThreadID {
			found = true
			break
		}
	}
	f.mu.Unlock()
	a := f.action("projection")
	if !found || a.Mode == "miss" {
		return `{"_tag":"Failure","cause":[{"_tag":"Fail","error":{"_tag":"OrchestrationV2GetThreadProjectionError","threadId":` +
			jsonString(req.ThreadID) + `,"message":"thread missing"}}]}`, a
	}
	return success(projection(req.ThreadID)), a
}

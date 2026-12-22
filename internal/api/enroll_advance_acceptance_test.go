package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/wake"
)

const enrollPlantedNonce = "example-private-enroll-channel-nonce"

type enrollOutput struct {
	stdout, stderr string
	Code           contract.Code
	Data           struct {
		Boundary, Actor string
		Intent          *core.IntentView
		Session         *string
		Instructions    *struct{ Project, Role, Digest, Quoted string }
		Waited          int     `json:"waited_seconds"`
		Next            *string `json:"next_command"`
	}
	NextStep *struct{ Command string } `json:"next_step"`
}

// String keeps assertion failures self-diagnosing without exposing fixture secrets.
func (o enrollOutput) String() string {
	return fmt.Sprintf("code=%s reply=%s stderr=%s", o.Code, o.stdout, o.stderr)
}

// runEnrollAdvance decodes exactly one JSON document; WP04 reuses this helper.
func runEnrollAdvance(t *testing.T, f *attachAcceptance, conversation string, options ...string) enrollOutput {
	t.Helper()
	return runEnrollAdvanceWithSleeper(t, f, conversation, nil, options...)
}

func runEnrollAdvanceWithSleeper(t *testing.T, f *attachAcceptance, conversation string, sleep func(context.Context, time.Duration) error, options ...string) enrollOutput {
	t.Helper()
	var stdout, stderr bytes.Buffer
	handlers := cli.LocalHandlers(nil, nil, nil, nil, nil, nil)
	if sleep != nil {
		client := cli.NewClient(f.local, f.clock)
		handlers["enroll.advance"] = func(ctx context.Context, opts map[string]string, stdin io.Reader) (contract.Result, error) {
			return client.EnrollAdvance(cli.WithEnrollSleeper(ctx, sleep), opts, stdin)
		}
	}
	args := append([]string{"enroll", "advance", "--conversation", conversation, "--json"}, options...)
	exit := cli.MainWithHandlers(args, nil, &stdout, &stderr, handlers)
	raw := stdout.Bytes()
	var result enrollOutput
	decoder := json.NewDecoder(bytes.NewReader(raw))
	attachMust(t, decoder.Decode(&result))
	var extra any
	if decoder.Decode(&extra) != io.EOF || exit != contract.ExitCode(result.Code) {
		t.Fatal("enroll output was not one document with the matching exit code")
	}
	// S2: every output is scanned against all planted and generated fixture
	// bearers, and a private channel nonce. No host credential files are read.
	result.stdout, result.stderr = stdout.String(), stderr.String()
	assertEnrollSecrets(t, f, result.stdout+result.stderr, enrollPlantedNonce)
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("enroll advance %v: %s", options, result)
		}
	})

	return result
}

func requireEnrollBoundary(t *testing.T, got enrollOutput, boundary string) {
	t.Helper()
	if got.Code != contract.CodeOK || got.Data.Boundary != boundary {
		t.Fatalf("enroll %s, want ok/%s", got, boundary)
	}
}

func publishEnrollRoles(t *testing.T, f *attachAcceptance, worker bool) {
	t.Helper()
	roles := []core.RoleEntry{{Role: "lead", Limit: 2, Capacity: 1, Instructions: "Lead instructions.", Grants: []string{"send", "observe"}}}
	if worker {
		roles = append(roles, core.RoleEntry{Role: "worker", Limit: 4, Capacity: 1, Instructions: "Worker instructions.", Grants: []string{"send", "observe"}})
	}
	export := map[string]any{"schema_version": 1, "source": map[string]string{"name": "spec-kitty", "revision": "2"}, "project": wiringProject, "expiry": attachExpiry, "roles": roles}
	var plan struct {
		Digest string `json:"project_digest"`
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	f.ok(f.post("governance/publish", wiringOperator, "enroll-publish", map[string]any{"export": export, "approved_digest": plan.Digest, "expected_revision": 1}), 200, nil)
}

func TestEnrollAdvanceBoundaries(t *testing.T) {
	t.Run("text_choices_remain_actionable_beside_rerun_without_leaking_digest", func(t *testing.T) {
		// P-1 risk: a rerun command hides agent menus and operator approvals in text mode.
		rerun := "agent-bus enroll advance --conversation " + attachConversation
		handlers := cli.Handlers{"enroll.advance": func(context.Context, map[string]string, io.Reader) (contract.Result, error) {
			return contract.Result{Code: contract.CodeOK, Data: map[string]any{
				"boundary": "approval", "next_command": rerun,
				"instructions": map[string]string{"quoted": "Read these instructions.", "digest": "private-instructions-digest"},
				"choices": []map[string]any{
					{"label": "Choose worker", "approver": "agent", "command": rerun + " --role worker"},
					{"label": "Approve worker", "approver": "operator", "command": "agent-bus project configure --project example --approve-intent example"},
					{"label": "Wait for operator", "approver": "agent", "command": nil},
				},
			}}, nil
		}}
		var stdout, stderr bytes.Buffer
		exit := cli.MainWithHandlers([]string{"enroll", "advance", "--conversation", attachConversation}, nil, &stdout, &stderr, handlers)
		want := "ok: approval\nRead these instructions.\nChoose worker (agent): " + rerun + " --role worker\n" +
			"Approve worker (operator): agent-bus project configure --project example --approve-intent example\n" +
			"Wait for operator (agent)\n" + rerun + "\n"
		if exit != 0 || stdout.String() != want || stderr.Len() != 0 {
			t.Fatal("text output must show each choice with its approver and optional command before the rerun, without the digest")
		}
	})
	t.Run("a_lead_is_never_auto_selected", func(t *testing.T) {
		f := newAttachAcceptance(t)
		publishEnrollRoles(t, f, true)
		got := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, got, "acknowledgement")
		if got.Data.Instructions.Role != "worker" {
			t.Fatalf("automatic enrollment took a privileged role: %s", got)
		}
	})
	t.Run("b_explicit_lead_is_required_and_works", func(t *testing.T) {
		f := newAttachAcceptance(t)
		publishEnrollRoles(t, f, false)
		requireEnrollBoundary(t, runEnrollAdvance(t, f, attachConversation), "role")
		got := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireEnrollBoundary(t, got, "acknowledgement")
		if got.Data.Instructions.Role != "lead" {
			t.Fatalf("explicit lead was ignored: %s", got)
		}
	})
	t.Run("c_wait_is_bounded_and_never_self_approves", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, 4, true)
		before := requestCount(f)
		sleep := func(ctx context.Context, d time.Duration) error {
			if d != time.Second {
				t.Fatalf("poll spacing=%s", d)
			}
			step := f.clock.step.Add(1)
			if step == 10 {
				state, err := f.local.ReadConversation(attachConversation)
				attachMust(t, err)
				f.approve(state.Intent)
			}
			if step > 30 {
				t.Fatal("wait exceeded deadline")
			}
			return ctx.Err()
		}
		got := runEnrollAdvanceWithSleeper(t, f, attachConversation, sleep, "--wait", "30")
		requireEnrollBoundary(t, got, "acknowledgement")
		if got.Data.Waited != 10 {
			t.Fatalf("waited=%d, want 10", got.Data.Waited)
		}
		polls := 0
		for _, r := range requestWindow(f, before) {
			if r.path == "/v1/project/configure" || r.path == "/v1/session/cancel" {
				t.Fatal("enrollment attempted an operator action")
			}
			if r.path == "/v1/session/join" && r.body.Pin != "" && r.body.Project == "" {
				polls++
			}
		}
		if polls != 10 {
			t.Fatalf("pinned polls=%d, want 10", polls)
		}
	})
	t.Run("d_unseen_policy_is_not_acknowledged", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, 4, false)
		first := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, first, "acknowledgement")
		before := requestCount(f)
		mismatch := runEnrollAdvance(t, f, attachConversation, "--digest", strings.Repeat("0", 64))
		if mismatch.Code != contract.CodeAcknowledgementRequired {
			t.Fatalf("different digest accepted: %s", mismatch)
		}
		for _, r := range requestWindow(f, before) {
			if r.path == acknowledgePath {
				t.Fatal("acknowledged a mismatched digest")
			}
		}
		// The fixture intercept runs after dispatch but before delivering the
		// read reply: publish after the CLI's read and before its acknowledge.
		changed := false
		newDigest := ""
		f.intercept = func(w http.ResponseWriter, r *http.Request, record attachRequest) bool {
			if record.path != "/v1/session/join" || record.data.Intent.State != "awaiting_acknowledgement" || changed {
				return false
			}
			changed = true
			newDigest = f.publishRole(2, 4, false)
			return false
		}
		before = requestCount(f)
		got := runEnrollAdvance(t, f, attachConversation, "--digest", first.Data.Instructions.Digest)
		if got.Code != contract.CodeAcknowledgementRequired || got.Data.Instructions == nil || got.Data.Instructions.Digest != newDigest {
			t.Fatalf("policy race did not show the replacement instructions: %s", got)
		}
		window := requestWindow(f, before)
		if len(window) != 3 || window[0].path != "/v1/session/join" || window[1].path != acknowledgePath || window[1].code != contract.CodeChoiceRequired || window[2].path != "/v1/session/join" || window[2].body.Pin == "" {
			t.Fatal("policy race must send one acknowledgement and exactly one pinned reread")
		}
	})
	t.Run("e_three_commands_reach_fresh_readiness", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, 4, false)
		shown := runEnrollAdvance(t, f, attachConversation) // A1
		requireEnrollBoundary(t, shown, "acknowledgement")
		joined := runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest) // A6
		requireEnrollBoundary(t, joined, "channel")
		p := f.start()
		challenge := p.notification("", "", "Confirm this wake channel by running:")
		var stdout, stderr bytes.Buffer
		if wake.Main([]string{"attach", "--conversation", attachConversation, "--channel-nonce", challenge.Params.Meta.Nonce}, nil, &stdout, &stderr) != 0 {
			t.Fatal("A7 confirmation failed")
		}
		if bytes.Contains(stdout.Bytes(), []byte(challenge.Params.Meta.Nonce)) || bytes.Contains(stderr.Bytes(), []byte(challenge.Params.Meta.Nonce)) {
			t.Fatal("confirmation echoed its nonce")
		}
		p.assertReady(p.first, p.readinessCutoff(time.Now()), *joined.Data.Session, enrollSessionHash(t, f, attachConversation))
		before := requestCount(f)
		ready := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, ready, "ready") // verification read, not a step needed to become ready
		assertEnrollSecrets(t, f, shown.stdout+shown.stderr+joined.stdout+joined.stderr+ready.stdout+ready.stderr, challenge.Params.Meta.Nonce)
		for _, r := range requestWindow(f, before) {
			if r.path == "/v1/session/join" {
				t.Fatal("enrollment rejoined an existing session")
			}
		}
	})
	t.Run("f_two_conversations_keep_membership_and_wakes_separate", testEnrollIsolation)
	t.Run("g_secret_scanner_has_a_positive_control", func(t *testing.T) {
		f := newAttachAcceptance(t)
		attachMust(t, f.local.WriteNonce(attachConversation, enrollPlantedNonce))
		f.publishRole(1, 4, false)
		runEnrollAdvance(t, f, attachConversation)
		raw, err := os.ReadFile(filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json"))
		attachMust(t, err)
		if !bytes.Contains(raw, []byte(wiringBase)) {
			t.Fatal("secret scanner positive control failed")
		}
		var store struct{ Pending []struct{ Bearer string } }
		attachMust(t, json.Unmarshal(raw, &store))
		var stdout, stderr bytes.Buffer
		cli.MainWithHandlers([]string{"enroll", "advance", "--conversation", attachConversation}, nil, &stdout, &stderr, cli.LocalHandlers(nil, nil, nil, nil, nil, nil))
		for _, p := range store.Pending {
			if p.Bearer != "" && (bytes.Contains(stdout.Bytes(), []byte(p.Bearer)) || bytes.Contains(stderr.Bytes(), []byte(p.Bearer))) {
				t.Fatal("human output leaked a prospective bearer")
			}
		}
	})
	t.Run("h_wrong_scope_is_refused_without_a_request", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, 4, false)
		shown := runEnrollAdvance(t, f, attachConversation)
		check := func() {
			before := requestCount(f)
			got := runEnrollAdvance(t, f, attachConversation, "--project", wiringProject, "--role", "lead")
			if got.Code != contract.CodeStateConflict || got.NextStep == nil || got.NextStep.Command != "agent-bus enroll advance --conversation "+attachConversation || requestCount(f) != before {
				t.Fatalf("wrong scope was accepted or sent a request: %s", got)
			}
		}
		check() // scoped pending entry
		requireEnrollBoundary(t, runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest), "channel")
		check() // existing session
	})
	t.Run("i_expired_acknowledgement_preserves_lead_scope_on_restart", func(t *testing.T) {
		// Risk: copying acknowledgement flags loses the explicitly chosen lead role.
		f := newAttachAcceptance(t)
		publishEnrollRoles(t, f, false)
		options := []string{"--project", wiringProject, "--role", "lead"}
		first := runEnrollAdvance(t, f, attachConversation, options...)
		requireEnrollBoundary(t, first, "acknowledgement")
		f.clock.step.Add(int64(attachExpiry.JoinIntentSeconds + 1))
		attachMust(t, f.h.app.Sweeper.Sweep(f.clock.Now()))
		ended := runEnrollAdvance(t, f, attachConversation, "--digest", first.Data.Instructions.Digest, "--wait", "30")
		requireEnrollBoundary(t, ended, "restart")
		command := "agent-bus enroll advance --conversation " + attachConversation + " --project " + wiringProject + " --role lead --wait 30"
		if ended.Data.Actor != "agent" || ended.Data.Intent == nil || ended.Data.Intent.State != "expired" || ended.Data.Next == nil || *ended.Data.Next != command {
			t.Fatalf("expired acknowledgement did not preserve the ended intent's scope without its digest: %s", ended)
		}
		state, err := f.local.ReadConversation(attachConversation)
		attachMust(t, err)
		if state.Pending {
			t.Fatal("expired pending entry still blocks a fresh join")
		}
		fresh := runEnrollAdvance(t, f, attachConversation, options...)
		requireEnrollBoundary(t, fresh, "acknowledgement")
		if fresh.Data.Intent.ID == first.Data.Intent.ID {
			t.Fatalf("restart reused the expired intent: %s", fresh)
		}
	})

	t.Run("j_session_join_after_expiry_is_not_trapped_by_stale_pending", func(t *testing.T) {
		// Risk: shared terminal cleanup leaves session join stuck on an expired candidate.
		f := newAttachAcceptance(t)
		f.publishRole(1, 4, false)
		scope := &cli.JoinScope{Project: wiringProject, Role: "worker"}
		first, err := f.client.Join(t.Context(), attachConversation, scope)
		attachMust(t, err)
		var initial attachResult
		attachMust(t, json.Unmarshal(first.Data, &initial))
		if first.Code != contract.CodeOK || initial.Intent.State != "awaiting_acknowledgement" {
			t.Fatalf("initial join: code=%s data=%s", first.Code, first.Data)
		}
		f.clock.step.Add(int64(attachExpiry.JoinIntentSeconds + 1))
		attachMust(t, f.h.app.Sweeper.Sweep(f.clock.Now()))
		request, err := cli.AttachPollRequest(attachConversation, initial.Intent.ID)
		attachMust(t, err)
		expired, err := f.client.Call(t.Context(), request)
		attachMust(t, err)
		var terminal attachResult
		attachMust(t, json.Unmarshal(expired.Data, &terminal))
		if terminal.Intent.State != "expired" {
			t.Fatalf("expired join: code=%s data=%s", expired.Code, expired.Data)
		}
		state, err := f.local.ReadConversation(attachConversation)
		attachMust(t, err)
		if state.Pending {
			t.Fatalf("expired session join still has a pending candidate: code=%s data=%s", expired.Code, expired.Data)
		}
		fresh, err := f.client.Join(t.Context(), attachConversation, scope)
		attachMust(t, err)
		var next attachResult
		attachMust(t, json.Unmarshal(fresh.Data, &next))
		if fresh.Code != contract.CodeOK || next.Intent.State != "awaiting_acknowledgement" || next.Intent.ID == initial.Intent.ID {
			t.Fatalf("fresh session join: code=%s data=%s", fresh.Code, fresh.Data)
		}
	})

}

// newEnrollIsolationFixture writes no response_timeout_seconds, so the client
// and every wait budget use the product default.
func newEnrollIsolationFixture(t *testing.T) *attachAcceptance {
	t.Helper()
	return newAttachAcceptanceWithTimeout(t, 0, nil)
}

func TestEnrollIsolationUsesDefaultResponseTimeout(t *testing.T) {
	f := newEnrollIsolationFixture(t)
	raw, err := os.ReadFile(f.local.ConfigFile())
	attachMust(t, err)
	var written map[string]json.RawMessage
	attachMust(t, json.Unmarshal(raw, &written))
	if override, ok := written["response_timeout_seconds"]; ok {
		t.Errorf("isolation fixture config sets response_timeout_seconds=%s", override)
	}
	cfg, err := f.local.ReadConfig()
	attachMust(t, err)
	// One budget each for dial/TLS, write and response read.
	effective := time.Duration(cfg.ResponseTimeoutSeconds) * time.Second
	if f.responseTimeoutSeconds != cfg.ResponseTimeoutSeconds || f.transportBudget() != 3*effective {
		t.Errorf("isolation fixture budgets use %ds (transport budget %s), effective response timeout is %s",
			f.responseTimeoutSeconds, f.transportBudget(), effective)
	}
}

func testEnrollIsolation(t *testing.T) {
	f := newEnrollIsolationFixture(t)
	publishEnrollRoles(t, f, true)
	sessions := map[string]string{}
	digests := map[string]string{}
	for _, role := range []string{"lead", "worker"} {
		conversation := "enroll-" + role
		shown := runEnrollAdvance(t, f, conversation, "--role", role)
		requireEnrollBoundary(t, shown, "acknowledgement")
		joined := runEnrollAdvance(t, f, conversation, "--digest", shown.Data.Instructions.Digest)
		requireEnrollBoundary(t, joined, "channel")
		sessions[role] = *joined.Data.Session
		digests[role] = shown.Data.Instructions.Digest
		reply, err := f.client.Call(t.Context(), cli.Request{Operation: "wake.status", Conversation: conversation})
		attachMust(t, err)
		if reply.Code != contract.CodeOK || !bytes.Contains(reply.Data, []byte(sessions[role])) {
			t.Fatalf("wake status lost conversation binding: code=%s data=%s", reply.Code, reply.Data)
		}
		reply, err = f.client.Call(t.Context(), cli.Request{Operation: "governance.status", Conversation: conversation})
		attachMust(t, err)
		var status struct {
			Sessions []struct{ Session, Standing string }
		}
		attachMust(t, json.Unmarshal(reply.Data, &status))
		current := false
		for _, session := range status.Sessions {
			if session.Session == sessions[role] && session.Standing == "current" {
				current = true
			}
		}
		if reply.Code != contract.CodeOK || !current {
			t.Fatalf("governance status lost acknowledgement binding: code=%s data=%s", reply.Code, reply.Data)
		}
	}
	if sessions["lead"] == sessions["worker"] || digests["lead"] == digests["worker"] {
		t.Fatal("two roles shared a session or acknowledgement")
	}
	// Delivery on live per-conversation channels is checked below, using a
	// request barrier rather than a sleep to observe both channels after send.
	testEnrollWakeIsolation(t, f, sessions)
}

func assertEnrollSecrets(t *testing.T, f *attachAcceptance, output string, nonces ...string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json"))
	attachMust(t, err)
	var store struct {
		Base     struct{ Bearer string }
		Sessions []struct{ Bearer string }
		Pending  []struct{ Bearer string }
	}
	attachMust(t, json.Unmarshal(raw, &store))
	secrets := append([]string{wiringBase, store.Base.Bearer}, nonces...)
	for _, s := range store.Sessions {
		secrets = append(secrets, s.Bearer)
	}
	for _, p := range store.Pending {
		secrets = append(secrets, p.Bearer)
	}
	for _, secret := range secrets {
		if secret != "" && strings.Contains(output, secret) {
			t.Fatal("output leaked fixture secret material")
		}
	}
}

func enrollSessionHash(t *testing.T, f *attachAcceptance, conversation string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json"))
	attachMust(t, err)
	var store struct {
		Sessions []struct {
			Conversation string `json:"conversation_ref"`
			Bearer       string
		}
	}
	attachMust(t, json.Unmarshal(raw, &store))
	for _, s := range store.Sessions {
		if s.Conversation == conversation {
			return wiringHash(s.Bearer)
		}
	}
	t.Fatal("fixture session bearer missing")
	return ""
}

type enrollChannel struct {
	*runningAttach
	deliveries []string // guarded by f.mu, as are runningAttach.messages
}

// startEnrollChannel uses the shared runningAttach recorder/await helpers with
// a different conversation, retaining delivery metadata for the isolation row.
func startEnrollChannel(t *testing.T, f *attachAcceptance, conversation string) *enrollChannel {
	t.Helper()
	input, stdin := io.Pipe()
	stdout, output := io.Pipe()
	p := &runningAttach{f: f, input: stdin, exited: make(chan struct{}), drained: make(chan struct{})}
	ch := &enrollChannel{runningAttach: p}
	p.first = requestCount(f)
	go func() {
		p.code = wake.MainWithTiming([]string{"attach", "--conversation", conversation}, input, output, p, wake.AttachTiming{Now: f.clock.Now})
		_ = output.Close()
		close(p.exited)
	}()
	go func() {
		defer close(p.drained)
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			var msg attachMessage
			var meta struct {
				Params struct{ Meta struct{ Deliveries string } }
			}
			if json.Unmarshal(scanner.Bytes(), &msg) != nil || json.Unmarshal(scanner.Bytes(), &meta) != nil {
				t.Error("invalid attach output")
				continue
			}
			f.mu.Lock()
			p.messages = append(p.messages, msg)
			if meta.Params.Meta.Deliveries != "" {
				ch.deliveries = append(ch.deliveries, strings.Split(meta.Params.Meta.Deliveries, ",")...)
			}
			f.mu.Unlock()
			f.signal()
		}
		if err := scanner.Err(); err != nil {
			t.Error(err)
		}
	}()
	p.stop = sync.OnceFunc(func() {
		_ = stdin.Close()
		defer stdout.Close()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), f.transportBudget())
		defer cancel()
		for _, done := range []<-chan struct{}{p.exited, p.drained} {
			select {
			case <-done:
			case <-ctx.Done():
				t.Error("timed out draining enrollment channel")
				return
			}
		}
		if p.code != 0 {
			t.Error("enrollment channel exited unsuccessfully")
		}
	})
	t.Cleanup(p.stop)
	p.send(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	p.await("MCP initialize", func() bool { return len(p.messages) > 0 && string(p.messages[0].ID) == "1" })
	p.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	return ch
}

func testEnrollWakeIsolation(t *testing.T, f *attachAcceptance, sessions map[string]string) {
	t.Helper()
	channels := map[string]*enrollChannel{}
	// D103: every refresh carries the project's expiry and the client caches
	// it, so each channel's distinct interval is served on its refresh.
	intervals := map[string]int{}
	for i, role := range []string{"lead", "worker"} {
		intervals[enrollSessionHash(t, f, "enroll-"+role)] = attachExpiry.ObservationIntervalSeconds + i
	}
	f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
		interval, ok := intervals[record.bearerHash]
		if record.path != "/v1/session/refresh" || record.code != contract.CodeOK || !ok {
			return false
		}
		var envelope, data map[string]json.RawMessage
		var expiry map[string]any
		attachMust(t, json.Unmarshal(record.response, &envelope))
		attachMust(t, json.Unmarshal(envelope["data"], &data))
		attachMust(t, json.Unmarshal(data["expiry"], &expiry))
		expiry["observation_interval_seconds"] = interval
		var err error
		data["expiry"], err = json.Marshal(expiry)
		attachMust(t, err)
		envelope["data"], err = json.Marshal(data)
		attachMust(t, err)
		body, err := json.Marshal(envelope)
		attachMust(t, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(record.status)
		_, _ = w.Write(body)
		return true
	}
	for i, role := range []string{"lead", "worker"} {
		conversation := "enroll-" + role
		// Risk: the other live channel's periodic report can win the shared-log
		// race. Distinct intervals identify the sender independently of its
		// bearer, so a wrong-bearer first report still fails assertReady.
		policy := attachExpiry
		policy.ObservationIntervalSeconds += i
		attachMust(t, f.local.WritePolicy(conversation, policy))
		ch := startEnrollChannel(t, f, conversation)
		ch.readinessInterval = policy.ObservationIntervalSeconds
		channels[role] = ch
		challenge := ch.notification("", "", "Confirm this wake channel by running:")
		var stdout, stderr bytes.Buffer
		if wake.Main([]string{"attach", "--conversation", conversation, "--channel-nonce", challenge.Params.Meta.Nonce}, nil, &stdout, &stderr) != 0 {
			t.Fatal("channel confirmation failed")
		}
		assertEnrollSecrets(t, f, stdout.String()+stderr.String(), challenge.Params.Meta.Nonce)
		ch.assertReady(ch.first, ch.readinessCutoff(time.Now()), sessions[role], enrollSessionHash(t, f, conversation))
	}
	ids := map[string]string{}
	for _, role := range []string{"lead", "worker"} {
		sender := "worker"
		if role == "worker" {
			sender = "lead"
		}
		body, err := json.Marshal(map[string]any{"schema_version": 1, "project": wiringProject, "session": sessions[sender], "kind": "question", "body": "Example isolated wake.", "to": []string{sessions[role]}})
		attachMust(t, err)
		const operation = "message.send"
		started := time.Now()
		reply, err := f.client.Call(t.Context(), cli.Request{Operation: operation, Conversation: "enroll-" + sender, Body: body})
		attachMust(t, err)
		if reply.Code != contract.CodeOK {
			t.Fatalf("send returned %s: operation=%s elapsed=%s response_timeout=%ds",
				reply.Code, operation, time.Since(started), f.responseTimeoutSeconds)
		}
		var sent struct{ Deliveries []struct{ ID string } }
		attachMust(t, json.Unmarshal(reply.Data, &sent))
		if len(sent.Deliveries) != 1 {
			t.Fatal("targeted send created unexpected deliveries")
		}
		ids[role] = sent.Deliveries[0].ID
	}
	for _, role := range []string{"lead", "worker"} {
		ch := channels[role]
		ch.await("own delivery notification", func() bool {
			for _, id := range ch.deliveries {
				if id == ids[role] {
					return true
				}
			}
			return false
		})
	}
	for _, ch := range channels {
		ch.stop()
	}
	for role, ch := range channels {
		for _, id := range ch.deliveries {
			for other, otherID := range ids {
				if other != role && id == otherID {
					t.Fatal("wake crossed conversation channels")
				}
			}
		}
		// Channel prompts deliberately carry private nonces. Enroll output must not.
		for _, msg := range ch.messages {
			if msg.Method == launcher.ClaudeChannelMethod && msg.Params.Meta.Nonce != "" {
				got := runEnrollAdvance(t, f, "enroll-"+role)
				assertEnrollSecrets(t, f, got.stdout+got.stderr, msg.Params.Meta.Nonce)
			}
		}
	}
}

func TestEnrollReadinessKeepsFirstChannelReport(t *testing.T) {
	// Risk: filtering interleaved reports by bearer masks a channel's first
	// wrong-bearer report when a later report uses the correct bearer.
	f := &attachAcceptance{wiringFixture: wiringFixture{t: t}}
	for i, interval := range []int{1, 2, 2} {
		report := attachRequest{path: observationPath, bearerHash: "wrong", completedAt: time.Now()}
		report.body.Subject, report.body.Interval = "wake_readiness", interval
		if i == 2 {
			report.bearerHash = "correct"
		}
		f.requests = append(f.requests, report)
	}
	p := &runningAttach{f: f, readinessInterval: 2}
	cutoff := time.Now().Add(time.Second)
	if got := p.firstReadiness(0, cutoff); got.body.Interval != 2 || got.bearerHash != "wrong" {
		t.Fatal("interleaved or later correct-bearer report masked the first channel report")
	}
	p.readinessInterval = 0
	if got := p.firstReadiness(0, cutoff); got.body.Interval != 1 {
		t.Fatal("single-channel lookup no longer selects the first report")
	}
}

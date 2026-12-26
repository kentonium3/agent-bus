package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/kentonium3/agent-bus/internal/governance"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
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
		Choices         []struct {
			Number   int
			Label    string
			Command  *string
			Approver string
		}
		Waits     []struct{ Message string }
		FullRoles *[]struct {
			Project, Role, Message, Command, Approver string
			Limit, Holders                            int
		} `json:"full_roles"`
	}
	NextStep *struct{ Command string } `json:"next_step"`
	Warnings []struct {
		Code             contract.Code
		Message, Command string
	}
}

// String keeps assertion failures self-diagnosing without exposing fixture secrets.
func (o enrollOutput) String() string {
	return fmt.Sprintf("code=%s reply=%s stderr=%s", o.Code, o.stdout, o.stderr)
}

// runFirstEnroll is a first call that names only its project. Risk (FR-010,
// D134): a call that names nothing is asked for the project and joins
// nothing, so a fixture that needs the first call's worker default (D107,
// D133) names the project, and that default must still act.
func runFirstEnroll(t *testing.T, f *attachAcceptance) enrollOutput {
	t.Helper()
	return runEnrollAdvance(t, f, attachConversation, "--project", wiringProject)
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
	roles := []governance.PolicyRole{{Role: "lead", Instructions: "Lead instructions.", Grants: []string{"send", "observe"}}}
	if worker {
		roles = append(roles, governance.PolicyRole{Role: "worker", Instructions: "Worker instructions.", Grants: []string{"send", "observe"}})
	}
	export := map[string]any{"schema_version": 3, "source": map[string]string{"name": "spec-kitty", "revision": "2"}, "project": wiringProject, "roles": roles}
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
		// D134: no approver tag; the operator's command says who runs it, and an
		// entry without a command is a status line.
		want := "ok: approval\nRead these instructions.\nChoose worker: " + rerun + " --role worker\n" +
			"Approve worker: agent-bus project configure --project example --approve-intent example\nThe operator runs this with `!`.\n" +
			"Wait for operator\n" + rerun + "\n"
		if exit != 0 || stdout.String() != want || stderr.Len() != 0 {
			t.Fatalf("text output must show each choice with its command, and who runs an operator's, before the rerun, without the digest:\n%s", stdout.String())
		}
	})
	t.Run("a_lead_is_never_auto_selected", func(t *testing.T) {
		f := newAttachAcceptance(t)
		publishEnrollRoles(t, f, true)
		got := runFirstEnroll(t, f)
		// D133: while the lead is vacant nothing is defaulted. The role choice
		// lists lead first, as a command that names it, and no join is sent.
		requireRoleQuestion(t, got)
		base := "agent-bus enroll advance --conversation " + attachConversation + " --project " + wiringProject + " --role "
		if c := got.Data.Choices; len(c) != 2 || c[0].Label != "Lead "+wiringProject+" (vacant)" || *c[0].Command != base+"lead" ||
			c[1].Label != "Join "+wiringProject+" as worker" || *c[1].Command != base+"worker" || len(got.Data.Waits) != 1 {
			t.Fatalf("the role choice does not offer the vacant lead first: %s", got)
		}
		state, err := f.local.ReadConversation(attachConversation)
		attachMust(t, err)
		for _, r := range requestWindow(f, 0) {
			if r.path == "/v1/session/join" && r.body.Role != "" || state.Session != "" {
				t.Fatalf("automatic enrollment took a role: %s", got)
			}
		}
	})
	t.Run("b_explicit_lead_is_required_and_works", func(t *testing.T) {
		f := newAttachAcceptance(t)
		publishEnrollRoles(t, f, false)
		requireEnrollBoundary(t, runFirstEnroll(t, f), "role")
		got := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireEnrollBoundary(t, got, "acknowledgement")
		if got.Data.Instructions.Role != "lead" {
			t.Fatalf("explicit lead was ignored: %s", got)
		}
	})
	t.Run("c_wait_is_bounded_and_never_self_approves", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, true)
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
		got := runEnrollAdvanceWithSleeper(t, f, attachConversation, sleep, "--project", wiringProject, "--wait", "30")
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
	t.Run("c2_the_approval_wait_is_a_status_entry", func(t *testing.T) {
		// Risk (post-merge review F5, D134): the server's "Wait for approval"
		// entry, which has no command and is the agent's, is dropped with the
		// agent's commands, so neither the run nor the form says it waits; or
		// it comes back as a choice. It is a wait, and the only choice is the
		// operator's approval.
		f := newAttachAcceptance(t)
		f.publishRole(1, true)
		got := runFirstEnroll(t, f)
		requireEnrollBoundary(t, got, "approval")
		if w, c := got.Data.Waits, got.Data.Choices; len(w) != 1 || w[0].Message != "Wait for approval" || len(c) != 1 || c[0].Command == nil ||
			c[0].Approver != "operator" || strings.Contains(got.stdout, `"number"`) {
			t.Fatalf("the approval boundary must carry the wait as an unnumbered status entry beside the operator's one choice: %s", got)
		}
		var stdout, stderr bytes.Buffer
		cli.MainWithHandlers([]string{"enroll", "advance", "--conversation", attachConversation}, nil, &stdout, &stderr, cli.LocalHandlers(nil, nil, nil, nil, nil, nil))
		if !strings.Contains(stdout.String(), "\nWait for approval\n") {
			t.Fatalf("the text output has no status line for the wait:\n%s", stdout.String())
		}
	})
	t.Run("d_unseen_policy_is_not_acknowledged", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, false)
		first := runFirstEnroll(t, f)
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
			newDigest = f.publishRole(2, false)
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
		f.publishRole(1, false)
		shown := runFirstEnroll(t, f) // A1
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
		f.publishRole(1, false)
		runFirstEnroll(t, f)
		raw, err := platform.ReadFile(filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json"))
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
		// Risk (R2-3): asking for lead while a worker join is pending gets one
		// command that continues as worker, or starts a join. With nothing
		// remembered the saved scope may be an offer, so the run reads the
		// pending intent once (review round 3) and sends nothing else.
		f := newAttachAcceptance(t)
		f.publishRole(1, false)
		shown := runFirstEnroll(t, f)
		before := requestCount(f)
		got := runEnrollAdvance(t, f, attachConversation, "--project", wiringProject, "--role", "lead")
		keep := "agent-bus enroll advance --conversation " + attachConversation + " --project " + wiringProject + " --role worker"
		cancel := "agent-bus session cancel --intent " + shown.Data.Intent.ID
		for _, r := range requestWindow(f, before) {
			if r.path != "/v1/session/join" || r.body.Pin != shown.Data.Intent.ID || r.body.Role != "" {
				t.Fatalf("a conflicting scope sent more than a read of the pending intent: %s %q", r.path, r.body.Role)
			}
		}
		if got.Code != contract.CodeStateConflict || got.NextStep == nil || got.NextStep.Command != "" || requestCount(f) > before+1 ||
			len(got.Data.Choices) != 2 || got.Data.Choices[0].Number != 1 || got.Data.Choices[1].Number != 2 ||
			got.Data.Choices[0].Command == nil || *got.Data.Choices[0].Command != keep || !strings.Contains(got.Data.Choices[0].Label, "worker") ||
			got.Data.Choices[1].Command == nil || *got.Data.Choices[1].Command != cancel {
			t.Fatalf("a conflicting scope must refuse with continue and cancel choices, no command and no new join: %s", got)
		}
		// The agent named lead last, so only the continue command, which names worker, finishes the worker join.
		requireEnrollBoundary(t, runBusCommand(t, f, keep+" --digest "+shown.Data.Instructions.Digest), "channel")
		before = requestCount(f)
		got = runEnrollAdvance(t, f, attachConversation, "--project", wiringProject, "--role", "lead")
		if got.Code != contract.CodeStateConflict || got.NextStep == nil || got.NextStep.Command != "" || len(got.Data.Choices) != 0 || requestCount(f) != before {
			t.Fatalf("a live session in another role must refuse with no command and no request: %s", got)
		}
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
		f.publishRole(1, false)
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
	raw, err := platform.ReadFile(filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json"))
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
	raw, err := platform.ReadFile(filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json"))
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

// publishKeptRoles publishes a one-slot lead and a four-slot worker.
func publishKeptRoles(t *testing.T, f *attachAcceptance, previous int) {
	t.Helper()
	publishLeadAndWorker(t, f, previous, 4)
}

func publishLeadAndWorker(t *testing.T, f *attachAcceptance, previous, workers int) {
	t.Helper()
	publishLeadAndWorkerApproval(t, f, previous, workers, false)
}

func publishLeadAndWorkerApproval(t *testing.T, f *attachAcceptance, previous, workers int, approval bool) {
	t.Helper()
	roles := []core.RoleEntry{
		{Role: "lead", Limit: 1, Capacity: 1, Instructions: fmt.Sprintf("Lead instructions %d.", previous), Grants: []string{"send", "observe"}},
		{Role: "worker", Limit: workers, Capacity: 1, NeedsApproval: approval, Instructions: fmt.Sprintf("Worker instructions %d.", previous), Grants: []string{"send", "observe"}},
	}
	export := f.settingsExport(previous, roles...)
	var plan struct {
		Digest string `json:"project_digest"`
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	f.ok(f.post("governance/publish", wiringOperator, fmt.Sprintf("kept-publish-%d", previous), map[string]any{"export": export, "approved_digest": plan.Digest, "expected_revision": previous}), 200, nil)
}

// runBusCommand runs one command line exactly as the bus printed it, through
// the real parser and the fixture's shared local store (NFR-001).
func runBusCommand(t *testing.T, f *attachAcceptance, command string) enrollOutput {
	t.Helper()
	args := strings.Fields(command)
	if len(args) < 3 || args[0] != "agent-bus" {
		t.Fatalf("not a bus command: %q", command)
	}
	if args[1] == "enroll" {
		if len(args) < 5 || args[2] != "advance" || args[3] != "--conversation" {
			t.Fatalf("unexpected enrol command: %q", command)
		}
		return runEnrollAdvance(t, f, args[4], args[5:]...)
	}
	var stdout, stderr bytes.Buffer
	cli.MainWithHandlers(append(args[1:], "--json"), nil, &stdout, &stderr, cli.LocalHandlers(nil, nil, nil, nil, nil, nil))
	var reply struct{ Code contract.Code }
	attachMust(t, json.Unmarshal(stdout.Bytes(), &reply))
	return enrollOutput{Code: reply.Code, stdout: stdout.String(), stderr: stderr.String()}
}

func requireBusOK(t *testing.T, f *attachAcceptance, command string) {
	t.Helper()
	if got := runBusCommand(t, f, command); got.Code != contract.CodeOK {
		t.Fatalf("%q: %s", command, got)
	}
}

// holdLead takes the only lead slot with another conversation.
func holdLead(t *testing.T, f *attachAcceptance, conversation string) {
	t.Helper()
	shown := runEnrollAdvance(t, f, conversation, "--role", "lead")
	requireEnrollBoundary(t, shown, "acknowledgement")
	requireEnrollBoundary(t, runBusCommand(t, f, *shown.Data.Next), "channel")
}

// whileLeadHeld runs first while another conversation holds the only lead
// slot, and then frees the slot. A call in first that names no role defaults
// to worker, which it does only while the lead is not vacant (D133).
func whileLeadHeld(t *testing.T, f *attachAcceptance, first func()) {
	t.Helper()
	holdLead(t, f, "enroll-lead")
	first()
	requireBusOK(t, f, "agent-bus session leave --conversation enroll-lead")
}

// requireLeadFull asserts the role choice, with the reason lead is unavailable.
func requireLeadFull(t *testing.T, got enrollOutput) string {
	t.Helper()
	requireEnrollBoundary(t, got, "role")
	full := got.Data.FullRoles
	if full == nil || len(*full) != 1 || (*full)[0].Role != "lead" || (*full)[0].Holders != 1 || got.Data.Next == nil {
		t.Fatalf("the role choice did not say that lead is full: %s", got)
	}
	// Risk (review 1): a listed choice starts a join in a role the caller did not ask for.
	for _, choice := range got.Data.Choices {
		if choice.Command != nil {
			t.Fatalf("a choice beside the full requested role starts another join: %s", got)
		}
	}
	return *got.Data.Next
}

// finishAsLead frees the lead slot, follows the bus's command, and asserts
// SC-004: no worker join was ever requested and the conversation is the lead.
func finishAsLead(t *testing.T, f *attachAcceptance, holder, next string) {
	t.Helper()
	requireBusOK(t, f, "agent-bus session leave --conversation "+holder)
	shown := runBusCommand(t, f, next)
	requireEnrollBoundary(t, shown, "acknowledgement")
	if shown.Data.Instructions.Role != "lead" {
		t.Fatalf("the freed slot was not joined as lead: %s", shown)
	}
	requireEnrollBoundary(t, runBusCommand(t, f, *shown.Data.Next), "channel")
	for _, r := range requestWindow(f, 0) {
		if r.path == "/v1/session/join" && r.body.Role == "worker" {
			t.Fatal("a worker join was requested for an agent that asked for lead")
		}
	}
	state, err := f.local.ReadConversation(attachConversation)
	attachMust(t, err)
	live := 0
	attachMust(t, f.store.View(func(tx *storage.Tx) error {
		summary, err := f.h.app.Membership.Summary(tx)
		live = summary.Idle + summary.Working + summary.Gone
		return err
	}))
	if state.Session == "" || state.Role != "lead" || live != 1 {
		t.Fatalf("want exactly one lead session, got role %q and %d sessions holding a slot", state.Role, live)
	}
}

// loseLeadSlot shows lead's instructions, then lets another conversation take
// the slot. It returns the shown reply.
func loseLeadSlot(t *testing.T, f *attachAcceptance) enrollOutput {
	t.Helper()
	publishKeptRoles(t, f, 1)
	shown := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
	requireEnrollBoundary(t, shown, "acknowledgement")
	holdLead(t, f, "enroll-holder")
	return shown
}

// requireNoWorkerJoin asserts that no request so far asked to join as worker.
// Declining a worker offer names worker and is not a join.
func requireNoWorkerJoin(t *testing.T, f *attachAcceptance) {
	t.Helper()
	for _, r := range requestWindow(f, 0) {
		if r.path == "/v1/session/join" && r.body.Role == "worker" && r.body.Choice != "decline_offer" {
			t.Fatal("a worker join was requested for an agent that asked for lead")
		}
	}
}

// runNamingWorker runs one command and asserts the rule of the named default
// (D107): a worker join is sent only by a command that says --role worker.
func runNamingWorker(t *testing.T, f *attachAcceptance, command string) enrollOutput {
	t.Helper()
	before := requestCount(f)
	got := runBusCommand(t, f, command)
	for _, r := range requestWindow(f, before) {
		if r.path == "/v1/session/join" && r.body.Role == "worker" && r.body.Choice != "decline_offer" && !strings.Contains(command, "--role worker") {
			t.Fatalf("%q sent a worker join without naming worker: %s", command, got)
		}
	}
	return got
}

// requireRoleQuestion asserts a role choice with no command to repeat.
func requireRoleQuestion(t *testing.T, got enrollOutput) {
	t.Helper()
	requireEnrollBoundary(t, got, "role")
	if got.Data.Next != nil || got.NextStep != nil && got.NextStep.Command != "" {
		t.Fatalf("a call that names no role after a cancel must ask: %s", got)
	}
}

// requireNamedRoleRefusal asserts the guard of the last named role (D107):
// the command run from request index before sent no join and no
// acknowledgement, no session exists, and the refusal hands back the command
// naming lead (with the project, when the agent named one) and the one
// naming the pending worker join, with no single command.
func requireNamedRoleRefusal(t *testing.T, f *attachAcceptance, got enrollOutput, before int) {
	t.Helper()
	for _, r := range requestWindow(f, before) {
		if r.path == "/v1/governance/acknowledge" || r.path == "/v1/session/join" && r.body.Role != "" {
			t.Fatalf("a command that names no role sent %s for the worker join after the agent named lead: %s", r.path, got)
		}
	}
	state, err := f.local.ReadConversation(attachConversation)
	attachMust(t, err)
	base := "agent-bus enroll advance --conversation " + attachConversation
	if got.Code != contract.CodeStateConflict || state.Session != "" || got.NextStep != nil && got.NextStep.Command != "" ||
		!strings.Contains(got.stdout, `"command":"`+base+` --role lead"`) && !strings.Contains(got.stdout, `"command":"`+base+" --project "+wiringProject+` --role lead"`) ||
		!strings.Contains(got.stdout, `"command":"`+base+" --project "+wiringProject+` --role worker"`) {
		t.Fatalf("want a refusal with the lead command and the worker command, and no session: %s", got)
	}
}

// pendingWorkerThenLead shows worker's instructions to a bare first call,
// then names lead, which is refused while the worker join is pending.
func pendingWorkerThenLead(t *testing.T, f *attachAcceptance) enrollOutput {
	t.Helper()
	publishKeptRoles(t, f, 1)
	holdLead(t, f, "enroll-lead")
	shown := runFirstEnroll(t, f)
	requireEnrollBoundary(t, shown, "acknowledgement")
	if conflict := runEnrollAdvance(t, f, attachConversation, "--role", "lead"); conflict.Code != contract.CodeStateConflict || len(conflict.Data.Choices) != 2 {
		t.Fatalf("asking for lead over the pending worker join: %s", conflict)
	}
	return shown
}

// rememberedScopes returns the remembered requests that name a project or a
// role. The marker a cancel leaves names neither.
func rememberedScopes(t *testing.T) []string {
	t.Helper()
	var named []string
	for _, file := range rememberedScopeFiles(t) {
		raw, err := os.ReadFile(file)
		attachMust(t, err)
		if !bytes.Contains(raw, []byte(`"project":null,"role":null`)) {
			named = append(named, string(raw))
		}
	}
	return named
}

func rememberedScopeFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(os.Getenv("XDG_STATE_HOME"), "agent-bus", "enroll-request", "*.json"))
	attachMust(t, err)
	return files
}

// keepingAcknowledgement runs a cancel and puts the kept acknowledgement back
// afterwards. The cancel itself removes it (D117), but one whose join entry is
// gone can still exist, for example from a clean-up that was interrupted.
func keepingAcknowledgement(t *testing.T, f *attachAcceptance, cancel string) {
	t.Helper()
	refs := enrollRecords(t, "governance.acknowledge")
	if len(refs) != 1 {
		t.Fatalf("%d acknowledgements are kept, want 1", len(refs))
	}
	record := f.statePath("attempts", refs[0]+".json")
	raw, err := platform.ReadOwnerFile(record)
	attachMust(t, err)
	var kept map[string]any
	f.editPending(func(pending []map[string]any) []map[string]any {
		for _, p := range pending {
			if p["attempt"] == refs[0] {
				kept = p
			}
		}
		return pending
	})
	requireBusOK(t, f, cancel)
	attachMust(t, platform.WriteAtomic(record, raw, 0600))
	f.editPending(func(pending []map[string]any) []map[string]any { return append(pending, kept) })
}

// TestEnrollKeepsTheRequestedRole guards User Story 3 and SC-004: an agent
// that asked for lead is never enrolled as worker by a command the bus gave
// it, whatever is interrupted. Each sequence runs the real command line.
func TestEnrollKeepsTheRequestedRole(t *testing.T) {
	t.Run("lead_full_from_the_start", func(t *testing.T) {
		// Risk: next_command drops the role, and the next run defaults to worker.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-holder")
		next := requireLeadFull(t, runEnrollAdvance(t, f, attachConversation, "--role", "lead"))
		for range 3 {
			next = requireLeadFull(t, runBusCommand(t, f, next))
		}
		finishAsLead(t, f, "enroll-holder", next)
	})
	t.Run("ended_menu_restart_keeps_the_role", func(t *testing.T) {
		// Risk (R2-2): an ended menu has no scope, so the restart command
		// drops the role and the fresh join defaults to worker.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-holder")
		asked := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		next := requireLeadFull(t, asked)
		// Another process cancels the waiting menu; this one's local entry stays.
		f.ok(f.post("session/cancel", wiringBase, "kept-cancel", map[string]any{"intent": asked.Data.Intent.ID}), 200, nil)
		ended := runBusCommand(t, f, next+" --wait 5")
		requireEnrollBoundary(t, ended, "restart")
		if ended.Data.Next == nil || *ended.Data.Next != next+" --wait 5" {
			t.Fatalf("the restart command must keep the requested role and --wait: %s", ended)
		}
		finishAsLead(t, f, "enroll-holder", requireLeadFull(t, runBusCommand(t, f, *ended.Data.Next)))
	})
	t.Run("lead_slot_lost_after_the_instructions_are_shown", func(t *testing.T) {
		// Risk: the digest command cannot carry a role, so the reset menu is answered as worker.
		f := newAttachAcceptance(t)
		shown := loseLeadSlot(t, f)
		next := requireLeadFull(t, runBusCommand(t, f, *shown.Data.Next))
		finishAsLead(t, f, "enroll-holder", requireLeadFull(t, runBusCommand(t, f, next)))
	})
	t.Run("run_killed_after_the_reset_is_saved", func(t *testing.T) {
		// Risk: the reset is saved locally with no scope, the run dies before
		// printing, and a new process has nothing that says lead.
		f := newAttachAcceptance(t)
		shown := loseLeadSlot(t, f)
		// What the killed run did: the acknowledgement that found the slot
		// gone, then the read that saved the reset menu.
		reply, err := f.client.Acknowledge(t.Context(), attachConversation, shown.Data.Intent.ID, shown.Data.Instructions.Digest, nil)
		attachMust(t, err)
		request, err := cli.AttachPollRequest(attachConversation, shown.Data.Intent.ID)
		attachMust(t, err)
		reset, err := f.client.Call(t.Context(), request)
		attachMust(t, err)
		var menu attachResult
		attachMust(t, json.Unmarshal(reset.Data, &menu))
		if reply.Code != contract.CodeChoiceRequired || menu.Intent.State != "available" {
			t.Fatalf("fixture did not reset the join to its menu: %s then %s", reply.Code, reset.Data)
		}
		next := requireLeadFull(t, runBusCommand(t, f, *shown.Data.Next))
		finishAsLead(t, f, "enroll-holder", requireLeadFull(t, runBusCommand(t, f, next)))
	})
	t.Run("attach_processes_the_reset_first", func(t *testing.T) {
		// Risk: the listener saves the reset menu before enrol runs, so enrol
		// starts from an unscoped entry.
		f := newAttachAcceptance(t)
		shown := loseLeadSlot(t, f)
		reply, err := f.client.Acknowledge(t.Context(), attachConversation, shown.Data.Intent.ID, shown.Data.Instructions.Digest, nil)
		attachMust(t, err)
		if reply.Code != contract.CodeChoiceRequired {
			t.Fatalf("fixture did not reset the join to its menu: %s", reply.Code)
		}
		p := f.start()
		// The listener has processed the reset once its read is saved locally.
		for deadline := time.Now().Add(f.transportBudget()); ; time.Sleep(10 * time.Millisecond) {
			state, err := f.local.ReadConversation(attachConversation)
			attachMust(t, err)
			if state.Project == "" {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the listener did not save the reset menu")
			}
		}
		p.stop()
		next := requireLeadFull(t, runBusCommand(t, f, *shown.Data.Next))
		finishAsLead(t, f, "enroll-holder", requireLeadFull(t, runBusCommand(t, f, next)))
	})
	t.Run("declined_lead_offer_then_bare_enrol", func(t *testing.T) {
		// Risk: declining an offer returns a menu, and a bare enrol answers it as worker.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-holder")
		requireLeadFull(t, runEnrollAdvance(t, f, attachConversation, "--role", "lead"))
		requireBusOK(t, f, "agent-bus session leave --conversation enroll-holder")
		var selection string
		attachMust(t, f.store.View(func(tx *storage.Tx) error {
			waiting, err := f.h.app.Membership.Waiting(tx, wiringProject)
			if err == nil && len(waiting) == 1 {
				selection = waiting[0].Handle
			}
			return err
		}))
		var offer struct{ Choices []struct{ Command string } }
		f.ok(f.post("session/offer", wiringOperator, "kept-offer", map[string]any{"selection": selection, "project": wiringProject, "role": "lead"}), 200, &offer)
		if len(offer.Choices) != 2 || !strings.HasSuffix(offer.Choices[1].Command, "--choice decline_offer") {
			t.Fatal("fixture did not offer lead")
		}
		requireBusOK(t, f, offer.Choices[1].Command)
		holdLead(t, f, "enroll-second-holder")
		bare := "agent-bus enroll advance --conversation " + attachConversation
		finishAsLead(t, f, "enroll-second-holder", requireLeadFull(t, runBusCommand(t, f, bare)))
	})
	t.Run("remembered_scope_is_removed_after_join_leave_and_cancel", func(t *testing.T) {
		// Risk (lead's condition, 2026-12-21): the remembered request outlives
		// the join it was for and steers a later enrolment, or holds a secret.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		shown := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireEnrollBoundary(t, shown, "acknowledgement")
		files := rememberedScopeFiles(t)
		if len(files) != 1 || platform.CheckOwnerOnly(files[0]) != nil {
			t.Fatalf("want one owner-only remembered request before the join, got %v", files)
		}
		raw, err := os.ReadFile(files[0])
		attachMust(t, err)
		assertEnrollSecrets(t, f, string(raw))
		// Joined with the server's own command, so no later enrol run tidies up.
		requireBusOK(t, f, "agent-bus governance acknowledge --conversation "+attachConversation+" --intent "+shown.Data.Intent.ID+" --digest "+shown.Data.Instructions.Digest)
		if left := rememberedScopeFiles(t); len(left) != 0 {
			t.Fatalf("the remembered request survived a completed join: %v", left)
		}
		// A crash between the join and the removal leaves the file: put it back.
		attachMust(t, platform.WriteAtomic(files[0], raw, 0600))
		requireBusOK(t, f, "agent-bus session leave --conversation "+attachConversation)
		if left := rememberedScopeFiles(t); len(left) != 0 {
			t.Fatalf("the remembered request survived session leave: %v", left)
		}
		pending := runEnrollAdvance(t, f, "enroll-cancelled", "--role", "worker")
		requireEnrollBoundary(t, pending, "acknowledgement")
		if len(rememberedScopeFiles(t)) != 1 {
			t.Fatal("the second conversation's request was not remembered")
		}
		requireBusOK(t, f, "agent-bus session cancel --intent "+pending.Data.Intent.ID)
		if left := rememberedScopes(t); len(left) != 0 {
			t.Fatalf("the remembered request survived session cancel: %v", left)
		}
	})
	t.Run("cancel_then_enrol_for_the_other_role", func(t *testing.T) {
		// Risk (R2-4): a cancelled join's local entry blocks the next
		// enrolment, or an old continue command joins a different role.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		requireEnrollBoundary(t, runEnrollAdvance(t, f, attachConversation, "--role", "worker"), "acknowledgement")
		conflict := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		if conflict.Code != contract.CodeStateConflict || len(conflict.Data.Choices) != 2 || conflict.Data.Choices[1].Command == nil {
			t.Fatalf("asking for lead over a pending worker join: %s", conflict)
		}
		requireBusOK(t, f, *conflict.Data.Choices[1].Command)
		state, err := f.local.ReadConversation(attachConversation)
		attachMust(t, err)
		if state.Pending || len(rememberedScopes(t)) != 0 {
			t.Fatal("cancel left the local pending entry or the remembered request")
		}
		lead := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireEnrollBoundary(t, lead, "acknowledgement")
		if lead.Data.Instructions.Role != "lead" {
			t.Fatalf("enrolling for the other role after a cancel: %s", lead)
		}
		// The continue command names worker, so it cannot continue the lead join.
		if stale := runBusCommand(t, f, *conflict.Data.Choices[0].Command); stale.Code != contract.CodeStateConflict {
			t.Fatalf("an old continue command joined a scope it does not name: %s", stale)
		}
	})
	t.Run("digest_run_with_nothing_remembered_stops_at_the_role_choice", func(t *testing.T) {
		// Risk (R2-1): a --digest run that names no role answers a reset
		// menu with the worker default and the old digest joins it.
		f := newAttachAcceptance(t)
		publishLeadAndWorker(t, f, 1, 1)
		holdLead(t, f, "enroll-lead")
		shown := runFirstEnroll(t, f)
		requireEnrollBoundary(t, shown, "acknowledgement")
		holder := runEnrollAdvance(t, f, "enroll-holder", "--role", "worker")
		requireEnrollBoundary(t, runBusCommand(t, f, *holder.Data.Next), "channel")
		reply, err := f.client.Acknowledge(t.Context(), attachConversation, shown.Data.Intent.ID, shown.Data.Instructions.Digest, nil)
		attachMust(t, err)
		if reply.Code != contract.CodeChoiceRequired {
			t.Fatalf("fixture did not reset the join to its menu: %s", reply.Code)
		}
		// Nothing remembered: the request file is lost, and the command names no role.
		for _, file := range rememberedScopeFiles(t) {
			attachMust(t, os.Remove(file))
		}
		requireBusOK(t, f, "agent-bus session leave --conversation enroll-holder")
		before := requestCount(f)
		got := runBusCommand(t, f, "agent-bus enroll advance --conversation "+attachConversation+" --digest "+shown.Data.Instructions.Digest)
		requireEnrollBoundary(t, got, "role")
		for _, r := range requestWindow(f, before) {
			if r.path == "/v1/session/join" && r.body.Role != "" {
				t.Fatalf("a --digest run chose %s for a caller that named no role", r.body.Role)
			}
		}
		// Risk (review 2): its next command is the bare one, which defaults to worker.
		// D134: the wait is a status entry, so the open worker role is the one choice.
		if got.Data.Next != nil || got.NextStep != nil && got.NextStep.Command != "" || len(got.Data.Choices) < 1 || len(got.Data.Waits) != 1 {
			t.Fatalf("a --digest run that named no role must stop for an explicit choice: %s", got)
		}
	})
	t.Run("a_refused_menu_shows_only_the_requested_role", func(t *testing.T) {
		// Risk (review 1): a menu that arrives inside a refusal is passed on
		// as the server wrote it, with commands that join other roles.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-holder")
		raced := false
		f.intercept = func(_ http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path == "/v1/session/join" && !raced {
				// Another process asks for the full lead role after this run
				// read its menu, so this run's answer is refused with a newer menu.
				raced = true
				f.ok(f.post("session/join", wiringBase, "kept-racing", map[string]any{"conversation_ref": attachConversation, "bearer_sha256": wiringHash("example-racing"), "project": wiringProject, "role": "lead"}), 200, nil)
			}
			return false
		}
		got := runEnrollAdvance(t, f, attachConversation, "--role", "worker")
		refused := false
		for _, r := range requestWindow(f, 0) {
			refused = refused || r.path == "/v1/session/join" && r.code == contract.CodeChoiceRequired
		}
		if !refused {
			t.Fatal("fixture did not refuse the menu answer with a newer menu")
		}
		requireEnrollBoundary(t, got, "role")
		for _, choice := range got.Data.Choices {
			if choice.Command != nil && (!strings.HasPrefix(*choice.Command, "agent-bus enroll advance ") || !strings.HasSuffix(*choice.Command, " --role worker")) {
				t.Fatalf("a refused menu offered a command outside the requested role: %s", got)
			}
		}
	})
	t.Run("offer_of_another_role_is_declined_without_changing_the_request", func(t *testing.T) {
		// Risk (review 3, 4): an agent waiting for lead is offered worker.
		// Looking at the offer saves worker as its request, or the answers
		// name no role (an older server), so declining ends in a worker join.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-holder")
		asked := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		next := requireLeadFull(t, asked)
		var selection string
		attachMust(t, f.store.View(func(tx *storage.Tx) error {
			waiting, err := f.h.app.Membership.Waiting(tx, wiringProject)
			if err == nil && len(waiting) == 1 {
				selection = waiting[0].Handle
			}
			return err
		}))
		f.ok(f.post("session/offer", wiringOperator, "kept-offer-worker", map[string]any{"selection": selection, "project": wiringProject, "role": "worker"}), 200, nil)
		// Risk (review 3b): a reread saves the offered scope locally, and the
		// unaccepted offer is then taken for a pending worker join.
		if _, err := f.client.EnrollJoin(t.Context(), attachConversation, nil, ""); err != nil {
			t.Fatal(err)
		}
		scoped := " --project " + wiringProject + " --role worker --from-intent "
		// An older server's offer answers name no project or role.
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path != "/v1/session/join" || !bytes.Contains(record.response, []byte(scoped)) {
				return false
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(record.status)
			_, _ = w.Write(bytes.ReplaceAll(record.response, []byte(scoped), []byte(" --from-intent ")))
			return true
		}
		decline := "agent-bus session join --conversation " + attachConversation + scoped + asked.Data.Intent.ID + " --choice decline_offer"
		offersDecline := func(got enrollOutput) bool {
			found := false
			for _, choice := range got.Data.Choices {
				if choice.Command != nil && !strings.Contains(*choice.Command, scoped) {
					t.Fatalf("an offer answer does not name the offered project and role: %s", got)
				}
				found = found || choice.Command != nil && *choice.Command == decline
			}
			return found && (got.NextStep == nil || got.NextStep.Command == "")
		}
		if got := runBusCommand(t, f, next); got.Code != contract.CodeStateConflict || !offersDecline(got) {
			t.Fatalf("an offer of another role must be refused with a decline command and no single command: %s", got)
		}
		// Naming the offered role shows the same answers and still chooses neither.
		worker := "agent-bus enroll advance --conversation " + attachConversation + " --project " + wiringProject + " --role worker"
		if got := runBusCommand(t, f, worker); got.Code != contract.CodeChoiceRequired || !offersDecline(got) {
			t.Fatalf("looking at the offer must show its answers and choose neither: %s", got)
		}
		files := rememberedScopeFiles(t)
		if len(files) != 1 {
			t.Fatalf("want one remembered request, got %v", files)
		}
		if raw, err := os.ReadFile(files[0]); err != nil || !bytes.Contains(raw, []byte(`"role":"lead"`)) {
			t.Fatalf("looking at a worker offer replaced the remembered lead request: %s", raw)
		}
		requireBusOK(t, f, decline)
		f.intercept = nil
		// Looking at the offer named worker last, so a bare call picks neither role; naming lead goes on.
		if bare := runEnrollAdvance(t, f, attachConversation); bare.Code != contract.CodeStateConflict || len(bare.Data.Choices) != 2 {
			t.Fatalf("a bare call after naming worker and declining must hand back both commands: %s", bare)
		}
		back := requireLeadFull(t, runBusCommand(t, f, "agent-bus enroll advance --conversation "+attachConversation+" --role lead"))
		requireBusOK(t, f, "agent-bus session leave --conversation enroll-holder")
		shown := runBusCommand(t, f, back)
		requireEnrollBoundary(t, shown, "acknowledgement")
		if shown.Data.Instructions.Role != "lead" {
			t.Fatalf("declining a worker offer did not keep the lead request: %s", shown)
		}
	})
	t.Run("a_kept_acknowledgement_is_not_a_pending_join", func(t *testing.T) {
		// Risk (review 6): after a cancel, an acknowledgement kept for
		// recovery still carries the cancelled role, and enrolment for a new
		// role is refused with only "continue" for the cancelled one.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		shown := runEnrollAdvance(t, f, attachConversation, "--role", "worker")
		requireEnrollBoundary(t, shown, "acknowledgement")
		// An acknowledgement the server refuses loses its reply, so it is kept for recovery.
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path != "/v1/governance/acknowledge" {
				return false
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{"))
			return true
		}
		if _, err := f.client.Acknowledge(t.Context(), attachConversation, shown.Data.Intent.ID, strings.Repeat("0", 64), nil); err != nil {
			t.Fatal(err)
		}
		f.intercept = nil
		keepingAcknowledgement(t, f, "agent-bus session cancel --intent "+shown.Data.Intent.ID)
		state, err := f.local.ReadConversation(attachConversation)
		attachMust(t, err)
		if !state.Pending || state.Intent != "" || state.Role != "worker" {
			t.Fatalf("fixture did not leave only the kept acknowledgement: %+v", state)
		}
		lead := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireEnrollBoundary(t, lead, "acknowledgement")
		if lead.Data.Instructions.Role != "lead" {
			t.Fatalf("a kept acknowledgement for the cancelled role steered the new enrolment: %s", lead)
		}
	})
	t.Run("a_failed_removal_does_not_undo_a_completed_join", func(t *testing.T) {
		// Risk (review 10): the remembered request cannot be removed, so a
		// completed join is reported as unknown and later runs fail.
		if os.Geteuid() == 0 {
			t.Skip("root can remove from a read-only directory")
		}
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		shown := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireEnrollBoundary(t, shown, "acknowledgement")
		files := rememberedScopeFiles(t)
		if len(files) != 1 {
			t.Fatalf("want one remembered request, got %v", files)
		}
		// Block the removal. A read-only directory does it on Unix. Windows
		// ignores that mode on directories, but refuses to delete a file
		// another handle holds open: Go opens files without delete sharing.
		dir := filepath.Dir(files[0])
		unblock := func() { attachMust(t, os.Chmod(dir, 0700)) }
		if runtime.GOOS == "windows" {
			held, err := os.Open(files[0])
			attachMust(t, err)
			release := sync.OnceFunc(func() { _ = held.Close() })
			t.Cleanup(release)
			unblock = release
		} else {
			attachMust(t, os.Chmod(dir, 0500))
			t.Cleanup(func() { _ = os.Chmod(dir, 0700) })
		}
		requireBusOK(t, f, "agent-bus governance acknowledge --conversation "+attachConversation+" --intent "+shown.Data.Intent.ID+" --digest "+shown.Data.Instructions.Digest)
		requireEnrollBoundary(t, runEnrollAdvance(t, f, attachConversation), "channel")
		if len(rememberedScopeFiles(t)) != 1 {
			t.Fatal("fixture did not block the removal")
		}
		// The next run with a session retries the removal.
		unblock()
		requireEnrollBoundary(t, runEnrollAdvance(t, f, attachConversation), "channel")
		if left := rememberedScopeFiles(t); len(left) != 0 {
			t.Fatalf("the removal was not retried: %v", left)
		}
	})
	t.Run("a_refused_remembered_request_fits_the_published_refusal", func(t *testing.T) {
		// Risk (review 11): the refusal names a location the response schema
		// does not list, so a validating caller rejects the diagnostic.
		contracts, err := filepath.Abs("../../docs/design/slice-1-contracts")
		attachMust(t, err)
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-holder")
		requireLeadFull(t, runEnrollAdvance(t, f, attachConversation, "--role", "lead"))
		files := rememberedScopeFiles(t)
		if len(files) != 1 {
			t.Fatalf("want one remembered request, got %v", files)
		}
		attachMust(t, platform.WriteAtomic(files[0], []byte("{"), 0600))
		got := runEnrollAdvance(t, f, attachConversation)
		if got.Code != contract.CodeUnsafeLocation {
			t.Fatalf("a malformed remembered request was not refused: %s", got)
		}
		pkg, findings := load.Load(contracts)
		if len(findings) != 0 {
			t.Fatal(findings)
		}
		schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli.enroll.advance.response:1")
		attachMust(t, err)
		var reply any
		attachMust(t, json.Unmarshal([]byte(got.stdout), &reply))
		if err := schema.Validate(reply); err != nil {
			t.Fatalf("the refusal does not fit the published response: %v", err)
		}
	})
	t.Run("first_enrolment_at_an_attach_created_intent_keeps_the_named_role", func(t *testing.T) {
		// Risk (review 3a): attach made the intent, so nothing is remembered.
		// The first enrolment names lead, is refused at a worker offer before
		// lead is saved, and after the decline a bare enrolment picks worker.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		// Attach's first join: an unscoped intent and no remembered request.
		if _, err := f.client.EnrollJoin(t.Context(), attachConversation, nil, ""); err != nil || len(rememberedScopeFiles(t)) != 0 {
			t.Fatalf("fixture did not start from an intent with nothing remembered: %v", err)
		}
		var selection string
		attachMust(t, f.store.View(func(tx *storage.Tx) error {
			waiting, err := f.h.app.Membership.Waiting(tx, wiringProject)
			if err == nil && len(waiting) == 1 {
				selection = waiting[0].Handle
			}
			return err
		}))
		f.ok(f.post("session/offer", wiringOperator, "kept-first-offer", map[string]any{"selection": selection, "project": wiringProject, "role": "worker"}), 200, nil)
		// Risk (review round 3, R3-1): attach's own reread saves the worker
		// offer as the pending scope before the agent has named any role.
		if _, err := f.client.EnrollJoin(t.Context(), attachConversation, nil, ""); err != nil {
			t.Fatal(err)
		}
		if state, err := f.local.ReadConversation(attachConversation); err != nil || state.Role != "worker" {
			t.Fatalf("fixture did not save the offered scope locally: %+v, %v", state, err)
		}
		offered := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		if offered.Code != contract.CodeStateConflict || len(offered.Data.Choices) != 2 || offered.Data.Choices[1].Command == nil || !strings.HasSuffix(*offered.Data.Choices[1].Command, " --choice decline_offer") {
			t.Fatalf("an offer of another role must be refused with a decline command: %s", offered)
		}
		requireBusOK(t, f, *offered.Data.Choices[1].Command)
		shown := runBusCommand(t, f, "agent-bus enroll advance --conversation "+attachConversation)
		requireEnrollBoundary(t, shown, "acknowledgement")
		if shown.Data.Instructions.Role != "lead" {
			t.Fatalf("a bare enrolment after declining worker chose %s, not the lead it first named", shown.Data.Instructions.Role)
		}
		requireNoWorkerJoin(t, f)
	})
	t.Run("a_bare_run_at_a_known_intent_with_nothing_remembered_asks", func(t *testing.T) {
		// Risk (lead's fallback, 2026-12-21): a role that was lost on any
		// path is replaced by the worker default once a join has started.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		if _, err := f.client.EnrollJoin(t.Context(), attachConversation, nil, ""); err != nil || len(rememberedScopeFiles(t)) != 0 {
			t.Fatalf("fixture did not start from an intent with nothing remembered: %v", err)
		}
		before := requestCount(f)
		got := runEnrollAdvance(t, f, attachConversation)
		// D134: a run that names nothing, with nothing remembered, is asked for
		// the project first, also at a known intent and with one project open.
		requireEnrollBoundary(t, got, "project")
		if got.Data.Next != nil || got.NextStep != nil && got.NextStep.Command != "" || len(got.Data.Choices) != 1 || len(got.Data.Waits) != 1 {
			t.Fatalf("a bare run at a known intent must stop for an explicit project and role: %s", got)
		}
		for _, r := range requestWindow(f, before) {
			if r.path == "/v1/session/join" && (r.body.Role != "" || r.body.Pin == "") {
				t.Fatalf("a bare run at a known intent sent a join for %q", r.body.Role)
			}
		}
	})
	t.Run("a_request_cleared_during_the_run_is_not_saved_again", func(t *testing.T) {
		// Risk (review round 3, stale save): the run reads lead from the
		// file, sees the join cancelled, which clears the file, and then
		// saves its earlier selection, so a bare run picks the cancelled role.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		shown := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireEnrollBoundary(t, shown, "acknowledgement")
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path != "/v1/session/cancel" {
				return false
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{"))
			return true
		}
		lost := runBusCommand(t, f, "agent-bus session cancel --intent "+shown.Data.Intent.ID)
		f.intercept = nil
		var unknown struct{ Attempt string }
		attachMust(t, json.Unmarshal([]byte(lost.stdout), &unknown))
		if lost.Code != contract.CodeOutcomeUnknown || unknown.Attempt == "" {
			t.Fatalf("fixture did not lose the cancel reply: %s", lost)
		}
		requireEnrollBoundary(t, runEnrollAdvance(t, f, attachConversation, "--project", wiringProject), "restart")
		requireBusOK(t, f, "agent-bus session cancel --attempt "+unknown.Attempt)
		for _, file := range rememberedScopeFiles(t) {
			if raw, err := os.ReadFile(file); err != nil || bytes.Contains(raw, []byte(`"role":"lead"`)) {
				t.Fatalf("the cancelled role was saved again: %s", raw)
			}
		}
		requireNoWorkerJoin(t, f)
	})
	t.Run("a_menu_cancelled_elsewhere_keeps_the_requested_role", func(t *testing.T) {
		// Risk (review round 3, scope match): lead is full, so the menu has
		// no scope. Another process cancels it; seeing that clears the lead
		// request, the run dies before printing, and a bare run joins worker.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-holder")
		asked := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireLeadFull(t, asked)
		f.ok(f.post("session/cancel", wiringBase, "kept-menu-cancel", map[string]any{"intent": asked.Data.Intent.ID}), 200, nil)
		// The run that sees the cancellation is killed before it prints its command.
		requireEnrollBoundary(t, runEnrollAdvance(t, f, attachConversation), "restart")
		requireLeadFull(t, runEnrollAdvance(t, f, attachConversation))
		requireNoWorkerJoin(t, f)
	})
	t.Run("a_cancel_verified_after_a_later_enrolment_still_clears_its_request", func(t *testing.T) {
		// Risk (review 5a): the cancel's reply is lost, an enrolment looks at
		// the ended join, and the replayed cancel leaves the cancelled role
		// remembered for the next bare enrolment.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		shown := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireEnrollBoundary(t, shown, "acknowledgement")
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path != "/v1/session/cancel" {
				return false
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{"))
			return true
		}
		lost := runBusCommand(t, f, "agent-bus session cancel --intent "+shown.Data.Intent.ID)
		f.intercept = nil
		var unknown struct{ Attempt string }
		attachMust(t, json.Unmarshal([]byte(lost.stdout), &unknown))
		if lost.Code != contract.CodeOutcomeUnknown || unknown.Attempt == "" {
			t.Fatalf("fixture did not lose the cancel reply: %s", lost)
		}
		requireEnrollBoundary(t, runBusCommand(t, f, "agent-bus enroll advance --conversation "+attachConversation), "restart")
		requireBusOK(t, f, "agent-bus session cancel --attempt "+unknown.Attempt)
		if left := rememberedScopes(t); len(left) != 0 {
			t.Fatalf("the verified cancel left the cancelled role remembered: %v", left)
		}
	})
	t.Run("a_cleared_request_makes_every_later_role_less_call_ask", func(t *testing.T) {
		// Risk (final round R4-1, N1): the agent named lead, the join was
		// cancelled by someone else and the cancel was seen, which clears the
		// request. Nothing is then known, so a bare call the agent types
		// defaults to worker, or the retry command enrolment hands back
		// drops the role.
		cleared := func(t *testing.T) (*attachAcceptance, enrollOutput) {
			f := newAttachAcceptance(t)
			publishKeptRoles(t, f, 1)
			shown := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
			requireEnrollBoundary(t, shown, "acknowledgement")
			f.ok(f.post("session/cancel", wiringBase, "kept-other-cancel", map[string]any{"intent": shown.Data.Intent.ID}), 200, nil)
			// Attach's read of the join sees the cancel and drops the local join.
			if _, err := f.client.EnrollJoin(t.Context(), attachConversation, nil, shown.Data.Intent.ID); err != nil {
				t.Fatal(err)
			}
			state, err := f.local.ReadConversation(attachConversation)
			attachMust(t, err)
			for _, file := range rememberedScopeFiles(t) {
				raw, err := os.ReadFile(file)
				if err != nil || bytes.Contains(raw, []byte(`"role":"lead"`)) {
					t.Fatalf("fixture did not clear the remembered role: %s", raw)
				}
			}
			if state.Pending {
				t.Fatalf("fixture did not drop the cancelled join: %+v", state)
			}
			return f, shown
		}
		asks := func(t *testing.T, f *attachAcceptance, got enrollOutput) {
			requireEnrollBoundary(t, got, "role")
			if got.Data.Next != nil || got.NextStep != nil && got.NextStep.Command != "" {
				t.Fatalf("a role-less call after a cleared request must ask: %s", got)
			}
			requireNoWorkerJoin(t, f)
		}
		t.Run("the_returned_retry_command", func(t *testing.T) {
			f, shown := cleared(t)
			lost := false
			f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
				if record.path != "/v1/session/join" || lost {
					return false
				}
				lost = true
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{"))
				return true
			}
			unknown := runBusCommand(t, f, *shown.Data.Next)
			if unknown.Code != contract.CodeOutcomeUnknown || unknown.NextStep == nil || unknown.NextStep.Command == "" {
				t.Fatalf("fixture did not lose the reply to the new join: %s", unknown)
			}
			// Every command handed for the join names lead, so the retry joins as lead.
			again := runBusCommand(t, f, unknown.NextStep.Command)
			requireEnrollBoundary(t, again, "acknowledgement")
			if !strings.Contains(unknown.NextStep.Command, "--role lead") || again.Data.Instructions.Role != "lead" {
				t.Fatalf("the retry command lost the requested role: %s", again)
			}
			requireNoWorkerJoin(t, f)
		})
		t.Run("a_bare_call_typed_by_the_agent", func(t *testing.T) {
			f, _ := cleared(t)
			asks(t, f, runEnrollAdvance(t, f, attachConversation))
		})
	})
	t.Run("a_conflicting_request_does_not_finish_a_saved_acknowledgement", func(t *testing.T) {
		// Risk (final round R4-2): a bare call shows worker's instructions,
		// its acknowledgement is saved and never reaches the server, and a
		// call naming lead replays it in recovery: the worker join completes
		// before the caller sees continue or cancel.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-lead")
		shown := runFirstEnroll(t, f)
		requireEnrollBoundary(t, shown, "acknowledgement")
		f.unreceived = func(r attachRequest) bool { return r.path == "/v1/governance/acknowledge" }
		if killed := runBusCommand(t, f, *shown.Data.Next); killed.Code != contract.CodeOutcomeUnknown {
			t.Fatalf("fixture did not keep the unsent acknowledgement: %s", killed)
		}
		f.unreceived = nil
		before := requestCount(f)
		got := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		for _, r := range requestWindow(f, before) {
			if r.path == "/v1/governance/acknowledge" || r.path == "/v1/session/join" && r.body.Role != "" {
				t.Fatalf("asking for lead sent %s for the worker join", r.path)
			}
		}
		state, err := f.local.ReadConversation(attachConversation)
		attachMust(t, err)
		if got.Code != contract.CodeStateConflict || len(got.Data.Choices) != 2 || state.Session != "" {
			t.Fatalf("asking for lead over a pending worker join must return continue and cancel, with no session: %s", got)
		}
	})
	t.Run("a_defaulted_first_call_names_worker_in_every_command", func(t *testing.T) {
		// Risk (lead's ruling D107): the worker default is known only to the
		// run that made it, so a command handed for that join, run after a
		// cancel or a lost file, defaults again for an agent that moved on.
		f := newAttachAcceptance(t)
		publishLeadAndWorkerApproval(t, f, 1, 4, true)
		holdLead(t, f, "enroll-lead")
		first := runFirstEnroll(t, f)
		requireEnrollBoundary(t, first, "approval")
		named := " --project " + wiringProject + " --role worker"
		if saved := rememberedScopes(t); !strings.HasSuffix(*first.Data.Next, named) || len(saved) != 1 || !strings.Contains(saved[0], `"role":"worker"`) {
			t.Fatalf("the default was not saved and named on the poll command: %s %v", first, saved)
		}
		f.approve(first.Data.Intent.ID)
		shown := runNamingWorker(t, f, *first.Data.Next)
		requireEnrollBoundary(t, shown, "acknowledgement")
		if !strings.Contains(*shown.Data.Next, named+" --digest ") || *shown.Data.Choices[0].Command != *shown.Data.Next {
			t.Fatalf("the acknowledgement command does not name worker: %s", shown)
		}
		requireEnrollBoundary(t, runNamingWorker(t, f, *shown.Data.Next), "channel")
	})
	t.Run("a_cancelled_default_with_nothing_remembered_is_not_joined_again", func(t *testing.T) {
		// Risk (final round R5-1): a first call defaulted to worker and waits
		// for approval, and no request file exists (a join begun before the
		// default was saved, or a lost file). The agent asks for lead and
		// cancels the worker join. The cancel leaves no marker, so a call
		// that names no role looks like a first call and joins as worker.
		f := newAttachAcceptance(t)
		publishLeadAndWorkerApproval(t, f, 1, 4, true)
		holdLead(t, f, "enroll-lead")
		first := runFirstEnroll(t, f)
		requireEnrollBoundary(t, first, "approval")
		conflict := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		if conflict.Code != contract.CodeStateConflict || len(conflict.Data.Choices) != 2 || conflict.Data.Choices[1].Command == nil {
			t.Fatalf("asking for lead over the pending worker join: %s", conflict)
		}
		for _, file := range rememberedScopeFiles(t) {
			attachMust(t, os.Remove(file))
		}
		requireBusOK(t, f, *conflict.Data.Choices[1].Command)
		requireRoleQuestion(t, runNamingWorker(t, f, "agent-bus enroll advance --conversation "+attachConversation))
		runNamingWorker(t, f, *first.Data.Next)
	})
	t.Run("a_kept_acknowledgement_does_not_scope_a_later_join", func(t *testing.T) {
		// Risk (final round R5-2): a first call naming only the project
		// defaulted to worker; its acknowledgement was saved and never
		// reached the server. The agent asks for lead and cancels the worker
		// join. The kept acknowledgement still names worker, and a call
		// naming only the project sends a join scoped to it.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-lead")
		shown := runEnrollAdvance(t, f, attachConversation, "--project", wiringProject)
		requireEnrollBoundary(t, shown, "acknowledgement")
		f.unreceived = func(r attachRequest) bool { return r.path == "/v1/governance/acknowledge" }
		killed := runNamingWorker(t, f, *shown.Data.Next)
		if killed.Code != contract.CodeOutcomeUnknown || killed.NextStep == nil || killed.NextStep.Command == "" {
			t.Fatalf("fixture did not keep the unsent acknowledgement: %s", killed)
		}
		f.unreceived = nil
		conflict := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		if conflict.Code != contract.CodeStateConflict || len(conflict.Data.Choices) != 2 || conflict.Data.Choices[1].Command == nil {
			t.Fatalf("asking for lead over the pending worker join: %s", conflict)
		}
		keepingAcknowledgement(t, f, *conflict.Data.Choices[1].Command)
		state, err := f.local.ReadConversation(attachConversation)
		attachMust(t, err)
		if !state.Pending || state.Intent != "" || state.Role != "worker" {
			t.Fatalf("fixture did not leave only the kept acknowledgement: %+v", state)
		}
		requireRoleQuestion(t, runNamingWorker(t, f, "agent-bus enroll advance --conversation "+attachConversation+" --project "+wiringProject))
		runNamingWorker(t, f, killed.NextStep.Command)
	})
	t.Run("attach_acknowledgement_does_not_finish_another_role_than_the_last_named", func(t *testing.T) {
		// Risk (option-A review A-1): a worker join is pending, the agent
		// names lead and is refused, then runs the acknowledgement command
		// attach printed for the worker intent. It names no role and
		// completes the worker join.
		f := newAttachAcceptance(t)
		shown := pendingWorkerThenLead(t, f)
		before := requestCount(f)
		got := runBusCommand(t, f, "agent-bus governance acknowledge --conversation "+attachConversation+" --intent "+shown.Data.Intent.ID+" --digest "+shown.Data.Instructions.Digest)
		requireNamedRoleRefusal(t, f, got, before)
	})
	t.Run("a_bare_call_does_not_replay_an_acknowledgement_for_another_role_than_the_last_named", func(t *testing.T) {
		// Risk (option-A review A-2): the worker acknowledgement is saved and
		// never reaches the server, the agent names lead and is refused, and
		// a bare call replays the acknowledgement: the worker join completes.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-lead")
		shown := runFirstEnroll(t, f)
		requireEnrollBoundary(t, shown, "acknowledgement")
		f.unreceived = func(r attachRequest) bool { return r.path == "/v1/governance/acknowledge" }
		if killed := runBusCommand(t, f, *shown.Data.Next); killed.Code != contract.CodeOutcomeUnknown {
			t.Fatalf("fixture did not keep the unsent acknowledgement: %s", killed)
		}
		f.unreceived = nil
		if conflict := runEnrollAdvance(t, f, attachConversation, "--role", "lead"); conflict.Code != contract.CodeStateConflict {
			t.Fatalf("asking for lead over the pending worker join: %s", conflict)
		}
		before := requestCount(f)
		requireNamedRoleRefusal(t, f, runEnrollAdvance(t, f, attachConversation), before)
	})
	t.Run("an_attempt_replay_does_not_finish_another_role_than_the_last_named", func(t *testing.T) {
		// Risk (G-1, post-merge fix pass): the worker acknowledgement is
		// saved and never reaches the server, the agent names lead and is
		// refused, and the saved acknowledgement's own --attempt command
		// replays it: the worker join completes.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-lead")
		shown := runFirstEnroll(t, f)
		requireEnrollBoundary(t, shown, "acknowledgement")
		f.unreceived = func(r attachRequest) bool { return r.path == "/v1/governance/acknowledge" }
		killed := runBusCommand(t, f, "agent-bus governance acknowledge --conversation "+attachConversation+" --intent "+shown.Data.Intent.ID+" --digest "+shown.Data.Instructions.Digest)
		f.unreceived = nil
		var unknown struct{ Attempt string }
		attachMust(t, json.Unmarshal([]byte(killed.stdout), &unknown))
		if killed.Code != contract.CodeOutcomeUnknown || unknown.Attempt == "" {
			t.Fatalf("fixture did not keep the unsent acknowledgement: %s", killed)
		}
		if conflict := runEnrollAdvance(t, f, attachConversation, "--role", "lead"); conflict.Code != contract.CodeStateConflict {
			t.Fatalf("asking for lead over the pending worker join: %s", conflict)
		}
		before := requestCount(f)
		requireNamedRoleRefusal(t, f, runBusCommand(t, f, "agent-bus governance acknowledge --attempt "+unknown.Attempt), before)
		// The continue choice names worker, and recovery then completes the join.
		base := "agent-bus enroll advance --conversation " + attachConversation
		requireEnrollBoundary(t, runNamingWorker(t, f, base+" --project "+wiringProject+" --role worker"), "channel")
	})
	t.Run("a_digest_only_call_does_not_finish_another_role_than_the_last_named", func(t *testing.T) {
		// Risk (option-A review A-3): a worker join waits for its
		// acknowledgement, the agent names lead and is refused, and a
		// command that carries only the digest completes the worker join.
		f := newAttachAcceptance(t)
		shown := pendingWorkerThenLead(t, f)
		before := requestCount(f)
		requireNamedRoleRefusal(t, f, runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest), before)
	})
	t.Run("attach_does_not_join_another_role_than_the_last_named", func(t *testing.T) {
		// Risk (lead's ruling, attach's first join; reviewer note N1): the
		// agent named lead and cancelled the worker join, an acknowledgement
		// kept for recovery still names worker, and a starting attach sends
		// a join scoped to it.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-lead")
		shown := runFirstEnroll(t, f)
		requireEnrollBoundary(t, shown, "acknowledgement")
		f.unreceived = func(r attachRequest) bool { return r.path == "/v1/governance/acknowledge" }
		if killed := runBusCommand(t, f, *shown.Data.Next); killed.Code != contract.CodeOutcomeUnknown {
			t.Fatalf("fixture did not keep the unsent acknowledgement: %s", killed)
		}
		f.unreceived = nil
		conflict := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		if conflict.Code != contract.CodeStateConflict || len(conflict.Data.Choices) != 2 || conflict.Data.Choices[1].Command == nil {
			t.Fatalf("asking for lead over the pending worker join: %s", conflict)
		}
		keepingAcknowledgement(t, f, *conflict.Data.Choices[1].Command)
		before := requestCount(f)
		p := f.startAttach(false, wake.AttachTiming{})
		base := "agent-bus enroll advance --conversation " + attachConversation
		sent := func() bool {
			for _, r := range f.requests[before:] {
				if r.path == "/v1/session/join" && r.body.Role == "worker" {
					return true
				}
			}
			return false
		}
		p.await("attach's answer to the saved worker scope", func() bool {
			return sent() || strings.Contains(p.stderr.String(), base+" --project "+wiringProject+" --role lead\n"+base+" --project "+wiringProject+" --role worker")
		})
		f.mu.Lock()
		defer f.mu.Unlock()
		if sent() {
			t.Fatalf("attach sent a worker join after the agent named lead: %s", p.stderr.String())
		}
	})
	t.Run("lost_first_join_reply_keeps_the_role", func(t *testing.T) {
		// Risk (R2-2): outcome_unknown hands back the unscoped command.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		var once sync.Once
		f.intercept = func(w http.ResponseWriter, r *http.Request, record attachRequest) bool {
			drop := false
			if record.path == "/v1/session/join" {
				once.Do(func() { drop = true })
			}
			if drop {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{"))
			}
			return drop
		}
		lost := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		want := "agent-bus enroll advance --conversation " + attachConversation + " --role lead"
		first := requestWindow(f, 0)[0]
		if lost.Code != contract.CodeOutcomeUnknown || lost.NextStep == nil || lost.NextStep.Command != want || first.body.Project != "" || first.body.Role != "" {
			t.Fatalf("a lost first join must stay unscoped on the wire and return the scoped command: %s", lost)
		}
		shown := runBusCommand(t, f, lost.NextStep.Command)
		requireEnrollBoundary(t, shown, "acknowledgement")
		if shown.Data.Instructions.Role != "lead" {
			t.Fatalf("the recovery command changed the role: %s", shown)
		}
	})
	t.Run("a_refused_request_for_another_project_is_kept", func(t *testing.T) {
		// Risk (whole-diff review D6-01): a join of one project is pending,
		// the agent names the same role in another project and is refused,
		// and a command that names no project completes the pending join.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		shown := runEnrollAdvance(t, f, attachConversation, "--project", wiringProject, "--role", "worker")
		requireEnrollBoundary(t, shown, "acknowledgement")
		if conflict := runEnrollAdvance(t, f, attachConversation, "--project", "example-other", "--role", "worker"); conflict.Code != contract.CodeStateConflict {
			t.Fatalf("asking for another project over the pending join: %s", conflict)
		}
		base := "agent-bus enroll advance --conversation " + attachConversation
		for _, command := range []string{
			base + " --digest " + shown.Data.Instructions.Digest,
			"agent-bus governance acknowledge --conversation " + attachConversation + " --intent " + shown.Data.Intent.ID + " --digest " + shown.Data.Instructions.Digest,
		} {
			before := requestCount(f)
			got := runBusCommand(t, f, command)
			for _, r := range requestWindow(f, before) {
				if r.path == "/v1/governance/acknowledge" {
					t.Fatalf("%q acknowledged the join of %s after the agent named example-other: %s", command, wiringProject, got)
				}
			}
			if got.Code != contract.CodeStateConflict || got.NextStep != nil && got.NextStep.Command != "" ||
				!strings.Contains(got.stdout, `"command":"`+base+` --project example-other --role worker"`) ||
				!strings.Contains(got.stdout, `"command":"`+base+" --project "+wiringProject+` --role worker"`) {
				t.Fatalf("%q: want a refusal with the command for each project and no single command: %s", command, got)
			}
		}
	})
	t.Run("a_refused_project_is_kept_after_the_pending_join_is_cancelled", func(t *testing.T) {
		// Risk (review D6-01-R1): the refused request for another project
		// is followed by the offered cancel, and a command that names only
		// the role is then enrolled in the one project that has an opening.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		shown := runEnrollAdvance(t, f, attachConversation, "--project", wiringProject, "--role", "worker")
		requireEnrollBoundary(t, shown, "acknowledgement")
		if conflict := runEnrollAdvance(t, f, attachConversation, "--project", "example-other", "--role", "worker"); conflict.Code != contract.CodeStateConflict {
			t.Fatalf("asking for another project over the pending join: %s", conflict)
		}
		requireBusOK(t, f, "agent-bus session cancel --intent "+shown.Data.Intent.ID)
		before := requestCount(f)
		got := runEnrollAdvance(t, f, attachConversation, "--role", "worker")
		for _, r := range requestWindow(f, before) {
			if r.path == "/v1/session/join" && r.body.Project == wiringProject && r.body.Role == "worker" {
				t.Fatalf("a join of %s was sent after the agent named example-other: %s", wiringProject, got)
			}
		}
		base := "agent-bus enroll advance --conversation " + attachConversation
		if got.Code != contract.CodeStateConflict || got.NextStep != nil && got.NextStep.Command != "" ||
			!strings.Contains(got.stdout, `"command":"`+base+` --project example-other --role worker"`) ||
			!strings.Contains(got.stdout, `"command":"`+base+" --project "+wiringProject+` --role worker"`) {
			t.Fatalf("want a refusal with the command for each project and no single command: %s", got)
		}
	})
	t.Run("a_project_named_after_a_cancel_is_kept", func(t *testing.T) {
		// Risk (whole-diff review D6-02): after a cancel the agent names only
		// a project, which is full, then only the role, and is enrolled in
		// the one other project that has an opening.
		f := newAttachAcceptance(t)
		publishLeadAndWorker(t, f, 1, 1)
		pending := runEnrollAdvance(t, f, attachConversation, "--role", "worker")
		requireEnrollBoundary(t, pending, "acknowledgement")
		requireBusOK(t, f, "agent-bus session cancel --intent "+pending.Data.Intent.ID)
		holdLead(t, f, "enroll-holder")
		held := runEnrollAdvance(t, f, "enroll-cancelled", "--role", "worker")
		requireEnrollBoundary(t, held, "acknowledgement")
		requireEnrollBoundary(t, runBusCommand(t, f, *held.Data.Next), "channel")
		f.ok(f.post("project/configure", wiringOperator, "kept-create-other", map[string]any{"action": "create", "project": "example-other"}), 200, nil)
		export := f.projectExport("example-other", 0,
			core.RoleEntry{Role: "worker", Limit: 4, Capacity: 1, Instructions: "Other worker instructions.", Grants: []string{"send", "observe"}})
		var plan struct {
			Digest string `json:"project_digest"`
		}
		f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
		f.ok(f.post("governance/publish", wiringOperator, "kept-publish-other", map[string]any{"export": export, "approved_digest": plan.Digest, "expected_revision": 0}), 200, nil)
		requireRoleQuestion(t, runEnrollAdvance(t, f, attachConversation, "--project", wiringProject))
		before := requestCount(f)
		got := runEnrollAdvance(t, f, attachConversation, "--role", "worker")
		for _, r := range requestWindow(f, before) {
			if r.path == "/v1/session/join" && r.body.Project == "example-other" {
				t.Fatalf("a join of example-other was sent after the agent named %s: %s", wiringProject, got)
			}
		}
		requireEnrollBoundary(t, got, "role")
	})
}

// TestEnrollExplainsAnUnavailableRole guards AD-9: enrolment says why a role
// cannot be joined, and passes on what the session's own read was told.
func TestEnrollExplainsAnUnavailableRole(t *testing.T) {
	t.Run("an_unpublished_role_is_not_available_and_never_full", func(t *testing.T) {
		// Risk: an unpublished role is reported as full, or with no reason at all.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		got := runEnrollAdvance(t, f, attachConversation, "--role", "example-unpublished")
		requireEnrollBoundary(t, got, "role")
		// D134: the wait is a status entry, in waits, and no choice is left.
		if len(got.Warnings) != 1 || got.Warnings[0].Code != contract.WarnScopeNotFound || got.Data.FullRoles == nil || len(*got.Data.FullRoles) != 0 ||
			len(got.Data.Choices) != 0 || len(got.Data.Waits) != 1 || got.Data.Waits[0].Message != "Wait to be assigned" ||
			got.Data.Next == nil || *got.Data.Next != "agent-bus enroll advance --conversation "+attachConversation+" --role example-unpublished" {
			t.Fatalf("an unpublished role must be reported as not available, with the wait entry: %s", got)
		}
	})
	t.Run("an_old_server_without_the_list_is_not_read_as_unpublished", func(t *testing.T) {
		// Risk (R2-8): a server that predates full_roles makes every full role look unpublished.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		holdLead(t, f, "enroll-holder")
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			var envelope, data map[string]json.RawMessage
			if record.path != "/v1/session/join" || json.Unmarshal(record.response, &envelope) != nil || json.Unmarshal(envelope["data"], &data) != nil || data["full_roles"] == nil {
				return false
			}
			delete(data, "full_roles")
			envelope["data"], _ = json.Marshal(data)
			body, _ := json.Marshal(envelope)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(record.status)
			_, _ = w.Write(body)
			return true
		}
		got := runEnrollAdvance(t, f, attachConversation, "--role", "lead")
		requireEnrollBoundary(t, got, "role")
		if len(got.Warnings) != 0 {
			t.Fatalf("a missing full_roles list was read as an unpublished role: %s", got)
		}
	})
	t.Run("a_joined_session_sees_its_stale_warning_as_received", func(t *testing.T) {
		// Risk (AD-5, review B8): enrolment reports ready and hides that the
		// instructions changed, or replaces an older server's text with its own.
		f := newAttachAcceptance(t)
		publishKeptRoles(t, f, 1)
		shown := runEnrollAdvance(t, f, attachConversation, "--role", "worker")
		requireEnrollBoundary(t, runBusCommand(t, f, *shown.Data.Next), "channel")
		publishKeptRoles(t, f, 2)
		const received = "Text from an older server."
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path != wakeStatusPath {
				return false
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(record.status)
			_, _ = w.Write(bytes.Replace(record.response, []byte(contract.Message(contract.WarnAcknowledgementStale)), []byte(received), 1))
			return true
		}
		got := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, got, "channel")
		if len(got.Warnings) != 1 || got.Warnings[0].Code != contract.WarnAcknowledgementStale || got.Warnings[0].Message != received ||
			!strings.HasPrefix(got.Warnings[0].Command, "agent-bus governance inspect --conversation "+attachConversation) {
			t.Fatalf("the stale warning was not passed on as received: %s", got)
		}
	})
	t.Run("text_output_shows_full_roles_and_warnings", func(t *testing.T) {
		// Risk: the reason for a full role and the warnings exist only in JSON.
		rerun := "agent-bus enroll advance --conversation " + attachConversation + " --role lead"
		handlers := cli.Handlers{"enroll.advance": func(context.Context, map[string]string, io.Reader) (contract.Result, error) {
			return contract.Result{Code: contract.CodeOK, Warnings: []contract.Warning{{Code: contract.WarnAcknowledgementStale, Command: "agent-bus governance inspect --conversation example"}},
				Data: map[string]any{"boundary": "role", "next_command": rerun,
					"choices":    []map[string]any{},
					"waits":      []map[string]any{{"message": "Wait to be assigned"}},
					"full_roles": []map[string]any{{"message": "All slots for lead in example are held (1 of 1). The limit is an admin setting.", "command": "agent-bus session status --project example", "approver": "operator"}},
				}}, nil
		}}
		var stdout, stderr bytes.Buffer
		exit := cli.MainWithHandlers([]string{"enroll", "advance", "--conversation", attachConversation}, nil, &stdout, &stderr, handlers)
		want := "ok: role\nagent-bus: acknowledgement_stale: " + contract.Message(contract.WarnAcknowledgementStale) + "\nagent-bus governance inspect --conversation example\n" +
			"Wait to be assigned\n" + // D134: a status line, and no approver tag anywhere.
			"All slots for lead in example are held (1 of 1). The limit is an admin setting.: agent-bus session status --project example\nThe operator runs this with `!`.\n" + rerun + "\n"
		if exit != 0 || stdout.String() != want || stderr.Len() != 0 {
			t.Fatalf("text output must show warnings and full roles:\n%s", stdout.String())
		}
	})
}

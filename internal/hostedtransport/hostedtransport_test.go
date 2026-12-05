//go:build hostedintegration && (linux || darwin)

package hostedtransport

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
)

func TestDiscoveryRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, mode   string
		fallback, ok bool
		probes       int
	}{
		{"userdata", "", false, true, 1},
		{"hostname", "hostname", false, false, 0},
		{"non-loopback", "non-loopback", false, false, 0},
		{"https", "https", false, false, 0},
		{"redirect", "redirect", false, false, 1},
		{"stale-pid-with-dev-fallback", "stale", true, true, 1},
		{"failed-probe-with-dev-fallback", "unavailable", true, true, 2},
		{"group-writable-record", "group-writable-record", true, false, 0},
		{"group-writable-directory", "group-writable-directory", true, false, 0},
		{"nested-identity", "nested", false, false, 1},
		{"descriptor-deadline", "stall", false, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var f *t3double.Fixture
			f = t3double.New(func(stage string) t3double.Action {
				if stage == "descriptor" && f.Counts().Descriptor == 1 {
					return t3double.Action{Mode: tc.mode, Status: map[string]int{"unavailable": 503}[tc.mode], Body: map[string]string{"nested": `{"environment":{"environmentId":"fixture"}}`}[tc.mode]}
				}
				return t3double.Action{}
			})
			base := f.Base(t)
			path := filepath.Join(base, "userdata", "server-runtime.json")
			origin, pid := f.Origin(), os.Getpid()
			if replacement := map[string]string{"hostname": "http://" + strings.Repeat("x", 2), "non-loopback": "http://" + net.IPv4bcast.String(), "https": strings.Replace(origin, "http://", "https://", 1)}[tc.mode]; replacement != "" {
				origin = replacement
			} else if tc.mode == "stale" {
				pid = 1<<31 - 1
			}
			refusedOrigin := tc.mode == "hostname" || tc.mode == "non-loopback" || tc.mode == "https"
			data := fmt.Appendf(nil, `{"version":1,"pid":%d,"origin":%q}`, pid, origin)
			if refusedOrigin && loopbackOrigin(origin) != "" || os.WriteFile(path, data, 0600) != nil || tc.fallback && f.WriteRuntime(base, "dev") != nil {
				t.Fatal("fixture origin or runtime setup differs")
			}
			if tc.mode == "group-writable-record" && os.Chmod(path, 0620) != nil {
				t.Fatal("group-writable runtime setup failed")
			}
			if tc.mode == "group-writable-directory" && os.Chmod(filepath.Dir(path), 0720) != nil {
				t.Fatal("group-writable runtime directory setup failed")
			}
			e, err := Discover(t.Context(), base, "")
			if err != map[bool]error{false: DiscoveryRefused}[tc.ok] || (e.ID() == f.EnvironmentID()) != tc.ok || f.Counts() != (t3double.Counts{Descriptor: tc.probes}) {
				t.Fatal("discovery binding, refusal, or request counts differ")
			}
		})
	}
}

func TestRPCRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, mode, body string
		status, configs  int
		want             error
	}{
		{"401", "", "", 401, 0, AuthRefused},
		{"426-no-retry", "", "", 426, 0, VersionUnsupported},
		{"malformed-reply", "", "{", 0, 1, RPCError{ResponseInvalid, false}},
		{"wrong-correlation", "wrong_id", "", 0, 1, RPCError{ResponseInvalid, false}},
		{"config-deadline", "stall", "", 0, 1, RPCError{TimedOut, false}},
		{"caller-deadline-late-reply", "late", "", 0, 1, RPCError{TimedOut, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := t3double.New(func(stage string) t3double.Action {
				if stage == "config" && tc.mode == "late" {
					time.Sleep(2 * time.Second)
				}
				return map[string]t3double.Action{"upgrade": {Status: tc.status}, "config": {Mode: tc.mode, Body: tc.body}}[stage]
			})
			e, c := pairFixture(t, f)
			ctx, cancel := context.WithTimeout(t.Context(), map[bool]time.Duration{true: time.Second, false: 2 * shortLimit}[tc.mode == "late"])
			defer cancel()
			id, err := e.SelectProvider(ctx, c, "codex", "codex-model")
			counts := f.Counts()
			if id != "" || err != tc.want || counts.Upgrade != 1 || counts.Protocol2 != 1 || counts.Config != tc.configs || counts.Launch != 0 || tc.mode == "stall" && ctx.Err() != nil {
				t.Fatal("RPC refusal, deadline, or request counts differ")
			}
		})
	}
}

func TestLaunchReplyValidation(t *testing.T) {
	const payload = `{"commandId":"example-command","threadId":"example-thread","projectId":"example-project","title":"Example","runtimeMode":"approval-required","interactionMode":"default","workspaceStrategy":{"type":"root"},"modelSelection":{"instanceId":"example-instance","model":"example-model"}}`
	const valid = `{"threadId":"example-thread","projection":{"thread":{"id":"example-thread"},"messages":[],"runs":[]},"resumed":false}`
	launchPayload := func(context.Context) ([]byte, error) { return []byte(payload), nil }
	check := func(t *testing.T, body string, want error) {
		t.Helper()
		f := t3double.New(func(stage string) t3double.Action {
			if stage == "launch-after-commit" {
				return t3double.Action{Body: `{"_tag":"Success","value":` + body + `}`}
			}
			return t3double.Action{}
		})
		e, c := pairFixture(t, f)
		if err := e.Launch(t.Context(), c, "example-thread", launchPayload); err != want || f.Counts().Launch != 1 {
			t.Fatalf("launch error = %v, want %v after one write", err, want)
		}
	}
	t.Run("valid", func(t *testing.T) { check(t, valid, nil) })
	invalid := RPCError{ResponseInvalid, true}
	for _, tc := range []struct{ name, old, replacement string }{
		{"top-level-id", `"threadId":"example-thread"`, `"threadId":"other-thread"`},
		{"projection-id", `"id":"example-thread"`, `"id":"other-thread"`},
		{"absent-resumed", `,"resumed":false`, ""},
		{"present-sequence", `"resumed":false`, `"resumed":false,"sequence":1`},
	} {
		t.Run(tc.name, func(t *testing.T) { check(t, strings.Replace(valid, tc.old, tc.replacement, 1), invalid) })
	}
	t.Run("null-arrays", func(t *testing.T) {
		check(t, strings.Replace(valid, `"messages":[]`, `"messages":null`, 1), invalid)
		check(t, strings.Replace(valid, `"runs":[]`, `"runs":null`, 1), invalid)
	})
}

func pairFixture(t *testing.T, f *t3double.Fixture) (Environment, Credential) {
	t.Helper()
	e, err := Discover(t.Context(), f.Base(t), "")
	c, exchange := e.Exchange(t.Context(), f.Code())
	if err != nil || e.ID() != f.EnvironmentID() || exchange != nil || c.EnvironmentID != e.ID() || c.Scopes() != [2]string{ReadGrant, OperateGrant} || f.Counts().Exchange != 1 {
		t.Fatal("fixture exchange failed")
	}
	return e, c
}

func TestCanaryChannels(t *testing.T) {
	channels := []string{"stdout", "stderr", "logs", "request-log", "errors", "result"}
	files, dir := make([]*os.File, len(channels)), t.TempDir()
	for i, ch := range channels {
		file, err := os.OpenFile(filepath.Join(dir, ch), os.O_CREATE|os.O_RDWR, 0600)
		if err != nil {
			t.Fatal("capture setup failed")
		}
		defer file.Close()
		files[i] = file
	}
	stdout, stderr, logger := os.Stdout, os.Stderr, log.Writer()
	defer func() { os.Stdout, os.Stderr = stdout, stderr; log.SetOutput(logger) }()
	os.Stdout, os.Stderr = files[0], files[1]
	log.SetOutput(files[2])
	var f *t3double.Fixture
	f = t3double.New(func(stage string) t3double.Action {
		if stage == "upgrade" && f.Counts().Upgrade == 3 {
			return t3double.Action{Status: 401, Body: f.Code() + f.Bearer()}
		}
		return t3double.Action{}
	})
	e, c := pairFixture(t, f)
	for _, tc := range []struct {
		provider, model, id string
		want                error
	}{{"claude_code", "claude-model", "claude-instance", nil}, {"codex", "codex-model", "codex-instance", nil}, {"codex", "codex-model", "", AuthRefused}} {
		id, err := e.SelectProvider(t.Context(), c, tc.provider, tc.model)
		_, errorCapture := fmt.Fprintln(files[4], err)
		_, resultCapture := fmt.Fprintf(files[5], "%v %#v %s\n", c, c, id)
		if id != tc.id || err != tc.want || errorCapture != nil || resultCapture != nil {
			t.Fatal("canary authentication control or capture differs")
		}
	}
	_, reused := e.Exchange(t.Context(), f.Code())
	_, requestCapture := fmt.Fprint(files[3], f.RequestLog())
	if _, err := fmt.Fprintln(files[4], reused); err != nil || requestCapture != nil || reused != AuthRefused || f.Counts().Exchange != 2 {
		t.Fatal("code reuse or capture differs")
	}
	canary := f.Bearer()
	plants := []string{"", canary, fmt.Sprintf(`\u%04x%s`, canary[0], canary[1:]), url.QueryEscape(canary), base64.StdEncoding.EncodeToString([]byte(canary))}
	for i, file := range files {
		for j, plant := range plants {
			if j > 0 && os.WriteFile(file.Name(), []byte(plant), 0600) != nil {
				t.Fatalf("capture plant failed for %s case %d", channels[i], j)
			}
			data, err := os.ReadFile(file.Name())
			if err != nil || f.CleanText(string(data)) != (j == 0) {
				t.Fatalf("capture check failed for %s case %d", channels[i], j)
			}
		}
	}
}

func launchDispatchThread(t *testing.T, e Environment, c Credential, threadID string) {
	t.Helper()
	err := e.Launch(t.Context(), c, threadID, func(context.Context) ([]byte, error) {
		return EncodeCreate(CreateInput{
			CommandID: "create-thread", ThreadID: threadID, ProjectID: "example-project", Title: "Example",
			ModelSelection: ModelSelection{InstanceID: "codex-instance", Model: "codex-model"},
		})
	})
	if err != nil {
		t.Fatalf("create control failed: %v", err)
	}
}

func TestDispatchAndProject(t *testing.T) {
	var f *t3double.Fixture
	f = t3double.New(func(stage string) t3double.Action {
		if stage == "dispatch-after-commit" {
			switch len(f.TurnTexts()) {
			case 3:
				return t3double.Action{Body: `{"_tag":"Success","value":{"sequence":2,"extra":true}}`}
			case 4:
				return t3double.Action{Mode: "drop"}
			case 5:
				return t3double.Action{Mode: "stall"}
			}
		}
		return t3double.Action{}
	})
	e, c := pairFixture(t, f)
	in := DispatchInput{ThreadID: "turn-thread", CommandID: "first-turn", MessageID: "turn-message", Text: "Example turn"}
	launchDispatchThread(t, e, c, in.ThreadID)

	first, err := e.Dispatch(t.Context(), c, in)
	replay, replayErr := e.Dispatch(t.Context(), c, in)
	if err != nil || replayErr != nil || first.Sequence == 0 || replay != first {
		t.Fatal("dispatch or receipt replay failed")
	}
	p, err := e.Lookup(t.Context(), c, in.ThreadID)
	r, found := p.RunFor(in.MessageID)
	if err != nil || len(p.Runs) != 1 || !found || r.ID == "" || r.UserMessageID != in.MessageID || r.State != "running" || r.Terminal() {
		t.Fatal("projection did not contain the single initiating run")
	}
	texts := f.TurnTexts()
	if len(texts) != 2 || texts[0] != in.Text || texts[1] != in.Text || strings.Contains(f.RequestLog(), in.Text) {
		t.Fatal("turn text capture or symbolic request log differs")
	}
	if _, found := p.RunFor("other-message"); found {
		t.Fatal("unmatched message found")
	}
	if !f.SetRunState(r.ID, "completed") {
		t.Fatal("could not mark the run completed")
	}
	p, err = e.Lookup(t.Context(), c, in.ThreadID)
	terminal, found := p.RunFor(in.MessageID)
	if err != nil || !found || terminal.ID != r.ID || !terminal.Terminal() {
		t.Fatal("projection did not reflect terminal state")
	}

	for _, tc := range []struct {
		command, message string
		kind             Kind
	}{
		{"extra-reply-member", in.MessageID, ResponseInvalid},
		{"dropped-reply", "dropped-message", Disconnected},
		{"blocked-reply", "blocked-message", TimedOut},
	} {
		t.Run(tc.command, func(t *testing.T) {
			attempt := in
			attempt.CommandID, attempt.MessageID = tc.command, tc.message
			start := time.Now()
			result, err := e.Dispatch(t.Context(), c, attempt)
			if err != (RPCError{tc.kind, true}) || result != (DispatchResult{}) {
				t.Fatalf("dispatch error = %v, want possible write with %v", err, tc.kind)
			}
			if tc.kind == TimedOut && time.Since(start) > rpcLimits[true]+2*time.Second {
				t.Fatal("dispatch exceeded write limit plus allowance")
			}
			p, lookupErr := e.Lookup(t.Context(), c, in.ThreadID)
			_, found := p.RunFor(tc.message)
			if lookupErr != nil || found != (tc.message != in.MessageID) {
				t.Fatal("projection did not confirm the write and reject an ambiguous match")
			}
		})
	}
}

func TestDoubleRejectsDispatchShape(t *testing.T) {
	f := t3double.New(nil)
	e, c := pairFixture(t, f)
	launchDispatchThread(t, e, c, "turn-thread")
	const valid = `{"type":"message.dispatch","commandId":"command","threadId":"turn-thread","messageId":"message","text":"Example","attachments":[],"dispatchMode":{"type":"start_immediately"},"createdBy":"user","creationSource":"web"}`
	for _, tc := range []struct{ name, old, replacement string }{
		{"string-mode", `{"type":"start_immediately"}`, `"start_immediately"`},
		{"missing-text", `,"text":"Example"`, ""},
		{"missing-attachments", `,"attachments":[]`, ""},
		{"missing-attribution", `,"createdBy":"user"`, ""},
		{"missing-source", `,"creationSource":"web"`, ""},
		{"fresh-context", `"text":"Example"`, `"text":"Example","freshContext":false`},
		{"model-selection", `"text":"Example"`, `"text":"Example","modelSelection":{}`},
		{"valid", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reply struct{ Sequence uint64 }
			payload := strings.Replace(valid, tc.old, tc.replacement, 1)
			err := e.rpc(t.Context(), c, dispatchMethod, []byte(payload), &reply, "", nil)
			if tc.name == "valid" {
				if err != nil || reply.Sequence == 0 || len(f.TurnTexts()) != 1 {
					t.Fatal("valid payload did not produce a receipt")
				}
			} else if err != (RPCError{Disconnected, true}) || len(f.TurnTexts()) != 0 {
				t.Fatal("invalid payload was not refused")
			}
		})
	}
}

func TestRunTerminal(t *testing.T) {
	for _, state := range []string{"completed", "interrupted", "failed", "cancelled", "rolled_back"} {
		if !(Run{State: state}).Terminal() {
			t.Errorf("state %q should be terminal", state)
		}
	}
	for _, state := range []string{"preparing", "queued", "starting", "running", "waiting", "releasing", ""} {
		if (Run{State: state}).Terminal() {
			t.Errorf("state %q should not be terminal", state)
		}
	}
}

func TestRunFor(t *testing.T) {
	const projection = `{"thread":{"id":"thread"},"messages":[],"runs":[{"id":"run","userMessageId":"message","status":"completed"}]}`
	var p Projection
	if err := json.Unmarshal([]byte(projection), &p); err != nil || !p.matches("thread") {
		t.Fatal("could not decode thread projection")
	}
	run, found := p.RunFor("message")
	if !found || run != (Run{ID: "run", UserMessageID: "message", State: "completed"}) || !run.Terminal() {
		t.Fatal("did not decode and match the terminal run")
	}
	if _, found := p.RunFor("other-message"); found {
		t.Fatal("matched a different message")
	}
	p.Runs[0].ID = ""
	if _, found := p.RunFor("message"); found {
		t.Fatal("matched a run without an ID")
	}
	p.Runs[0] = run
	p.Runs = append(p.Runs, Run{ID: "second-run", UserMessageID: "message", State: "queued"})
	if _, found := p.RunFor("message"); found {
		t.Fatal("matched an ambiguous message")
	}
}

func TestInterruptExactRun(t *testing.T) {
	var f *t3double.Fixture
	f = t3double.New(func(stage string) t3double.Action {
		if stage == "interrupt" {
			switch len(f.InterruptPayloads()) {
			case 1:
				return t3double.Action{Mode: "drop"}
			case 2:
				return t3double.Action{Mode: "waiting"}
			}
		}
		return t3double.Action{}
	})
	e, c := pairFixture(t, f)
	const thread = "stop-thread"
	launchDispatchThread(t, e, c, thread)
	for _, message := range []string{"stop-message", "newer-message"} {
		if _, err := e.Dispatch(t.Context(), c, DispatchInput{ThreadID: thread, CommandID: message, MessageID: message}); err != nil {
			t.Fatalf("fixture dispatch failed: %v", err)
		}
	}
	p, err := e.Lookup(t.Context(), c, thread)
	run, found := p.RunFor("stop-message")
	if err != nil || !found || run.State != "running" {
		t.Fatalf("fixture run missing: %v", err)
	}
	for _, row := range []struct {
		state string
		err   error
	}{{"interrupted", nil}, {"interrupted", RPCError{Disconnected, true}}, {"waiting", nil}} {
		if !f.SetRunState(run.ID, "running") {
			t.Fatal("could not reset the target run")
		}
		result, err := e.Interrupt(t.Context(), c, thread, run.ID)
		if err != row.err || (result.Sequence != 0) != (row.err == nil) {
			t.Fatalf("interrupt receipt = %+v, %v, want error %v", result, err, row.err)
		}
		p, err := e.Lookup(t.Context(), c, thread)
		ended, endedFound := p.RunFor("stop-message")
		newer, newerFound := p.RunFor("newer-message")
		if err != nil || !endedFound || ended.State != row.state || !newerFound || newer.State != "running" {
			t.Fatalf("interrupt did not change only its target: %v", err)
		}
	}
	payloads := f.InterruptPayloads()
	if got := f.Counts(); len(payloads) != 3 || got.Interrupt != 3 || got.Dispatch != 5 || got.Turns != 2 {
		t.Fatalf("unexpected interrupt counts: %+v", got)
	}
	commandIDs := map[string]bool{}
	for _, payload := range payloads {
		var fields map[string]string
		if json.Unmarshal([]byte(payload), &fields) != nil || len(fields) != 4 || fields["type"] != "run.interrupt" ||
			fields["threadId"] != thread || fields["runId"] != run.ID || fields["commandId"] == "" || commandIDs[fields["commandId"]] {
			t.Fatal("interrupt payload did not contain exactly the pinned fields and a fresh command ID")
		}
		commandIDs[fields["commandId"]] = true
	}
	if _, err := e.Interrupt(t.Context(), c, thread, "missing-run"); err != (RPCError{RPCFailed, true}) {
		t.Fatalf("unknown-run interrupt error = %v", err)
	}
	held := f.SeedQueuedRun(thread, "held-message", true)
	unheld := f.SeedQueuedRun(thread, "unheld-message", false)
	p, err = e.Lookup(t.Context(), c, thread)
	want := []Run{{ID: held, UserMessageID: "held-message", State: "queued", QueueHeld: true},
		{ID: unheld, UserMessageID: "unheld-message", State: "queued"}}
	if err != nil || len(p.Runs) != 4 || !slices.Equal(p.Runs[2:], want) {
		t.Fatalf("queued fixture runs did not survive projection: %v", err)
	}
}

// Keep unknown outcomes and ambiguous writes from being read as successful stop replies.
func TestForceStopOutcomesAndWriteErrors(t *testing.T) {
	modes := []string{"", "released", "releasing", "shared", "unknown", "", "drop"}
	var f *t3double.Fixture
	f = t3double.New(func(stage string) t3double.Action {
		if stage == "force_stop" {
			return t3double.Action{Mode: modes[f.Counts().ForceStop]}
		}
		return t3double.Action{}
	})
	e, c := pairFixture(t, f)
	const thread = "force-stop-thread"
	launchDispatchThread(t, e, c, thread)
	for _, message := range []string{"older-message", "current-message"} {
		if _, err := e.Dispatch(t.Context(), c, DispatchInput{ThreadID: thread, CommandID: message, MessageID: message}); err != nil {
			t.Fatalf("fixture dispatch failed: %v", err)
		}
	}
	p, err := e.Lookup(t.Context(), c, thread)
	older, olderFound := p.RunFor("older-message")
	current, currentFound := p.RunFor("current-message")
	if err != nil || !olderFound || !currentFound {
		t.Fatalf("fixture runs missing: %v", err)
	}
	for _, want := range []string{"killed", "released", "releasing", "shared"} {
		if outcome, err := e.ForceStop(t.Context(), c, thread, current.ID); outcome != want || err != nil {
			t.Fatalf("force-stop = %q, %v, want %q", outcome, err, want)
		}
	}
	if outcome, err := e.ForceStop(t.Context(), c, thread, current.ID); outcome != "" || !errors.Is(err, ResponseInvalid) {
		t.Fatalf("unknown force-stop outcome = %q, %v", outcome, err)
	}
	// A newer run must fence force-stop of a stale run ID.
	if outcome, err := e.ForceStop(t.Context(), c, thread, older.ID); outcome != "" || !errors.Is(err, Superseded) {
		t.Fatalf("stale force-stop = %q, %v", outcome, err)
	}
	if !f.SetRunState(current.ID, "running") {
		t.Fatal("could not reset the target run")
	}
	if outcome, err := e.ForceStop(t.Context(), c, thread, current.ID); outcome != "" || err != (RPCError{Disconnected, true}) {
		t.Fatalf("lost force-stop reply = %q, %v, want possible write", outcome, err)
	}
	p, err = e.Lookup(t.Context(), c, thread)
	stopped, found := p.RunFor("current-message")
	if err != nil || !found || stopped.State != "interrupted" {
		t.Fatalf("lost reply fixture did not apply force-stop: %v", err)
	}
}

func TestNonTerminalProjection(t *testing.T) {
	const raw = `{"runs":[{"id":"one","status":"completed"},{"id":"two","status":"running"},` +
		`{"id":"three","status":"queued","queueHeld":true},{"id":"four","status":"queued"},{"id":"five","status":"interrupted"}]}`
	var p Projection
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatal(err)
	}
	want := []Run{{ID: "two", State: "running"}, {ID: "three", State: "queued", QueueHeld: true}, {ID: "four", State: "queued"}}
	if got := p.NonTerminal(); !slices.Equal(got, want) {
		t.Fatalf("non-terminal runs = %+v, want %+v", got, want)
	}
}

func TestOriginBindingScope(t *testing.T) {
	var first, second OriginBinding
	a := Environment{id: "fixture-environment", origin: "http://bus.example.test", binding: &first}
	b := Environment{id: a.id, origin: "http://other.example.test", binding: &first}
	if !a.originMatches() {
		t.Fatal("first origin was refused")
	}
	if b.originMatches() {
		t.Fatal("changed origin was accepted for the same environment")
	}
	b.binding = &second
	if !b.originMatches() {
		t.Fatal("another installation inherited the first origin")
	}
	if !a.originMatches() {
		t.Fatal("an origin refusal replaced the original binding")
	}
}

func TestOriginBindingRefusesCredentials(t *testing.T) {
	var binding OriginBinding
	a, b := t3double.New(nil), t3double.New(nil)
	baseA, baseB := a.Base(t), b.Base(t)
	first, err := binding.Discover(t.Context(), baseA, "")
	if err != nil {
		t.Fatalf("initial discovery failed: %v", err)
	}
	refused, err := binding.Discover(t.Context(), baseB, "")
	if err != EnvironmentChanged || refused != (Environment{}) || first.ID() != b.EnvironmentID() {
		t.Fatal("second origin advertising the same environment was not refused")
	}

	other := Environment{id: b.EnvironmentID(), origin: b.Origin(), binding: &binding}
	if _, err := other.Exchange(t.Context(), b.Code()); err != EnvironmentChanged {
		t.Fatalf("exchange to second origin returned %v", err)
	}
	c, err := first.Exchange(t.Context(), a.Code())
	if err != nil {
		t.Fatalf("exchange to first origin returned %v", err)
	}
	if a.CredentialRequests() != 1 {
		t.Fatal("first origin did not record the exchange form")
	}
	in := DispatchInput{ThreadID: "bound-thread", CommandID: "bound-command", MessageID: "bound-message", Text: "Example turn"}
	if _, err := other.Dispatch(t.Context(), c, in); err != EnvironmentChanged {
		t.Fatalf("dispatch to second origin returned %v", err)
	}
	if b.Counts() != (t3double.Counts{Descriptor: 1}) {
		t.Fatal("second origin received a request beyond its descriptor probe")
	}
	if b.CredentialRequests() != 0 {
		t.Fatal("second origin received credentials")
	}

	first, err = binding.Discover(t.Context(), baseA, "")
	if err != nil {
		t.Fatalf("rediscovery of first origin failed: %v", err)
	}
	launchDispatchThread(t, first, c, in.ThreadID)
	beforeDispatch := a.CredentialRequests()
	if result, err := first.Dispatch(t.Context(), c, in); err != nil || result.Sequence == 0 {
		t.Fatal("dispatch to first origin failed")
	}
	if a.CredentialRequests() != beforeDispatch+1 {
		t.Fatal("first origin did not record the dispatch bearer")
	}
}

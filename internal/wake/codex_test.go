package wake

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// codexCall sends a tools/call the way Codex does: the thread id rides in
// params._meta, beside the name and the arguments, never inside them.
func codexCall(c *scriptedClient, meta any, name string, args object) int {
	c.t.Helper()
	c.calls++
	c.tools[c.calls] = name
	params := object{"name": name, "arguments": args}
	if meta != nil {
		params["_meta"] = meta
	}
	raw, err := json.Marshal(object{"jsonrpc": "2.0", "id": c.calls, "method": "tools/call", "params": params})
	must(c.t, err)
	c.send(string(raw))
	return c.calls
}

// codexThread is the _meta of a captured Codex call for one thread.
func codexThread(id string) object {
	return object{"threadId": id, "x-codex-turn-metadata": object{"thread_id": id}}
}

// Risk (NFR-002, Codex side): a cancelled form leaves state that breaks the
// next $agent-bus: the server is bound or joined, the thread is no longer
// fixed, the conversation lock is gone, or the form does not open again.
//
// It drives the built `agent-bus attach --provider codex` as a scripted MCP
// client against a real bus, and owns join_cancelled for the delegation gate.
func TestCodexModeCancelLeavesUnbound(t *testing.T) {
	bus := startCandidateBus(t, buildAgentBus(t))
	publishLeadAndWorker(bus)
	const thread, worker = "example-thread-cancelled", candidateProject + "/worker"
	c := attachScripted(t, bus, true, "attach", "--provider", "codex")

	id := codexCall(c, codexThread(thread), "join_form", object{})
	form := c.form("the form")
	c.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":` + strconv.Itoa(id) + `}}`)
	c.refused(id, "join_cancelled")
	// An accept that arrives after the cancel is not a commit.
	c.answer(form, accept(worker))

	// Still unbound, and nothing joined: the form opens again for this thread.
	c.refused(codexCall(c, codexThread(thread), "message_read", object{}), "not_member")
	id = codexCall(c, codexThread(thread), "join_form", object{})
	again := c.form("the form of the next join_form")
	c.answer(again, `{"action":"cancel"}`)
	c.refused(id, "join_cancelled")
	// The thread stays fixed: another thread's call is refused.
	c.refused(codexCall(c, codexThread("example-thread-other"), "join_form", object{}), "state_conflict")
	// The lock is still held by this process: a second server for the thread
	// is refused on its first call, after the lock wait.
	second := attachScripted(t, bus, true, "attach", "--provider", "codex")
	second.refused(codexCall(second, codexThread(thread), "join_form", object{}), "conversation_held")
}

// codexFake stands behind a Codex-mode server. It records, in order, every
// lookup the server makes: the conversation lock, a read of the saved state, a
// session binding and each client call.
type codexFake struct {
	*fakeJoins
	local *cli.Local // When set, the lock is the real one.

	mu       sync.Mutex
	seen     []string
	saved    cli.Conversation // What the saved state holds for the thread.
	bearer   string           // Stands for the saved entry's bearer; a binding carries it.
	holdErr  error            // Refuses the next lock, once.
	bindErr  error
	released int
}

type codexBound struct{}

func (f *codexFake) note(what string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, what)
}

func (f *codexFake) lookups() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.seen)
}

func (f *codexFake) save(state cli.Conversation) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.saved = state
}

func (f *codexFake) hold(thread string) (func() error, error) {
	f.note("lock " + thread)
	f.mu.Lock()
	err := f.holdErr
	f.holdErr = nil
	f.mu.Unlock()
	if err != nil {
		return nil, err
	}
	release := func() error { return nil }
	if f.local != nil {
		if release, err = f.local.HoldConversation(thread, time.Second); err != nil {
			return nil, err
		}
	}
	return func() error {
		f.mu.Lock()
		f.released++
		f.mu.Unlock()
		return release()
	}, nil
}

func (f *codexFake) state(thread string) (cli.Conversation, error) {
	f.note("state " + thread)
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.saved, nil
}

func (f *codexFake) bind(ctx context.Context, thread, session string) (context.Context, error) {
	f.note("bind " + thread + " " + session)
	f.mu.Lock()
	err, bearer := f.bindErr, f.bearer
	f.mu.Unlock()
	if err != nil {
		return ctx, err
	}
	return context.WithValue(ctx, codexBound{}, session+bearer), nil
}

func (f *codexFake) JoinChoices(ctx context.Context, thread string) ([]cli.JoinChoice, error) {
	f.note("choices " + thread)
	return f.fakeJoins.JoinChoices(ctx, thread)
}

func (f *codexFake) EnrollAdvance(ctx context.Context, opts map[string]string, in io.Reader) (contract.Result, error) {
	f.note("advance " + opts["conversation"])
	return f.fakeJoins.EnrollAdvance(ctx, opts, in)
}

func (f *codexFake) Call(ctx context.Context, request cli.Request) (cli.Reply, error) {
	session, _ := ctx.Value(codexBound{}).(string)
	f.note("call " + request.Operation + " " + request.Conversation + " as " + session)
	return f.fakeJoins.Call(ctx, request)
}

func (f *codexFake) Acknowledge(context.Context, string, string, string, *string) (cli.Reply, error) {
	f.note("acknowledge")
	return cli.Reply{}, contract.Refuse(contract.CodeForbidden)
}

func (f *codexFake) ReplayToolAttempt(ctx context.Context, _, op, thread string) (cli.Reply, error) {
	session, _ := ctx.Value(codexBound{}).(string)
	f.note("replay " + op + " " + thread + " as " + session)
	return cli.Reply{}, contract.Refuse(contract.CodeForbidden)
}

// startCodex runs the Codex server mode over pipes on fake, with a client that
// declared form elicitation.
func startCodex(t *testing.T, fake *codexFake) *scriptedClient {
	t.Helper()
	if fake.fakeJoins == nil {
		fake.fakeJoins = &fakeJoins{}
	}
	ctx, cancel := joinWait(t)
	in, input := io.Pipe()
	output, out := io.Pipe()
	mode := &codexMode{hold: fake.hold, state: fake.state, session: fake.bind}
	served := make(chan int, 1)
	go func() { served <- mode.serve(fake, in, out, &diagnostic{out: io.Discard}, time.Second) }()
	c, scanned := newScriptedClient(t, ctx, input, output)
	t.Cleanup(func() {
		input.Close()
		if code := <-served; code != 0 {
			t.Errorf("the server ended with %d when its input closed", code)
		}
		out.Close()
		<-scanned
		cancel()
		// No channel notification is ever sent to Codex.
		for len(c.notices) > 0 {
			t.Errorf("the server sent Codex the notification %s", (<-c.notices).Method)
		}
	})
	c.initialize(true)
	return c
}

// codexJoined is the enrol result of a joined session as enrolment returns it
// today: the Claude channel boundary with its confirm command. It also saves
// the session, as the real client does.
func (f *codexFake) codexJoined(thread string) func() (contract.Result, error) {
	return func() (contract.Result, error) {
		f.save(cli.Conversation{Session: sessionID, Project: "example-alpha", Role: "worker"})
		command := "agent-bus attach --conversation " + thread + " --channel-nonce <from the prompt>"
		return contract.Result{Code: contract.CodeOK, Data: object{"conversation_ref": thread, "boundary": "channel", "actor": "agent", "intent": nil,
			"session": sessionID, "choices": []object{{"label": "Confirm the wake channel", "command": command, "approver": "agent"}},
			"waited_seconds": 0, "next_command": nil}}, nil
	}
}

// handPolling requires a joined result that hands Codex nothing of the Claude
// channel: the hand_polling boundary, no choice and no command.
func handPolling(t *testing.T, out joinOutcome) {
	t.Helper()
	var data struct {
		Boundary, Actor string
		Session         *string
		Choices         []any
		Next            *string `json:"next_command"`
	}
	must(t, json.Unmarshal(out.Data, &data))
	if out.Code != "ok" || data.Boundary != "hand_polling" || data.Actor != "none" || data.Session == nil || *data.Session != sessionID ||
		len(data.Choices) != 0 || data.Next != nil || strings.Contains(string(out.Data), "attach") || strings.Contains(string(out.Data), "nonce") {
		t.Fatalf("joined result = %s %s, want hand_polling with no channel command", out.Code, out.Data)
	}
}

// Risk (D8, the identity property): a model-named or foreign identity binds.
// A call whose _meta.threadId is missing, malformed or another thread's
// reaches the conversation lock, a state or credential read or the client; a
// thread id is taken from the arguments; or the fixed thread changes.
func TestCodexModeThreadIdentity(t *testing.T) {
	const threadT, threadU = "example-thread-t", "example-thread-u"
	const noThread = "restart Codex; this call carried no thread id"
	local, _, state := startLocal(t)
	fake := &codexFake{local: local}
	c := startCodex(t, fake)

	for name, meta := range map[string]any{
		"no _meta": nil, "empty _meta": object{}, "empty id": object{"threadId": ""}, "a number": object{"threadId": 7},
		"an object": object{"threadId": object{"threadId": threadT}}, "a space": object{"threadId": "example thread"},
		"too long": object{"threadId": strings.Repeat("a", 129)}, "only the turn metadata": object{"x-codex-turn-metadata": object{"thread_id": threadT}},
		"the wrong case": object{"threadid": threadT},
	} {
		for _, tool := range []string{"join_form", "message_read"} {
			if out := c.refused(codexCall(c, meta, tool, object{}), contract.CodeRequestInvalid); out.NextStep.Command == nil || *out.NextStep.Command != noThread {
				t.Errorf("%s, %s: next step = %+v, want %q", name, tool, out.NextStep, noThread)
			}
		}
	}
	// A thread id in the arguments is not an identity: no tool takes one.
	c.refused(codexCall(c, nil, "join_form", object{"threadId": threadT, "conversation": threadT}), contract.CodeRequestInvalid)
	c.send(`{"jsonrpc":"2.0","id":"example-list","method":"tools/list"}`)
	var listed struct {
		Tools []struct {
			Name        string
			InputSchema struct{ Properties map[string]json.RawMessage }
		}
	}
	must(t, json.Unmarshal(c.next("the tool list").Result, &listed))
	for _, tool := range listed.Tools {
		for _, member := range []string{"conversation", "threadId", "thread_id"} {
			if _, takes := tool.InputSchema.Properties[member]; takes {
				t.Errorf("%s takes a %s argument", tool.Name, member)
			}
		}
	}
	if len(listed.Tools) != 24 {
		t.Fatalf("the server lists %d tools, want 24", len(listed.Tools))
	}
	lock := filepath.Join(state, "attach", threadT+".lock")
	if _, err := os.Stat(lock); err == nil || len(fake.lookups()) != 0 {
		t.Fatalf("calls with no valid thread id reached %v (lock file: %v)", fake.lookups(), err == nil)
	}

	// A refused lock fixes nothing: the next call takes it.
	fake.holdErr = contract.Refuse(contract.CodeConversationHeld)
	c.refused(codexCall(c, codexThread(threadT), "join_form", object{}), contract.CodeConversationHeld)
	if got := fake.lookups(); !slices.Equal(got, []string{"lock " + threadT}) {
		t.Fatalf("a call refused the lock reached %v", got)
	}
	// The first valid call fixes the thread and takes the conversation lock.
	c.refused(codexCall(c, codexThread(threadT), "join_form", object{}), contract.CodeJoinNotAccepting)
	fixed := []string{"lock " + threadT, "lock " + threadT, "state " + threadT, "state " + threadT, "choices " + threadT}
	if _, err := os.Stat(lock); err != nil || !slices.Equal(fake.lookups(), fixed) {
		t.Fatalf("the first valid call reached %v (lock file: %v), want %v", fake.lookups(), err, fixed)
	}
	if release, err := local.HoldConversation(threadT, 0); err == nil {
		_ = release()
		t.Fatal("the fixed thread's conversation lock is not held")
	}
	// Another thread, or none, is refused before any lookup, and T stays fixed.
	c.refused(codexCall(c, codexThread(threadU), "join_form", object{}), contract.CodeStateConflict)
	// A bound tool's output schema admits the admission refusal: refused
	// checks the result against it.
	c.refused(codexCall(c, codexThread(threadU), "message_read", object{}), contract.CodeStateConflict)
	c.refused(codexCall(c, nil, "join_form", object{}), contract.CodeRequestInvalid)
	if got := fake.lookups(); !slices.Equal(got, fixed) {
		t.Fatalf("a call for another thread reached %v", got[len(fixed):])
	}
	// Unbound, the other tools keep today's refusal and reach no client.
	c.refused(codexCall(c, codexThread(threadT), "message_read", object{}), contract.CodeNotMember)
	c.refused(codexCall(c, codexThread(threadT), "join_form", object{}), contract.CodeJoinNotAccepting)
	want := append(slices.Clone(fixed), "state "+threadT, "state "+threadT, "state "+threadT, "choices "+threadT)
	if got := fake.lookups(); !slices.Equal(got, want) {
		t.Fatalf("thread T's later calls reached %v, want %v", got, want)
	}

	// A second server for the open thread whose first call is a bound tool:
	// the refusal is conversation_held, and it fits that tool's output schema.
	second := startCodex(t, &codexFake{local: local})
	second.refused(codexCall(second, codexThread(threadT), "message_read", object{}), contract.CodeConversationHeld)
}

// Risk (D134, post-merge review): a Codex-mode admission refusal of a bound
// tool does not fit the tool's advertised output schema, so a validating
// client drops it; or the alternative that admits it admits any refusal.
func TestCodexAdmissionRefusalFitsEveryBoundTool(t *testing.T) {
	bound := 0
	for _, tool := range advertisedTools {
		if tool.Operation == "join.form" || tool.Operation == "join.acknowledge" {
			continue
		}
		bound++
		schema := compileStandaloneToolSchema(t, tool.OutputSchema)
		for code, fits := range map[contract.Code]bool{contract.CodeStateConflict: true, contract.CodeConversationHeld: true, contract.CodeJoinDeclined: false} {
			instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(contract.RefusalEnvelope(tool.Operation, contract.Refuse(code))))
			must(t, err)
			if err := schema.Validate(instance); (err == nil) != fits {
				t.Errorf("%s: a %s refusal fits the output schema = %t, want %t (%v)", tool.Name, code, err == nil, fits, err)
			}
		}
	}
	if bound != 22 {
		t.Fatalf("checked %d bound tools, want 22", bound)
	}
}

// Risk (R2-3a): a joined result leaves the server unbound, whether it came
// from join_acknowledge or from join_form itself; a Claude channel boundary or
// confirm command reaches Codex; or a result that is not joined binds.
func TestCodexModeBindsAfterJoin(t *testing.T) {
	const thread, alpha = "example-thread-join", "example-alpha"
	open := []cli.JoinChoice{{Project: alpha, Role: "worker", Accepting: true}}
	read := "call message.read " + thread + " as " + sessionID
	accepted := func(t *testing.T, fake *codexFake) (*scriptedClient, int) {
		c := startCodex(t, fake)
		id := codexCall(c, codexThread(thread), "join_form", object{})
		c.answer(c.form("the form"), accept(alpha+"/worker"))
		return c, id
	}
	t.Run("an acknowledged join binds", func(t *testing.T) {
		fake := &codexFake{fakeJoins: &fakeJoins{pairs: open}}
		fake.results = []func() (contract.Result, error){func() (contract.Result, error) {
			fake.save(cli.Conversation{Intent: scopedIntent, Pending: true})
			return acknowledgementResult(alpha, "worker")
		}, fake.codexJoined(thread)}
		c, id := accepted(t, fake)
		if out := c.outcome(id, "the accepted join"); out.Code != string(contract.CodeAcknowledgementRequired) {
			t.Fatalf("accepted join = %+v", out)
		}
		c.refused(codexCall(c, codexThread(thread), "message_read", object{}), contract.CodeNotMember)
		handPolling(t, c.outcome(codexCall(c, codexThread(thread), "join_acknowledge", object{"digest": digest}), "the acknowledged join"))
		codexCall(c, codexThread(thread), "message_read", object{})
		c.next("the bound read")
		got := fake.lookups()
		bound := "bind " + thread + " " + sessionID
		if slices.Contains(got[:len(got)-5], read) || !slices.Equal(got[len(got)-5:], []string{"advance " + thread, bound, "state " + thread, bound, read}) {
			t.Fatalf("lookups = %v, want the session bound inside the join and the read served on the saved entry", got)
		}
		advances, _ := fake.sent()
		want := []map[string]string{{"conversation": thread, "project": alpha, "role": "worker"}, {"conversation": thread, "project": alpha, "role": "worker", "digest": digest}}
		if !reflect.DeepEqual(advances, want) {
			t.Fatalf("advances = %v, want both scoped to the fixed thread", advances)
		}
	})
	t.Run("a join that join_form itself returns binds", func(t *testing.T) {
		fake := &codexFake{fakeJoins: &fakeJoins{pairs: open}}
		fake.results = []func() (contract.Result, error){fake.codexJoined(thread)}
		c, id := accepted(t, fake)
		handPolling(t, c.outcome(id, "the recovered join"))
		codexCall(c, codexThread(thread), "message_read", object{})
		c.next("the bound read")
		if got := fake.lookups(); got[len(got)-1] != read {
			t.Fatalf("lookups = %v, want the read bound to the recovered session", got)
		}
	})
	// T033: an unmapped working directory is operator work, as received, and
	// binds nothing.
	t.Run("the workspace boundary stays unbound", func(t *testing.T) {
		command := "agent-bus project configure --project " + alpha + " --map-workspace example-workspace"
		workspace := object{"conversation_ref": thread, "boundary": "workspace", "actor": "operator",
			"intent": object{"id": scopedIntent, "state": "choosing_workspace", "scope": object{"project": alpha, "role": "worker"}}, "session": nil,
			"choices": []object{{"label": "Operator maps this workspace", "command": command, "approver": "operator"}}, "waited_seconds": 0, "next_command": nil}
		fake := &codexFake{fakeJoins: &fakeJoins{pairs: open}}
		fake.results = []func() (contract.Result, error){func() (contract.Result, error) {
			return contract.Result{Code: contract.CodeOK, Data: workspace}, nil
		}}
		c, id := accepted(t, fake)
		out := c.outcome(id, "the workspace boundary")
		var got object
		must(t, json.Unmarshal(out.Data, &got))
		want, _ := json.Marshal(workspace)
		var wanted object
		must(t, json.Unmarshal(want, &wanted))
		if out.Code != "ok" || !reflect.DeepEqual(got, wanted) {
			t.Fatalf("workspace result = %s %s, want it as received", out.Code, out.Data)
		}
		c.refused(codexCall(c, codexThread(thread), "message_read", object{}), contract.CodeNotMember)
		if got := strings.Join(fake.lookups(), "\n"); strings.Contains(got, "bind") || strings.Contains(got, "call") {
			t.Fatalf("operator work reached %s", got)
		}
	})
	// Review cycle 1: the join's own caller gets the refusal, not the next call.
	t.Run("a refused binding reaches the join caller", func(t *testing.T) {
		fake := &codexFake{fakeJoins: &fakeJoins{pairs: open}, bindErr: contract.Refuse(contract.CodeNotMember)}
		fake.results = []func() (contract.Result, error){func() (contract.Result, error) {
			fake.save(cli.Conversation{Intent: scopedIntent, Pending: true})
			return acknowledgementResult(alpha, "worker")
		}, fake.codexJoined(thread)}
		c, id := accepted(t, fake)
		c.outcome(id, "the accepted join")
		c.refused(codexCall(c, codexThread(thread), "join_acknowledge", object{"digest": digest}), contract.CodeNotMember)
		c.refused(codexCall(c, codexThread(thread), "message_read", object{}), contract.CodeNotMember)
		if got := strings.Join(fake.lookups(), "\n"); strings.Contains(got, "call") {
			t.Fatalf("a call ran on a refused binding: %s", got)
		}
	})
}

// Risk (D8, D10): a thread that already has a saved session is not bound on
// its first call, so its tools stay not_member until Codex restarts.
func TestCodexModeSavedSession(t *testing.T) {
	const thread = "example-thread-saved"
	fake := &codexFake{saved: cli.Conversation{Session: sessionID, Project: "example-alpha", Role: "worker"}}
	c := startCodex(t, fake)
	codexCall(c, codexThread(thread), "message_read", object{})
	c.next("the first call's read")
	want := []string{"lock " + thread, "state " + thread, "bind " + thread + " " + sessionID, "call message.read " + thread + " as " + sessionID}
	if got := fake.lookups(); !slices.Equal(got, want) {
		t.Fatalf("the first call reached %v, want %v", got, want)
	}
	out := c.refused(codexCall(c, codexThread(thread), "join_form", object{}), contract.CodeJoinAlreadyJoined)
	if out.NextStep.Command == nil || *out.NextStep.Command != "agent-bus session status --project example-alpha --conversation "+thread {
		t.Fatalf("join_form on a joined thread = %+v", out.NextStep)
	}
	// Review cycle 1: the saved session is replaced (a rejoin outside the
	// server). The next call is served on the new session, never the old one.
	const replaced = "s-00000000000000000000000009"
	fake.save(cli.Conversation{Session: replaced, Project: "example-alpha", Role: "worker"})
	before := len(fake.lookups())
	codexCall(c, codexThread(thread), "message_read", object{})
	c.next("the read after the session was replaced")
	rebound := []string{"state " + thread, "bind " + thread + " " + replaced, "call message.read " + thread + " as " + replaced}
	if got := fake.lookups()[before:]; !slices.Equal(got, rebound) {
		t.Fatalf("after the saved session changed the call reached %v, want %v", got, rebound)
	}
	// Review round 2: a resume keeps the session id and stores a rotated
	// bearer. The next call is served on the saved entry as it is now, not on
	// the binding made before the rotation (which the client refuses not_member).
	fake.mu.Lock()
	fake.bearer = " with example-rotated-bearer"
	fake.mu.Unlock()
	before = len(fake.lookups())
	codexCall(c, codexThread(thread), "message_read", object{})
	c.next("the read after the bearer was rotated")
	rotated := []string{"state " + thread, "bind " + thread + " " + replaced, "call message.read " + thread + " as " + replaced + " with example-rotated-bearer"}
	if got := fake.lookups()[before:]; !slices.Equal(got, rotated) {
		t.Fatalf("after the bearer was rotated the call reached %v, want %v", got, rotated)
	}
	// Post-merge review F2: every bound tool path, not only reads.
	for name, held := range map[string]struct {
		tool string
		args object
	}{
		"a read":             {"message_read", object{}},
		"a write":            {"message_send", object{"kind": "question", "to": []string{"role:lead"}, "body": "hello"}},
		"an acknowledgement": {"message_ack", object{"deliveries": []string{deliveryID}}},
		"a work operation":   {"work_begin", object{"delivery": deliveryID}},
		"a replayed attempt": {"message_send", object{"attempt": "example"}},
	} {
		t.Run(name+" held across a rejoin", func(t *testing.T) { codexHeldAcrossRejoin(t, held.tool, held.args) })
	}
	// Post-cap fix 1: the publication races the gate, before the capture.
	for name, gateSaw := range map[string]cli.Conversation{
		"the gate saw A":       {Session: sessionID, Project: "example-alpha", Role: "worker"},
		"the gate saw unbound": {},
	} {
		t.Run(name+", B was published before the capture", func(t *testing.T) { codexPublishedBeforeCapture(t, gateSaw) })
	}
}

// Risk (D8, post-merge review round 2, F2): a call runs on a binding its gate
// never resolved. join_acknowledge publishes session B after the gate resolved
// the call's context (session A, or no session at all) and before the call's
// admission is captured; the call must be refused not_member and reach no
// client. An explicit unbound never becomes B.
func codexPublishedBeforeCapture(t *testing.T, gateSaw cli.Conversation) {
	const thread, sessionB = "example-thread-raced", "s-00000000000000000000000009"
	fake := &codexFake{fakeJoins: &fakeJoins{}, saved: gateSaw}
	h := holdCodexWorkers(t, fake, thread)
	h.mode.gated = func() {
		h.mode.gated = nil
		fake.save(cli.Conversation{Session: sessionB, Project: "example-alpha", Role: "worker"})
		_, err := h.mode.bind(sessionB) // As codexJoins does for a joined result.
		must(t, err)
	}
	raced := h.admit(1, "message_send", object{"kind": "question", "to": []string{"role:lead"}, "body": "hello"})
	if code := h.run(raced); code != string(contract.CodeNotMember) {
		t.Errorf("the call whose gate resolved %q, captured after B was published = %s, want not_member", gateSaw.Session, code)
	}
	if reached := h.reached(); len(reached) != 0 {
		t.Fatalf("the client was reached by %v: the call ran on a binding its gate did not resolve", reached)
	}
}

// heldCodex is a Codex-mode server whose test stands in for the peer's worker:
// it takes each admitted line off the pipe admitLines forwards to and runs it
// when it chooses.
type heldCodex struct {
	mode    *codexMode
	admit   func(id int, name string, args object) rpcMessage
	run     func(rpcMessage) string
	reached func() []string // The client calls and replays made so far.
}

func holdCodexWorkers(t *testing.T, fake *codexFake, thread string) heldCodex {
	ctx, cancel := joinWait(t)
	t.Cleanup(cancel)
	tools := &channelTools{client: fake, join: &joinTools{}}
	mode := &codexMode{hold: fake.hold, state: fake.state, session: fake.bind, ctx: ctx, tools: tools}
	peer := mcpPeer{out: make(chan outputLine, 4), tools: tools, calls: new(toolCalls)}
	in, input := io.Pipe()
	admitted, forward := io.Pipe()
	go mode.admitLines(ctx, peer, in, forward)
	t.Cleanup(func() { input.Close(); admitted.Close() })
	lines := make(chan rpcMessage)
	go func() {
		decoder := json.NewDecoder(admitted)
		decoder.UseNumber()
		for {
			var request rpcMessage
			if decoder.Decode(&request) != nil {
				return
			}
			select {
			case lines <- request:
			case <-ctx.Done():
				return
			}
		}
	}()
	return heldCodex{mode: mode, admit: func(id int, name string, args object) rpcMessage {
		raw, err := json.Marshal(object{"jsonrpc": "2.0", "id": id, "method": "tools/call",
			"params": object{"name": name, "arguments": args, "_meta": codexThread(thread)}})
		must(t, err)
		_, err = input.Write(append(raw, '\n'))
		must(t, err)
		return awaitEvent(t, ctx, lines, "the admitted "+name)
	}, run: func(request rpcMessage) string {
		raw, err := json.Marshal(peer.respond(ctx, request).Result)
		must(t, err)
		var result struct{ StructuredContent struct{ Code string } }
		must(t, json.Unmarshal(raw, &result))
		return result.StructuredContent.Code
	}, reached: func() (reached []string) {
		for _, lookup := range fake.lookups() {
			if strings.HasPrefix(lookup, "call ") || strings.HasPrefix(lookup, "replay ") {
				reached = append(reached, lookup)
			}
		}
		return reached
	}}
}

// Risk (D8, post-merge review F2): a call admitted under session A runs as a
// session bound later. Its worker is held between admission and execution
// while the saved session becomes B and the server binds B; the held call must
// be refused not_member and reach no client, as A or as B.
//
// The workers are held by holdCodexWorkers.
func codexHeldAcrossRejoin(t *testing.T, tool string, args object) {
	const thread, sessionB = "example-thread-held", "s-00000000000000000000000009"
	fake := &codexFake{fakeJoins: &fakeJoins{}, saved: cli.Conversation{Session: sessionID, Project: "example-alpha", Role: "worker"}}
	h := holdCodexWorkers(t, fake, thread)

	held := h.admit(1, tool, args) // Admitted under A; its worker has not run.
	fake.save(cli.Conversation{Session: sessionB, Project: "example-alpha", Role: "worker"})
	next := h.admit(2, "work_read", object{"view": "assigned"}) // Its admission binds B.
	if code := h.run(held); code != string(contract.CodeNotMember) {
		t.Errorf("the call admitted under A, run after B was bound = %s, want not_member", code)
	}
	h.run(next)
	if reached, want := h.reached(), []string{"call work.read " + thread + " as " + sessionB}; !slices.Equal(reached, want) {
		t.Fatalf("the client was reached by %v, want only %v: the held call ran on a later binding", reached, want)
	}
}

// Risk (D134, the fifth attach form): `attach --provider codex` accepts a
// conversation, nonce, launch id or another provider, or one of the four
// existing forms is read differently.
func TestCodexArgs(t *testing.T) {
	nonce := strings.Repeat("N", 43)
	codex := []string{"attach", "--provider", "codex"}
	if !codexArgs(codex) {
		t.Fatal("attach --provider codex is not the Codex form")
	}
	for _, args := range [][]string{
		{"attach", "--provider", "claude_code"}, {"attach", "--provider"}, {"attach", "--provider", "codex", "--wait-for-join"},
		{"attach", "--provider", "codex", "--conversation", conversation}, {"attach", "--conversation", conversation, "--provider", "codex"},
		{"attach", "--provider", "codex", "--channel-nonce", nonce}, {"attach", "--provider", "codex", "--launch-id", testLaunch},
		{"attach", "--provider=codex"}, {"--provider", "codex"}, {"attach", "codex", "--provider"},
	} {
		var stderr strings.Builder
		if code := Main(args, strings.NewReader(""), io.Discard, &stderr); codexArgs(args) || code != 2 || stderr.String() != "agent-bus: usage_invalid\n" {
			t.Errorf("%v: exit %d, stderr %q, want usage_invalid", args, code, stderr.String())
		}
	}
	for _, form := range []struct {
		args          []string
		launch, nonce string
		wait          bool
	}{
		{[]string{"attach", "--conversation", conversation}, "", "", false},
		{[]string{"attach", "--conversation", conversation, "--channel-nonce", nonce}, "", nonce, false},
		{[]string{"attach", "--launch-id", testLaunch, "--conversation", conversation}, testLaunch, "", false},
		{[]string{"attach", "--conversation", conversation, "--wait-for-join"}, "", "", true},
	} {
		got, launch, candidate, waits, valid := attachArgs(form.args)
		if codexArgs(form.args) || !valid || got != conversation || launch != form.launch || candidate != form.nonce || waits != form.wait {
			t.Errorf("%v is read differently", form.args)
		}
	}
	if _, _, _, _, valid := attachArgs(codex); valid {
		t.Error("attachArgs reads the Codex form as one of the four")
	}
}

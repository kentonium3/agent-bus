package wake

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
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

// clientLine is one line the MCP server wrote, with its params kept whole.
type clientLine struct {
	ID     json.RawMessage
	Method string
	Result json.RawMessage
	Error  *rpcError
	Params json.RawMessage
}

// scriptedClient is an MCP client that a test scripts line by line. It reads
// the server's requests and replies in order and keeps notifications apart.
type scriptedClient struct {
	t       *testing.T
	ctx     context.Context
	input   io.Writer
	lines   chan clientLine
	notices chan clientLine
	tools   map[int]string
	calls   int
}

func newScriptedClient(t *testing.T, ctx context.Context, input io.Writer, output io.Reader) (*scriptedClient, <-chan struct{}) {
	c := &scriptedClient{t: t, ctx: ctx, input: input, lines: make(chan clientLine, 16), notices: make(chan clientLine, 64), tools: map[int]string{}}
	scanned := make(chan struct{})
	go func() {
		defer close(scanned)
		scanner := newPeerScanner(output)
		for scanner.Scan() {
			var line clientLine
			if json.Unmarshal(scanner.Bytes(), &line) != nil {
				t.Error("the server wrote a line that is not JSON")
				return
			}
			if line.ID == nil {
				select {
				case c.notices <- line:
				default: // A test that reads no notifications lets them go.
				}
				continue
			}
			select {
			case c.lines <- line:
			case <-ctx.Done():
				return
			}
		}
	}()
	return c, scanned
}

func (c *scriptedClient) send(line string) {
	c.t.Helper()
	_, err := io.WriteString(c.input, line+"\n")
	must(c.t, err)
}

func (c *scriptedClient) next(what string) clientLine {
	c.t.Helper()
	return awaitEvent(c.t, c.ctx, c.lines, what)
}

// initialize declares form elicitation, or no elicitation at all.
func (c *scriptedClient) initialize(form bool) {
	c.t.Helper()
	capabilities := `{}`
	if form {
		capabilities = `{"elicitation":{"form":{}}}`
	}
	c.send(`{"jsonrpc":"2.0","id":"example-init","method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":` + capabilities + `}}`)
	if got := c.next("the initialize result"); string(got.ID) != `"example-init"` || got.Error != nil {
		c.t.Fatalf("initialize was answered with id %s, error %v", got.ID, got.Error)
	}
	c.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
}

func (c *scriptedClient) call(name string, args object) int {
	c.t.Helper()
	c.calls++
	c.tools[c.calls] = name
	c.send(toolCallJSON(c.t, c.calls, name, args))
	return c.calls
}

// joinOutcome is the envelope of a join tool's result.
type joinOutcome struct {
	Operation, Status, Code, Message string
	Data                             json.RawMessage
	NextStep                         *struct {
		Text    string
		Command *string
	} `json:"next_step"`
}

// outcome reads the result of call id, which must be the next line, and holds
// it to the tool's frozen output schema.
func (c *scriptedClient) outcome(id int, what string) joinOutcome {
	c.t.Helper()
	line := c.next(what)
	if string(line.ID) != strconv.Itoa(id) || line.Method != "" || line.Error != nil {
		c.t.Fatalf("%s: got id %s method %q error %v, want the result of call %d", what, line.ID, line.Method, line.Error, id)
	}
	var result struct {
		StructuredContent json.RawMessage
		IsError           bool
	}
	must(c.t, json.Unmarshal(line.Result, &result))
	index := slices.IndexFunc(advertisedTools, func(tool toolDescriptor) bool { return tool.Name == c.tools[id] })
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(result.StructuredContent))
	must(c.t, err)
	if err := compileStandaloneToolSchema(c.t, advertisedTools[index].OutputSchema).Validate(instance); err != nil {
		c.t.Fatalf("%s: the result does not fit the tool's output schema: %v\n%s", what, err, result.StructuredContent)
	}
	var out joinOutcome
	must(c.t, json.Unmarshal(result.StructuredContent, &out))
	if out.Operation != toolsByName[c.tools[id]] || result.IsError != (out.Status != "ok") {
		c.t.Fatalf("%s: operation %q, status %q, isError %v", what, out.Operation, out.Status, result.IsError)
	}
	return out
}

// refused requires a refusal with the code and a next step for the reader.
func (c *scriptedClient) refused(id int, code contract.Code) joinOutcome {
	c.t.Helper()
	out := c.outcome(id, "the "+string(code)+" result")
	if out.Code != string(code) || out.Status == "ok" || out.NextStep == nil || out.NextStep.Text == "" {
		c.t.Fatalf("result = %+v, want %s with a next step", out, code)
	}
	return out
}

// shownForm is an elicitation/create request as the client received it.
type shownForm struct {
	id      string
	Message string
	Schema  json.RawMessage `json:"requestedSchema"`
	options []string        // Each option as "const=title", in order.
}

func (c *scriptedClient) form(what string) shownForm {
	c.t.Helper()
	line := c.next(what)
	if line.Method != "elicitation/create" {
		c.t.Fatalf("%s: got id %s method %q result %s, want a form", what, line.ID, line.Method, line.Result)
	}
	form := shownForm{id: string(line.ID)}
	must(c.t, json.Unmarshal(line.Params, &form))
	var schema struct {
		Properties struct {
			Scope struct {
				OneOf []struct{ Const, Title string }
			}
		}
	}
	must(c.t, json.Unmarshal(form.Schema, &schema))
	for _, option := range schema.Properties.Scope.OneOf {
		form.options = append(form.options, option.Const+"="+option.Title)
	}
	return form
}

func (c *scriptedClient) answer(form shownForm, result string) {
	c.t.Helper()
	c.send(`{"jsonrpc":"2.0","id":` + form.id + `,"result":` + result + `}`)
}

func accept(scope string) string { return `{"action":"accept","content":{"scope":"` + scope + `"}}` }

// reopens requires the next join_form to show a form on its first try, and
// closes it: the outcome before it left nothing joined and no form open.
func (c *scriptedClient) reopens() shownForm {
	c.t.Helper()
	id := c.call("join_form", object{})
	form := c.form("the form of the next join_form")
	c.answer(form, `{"action":"cancel"}`)
	c.refused(id, contract.CodeJoinCancelled)
	return form
}

// joinWait bounds every wait of these tests, so a missing line fails soon.
func joinWait(t *testing.T) (context.Context, context.CancelFunc) {
	return context.WithTimeout(t.Context(), 2*time.Minute)
}

// buildAgentBus builds the agent-bus executable from this tree. The join
// tools' delegated tests drive it, so they need no executable from outside.
func buildAgentBus(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "agent-bus")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-buildvcs=false", "-o", bin, "github.com/kentonium3/agent-bus/cmd/agent-bus")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building agent-bus: %v\n%s", err, out)
	}
	return bin
}

// attachScripted starts the executable's attach as the worker and scripts its
// MCP client over the process's stdin and stdout.
func attachScripted(t *testing.T, bus *candidateBus, form bool, args ...string) *scriptedClient {
	t.Helper()
	ctx, cancel := joinWait(t)
	cmd := bus.command(ctx, bus.worker, args...)
	stdin, err := cmd.StdinPipe()
	must(t, err)
	stdout, err := cmd.StdoutPipe()
	must(t, err)
	must(t, cmd.Start())
	c, scanned := newScriptedClient(t, ctx, stdin, stdout)
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = cmd.Process.Kill()
		<-scanned
		_ = cmd.Wait()
		cancel()
	})
	c.initialize(form)
	return c
}

// publishLeadAndWorker publishes the candidate project with both roles.
func publishLeadAndWorker(bus *candidateBus) {
	role := func(name string) object {
		return object{"role": name, "needs_approval": false, "instructions": "Read the policy.", "grants": []string{"observe", "wake"}}
	}
	bus.publish(object{"schema_version": 3, "source": object{"name": "written-by-hand", "revision": "1"}, "project": candidateProject,
		"roles": []object{role("lead"), role("worker")}})
}

// enrolData is what the tests read of an enrol result's data.
type enrolData struct {
	Boundary string
	Session  *string
	Intent   *struct{ ID string }
	Next     *string `json:"next_command"`
	Choices  []struct{ Command *string }
	Pairs    []cli.JoinChoice
}

func (bus *candidateBus) enrol(conversation, role string, more ...string) (contract.Code, enrolData) {
	bus.t.Helper()
	code, raw := bus.run(bus.worker, append([]string{"enroll", "advance", "--conversation", conversation, "--project", candidateProject, "--role", role}, more...)...)
	var data enrolData
	_ = json.Unmarshal(raw, &data)
	return code, data
}

// joinByCommand joins a conversation the way the operator's own command does,
// and returns its session.
func (bus *candidateBus) joinByCommand(conversation, role string) string {
	bus.t.Helper()
	code, raw := bus.run(bus.worker, "enroll", "advance", "--conversation", conversation, "--project", candidateProject, "--role", role)
	var presented struct{ Instructions struct{ Digest string } }
	_ = json.Unmarshal(raw, &presented)
	if code != contract.CodeOK || presented.Instructions.Digest == "" {
		bus.t.Fatalf("the join of %s as %s presented no instructions: %s", conversation, role, code)
	}
	code, data := bus.enrol(conversation, role, "--digest", presented.Instructions.Digest)
	if code != contract.CodeOK || data.Session == nil {
		bus.t.Fatalf("the join of %s as %s made no session: %s", conversation, role, code)
	}
	return *data.Session
}

// TestJoinFormOutcomes drives the built `agent-bus attach` as a scripted MCP
// client against a real bus. Each row is one outcome of join_form that joins
// nothing (NFR-001, FR-007, FR-008): the row's risk is that the outcome returns
// another code, gives the reader no next step, or joins anyway.
func TestJoinFormOutcomes(t *testing.T) {
	bus := startCandidateBus(t, buildAgentBus(t))
	publishLeadAndWorker(bus)
	start := func(t *testing.T, conversation string, form bool) *scriptedClient {
		return attachScripted(t, bus, form, "attach", "--conversation", conversation, "--wait-for-join")
	}
	const lead, worker = candidateProject + "/lead", candidateProject + "/worker"
	both := []string{lead + "=" + candidateProject + " · lead", worker + "=" + candidateProject + " · worker"}
	// The session that holds the lead from the stale row on.
	const leadConversation = "example-lead-holder"

	// Risk: a client that declared no form is sent one, or the missing form is
	// reported as the operator's decline.
	t.Run("join_form_unavailable", func(t *testing.T) {
		c := start(t, "example-unavailable", false)
		for range 2 {
			c.refused(c.call("join_form", object{}), "join_form_unavailable")
		}
	})
	// Risk: a declined form joins, or leaves the form open for the next run.
	t.Run("join_declined", func(t *testing.T) {
		c := start(t, "example-declined", true)
		id := c.call("join_form", object{})
		form := c.form("the form")
		if !slices.Equal(form.options, both) || form.Message != "Choose the project and role for this session." {
			t.Fatalf("form = %q %q", form.Message, form.options)
		}
		c.answer(form, `{"action":"decline"}`)
		c.refused(id, "join_declined")
		c.reopens()
	})
	// Risk: an answer the form did not list is joined.
	t.Run("join_choice_invalid", func(t *testing.T) {
		c := start(t, "example-invalid", true)
		id := c.call("join_form", object{})
		c.answer(c.form("the form"), accept(candidateProject+"/example-unlisted"))
		c.refused(id, "join_choice_invalid")
		c.reopens()
	})
	// Risk: a second call opens a second form, or the first cannot be answered.
	t.Run("join_form_busy", func(t *testing.T) {
		c := start(t, "example-busy", true)
		first := c.call("join_form", object{})
		form := c.form("the first form")
		c.refused(c.call("join_form", object{}), "join_form_busy")
		c.answer(form, `{"action":"decline"}`)
		c.refused(first, "join_declined")
		c.reopens()
	})
	// Risk: with a join for another role pending, the tool hands the model a
	// command that continues it, cancels it itself, or loops on it.
	t.Run("join_choice_conflict", func(t *testing.T) {
		const conversation = "example-conflict"
		_, pending := bus.enrol(conversation, "worker")
		if pending.Boundary != "acknowledgement" || pending.Intent == nil {
			t.Fatalf("the pending worker join = %+v", pending)
		}
		cancel := "agent-bus session cancel --intent " + pending.Intent.ID
		c := start(t, conversation, true)
		for range 2 { // The same outcome and command each time it is reached.
			id := c.call("join_form", object{})
			c.answer(c.form("the form"), accept(lead))
			if out := c.refused(id, "join_choice_conflict"); out.NextStep.Command == nil || *out.NextStep.Command != cancel || string(out.Data) != "null" {
				t.Fatalf("conflict result = %+v, want only the cancel command %q", out, cancel)
			}
		}
		// The pending join is untouched: the operator's cancel still finds it.
		bus.ok(bus.worker, "session", "cancel", "--intent", pending.Intent.ID)
		c.reopens()
	})
	// Risk: a pair that filled while the form was open is joined, or the model
	// gets the enrol command of the full role.
	t.Run("join_choice_stale", func(t *testing.T) {
		c := start(t, "example-stale", true)
		id := c.call("join_form", object{})
		form := c.form("the form")
		bus.joinByCommand(leadConversation, "lead")
		c.answer(form, accept(lead))
		if out := c.refused(id, "join_choice_stale"); out.NextStep.Command != nil || string(out.Data) != "null" {
			t.Fatalf("stale result = %+v, want no command and no data", out)
		}
		// Nothing joined: the next form lists the lead as taken.
		next := c.reopens()
		want := "Choose the project and role for this session.\n\nNot accepting more agents: " + candidateProject + " · lead (taken)."
		if next.Message != want || !slices.Equal(next.options, both[1:]) {
			t.Fatalf("the next form = %q %q", next.Message, next.options)
		}
	})
	// Risk: a joined conversation is shown a form and joins a second time.
	t.Run("join_already_joined", func(t *testing.T) {
		c := start(t, leadConversation, true)
		out := c.refused(c.call("join_form", object{}), "join_already_joined")
		want := "agent-bus session status --project " + candidateProject + " --conversation " + leadConversation
		if out.NextStep.Command == nil || *out.NextStep.Command != want {
			t.Fatalf("already joined result = %+v, want the command %q", out, want)
		}
	})
	// Risk: with nothing to choose an empty form is shown, or the operator is
	// not told which pairs are closed and why.
	t.Run("join_not_accepting", func(t *testing.T) {
		for _, conversation := range []string{"example-worker-1", "example-worker-2", "example-worker-3"} {
			bus.joinByCommand(conversation, "worker")
		}
		c := start(t, "example-not-accepting", true)
		out := c.refused(c.call("join_form", object{}), "join_not_accepting")
		var data enrolData
		must(t, json.Unmarshal(out.Data, &data))
		want := []cli.JoinChoice{{Project: candidateProject, Role: "lead", Reason: "lead_taken"}, {Project: candidateProject, Role: "worker", Reason: "role_full"}}
		if !slices.Equal(data.Pairs, want) || out.Message != contract.Message(contract.CodeJoinNotAccepting) {
			t.Fatalf("not accepting result = %q %+v", out.Message, data.Pairs)
		}
	})
	// Risk (post-merge review F5): a join that waits for the operator's
	// approval does not say so, or offers the wait as a choice. The result
	// carries the wait as a status entry: no command, no number, and the only
	// choice is the operator's approval.
	t.Run("the approval wait is a status entry", func(t *testing.T) {
		const reviewer = "example-review" // With the fixture's machine and project, the agent's name must fit 48 characters (D135).
		role := func(name string, approval bool) object {
			return object{"role": name, "needs_approval": approval, "instructions": "Read the policy.", "grants": []string{"observe", "wake"}}
		}
		bus.publish(object{"schema_version": 3, "source": object{"name": "written-by-hand", "revision": "2"}, "project": candidateProject,
			"roles": []object{role("lead", false), role("worker", false), role(reviewer, true)}})
		c := start(t, "example-approval-wait", true)
		id := c.call("join_form", object{})
		c.answer(c.form("the form"), accept(candidateProject+"/"+reviewer))
		out := c.outcome(id, "the join that waits for approval")
		var data struct {
			Boundary string
			Choices  []struct {
				Command  *string
				Approver string
			}
			Waits []struct{ Message string }
		}
		must(t, json.Unmarshal(out.Data, &data))
		if out.Code != "ok" || data.Boundary != "approval" || len(data.Waits) != 1 || data.Waits[0].Message != "Wait for approval" ||
			len(data.Choices) != 1 || data.Choices[0].Command == nil || data.Choices[0].Approver != "operator" || strings.Contains(string(out.Data), `"number"`) {
			t.Fatalf("approval result = %s %s, want the wait as a status entry beside the operator's one choice", out.Code, out.Data)
		}
	})
}

// TestJoinAcknowledge drives the built `agent-bus attach` against a real bus.
// Risk (D134): join_acknowledge changes something without an accepted join,
// with another digest, or for a join that replaced the accepted one; or the
// accepted join is not acknowledged and adopted by the waiting session.
func TestJoinAcknowledge(t *testing.T) {
	bus := startCandidateBus(t, buildAgentBus(t))
	publishLeadAndWorker(bus)
	start := func(t *testing.T, conversation string) *scriptedClient {
		return attachScripted(t, bus, true, "attach", "--conversation", conversation, "--wait-for-join")
	}
	other := strings.Repeat("e", 64)
	// presented accepts the worker pair in the form and returns what the result presents.
	presented := func(t *testing.T, c *scriptedClient) (digest, intent string) {
		t.Helper()
		id := c.call("join_form", object{})
		c.answer(c.form("the form"), accept(candidateProject+"/worker"))
		out := c.outcome(id, "the accepted join")
		var data struct {
			enrolData
			Instructions struct{ Digest, Quoted string }
		}
		must(t, json.Unmarshal(out.Data, &data))
		step := `join_acknowledge {"digest":"` + data.Instructions.Digest + `"}`
		if out.Code != string(contract.CodeAcknowledgementRequired) || data.Boundary != "acknowledgement" || data.Intent == nil || data.Session != nil ||
			!policyDigest.MatchString(data.Instructions.Digest) || !strings.Contains(data.Instructions.Quoted, "Read the policy.") ||
			data.Next == nil || *data.Next != step || out.NextStep == nil || out.NextStep.Command == nil || *out.NextStep.Command != step ||
			len(data.Choices) != 1 || data.Choices[0].Command == nil || *data.Choices[0].Command != step {
			t.Fatalf("accepted join = %+v %s", out, out.Data)
		}
		return data.Instructions.Digest, data.Intent.ID
	}
	unexpected := func(t *testing.T, c *scriptedClient, digest string) {
		t.Helper()
		c.refused(c.call("join_acknowledge", object{"digest": digest}), "join_acknowledge_unexpected")
	}

	t.Run("no accepted join", func(t *testing.T) {
		const conversation = "example-no-accept"
		c := start(t, conversation)
		unexpected(t, c, other)
		c.reopens() // Nothing was joined or left open.
	})
	t.Run("accepted join", func(t *testing.T) {
		const conversation = "example-accepted"
		c := start(t, conversation)
		digest, _ := presented(t, c)
		unexpected(t, c, other) // A digest that was not presented.
		out := c.outcome(c.call("join_acknowledge", object{"digest": digest}), "the acknowledgement")
		var data enrolData
		must(t, json.Unmarshal(out.Data, &data))
		if out.Code != string(contract.CodeOK) || data.Boundary != "channel" || data.Session == nil {
			t.Fatalf("acknowledgement = %+v %s", out, out.Data)
		}
		// The waiting attach adopts the session and prompts on the channel, as
		// it does for the operator's own enrolment (agent-bus#428).
		prompt := awaitEvent(t, c.ctx, c.notices, "the channel confirmation prompt")
		if prompt.Method != "notifications/claude/channel" || !strings.Contains(string(prompt.Params), "Confirm this wake channel by running: agent-bus attach --conversation "+conversation) {
			t.Fatalf("after the join the session was sent %s %s", prompt.Method, prompt.Params)
		}
		unexpected(t, c, digest) // The accepted join is used up.
		c.refused(c.call("join_form", object{}), contract.CodeJoinAlreadyJoined)
	})
	t.Run("replaced join", func(t *testing.T) {
		const conversation = "example-replaced"
		c := start(t, conversation)
		digest, intent := presented(t, c)
		// The operator cancels the accepted join and starts it again by command.
		bus.ok(bus.worker, "session", "cancel", "--intent", intent)
		_, replacement := bus.enrol(conversation, "worker")
		if replacement.Boundary != "acknowledgement" || replacement.Intent == nil || replacement.Intent.ID == intent {
			t.Fatalf("the replacement join = %+v", replacement)
		}
		unexpected(t, c, digest)
		if _, after := bus.enrol(conversation, "worker"); after.Boundary != "acknowledgement" || after.Session != nil || after.Intent == nil || after.Intent.ID != replacement.Intent.ID {
			t.Fatalf("the refused acknowledgement changed the replacement join: %+v", after)
		}
	})
}

// fakeJoins is the join tools' client with scripted answers. It records every
// call, so a test can say exactly what was sent before and after the answer.
type fakeJoins struct {
	mu       sync.Mutex
	pairs    []cli.JoinChoice
	advances []map[string]string
	calls    []cli.Request
	results  []func() (contract.Result, error) // One per advance, in order.
}

func (f *fakeJoins) JoinChoices(context.Context, string) ([]cli.JoinChoice, error) {
	return f.pairs, nil
}

func (f *fakeJoins) EnrollAdvance(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.advances = append(f.advances, opts)
	if len(f.advances) > len(f.results) {
		return contract.Result{}, contract.Refuse(contract.CodeInternalError)
	}
	return f.results[len(f.advances)-1]()
}

func (f *fakeJoins) Call(_ context.Context, request cli.Request) (cli.Reply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, request)
	return cli.Reply{Code: contract.CodeOK}, nil
}

func (f *fakeJoins) sent() (advances []map[string]string, calls []cli.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.advances), slices.Clone(f.calls)
}

// startJoinPeer runs the MCP peer over pipes with the join tools on fake.
func startJoinPeer(t *testing.T, fake *fakeJoins) *scriptedClient {
	t.Helper()
	ctx, cancel := joinWait(t)
	in, input := io.Pipe()
	output, out := io.Pipe()
	tools := &channelTools{conversation: conversation}
	peer := mcpPeer{out: make(chan outputLine), ready: make(chan struct{}), tools: tools, calls: new(toolCalls)}
	tools.join = &joinTools{client: fake, conversation: conversation, request: peer.request, formCapable: peer.formCapable,
		state: func(string) (cli.Conversation, error) { return cli.Conversation{}, nil }}
	read := make(chan struct{})
	go peer.write(ctx, out, func(int) {})
	go func() {
		defer close(read)
		peer.read(ctx, in, func(int) {})
	}()
	c, scanned := newScriptedClient(t, ctx, input, output)
	t.Cleanup(func() {
		input.Close()
		<-read
		cancel()
		peer.calls.wait()
		output.Close()
		<-scanned
	})
	c.initialize(true)
	return c
}

// acknowledgementResult is the enrol result at the acknowledgement boundary.
func acknowledgementResult(project, role string) (contract.Result, error) {
	command := "agent-bus enroll advance --conversation " + conversation + " --project " + project + " --role " + role + " --digest " + digest
	return contract.Result{Code: contract.CodeOK, Data: object{"conversation_ref": conversation, "boundary": "acknowledgement", "actor": "agent",
		"intent":  object{"id": scopedIntent, "state": "awaiting_acknowledgement", "scope": object{"project": project, "role": role}},
		"session": nil, "choices": []object{{"label": "Acknowledge the presented instructions", "command": command, "approver": "agent"}},
		"instructions":   object{"project": project, "role": role, "digest": digest, "quoted": "example-quoted"},
		"waited_seconds": 0, "next_command": command}}, nil
}

// Risk (FR-002, FR-003): the model can choose. A single open pair is joined
// with no form, a pair the form did not list is joined, something is written
// before the operator answers, a join without the accepted project and role
// is sent, or an offer's accept command is handed to the model.
func TestJoinFormOperatorChooses(t *testing.T) {
	const alpha, beta = "example-alpha", "example-beta"
	t.Run("one open pair still asks", func(t *testing.T) {
		fake := &fakeJoins{pairs: []cli.JoinChoice{{Project: alpha, Role: "worker", Accepting: true}},
			results: []func() (contract.Result, error){func() (contract.Result, error) { return acknowledgementResult(alpha, "worker") }}}
		c := startJoinPeer(t, fake)
		id := c.call("join_form", object{})
		form := c.form("the form for the only pair")
		wantSchema := `{"properties":{"scope":{"oneOf":[{"const":"example-alpha/worker","title":"example-alpha · worker"}],"title":"Project and role","type":"string"}},"required":["scope"],"type":"object"}`
		if string(form.Schema) != wantSchema || form.Message != "Choose the project and role for this session." {
			t.Fatalf("form = %q %s", form.Message, form.Schema)
		}
		if advances, calls := fake.sent(); len(advances)+len(calls) != 0 {
			t.Fatalf("before the operator answered the tool sent %v %v", advances, calls)
		}
		c.answer(form, accept(alpha+"/worker"))
		if out := c.outcome(id, "the accepted join"); out.Code != string(contract.CodeAcknowledgementRequired) || strings.Contains(string(out.Data), "enroll advance") {
			t.Fatalf("accepted join = %+v %s", out, out.Data)
		}
		advances, calls := fake.sent()
		want := []map[string]string{{"conversation": conversation, "project": alpha, "role": "worker"}}
		if !reflect.DeepEqual(advances, want) || len(calls) != 0 {
			t.Fatalf("the tool sent %v %v, want one advance scoped to the accepted pair", advances, calls)
		}
	})
	t.Run("only open pairs are options", func(t *testing.T) {
		fake := &fakeJoins{pairs: []cli.JoinChoice{
			{Project: alpha, Role: "lead", Accepting: true}, {Project: alpha, Role: "worker", Reason: "role_full"},
			{Project: beta, Role: "lead", Reason: "lead_taken"}, {Project: beta, Role: "example-reviewer", Reason: "not_open"}, {Project: beta, Role: "worker", Accepting: true},
			// Risk: the two D135 reasons show an empty label (r2 finding 8).
			{Project: "example-gamma", Role: "worker", Reason: "project_full"}, {Project: "example-gamma", Role: "example-reviewer", Reason: "name_too_long"}}}
		c := startJoinPeer(t, fake)
		id := c.call("join_form", object{})
		form := c.form("the form")
		wantMessage := "Choose the project and role for this session.\n\nNot accepting more agents: example-alpha · worker (full), example-beta · lead (taken), example-beta · example-reviewer (not open), " +
			"example-gamma · worker (project full), example-gamma · example-reviewer (name too long)."
		wantOptions := []string{alpha + "/lead=example-alpha · lead", beta + "/worker=example-beta · worker"}
		if form.Message != wantMessage || !slices.Equal(form.options, wantOptions) {
			t.Fatalf("form = %q %q", form.Message, form.options)
		}
		// A pair the bus listed as closed is not one of the form's choices.
		c.answer(form, accept(beta+"/lead"))
		c.refused(id, contract.CodeJoinChoiceInvalid)
		if advances, calls := fake.sent(); len(advances)+len(calls) != 0 {
			t.Fatalf("an unlisted answer sent %v %v", advances, calls)
		}
	})
	// Operator work (approval, and workspace alike) is the enrol result as received.
	t.Run("operator work is passed on unchanged", func(t *testing.T) {
		approve := "agent-bus project configure --project " + alpha + " --approve-intent " + scopedIntent + " --role worker"
		received := object{"conversation_ref": conversation, "boundary": "approval", "actor": "operator",
			"intent":  object{"id": scopedIntent, "state": "awaiting_approval", "scope": object{"project": alpha, "role": "worker"}},
			"session": nil, "choices": []object{{"label": "Operator approves this join", "command": approve, "approver": "operator"}},
			"waited_seconds": 0, "next_command": "agent-bus enroll advance --conversation " + conversation + " --project " + alpha + " --role worker"}
		fake := &fakeJoins{pairs: []cli.JoinChoice{{Project: alpha, Role: "worker", Accepting: true}},
			results: []func() (contract.Result, error){func() (contract.Result, error) { return contract.Result{Code: contract.CodeOK, Data: received}, nil }}}
		c := startJoinPeer(t, fake)
		id := c.call("join_form", object{})
		c.answer(c.form("the form"), accept(alpha+"/worker"))
		out := c.outcome(id, "the join that waits for approval")
		want, err := json.Marshal(received)
		must(t, err)
		var got, sent any
		must(t, json.Unmarshal(out.Data, &got))
		must(t, json.Unmarshal(want, &sent))
		if out.Code != string(contract.CodeOK) || !reflect.DeepEqual(got, sent) {
			t.Fatalf("operator work = %+v %s, want %s", out, out.Data, want)
		}
	})
	t.Run("an offer for the accepted pair", func(t *testing.T) {
		offer := "agent-bus session join --conversation " + conversation + " --project " + alpha + " --role lead --from-intent " + intentID + " --choice "
		fake := &fakeJoins{pairs: []cli.JoinChoice{{Project: alpha, Role: "lead", Accepting: true}}, results: []func() (contract.Result, error){
			func() (contract.Result, error) {
				return contract.Result{}, contract.Refuse(contract.CodeChoiceRequired).WithData(object{
					"intent": object{"id": intentID, "state": "offered", "scope": object{"project": alpha, "role": "lead"}},
					"choices": []object{{"number": 1, "approver": "agent", "command": offer + "accept_offer", "label": "example-accept"},
						{"number": 2, "approver": "agent", "command": offer + "decline_offer", "label": "example-decline"}}})
			},
			func() (contract.Result, error) { return acknowledgementResult(alpha, "lead") }}}
		c := startJoinPeer(t, fake)
		id := c.call("join_form", object{})
		c.answer(c.form("the form"), accept(alpha+"/lead"))
		if out := c.outcome(id, "the join after the offer"); out.Code != string(contract.CodeAcknowledgementRequired) || strings.Contains(string(out.Data), "session join") {
			t.Fatalf("join after the offer = %+v %s", out, out.Data)
		}
		advances, calls := fake.sent()
		var body struct{ Project, Role, Choice, FromIntent string }
		if len(calls) == 1 {
			must(t, json.Unmarshal(calls[0].Body, &body))
		}
		if len(advances) != 2 || !reflect.DeepEqual(advances[0], advances[1]) || len(calls) != 1 || calls[0].Operation != "session.join" ||
			body.Project != alpha || body.Role != "lead" || body.Choice != "accept_offer" {
			t.Fatalf("the tool sent %v %+v, want the offer accepted for the pair between two scoped advances", advances, calls)
		}
	})
}

// Risk (NFR-002): a cancelled form joins anyway through a late answer, or the
// cancel leaves a form open so the retry is refused; and the other way round,
// a cancel after the commit point stops a join that has started and reports
// that nothing joined. This runs attach itself, with its own client and local
// state, as the launcher starts it.
func TestJoinFormCancelThenLateAccept(t *testing.T) {
	// choices serves join.choices beside the join fixture's own operations.
	choices := func(f *fakeBus, hold func(busRequest)) {
		inner := f.handler
		f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
			if req.Operation == "join.choices" {
				f.reply(w, req, contract.CodeOK, object{"pairs": []object{{"project": "example", "role": "worker", "accepting": true}}})
				return
			}
			hold(req)
			inner(w, r, req)
		})
	}
	open := func(t *testing.T, f *fakeBus) *testPeer {
		p := f.startWaitingPeer(t, 100*time.Millisecond)
		p.send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"capabilities":{"elicitation":{"form":{}}}}}`)
		if string(p.next().ID) != "1" {
			t.Fatal("initialize was not answered")
		}
		p.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
		return p
	}
	code := func(t *testing.T, msg peerMessage, id string) string {
		t.Helper()
		var result struct{ StructuredContent struct{ Code string } }
		if string(msg.ID) != id || json.Unmarshal(msg.Result, &result) != nil {
			t.Fatalf("got id %s method %q, want the result of call %s", msg.ID, msg.Method, id)
		}
		return result.StructuredContent.Code
	}
	settle := func(t *testing.T, p *testPeer) {
		t.Helper()
		p.send(`{"jsonrpc":"2.0","id":"example-ping","method":"ping"}`)
		if got := p.next(); string(got.ID) != `"example-ping"` {
			t.Fatalf("the server wrote id %s method %q before the ping reply", got.ID, got.Method)
		}
	}

	t.Run("the cancel wins", func(t *testing.T) {
		f, _ := joinBus(t)
		choices(f, func(busRequest) {})
		p := open(t, f)
		p.send(toolCallJSON(t, 7, "join_form", object{}))
		form := p.next()
		if form.Method != "elicitation/create" {
			t.Fatalf("join_form sent %q, want the form", form.Method)
		}
		p.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":7}}`)
		if got := code(t, p.next(), "7"); got != string(contract.CodeJoinCancelled) {
			t.Fatalf("the cancelled call returned %s", got)
		}
		p.send(`{"jsonrpc":"2.0","id":` + string(form.ID) + `,"result":` + accept("example/worker") + `}`)
		settle(t, p)
		for _, req := range f.snapshot() {
			if req.Operation != "join.choices" {
				t.Fatalf("after a cancel the bus received %s", req.Operation)
			}
		}
		state, err := f.local.ReadConversation(conversation)
		must(t, err)
		if state.Session != "" || state.Intent != "" || state.Pending || state.Project != "" {
			t.Fatalf("after a cancel the conversation holds %+v", state)
		}
		if saved, _ := filepath.Glob(filepath.Join(f.state, "enroll-request", "*")); len(saved) != 0 {
			t.Fatalf("after a cancel a join request is saved: %v", saved)
		}
		// The retry shows the form on its first try.
		p.send(toolCallJSON(t, 8, "join_form", object{}))
		retry := p.next()
		if retry.Method != "elicitation/create" || string(retry.ID) == string(form.ID) {
			t.Fatalf("the retry sent id %s method %q, want a new form", retry.ID, retry.Method)
		}
		p.send(`{"jsonrpc":"2.0","id":` + string(retry.ID) + `,"result":{"action":"decline"}}`)
		if got := code(t, p.next(), "8"); got != string(contract.CodeJoinDeclined) {
			t.Fatalf("the declined retry returned %s", got)
		}
		p.input.Close()
		p.finish(0, f)
	})
	t.Run("the accept wins", func(t *testing.T) {
		f, _ := joinBus(t)
		entered, release := make(chan struct{}), make(chan struct{})
		var once sync.Once
		choices(f, func(req busRequest) {
			if isRoleSelection(req) { // The accepted pair's join is on the bus.
				once.Do(func() { close(entered) })
				<-release
			}
		})
		p := open(t, f)
		p.send(toolCallJSON(t, 7, "join_form", object{}))
		form := p.next()
		if form.Method != "elicitation/create" {
			t.Fatalf("join_form sent %q, want the form", form.Method)
		}
		p.send(`{"jsonrpc":"2.0","id":` + string(form.ID) + `,"result":` + accept("example/worker") + `}`)
		ctx, cancel := joinWait(t)
		defer cancel()
		awaitEvent(t, ctx, entered, "the accepted pair's join")
		p.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":7}}`)
		settle(t, p) // The cancel is handled while the join is still out.
		close(release)
		if got := code(t, p.next(), "7"); got != string(contract.CodeAcknowledgementRequired) {
			t.Fatalf("a cancel after the commit point returned %s, want the join's own result", got)
		}
		state, err := f.local.ReadConversation(conversation)
		must(t, err)
		if state.Intent != scopedIntent || state.Project != "example" || state.Role != "worker" {
			t.Fatalf("the committed join saved %+v", state)
		}
		p.input.Close()
		p.finish(0, f)
	})
}

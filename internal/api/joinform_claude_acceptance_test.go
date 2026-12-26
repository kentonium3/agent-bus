package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/wake"
)

// End-to-end rehearsal of the operator join form on the Claude path (D134):
// the real server handlers, the real client and a running
// `attach --wait-for-join`, driven by a scripted MCP client. The outcome table
// is owned by internal/wake; this file proves the whole path once.

const (
	formInitialize  = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{"elicitation":{"form":{}}}}}`
	plainInitialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{}}}`
	formQuestion    = "Choose the project and role for this session."
)

// pinProfile puts every profile variable a client or provider reads under the
// test's own directory, before the fixture is built. No rehearsal can reach a
// real profile. With single, the client uses one directory; otherwise the
// fixture's split config and state directories are used.
func pinProfile(t *testing.T, single bool) (root string) {
	t.Helper()
	root = physicalTempDir(t)
	for _, name := range []string{"USERPROFILE", "CODEX_HOME", "CLAUDE_CONFIG_DIR", platform.ClientDirVariable} {
		t.Setenv(name, filepath.Join(root, "pinned-"+strings.ToLower(name)))
	}
	if !single {
		unsetForTest(t, platform.ClientDirVariable)
	}
	return root
}

// unsetForTest removes a variable for the test and restores it afterwards.
func unsetForTest(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "") // registers the restore
	attachMust(t, os.Unsetenv(name))
}

// formServer is an MCP server under rehearsal, as its scripted client sees
// it: every line it wrote, in order.
type formServer struct {
	t       *testing.T
	f       *attachAcceptance
	input   io.Writer
	budget  time.Duration
	mu      sync.Mutex
	lines   []formLine
	changed chan struct{}
}

// formLine is one line the server wrote.
type formLine struct {
	ID     json.RawMessage
	Method string
	Result *struct {
		IsError           bool `json:"isError"`
		StructuredContent formOutcome
	}
	Error  json.RawMessage
	Params struct {
		Message string
		Schema  struct {
			Properties struct {
				Scope struct {
					OneOf []struct{ Const, Title string }
				}
			}
		} `json:"requestedSchema"`
	}
}

// formOutcome is the envelope of a tool result, and what the rehearsals read
// of its data.
type formOutcome struct {
	Status, Code string
	NextStep     *struct {
		Text    string
		Command *string
	} `json:"next_step"`
	Data struct {
		Boundary     string
		Actor        string
		Session      *string
		Intent       *struct{ ID string }
		Instructions struct{ Digest, Quoted string }
		Next         *string `json:"next_command"`
		Choices      []struct{ Command *string }
		Pairs        []struct{ Project, Role string }
		Items        []json.RawMessage
	}
}

// read collects the server's output until it closes.
func (s *formServer) read(output io.Reader) (done chan struct{}) {
	done = make(chan struct{})
	go func() {
		defer close(done)
		scanner := bufio.NewScanner(output)
		scanner.Buffer(nil, 1<<20)
		for scanner.Scan() {
			var line formLine
			if json.Unmarshal(scanner.Bytes(), &line) != nil {
				s.t.Error("the server wrote a line that is not JSON")
				continue
			}
			s.mu.Lock()
			s.lines = append(s.lines, line)
			s.mu.Unlock()
			select {
			case s.changed <- struct{}{}:
			default:
			}
		}
	}()
	return done
}

func (s *formServer) send(format string, args ...any) {
	s.t.Helper()
	sent := make(chan error, 1)
	go func() { _, err := fmt.Fprintf(s.input, format+"\n", args...); sent <- err }()
	select {
	case err := <-sent:
		attachMust(s.t, err)
	case <-time.After(s.budget):
		s.t.Fatal("timed out writing to the server")
	}
}

// find waits, within the budget, for the first line that match accepts.
func (s *formServer) find(what string, match func(formLine) bool) formLine {
	s.t.Helper()
	limit := time.After(s.budget)
	for {
		s.mu.Lock()
		at := slices.IndexFunc(s.lines, match)
		var line formLine
		if at >= 0 {
			line = s.lines[at]
		}
		s.mu.Unlock()
		if at >= 0 {
			return line
		}
		select {
		case <-s.changed:
		case <-time.After(waitLook):
		case <-limit:
			s.t.Fatalf("timed out waiting for %s", what)
		}
	}
}

func (s *formServer) initialize(line string) {
	s.t.Helper()
	s.send("%s", line)
	if got := s.find("the initialize result", func(l formLine) bool { return string(l.ID) == "1" }); len(got.Error) != 0 {
		s.t.Fatal("initialize was refused")
	}
	s.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
}

// call sends a tools/call with the given id. meta is the params._meta object
// as JSON, or empty: Claude Code sends none, Codex sends its thread id there.
func (s *formServer) call(id int, name, arguments, meta string) {
	s.t.Helper()
	if meta != "" {
		meta = `,"_meta":` + meta
	}
	s.send(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":%s%s}}`, id, name, arguments, meta)
}

// outcome is the result of call id. A result is a refusal exactly when it is
// marked as an error.
func (s *formServer) outcome(id int) formOutcome {
	s.t.Helper()
	want := fmt.Sprint(id)
	line := s.find("the result of call "+want, func(l formLine) bool { return string(l.ID) == want && l.Method == "" })
	if line.Result == nil || len(line.Error) != 0 {
		s.t.Fatalf("call %d was answered with a JSON-RPC error", id)
	}
	out := line.Result.StructuredContent
	if out.Code == "" || line.Result.IsError != (out.Status != "ok") {
		s.t.Fatalf("call %d: code %q, status %q, isError %v", id, out.Code, out.Status, line.Result.IsError)
	}
	return out
}

// wantCode requires call id to end with the code and, for a refusal, a next
// step for the reader.
func (s *formServer) wantCode(id int, code contract.Code) formOutcome {
	s.t.Helper()
	out := s.outcome(id)
	if out.Code != string(code) || out.Status != "ok" && (out.NextStep == nil || out.NextStep.Text == "") {
		s.t.Fatalf("call %d ended with %s, want %s with a next step", id, out.Code, code)
	}
	return out
}

// form is the nth form the server showed: its request id, its message and its
// options as "const=title", in order.
func (s *formServer) form(n int) (id, message string, options []string) {
	s.t.Helper()
	var line formLine
	limit := time.Now().Add(s.budget)
	for {
		s.mu.Lock()
		seen := 0
		for _, l := range s.lines {
			if l.Method == "elicitation/create" {
				if seen++; seen == n {
					line = l
				}
			}
		}
		s.mu.Unlock()
		if seen >= n {
			break
		}
		if time.Now().After(limit) {
			s.t.Fatalf("timed out waiting for form %d", n)
		}
		time.Sleep(waitLook)
	}
	for _, option := range line.Params.Schema.Properties.Scope.OneOf {
		options = append(options, option.Const+"="+option.Title)
	}
	return string(line.ID), line.Params.Message, options
}

func (s *formServer) forms() (n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, line := range s.lines {
		if line.Method == "elicitation/create" {
			n++
		}
	}
	return n
}

func (s *formServer) answer(id, result string) {
	s.t.Helper()
	s.send(`{"jsonrpc":"2.0","id":%s,"result":%s}`, id, result)
}

func acceptPair(project, role string) string {
	return fmt.Sprintf(`{"action":"accept","content":{"scope":%q}}`, project+"/"+role)
}

// nothingJoined requires that the conversation has no join and no session,
// locally and on the bus, and that the bus was sent no join since from.
func (f *attachAcceptance) nothingJoined(what, conversation string, from int) {
	f.t.Helper()
	state, err := f.local.ReadConversation(conversation)
	attachMust(f.t, err)
	if state.Intent != "" || state.Session != "" {
		f.t.Fatalf("%s: the conversation has a saved join or session", what)
	}
	for _, r := range requestWindow(f, from) {
		if r.path == "/v1/session/join" || r.path == acknowledgePath {
			f.t.Fatalf("%s: the bus was sent %s", what, r.path)
		}
	}
}

// claudeSession is a running `attach --wait-for-join` with its scripted
// client. The harness's own start names no waiting form and declares no form
// capability, so the rehearsal starts attach itself and reads it both ways:
// as the harness does (p) and line by line (formServer).
type claudeSession struct {
	*formServer
	p *runningAttach
}

func startClaudeSession(f *attachAcceptance) claudeSession {
	f.t.Helper()
	input, stdin := io.Pipe()
	stdout, output := io.Pipe()
	p := &runningAttach{f: f, input: stdin, exited: make(chan struct{}), drained: make(chan struct{})}
	s := &formServer{t: f.t, f: f, input: stdin, budget: f.transportBudget(), changed: make(chan struct{}, 1)}
	f.mu.Lock()
	p.first = len(f.requests)
	f.attaches = append(f.attaches, p)
	f.mu.Unlock()
	go func() {
		p.code = wake.MainWithTiming([]string{"attach", "--conversation", attachConversation, "--wait-for-join"}, input, output, p,
			wake.AttachTiming{Now: f.clock.Now})
		p.exitedAt = time.Now()
		_ = output.Close()
		close(p.exited)
	}()
	// Each line goes to the harness's history and to the scripted client.
	lines, copyTo := io.Pipe()
	read := s.read(lines)
	go func() {
		defer close(p.drained)
		defer copyTo.Close()
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(nil, 1<<20)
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
			_, _ = copyTo.Write(append(scanner.Bytes(), '\n'))
		}
	}()
	p.stop = sync.OnceFunc(func() {
		_ = stdin.Close() // EOF ends attach.
		defer stdout.Close()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(f.t.Context()), f.transportBudget())
		defer cancel()
		for _, done := range []<-chan struct{}{p.exited, p.drained, read} {
			select {
			case <-done:
			case <-ctx.Done():
				f.t.Error("timed out stopping attach and draining MCP")
				return
			}
		}
		f.mu.Lock()
		p.last = len(f.requests)
		f.mu.Unlock()
	})
	f.t.Cleanup(p.stop)
	s.initialize(formInitialize)
	return claudeSession{s, p}
}

// quietBeforeTheCall requires that an invoked-by-nobody session offers and
// starts nothing (FR-011): no bus join, no saved join, no form and no channel
// notification within the window.
func (c claudeSession) quietBeforeTheCall() {
	c.t.Helper()
	time.Sleep(10 * waitUnit) // bounded: one attach second
	c.f.nothingJoined("before join_form", attachConversation, c.p.first)
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, line := range c.lines {
		if line.Method != "" {
			c.t.Fatalf("the session was sent %s before the operator invoked agent-bus", line.Method)
		}
	}
}

// sessionBearerHash is the digest of the bearer the client saved for the
// conversation's session.
func (f *attachAcceptance) sessionBearerHash(conversation string) string {
	f.t.Helper()
	raw, err := platform.ReadFile(f.bearersPath())
	attachMust(f.t, err)
	var store struct {
		Sessions []struct {
			Conversation string `json:"conversation_ref"`
			Bearer       string
		}
	}
	attachMust(f.t, json.Unmarshal(raw, &store))
	for _, session := range store.Sessions {
		if session.Conversation == conversation && session.Bearer != "" {
			f.know("bearer", session.Bearer)
			return wiringHash(session.Bearer)
		}
	}
	f.t.Fatalf("no session is saved for %s", conversation)
	return ""
}

// Risk (FR-006, SC-003, FR-011): the Claude path does not reach ready through
// the form; something is offered or joined before the operator invokes
// agent-bus; the form lists a pair that is not accepting; or a single open
// pair is joined without asking.
func TestJoinFormClaudeRehearsal(t *testing.T) {
	t.Run("the form joins the chosen pair and the session reaches ready", func(t *testing.T) {
		pinProfile(t, true)
		f := newAttachAcceptanceWithLimit(t, 4, nil, 1)
		digests := f.publishRoles(1, false, "lead", attachRole, otherRole)
		// Another conversation holds the one worker place, so that pair is
		// not accepting. Its join also maps this workspace.
		f.digest = digests[attachRole]
		const holder = "example-rehearsal-holder"
		f.wiringFixture.mint(f.wiringFixture.join(holder, f.workspace()), holder)

		c := startClaudeSession(f)
		c.quietBeforeTheCall()

		c.call(2, "join_form", `{}`, "")
		form, message, options := c.form(1)
		wantOptions := []string{wiringProject + "/lead=" + wiringProject + " · lead", wiringProject + "/" + otherRole + "=" + wiringProject + " · " + otherRole}
		if !slices.Equal(options, wantOptions) {
			t.Fatalf("the form lists %q, want only the accepting pairs %q", options, wantOptions)
		}
		if want := formQuestion + "\n\nNot accepting more agents: " + wiringProject + " · " + attachRole + " (full)."; message != want {
			t.Fatalf("the form says %q, want %q", message, want)
		}
		f.nothingJoined("while the form is open", attachConversation, c.p.first)

		c.answer(form, acceptPair(wiringProject, otherRole))
		presented := c.wantCode(2, contract.CodeAcknowledgementRequired)
		digest := presented.Data.Instructions.Digest
		if presented.Data.Boundary != "acknowledgement" || digest != digests[otherRole] || presented.Data.Session != nil ||
			!strings.Contains(presented.Data.Instructions.Quoted, "Attach instructions for revision 2.") {
			t.Fatalf("the accepted join stopped at %q with the reviewer instructions presented: %t", presented.Data.Boundary, digest == digests[otherRole])
		}

		start := requestCount(f)
		c.call(3, "join_acknowledge", fmt.Sprintf(`{"digest":%q}`, digest), "")
		joined := c.wantCode(3, contract.CodeOK)
		if joined.Data.Boundary != "channel" || joined.Data.Session == nil {
			t.Fatalf("the acknowledgement stopped at %q, want channel with a session", joined.Data.Boundary)
		}

		// The waiting attach adopts the session and prompts once. The skill
		// answers the prompt with the command it gives.
		challenge := c.p.notification("", "", "Confirm this wake channel by running:")
		nonce := challenge.Params.Meta.Nonce
		command := "agent-bus attach --conversation " + attachConversation + " --channel-nonce " + nonce
		if nonce == "" || !strings.Contains(challenge.Params.Content, "Confirm this wake channel by running: "+command) {
			t.Fatal("the adopted session was not asked to confirm its wake channel with a command")
		}
		confirmed := time.Now()
		if wake.Main(f.commandArgs(command), nil, io.Discard, io.Discard) != 0 {
			t.Fatal("the channel confirmation failed")
		}
		c.p.assertReady(start, c.p.readinessCutoff(confirmed), *joined.Data.Session, f.sessionBearerHash(attachConversation))

		state, err := f.local.ReadConversation(attachConversation)
		attachMust(t, err)
		if state.Session != *joined.Data.Session || state.Project != wiringProject || state.Role != otherRole {
			t.Fatalf("the session is saved for %s as %s, want %s as %s", state.Project, state.Role, wiringProject, otherRole)
		}
		var status struct {
			Sessions []struct {
				Session, Role string
				Readiness     *struct {
					Value string
					Fresh bool
				}
			}
		}
		answer := f.status()
		attachMust(t, json.Unmarshal(answer.Data, &status))
		if answer.Code != contract.CodeOK || len(status.Sessions) != 1 || status.Sessions[0].Session != state.Session || status.Sessions[0].Role != otherRole ||
			status.Sessions[0].Readiness == nil || status.Sessions[0].Readiness.Value != "ready" || !status.Sessions[0].Readiness.Fresh {
			t.Fatalf("wake status ended with %s for %d sessions, want this session as %s, ready and fresh", answer.Code, len(status.Sessions), otherRole)
		}
		for _, message := range c.p.messages {
			if message.Method == launcher.ClaudeChannelMethod && strings.Contains(message.Params.Content, "join choices") {
				t.Fatal("the channel showed a join menu beside the form")
			}
		}
		if c.forms() != 1 {
			t.Fatalf("the operator was shown %d forms, want 1", c.forms())
		}
	})

	// One project with one open role still asks (FR-003), and a cancelled
	// form joins nothing and can be opened again (NFR-002, one run).
	t.Run("a single open pair still asks, and cancel joins nothing", func(t *testing.T) {
		pinProfile(t, true)
		f := newAttachAcceptance(t)
		f.mapWorkspace()
		f.publishRole(1, false)
		c := startClaudeSession(f)
		from := requestCount(f) // after the fixture's own workspace join

		c.call(2, "join_form", `{}`, "")
		form, message, options := c.form(1)
		if want := []string{wiringProject + "/" + attachRole + "=" + wiringProject + " · " + attachRole}; !slices.Equal(options, want) || message != formQuestion {
			t.Fatalf("the form lists %q and says %q, want the one pair %q", options, message, want)
		}
		f.nothingJoined("before the form is answered", attachConversation, from)
		c.answer(form, `{"action":"cancel"}`)
		c.wantCode(2, contract.CodeJoinCancelled)
		f.nothingJoined("after the cancel", attachConversation, from)

		c.call(3, "join_form", `{}`, "")
		again, _, options := c.form(2)
		if len(options) != 1 {
			t.Fatalf("the form after a cancel lists %q, want the one pair", options)
		}
		c.answer(again, `{"action":"cancel"}`)
		c.wantCode(3, contract.CodeJoinCancelled)
		f.nothingJoined("after the second cancel", attachConversation, from)
	})
}

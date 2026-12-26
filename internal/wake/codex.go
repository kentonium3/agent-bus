package wake

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// codexArgs reports the Codex form, exactly `attach --provider codex` (D134).
func codexArgs(args []string) bool {
	return len(args) == 3 && args[0] == "attach" && args[1] == "--provider" && args[2] == "codex"
}

type codexClient interface {
	toolClient
	joinClient
}

// codexMode is the Codex server mode (D134). The server starts with no
// conversation and unbound. The conversation is the Codex thread: the
// client's _meta.threadId of the first valid tools/call, fixed for the
// process. Only admit, on the one goroutine that reads stdin, touches the
// fields below the seams.
type codexMode struct {
	hold    func(thread string) (release func() error, err error)
	state   func(thread string) (cli.Conversation, error)
	session func(ctx context.Context, thread, session string) (context.Context, error)

	ctx     context.Context
	tools   *channelTools
	release func() error
	gated   func() // Test seam: runs between the gate and the capture.
}

func attachCodex(stdin io.Reader, stdout io.Writer, log *diagnostic, second time.Duration) int {
	local, err := cli.DefaultLocal()
	if err != nil {
		log.write(string(codeOf(cli.Reply{}, err)))
		return 2
	}
	client := cli.NewClient(local, nil)
	mode := codexMode{state: local.ReadConversation, session: client.BindSession, hold: func(thread string) (func() error, error) {
		return holdConversation(local, thread, cli.AttachHoldWait/time.Second*second)
	}}
	return mode.serve(client, stdin, stdout, log, second)
}

// serve runs the MCP peer with admit in front of it: every line of stdin
// passes through here, and a tools/call reaches the peer only once admitted.
// There is no supervisor, so no join at start, no heartbeat and no channel
// notification. It ends when Codex closes stdin.
func (m *codexMode) serve(client codexClient, stdin io.Reader, stdout io.Writer, log *diagnostic, second time.Duration) int {
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan int, 1)
	var exitOnce sync.Once
	finish := func(code int) { cancel(); result <- code }
	exit := func(code int) { exitOnce.Do(func() { finish(code) }) }
	peer := mcpPeer{out: make(chan outputLine), ready: make(chan struct{}), calls: new(toolCalls), tools: &channelTools{client: client}}
	peer.tools.join = &joinTools{client: codexJoins{client, func(session string) error { _, err := m.bind(session); return err }}, state: m.state, request: peer.request, formCapable: peer.formCapable}
	m.ctx, m.tools = ctx, peer.tools
	admitted, forward := io.Pipe()
	done := make(chan struct{}, 3)
	go func() { peer.write(ctx, stdout, exit); done <- struct{}{} }()
	go peer.read(ctx, admitted, exit)
	go func() {
		m.admitLines(ctx, peer, stdin, forward)
		<-ctx.Done() // The conversation lock (D92) is kept until the server ends.
		if m.release != nil {
			_ = m.release()
		}
		done <- struct{}{}
	}()
	go func() {
		handshake := time.NewTimer(handshakeBoundSeconds * second)
		defer handshake.Stop()
		select {
		case <-peer.ready:
		case <-handshake.C:
			peer.handshakeExpired(&exitOnce, log, finish)
		case <-ctx.Done():
		}
	}()

	code := <-result
	_ = admitted.Close()
	if closer, ok := stdin.(io.Closer); ok {
		_ = closer.Close()
	}
	go func() { peer.calls.wait(); done <- struct{}{} }()
	// The same grace as the other attach forms: a stuck write, read or call
	// cannot keep the process, and so the lock, for longer.
	grace := time.NewTimer(second)
	defer grace.Stop()
	for range cap(done) {
		select {
		case <-done:
		case <-grace.C:
			return code
		}
	}
	return code
}

// admitLines copies stdin to the peer line by line. A tools/call that admit
// refuses is answered here and never reaches the peer.
func (m *codexMode) admitLines(ctx context.Context, peer mcpPeer, stdin io.Reader, forward *io.PipeWriter) {
	defer forward.Close()
	reader := bufio.NewReader(stdin)
	for {
		raw, oversized, err := readLine(reader)
		if oversized {
			raw = []byte("oversized\n") // The peer answers it as it answers the line: a parse error.
		}
		// Decoded as the peer decodes it, so both read the same call.
		var request rpcMessage
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if decoder.Decode(&request) == nil && request.ID != nil && request.Method == "tools/call" {
			if resolved, refusal := m.admit(request.Params); refusal != nil {
				peer.send(ctx, outputLine{message: codexRefusal(request, refusal)})
				raw = nil
			} else if json.Valid(raw) && request.Version == "2.0" && validID(request.ID) {
				if m.gated != nil {
					m.gated()
				}
				// The peer runs exactly these lines. The call carries the
				// binding its gate resolved to its worker, unbound included:
				// a binding published since is not read. A value the client
				// put under the key is replaced.
				request.Params.(map[string]any)["_meta"].(map[string]any)[admissionKey] = m.tools.admitCall(resolved)
				raw, _ = json.Marshal(request)
				raw = append(raw, '\n')
			}
		}
		if len(raw) > 0 {
			if _, failed := forward.Write(raw); failed != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// admit is the identity gate (D134). The thread id comes only from the
// client's params._meta.threadId, never from the arguments, the environment or
// a file. It is checked before the conversation lock, any state or credential
// read and any client call: a call without a well-formed id is refused, the
// first valid id fixes the conversation and takes its lock, and another id is
// refused from then on. Then the session saved for the thread is bound before
// the call runs, every time: a thread that was already joined, a join made by
// command, a session that replaced the bound one, and a resume that kept the
// session id and rotated its bearer. It returns that binding, nil for a thread
// with no session; admitLines captures exactly it for the call, which runs on
// it or is refused (channelTools.boundFor).
func (m *codexMode) admit(params any) (context.Context, error) {
	top, _ := params.(map[string]any)
	meta, _ := top["_meta"].(map[string]any)
	thread, _ := meta["threadId"].(string)
	switch {
	case !conversationRef.MatchString(thread):
		return nil, errCodexNoThread
	case m.tools.conversation == "":
		release, err := m.hold(thread)
		if err != nil {
			return nil, err // Nothing is fixed, so a later call can try again.
		}
		m.release, m.tools.conversation, m.tools.join.conversation = release, thread, thread
	case thread != m.tools.conversation:
		return nil, contract.Refuse(contract.CodeStateConflict)
	}
	state, err := m.state(thread)
	if err != nil || state.Session == "" {
		return nil, err
	}
	return m.bind(state.Session)
}

// bind binds the tools to the entry saved for the fixed thread, and only that
// one: BindSession reads that conversation's entry and refuses when session is
// not its session. The binding carries the whole entry, so it is made again on
// each call and never compared by id. A refusal changes nothing.
// It returns the binding it made, nil when refused.
func (m *codexMode) bind(session string) (context.Context, error) {
	live, err := m.session(m.ctx, m.tools.conversation, session)
	if err != nil {
		return nil, err
	}
	live = context.WithValue(live, codexSession{}, session)
	m.tools.bind(live)
	return live, nil
}

// The envelope schema fixes next_step.text per code, so the frozen step rides
// in next_step.command, the member a refusal's own next step goes in.
var errCodexNoThread = contract.Refuse(contract.CodeRequestInvalid).WithCommand("restart Codex; this call carried no thread id")

// codexRefusal answers a call that admit refused, in the tool's own envelope.
func codexRefusal(request rpcMessage, refusal error) rpcMessage {
	top, _ := request.Params.(map[string]any)
	name, _ := top["name"].(string)
	reply, op := rpcMessage{Version: "2.0", ID: request.ID}, toolsByName[name]
	if reply.Result = toolResult(op, cli.Reply{}, refusal); op == "" {
		reply.Result, reply.Error = nil, &rpcError{-32602, "Invalid params"}
	}
	return reply
}

// codexJoins is the join tools' client in Codex mode. Enrolment answers a
// joined session that is not yet wake-ready with the Claude channel boundary
// and its confirm command. Codex has no channel: it gets hand_polling, with
// no choice and no command (D134, R2-3a). Every joined result binds the server
// before it is returned, and a refused binding is returned in its place.
type codexJoins struct {
	joinClient
	bind func(session string) error
}

func (c codexJoins) EnrollAdvance(ctx context.Context, opts map[string]string, stdin io.Reader) (contract.Result, error) {
	result, err := c.joinClient.EnrollAdvance(ctx, opts, stdin)
	var data map[string]any
	if raw, _ := json.Marshal(result.Data); err == nil && json.Unmarshal(raw, &data) == nil && data["boundary"] == "channel" {
		data["boundary"], data["actor"], data["choices"], data["next_command"] = "hand_polling", "none", []any{}, nil
		result.Data = data
	}
	if session, _ := data["session"].(string); err == nil && session != "" {
		if err := c.bind(session); err != nil {
			return contract.Result{}, err
		}
	}
	return result, err
}

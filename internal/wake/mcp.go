package wake

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"sync"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

const maxLine = 1 << 20

type rpcMessage struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  any             `json:"params,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type outputLine struct {
	message rpcMessage
	written chan struct{}
}

type mcpPeer struct {
	out   chan outputLine
	ready chan struct{}
	tools *channelTools
	calls *toolCalls
}

// toolCalls are the tool calls that are running. None starts once ctx has
// ended, so wait doesn't need the reader, which can be stuck in a read.
//
// It also holds the registry the reader and the workers share (D6): mcpPeer is
// passed by value, so this state lives behind the pointer. reg guards it; mu is
// held across wait, so a worker never takes mu.
type toolCalls struct {
	mu      sync.Mutex
	running sync.WaitGroup

	reg     sync.Mutex
	form    bool                          // The client declared form elicitation at initialize.
	sent    int                           // Outbound requests so far; ids are "bus-<n>".
	pending map[string]chan rpcResponse   // Outbound requests awaiting the client's reply.
	cancels map[string]context.CancelFunc // In-flight tools/call by raw request id.
}

// rpcResponse is the client's reply to an outbound request.
type rpcResponse struct {
	ID, Result json.RawMessage
	Error      *rpcError
}

// locked runs do on the registry. A peer built without one skips it.
func (c *toolCalls) locked(do func()) {
	if c == nil {
		return
	}
	c.reg.Lock()
	defer c.reg.Unlock()
	if c.pending == nil {
		c.pending, c.cancels = map[string]chan rpcResponse{}, map[string]context.CancelFunc{}
	}
	do()
}

// start registers the call under its raw id before its worker starts, so a
// notifications/cancelled that follows it at once is not lost.
func (c *toolCalls) start(ctx context.Context, id json.RawMessage, call func(context.Context)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	ctx, cancel := context.WithCancel(ctx)
	c.locked(func() { c.cancels[string(id)] = cancel })
	c.running.Go(func() {
		defer c.locked(func() { delete(c.cancels, string(id)); cancel() })
		call(ctx)
	})
}

// cancel ends the in-flight tools/call that a notifications/cancelled names.
// The id is compared as raw JSON, so 41 and "41" differ; an unknown id is ignored.
func (c *toolCalls) cancel(raw []byte) {
	var note struct {
		Params struct{ RequestID json.RawMessage }
	}
	if json.Unmarshal(raw, &note) == nil {
		c.locked(func() {
			if cancel := c.cancels[string(note.Params.RequestID)]; cancel != nil {
				cancel()
			}
		})
	}
}

// deliver reports whether raw is a response (an id with a result or an error),
// and hands it to the request waiting for it. A reply to an id that was never
// sent, or that has ended, is dropped (D6). It never blocks the reader.
func (c *toolCalls) deliver(raw []byte) bool {
	var got rpcResponse
	var id string
	if json.Unmarshal(raw, &got) != nil || got.ID == nil || got.Result == nil && got.Error == nil {
		return false
	}
	if json.Unmarshal(got.ID, &id) == nil {
		c.locked(func() {
			if reply := c.pending[id]; reply != nil {
				delete(c.pending, id)
				reply <- got
			}
		})
	}
	return true
}

// wait is for after ctx has ended.
func (c *toolCalls) wait() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.running.Wait()
}

func (p mcpPeer) send(ctx context.Context, line outputLine) bool {
	select {
	case p.out <- line:
		return true
	case <-ctx.Done():
		return false
	}
}

// notify requires identifier meta keys (letters, digits and underscore).
func (p mcpPeer) notify(ctx context.Context, content string, meta map[string]string) bool {
	_, written := p.post(ctx, content, meta)
	return written
}

// post reports whether the writer accepted the line and whether it was
// written before ctx ended; an accepted line may still be written later.
func (p mcpPeer) post(ctx context.Context, content string, meta map[string]string) (accepted, written bool) {
	line := outputLine{
		message: rpcMessage{Version: "2.0", Method: launcher.ClaudeCode{}.ChannelMethod(),
			Params: map[string]any{"content": content, "meta": meta}},
		written: make(chan struct{}),
	}
	if !p.send(ctx, line) {
		return false, false
	}
	select {
	case <-line.written:
		return true, true
	case <-ctx.Done():
		return true, false
	}
}

func (p mcpPeer) write(ctx context.Context, stdout io.Writer, exit func(int)) {
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	for {
		select {
		case <-ctx.Done():
			return
		case line := <-p.out:
			if err := encoder.Encode(line.message); err != nil {
				exit(0)
				return
			}
			if line.written != nil {
				close(line.written)
			}
		}
	}
}

func (p mcpPeer) read(ctx context.Context, stdin io.Reader, exit func(int)) {
	reader := bufio.NewReader(stdin)
	ready := p.ready
	for ctx.Err() == nil {
		raw, oversized, err := readLine(reader)
		if len(raw) != 0 || oversized {
			var request rpcMessage
			decoder := json.NewDecoder(bytes.NewReader(raw))
			decoder.UseNumber()
			switch {
			case oversized || !json.Valid(raw):
				p.send(ctx, outputLine{message: rpcMessage{Version: "2.0", ID: json.RawMessage("null"),
					Error: &rpcError{-32700, "Parse error"}}})
			case decoder.Decode(&request) != nil || request.Version != "2.0" || !validID(request.ID) || request.Method == "" && !p.calls.deliver(raw):
				p.send(ctx, outputLine{message: rpcMessage{Version: "2.0", ID: json.RawMessage("null"),
					Error: &rpcError{-32600, "Invalid Request"}}})
			case request.Method == "":
				// A response, routed or dropped by deliver above.
			case request.Method == "notifications/initialized" && request.ID == nil:
				if ready != nil {
					close(ready)
					ready = nil
				}
			case request.Method == "notifications/cancelled" && request.ID == nil:
				p.calls.cancel(raw)
			case request.ID != nil && request.Method == "tools/call":
				// The reply is sent even when the call was cancelled (T-13).
				p.calls.start(ctx, request.ID, func(call context.Context) { p.send(ctx, outputLine{message: p.respond(call, request)}) })
			case request.ID != nil:
				p.send(ctx, outputLine{message: p.respond(ctx, request)})
			}
		}
		if err != nil {
			exit(0)
			return
		}
	}
}

// request sends a request to the client and waits for its reply (D6). It
// returns the raw result, or the client's error, or a Go error when ctx ends or
// the peer has no registry. ctx is the tool call's context, which the client's
// notifications/cancelled for that call ends. Whether a reply still counts
// after a cancel is the caller's commit point, not decided here.
func (p mcpPeer) request(ctx context.Context, method string, params any) (json.RawMessage, *rpcError, error) {
	if p.calls == nil {
		return nil, nil, errors.New("this MCP peer cannot send requests")
	}
	var id string
	reply := make(chan rpcResponse, 1)
	p.calls.locked(func() {
		p.calls.sent++
		id = "bus-" + strconv.Itoa(p.calls.sent)
		p.calls.pending[id] = reply
	})
	defer p.calls.locked(func() { delete(p.calls.pending, id) })
	if !p.send(ctx, outputLine{message: rpcMessage{Version: "2.0", ID: json.RawMessage(strconv.Quote(id)), Method: method, Params: params}}) {
		return nil, nil, ctx.Err()
	}
	select {
	case got := <-reply:
		return got.Result, got.Error, nil
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
}

// formCapable reports whether the client declared form elicitation at
// initialize (D6, T-11). It only gates the offer; the commit is the caller's.
func (p mcpPeer) formCapable() (form bool) {
	p.calls.locked(func() { form = p.calls.form })
	return form
}

// declaresForm reads capabilities.elicitation from the initialize params. A
// form member, or an empty object (the 2025-06-18 form), is form support (T-11).
func declaresForm(params any) bool {
	top, _ := params.(map[string]any)
	capabilities, _ := top["capabilities"].(map[string]any)
	elicitation, declared := capabilities["elicitation"].(map[string]any)
	_, form := elicitation["form"]
	return declared && (form || len(elicitation) == 0)
}

func validID(id json.RawMessage) bool {
	if len(id) == 0 {
		return true
	}
	first := id[0]
	return first == '"' || first == '-' || first >= '0' && first <= '9' || string(id) == "null"
}

func readLine(reader *bufio.Reader) ([]byte, bool, error) {
	var line []byte
	oversized := false
	for {
		part, err := reader.ReadSlice('\n')
		if len(line)+len(part) > maxLine {
			oversized, line = true, nil
		}
		if !oversized {
			line = append(line, part...)
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return line, oversized, err
		}
	}
}

func (p mcpPeer) respond(ctx context.Context, request rpcMessage) rpcMessage {
	reply := rpcMessage{Version: "2.0", ID: request.ID}
	switch request.Method {
	case "initialize":
		p.calls.locked(func() { p.calls.form = declaresForm(request.Params) })
		reply.Result = map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{"experimental": map[string]any{"claude/channel": struct{}{}}, "tools": struct{}{}},
			"serverInfo":      map[string]string{"name": "agent-bus", "version": cli.Version},
		}
	case "ping":
		reply.Result = struct{}{}
	case "tools/list":
		reply.Result = map[string]any{"tools": advertisedTools}
	case "tools/call":
		reply.Result, reply.Error = p.tools.call(ctx, request.Params)
	default:
		reply.Error = &rpcError{-32601, "Method not found"}
	}
	return reply
}

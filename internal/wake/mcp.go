package wake

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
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
type toolCalls struct {
	mu      sync.Mutex
	running sync.WaitGroup
}

func (c *toolCalls) start(ctx context.Context, call func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ctx.Err() == nil {
		c.running.Go(call)
	}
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
			case decoder.Decode(&request) != nil || request.Version != "2.0" || request.Method == "" || !validID(request.ID):
				p.send(ctx, outputLine{message: rpcMessage{Version: "2.0", ID: json.RawMessage("null"),
					Error: &rpcError{-32600, "Invalid Request"}}})
			case request.Method == "notifications/initialized" && request.ID == nil:
				if ready != nil {
					close(ready)
					ready = nil
				}
			case request.ID != nil && request.Method == "tools/call":
				p.calls.start(ctx, func() { p.send(ctx, outputLine{message: p.respond(ctx, request)}) })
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

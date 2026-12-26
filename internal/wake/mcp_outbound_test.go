package wake

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
)

// outboundPeer is a scripted MCP client around a real mcpPeer whose reader and
// writer run over pipes (operator-join-form D6). No test here sleeps to order
// events: each waits for the line or the result before it.
type outboundPeer struct {
	t     *testing.T
	ctx   context.Context
	peer  mcpPeer
	input *io.PipeWriter
	lines chan peerMessage
}

func startOutbound(t *testing.T, tools *channelTools) *outboundPeer {
	t.Helper()
	ctx, cancel := testContext(t, t.Context())
	in, input := io.Pipe()
	output, out := io.Pipe()
	o := &outboundPeer{t: t, ctx: ctx, input: input, lines: make(chan peerMessage, 16),
		peer: mcpPeer{out: make(chan outputLine), ready: make(chan struct{}), tools: tools, calls: new(toolCalls)}}
	read, scanned := make(chan struct{}), make(chan struct{})
	go o.peer.write(ctx, out, func(int) {})
	go func() {
		defer close(read)
		o.peer.read(ctx, in, func(int) {})
	}()
	go func() {
		defer close(scanned)
		scanner := newPeerScanner(output)
		for scanner.Scan() {
			var msg peerMessage
			if json.Unmarshal(scanner.Bytes(), &msg) != nil {
				t.Error("the peer wrote a line that is not JSON")
				return
			}
			select {
			case o.lines <- msg:
			case <-ctx.Done():
				return
			}
		}
	}()
	t.Cleanup(func() {
		input.Close()
		<-read
		cancel()
		o.peer.calls.wait()
		output.Close()
		<-scanned
	})
	return o
}

func (o *outboundPeer) send(line string) {
	o.t.Helper()
	_, err := io.WriteString(o.input, line+"\n")
	must(o.t, err)
}

func (o *outboundPeer) next(what string) peerMessage {
	o.t.Helper()
	return awaitEvent(o.t, o.ctx, o.lines, what)
}

// settled sends a ping and requires its reply to be the very next line: the
// reader has handled every earlier line and wrote nothing for it.
func (o *outboundPeer) settled(what string) {
	o.t.Helper()
	o.send(`{"jsonrpc":"2.0","id":"example-ping","method":"ping"}`)
	if got := o.next(what); string(got.ID) != `"example-ping"` || got.Error != nil {
		o.t.Fatalf("%s: the peer wrote id %s (error %v) before the ping reply", what, got.ID, got.Error)
	}
}

func (o *outboundPeer) pendingCount() int {
	o.peer.calls.reg.Lock()
	defer o.peer.calls.reg.Unlock()
	return len(o.peer.calls.pending)
}

type outboundResult struct {
	result json.RawMessage
	fault  *rpcError
	err    error
}

// ask issues one outbound request on its own goroutine.
func (o *outboundPeer) ask(ctx context.Context, params any) chan outboundResult {
	done := make(chan outboundResult, 1)
	go func() {
		result, fault, err := o.peer.request(ctx, "elicitation/create", params)
		done <- outboundResult{result, fault, err}
	}()
	return done
}

// Risk: a client's reply reaches the wrong waiter, or none.
func TestOutboundResponseRouted(t *testing.T) {
	o := startOutbound(t, nil)
	first := o.ask(o.ctx, object{"message": "example-first"})
	one := o.next("the first outbound request")
	second := o.ask(o.ctx, object{"message": "example-second"})
	two := o.next("the second outbound request")
	if one.Method != "elicitation/create" || string(one.ID) != `"bus-1"` || string(two.ID) != `"bus-2"` {
		t.Fatalf("outbound requests = %s %s and %s, want elicitation/create with ids bus-1 and bus-2", one.Method, one.ID, two.ID)
	}
	// The client answers the second request first.
	o.send(`{"jsonrpc":"2.0","id":"bus-2","error":{"code":-32042,"message":"example-refused"}}`)
	o.send(`{"jsonrpc":"2.0","id":"bus-1","result":{"action":"accept","content":{"choice":"example-first"}}}`)
	got := awaitEvent(t, o.ctx, second, "the second waiter")
	if got.err != nil || got.result != nil || got.fault == nil || got.fault.Code != -32042 || got.fault.Message != "example-refused" {
		t.Fatalf("second waiter = %s %v %v, want the client's error", got.result, got.fault, got.err)
	}
	got = awaitEvent(t, o.ctx, first, "the first waiter")
	if got.err != nil || got.fault != nil || string(got.result) != `{"action":"accept","content":{"choice":"example-first"}}` {
		t.Fatalf("first waiter = %s %v %v, want its own raw result", got.result, got.fault, got.err)
	}
	o.settled("after both replies")
}

// Risk: a reply the bus never asked for, or a late one, is answered with -32600
// or reaches a waiter.
func TestOutboundUnknownReplyDropped(t *testing.T) {
	o := startOutbound(t, nil)
	o.send(`{"jsonrpc":"2.0","id":"bus-999","result":{}}`)
	o.send(`{"jsonrpc":"2.0","id":"bus-999","error":{"code":-32603,"message":"example-late"}}`)
	o.send(`{"jsonrpc":"2.0","id":7,"result":null}`)
	o.settled("after replies to requests the bus never sent")

	asked := o.ask(o.ctx, nil)
	o.next("the outbound request")
	o.send(`{"jsonrpc":"2.0","id":"bus-1","result":{"action":"decline"}}`)
	o.send(`{"jsonrpc":"2.0","id":"bus-1","result":{"action":"accept"}}`)
	if got := awaitEvent(t, o.ctx, asked, "the waiter"); string(got.result) != `{"action":"decline"}` {
		t.Fatalf("waiter got %s, want the first reply only", got.result)
	}
	o.settled("after a second reply to an answered request")

	// A message that is neither a request nor a response is still refused.
	o.send(`{"jsonrpc":"2.0","id":5}`)
	if got := o.next("the refusal"); string(got.ID) != "null" || got.Error == nil || got.Error.Code != -32600 {
		t.Fatal("a message with neither a method nor a result did not return -32600")
	}
}

// Risk: notifications/cancelled for a running tools/call does not stop it, so
// an abandoned form keeps waiting.
func TestOutboundCancelEndsCall(t *testing.T) {
	o := startOutbound(t, nil)
	done := make(chan error, 1)
	o.peer.calls.start(o.ctx, json.RawMessage("41"), func(ctx context.Context) {
		_, _, err := o.peer.request(ctx, "elicitation/create", nil)
		done <- err
	})
	o.next("the outbound request of the running call")
	// Another call's id, and the string "41", are not this call.
	o.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":42}}`)
	o.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"41"}}`)
	o.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":[41]}`)
	o.settled("after cancels that name other calls")
	select {
	case err := <-done:
		t.Fatalf("a cancel for another call ended this one: %v", err)
	default:
	}
	o.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":41,"reason":"example-abandoned"}}`)
	if err := awaitEvent(t, o.ctx, done, "the cancelled call"); !errors.Is(err, context.Canceled) {
		t.Fatalf("request returned %v, want context.Canceled", err)
	}
	if n := o.pendingCount(); n != 0 {
		t.Fatalf("%d pending outbound entries after the parent call was cancelled", n)
	}
	o.settled("after the cancel")
}

// Risk: a cancel that arrives right after the call is lost because the call was
// registered after its worker started.
func TestOutboundCancelBeforeStart(t *testing.T) {
	// The acknowledgement tool waits on its call context until the presented
	// instructions are written, which never happens here: only the cancel ends it.
	nonce := "example-" + strings.Repeat("n", 35)
	digest := strings.Repeat("a", 64)
	tools := &channelTools{presentation: &presentedPolicy{intent: scopedIntent, digest: digest, nonce: nonce, output: make(chan struct{})}}
	o := startOutbound(t, tools)
	call := toolCallJSON(t, 9, acknowledgeTool, object{"intent": scopedIntent, "digest": digest, "channel_nonce": nonce})
	o.send(call + "\n" + `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":9}}`)
	// The worker still answers a cancelled call (T-13); clients ignore it.
	if got := o.next("the reply of the cancelled call"); string(got.ID) != "9" || got.Error != nil {
		t.Fatalf("cancelled call replied id %s error %v", got.ID, got.Error)
	}
	o.peer.calls.wait()
	o.peer.calls.reg.Lock()
	defer o.peer.calls.reg.Unlock()
	if len(o.peer.calls.cancels) != 0 {
		t.Fatal("a finished call is still registered")
	}
}

// Risk: a pending entry survives its reply, its tool-context end or its
// parent's cancel, so a later reply with the same id is routed.
func TestOutboundPendingEnds(t *testing.T) {
	o := startOutbound(t, nil)
	late := func(id, what string) {
		t.Helper()
		if n := o.pendingCount(); n != 0 {
			t.Fatalf("%s: %d pending outbound entries", what, n)
		}
		o.send(`{"jsonrpc":"2.0","id":"` + id + `","result":{"action":"accept"}}`)
		o.settled(what)
	}

	asked := o.ask(o.ctx, nil)
	o.next("the answered request")
	o.send(`{"jsonrpc":"2.0","id":"bus-1","result":{}}`)
	awaitEvent(t, o.ctx, asked, "the answered waiter")
	late("bus-1", "after a reply")

	ended, end := context.WithCancel(o.ctx)
	asked = o.ask(ended, nil)
	o.next("the request whose tool context ends")
	end()
	if got := awaitEvent(t, o.ctx, asked, "the ended waiter"); !errors.Is(got.err, context.Canceled) {
		t.Fatalf("request returned %v after its context ended", got.err)
	}
	late("bus-2", "after the tool context ended")

	o.peer.calls.start(o.ctx, json.RawMessage(`"example-call"`), func(ctx context.Context) {
		result, fault, err := o.peer.request(ctx, "elicitation/create", nil)
		asked <- outboundResult{result, fault, err}
	})
	o.next("the request of the call that is cancelled")
	o.send(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"example-call"}}`)
	if got := awaitEvent(t, o.ctx, asked, "the cancelled waiter"); !errors.Is(got.err, context.Canceled) {
		t.Fatalf("request returned %v after its parent was cancelled", got.err)
	}
	late("bus-3", "after the parent's cancel")

	// A peer built without a registry refuses to send and does not panic.
	bare := mcpPeer{out: make(chan outputLine)}
	if _, _, err := bare.request(o.ctx, "elicitation/create", nil); err == nil || bare.formCapable() {
		t.Fatal("a peer with no registry sent a request or reported form support")
	}
}

// Risk: the form capability is guessed instead of read from initialize.
func TestOutboundFormCapability(t *testing.T) {
	o := startOutbound(t, nil)
	if o.peer.formCapable() {
		t.Fatal("form support reported before initialize")
	}
	var first string
	for _, tc := range []struct {
		name, params string
		want         bool
	}{
		{"form and url", `{"capabilities":{"elicitation":{"form":{},"url":{}}}}`, true},
		{"no elicitation", `{"capabilities":{"roots":{}}}`, false},
		// T-11: an empty object is form support (MCP 2025-11-25 back-compatibility).
		{"empty elicitation", `{"capabilities":{"elicitation":{}}}`, true},
		{"url only", `{"capabilities":{"elicitation":{"url":{}}}}`, false},
		{"form only", `{"protocolVersion":"2025-11-25","capabilities":{"elicitation":{"form":{}}}}`, true},
		{"elicitation not an object", `{"capabilities":{"elicitation":true}}`, false},
		{"no capabilities", `{}`, false},
	} {
		o.send(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":` + tc.params + `}`)
		got := o.next("the initialize result")
		if first == "" {
			first = string(got.Result)
		}
		if got.Error != nil || string(got.Result) != first || !strings.Contains(first, `"protocolVersion":"2025-06-18"`) {
			t.Fatalf("%s: the initialize result changed: %s", tc.name, got.Result)
		}
		if o.peer.formCapable() != tc.want {
			t.Fatalf("%s: formCapable = %v, want %v", tc.name, !tc.want, tc.want)
		}
	}
}

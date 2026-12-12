package wake

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
)

func TestHandshake(t *testing.T) {
	startLocal(t)
	p := startPeer(t, time.Second)
	p.send(`{"jsonrpc":"2.0","id":6.00,"method":"ping"}`)
	if got := p.next(); string(got.ID) != "6.00" || string(got.Result) != "{}" {
		t.Fatal("ping did not preserve the raw id and return an empty result")
	}
	for range 2 {
		p.send(`{"jsonrpc":"2.0","id":"request<","method":"initialize"}`)
		got := p.next()
		var result any
		must(t, json.Unmarshal(got.Result, &result))
		want := object{"protocolVersion": "2025-06-18",
			"capabilities": object{"experimental": object{"claude/channel": object{}}, "tools": object{}},
			"serverInfo":   object{"name": "agent-bus", "version": cli.Version}}
		if string(got.ID) != `"request<"` || !reflect.DeepEqual(result, want) {
			t.Fatal("initialize response differs from the MCP contract")
		}
	}
	p.send(`{"jsonrpc":"2.0","method":"other/notification"}`)
	p.send(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	got := p.next()
	var list struct{ Tools []toolDescriptor }
	must(t, json.Unmarshal(got.Result, &list))
	if string(got.ID) != "2" || !reflect.DeepEqual(list.Tools, advertisedTools) {
		t.Fatal("tools/list did not return the advertised schemas in order")
	}
	p.send(`{"jsonrpc":"2.0","id":3,"method":"other/request"}`)
	if got := p.next(); string(got.ID) != "3" || got.Error == nil || got.Error.Code != -32601 {
		t.Fatal("unknown method did not return -32601")
	}
	for _, broken := range []string{"{", strings.Repeat("x", maxLine+1), ""} {
		p.send(broken)
		if got := p.next(); string(got.ID) != "null" || got.Error == nil || got.Error.Code != -32700 {
			t.Fatal("parse error did not return -32700")
		}
	}
	p.input.Close()
	p.finish(0)
}

func TestSingleWriter(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p := mcpPeer{out: make(chan outputLine), ready: make(chan struct{})}
	var stdout bytes.Buffer
	written := make(chan struct{})
	go func() {
		defer close(written)
		p.write(ctx, &stdout, func(int) { t.Error("unexpected writer exit") })
	}()
	const senders, count = 5, 40
	var group sync.WaitGroup
	for range senders {
		group.Go(func() {
			for range count {
				p.notify(ctx, "example", map[string]string{})
			}
		})
	}
	readerDone := make(chan struct{})
	go func() {
		p.read(ctx, strings.NewReader(strings.Repeat("{\"jsonrpc\":\"2.0\",\"method\":\"ping\",\"id\":1}\n", count)), func(int) {})
		close(readerDone)
	}()
	group.Wait()
	<-readerDone
	cancel()
	<-written
	lines := bytes.Split(bytes.TrimSuffix(stdout.Bytes(), []byte("\n")), []byte("\n"))
	if len(lines) != (senders+1)*count {
		t.Fatalf("wrote %d MCP lines", len(lines))
	}
	for _, line := range lines {
		var msg peerMessage
		if json.Unmarshal(line, &msg) != nil || msg.Version != "2.0" {
			t.Fatal("stdout lines interleaved")
		}
	}
}

func TestStdoutFailure(t *testing.T) {
	startLocal(t)
	code := Main([]string{"attach", "--conversation", conversation}, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`), brokenWriter{}, io.Discard)
	if code != 0 {
		t.Fatalf("stdout failure exit %d", code)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

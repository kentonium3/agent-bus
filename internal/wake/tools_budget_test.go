package wake

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// toolsListBudget caps the tools/list response line the attach server writes.
// Real clients accept far more (12 MB measured on agent-bus#297) and keep
// outputSchema out of model context; the budget keeps growth visible and the
// line below the test peer's cap. Step B of #297 restructures the schemas and
// lowers it to 512 KiB.
const toolsListBudget = 2 << 20

func TestToolsListBudget(t *testing.T) {
	// Threshold ordering: the budget is meant to fail before the peer cap does.
	if peerMaxLine <= toolsListBudget {
		t.Fatalf("test peer cap %d must exceed the tools/list budget %d", peerMaxLine, toolsListBudget)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	p := mcpPeer{out: make(chan outputLine, 1)}
	reply := p.respond(ctx, rpcMessage{Version: "2.0", ID: json.RawMessage(`2`), Method: "tools/list"})
	if reply.Error != nil {
		t.Fatalf("tools/list error = %+v", reply.Error)
	}
	var buf bytes.Buffer
	exited := make(chan int, 1)
	w := startWorker(ctx, func(ctx context.Context) { p.write(ctx, &buf, func(code int) { exited <- code }) })
	defer w.stop()
	written := make(chan struct{})
	if !p.send(ctx, outputLine{message: reply, written: written}) {
		t.Fatal("tools/list reply was not queued")
	}
	select {
	case <-written:
	case code := <-exited:
		t.Fatalf("writer exited with %d before writing tools/list", code)
	case <-ctx.Done():
		t.Fatal("tools/list reply was not written in time")
	}
	line := buf.Bytes()
	if !bytes.HasSuffix(line, []byte("\n")) || bytes.Count(line, []byte("\n")) != 1 {
		t.Fatal("tools/list reply is not exactly one line")
	}
	var decoded struct {
		Result struct {
			Tools []json.RawMessage `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(line, &decoded); err != nil || len(decoded.Result.Tools) != len(advertisedTools) {
		t.Fatalf("tools/list line decoded to %d tools, %v; want %d", len(decoded.Result.Tools), err, len(advertisedTools))
	}
	t.Logf("tools/list line: %d bytes, budget %d, headroom %d", len(line), toolsListBudget, toolsListBudget-len(line))
	if len(line) > toolsListBudget {
		t.Fatalf("tools/list line is %d bytes, over the %d-byte budget (agent-bus#297)", len(line), toolsListBudget)
	}
}

// TestPeerScannerReadsLongLines checks that the test peer reads a valid line
// longer than the production client-read bound maxLine (agent-bus#297).
func TestPeerScannerReadsLongLines(t *testing.T) {
	text := strings.Repeat("x", maxLine+maxLine/2)
	line, err := json.Marshal(rpcMessage{Version: "2.0", ID: json.RawMessage(`1`), Result: map[string]string{"text": text}})
	must(t, err)
	scanner := newPeerScanner(bytes.NewReader(append(line, '\n')))
	if !scanner.Scan() {
		t.Fatalf("peer scanner refused a %d-byte line: %v", len(line), scanner.Err())
	}
	if !bytes.Equal(scanner.Bytes(), line) {
		t.Fatal("peer scanner changed the line")
	}
}

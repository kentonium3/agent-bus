package wake

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// attemptFiles reads the client's attempt records, by file name.
func attemptFiles(t *testing.T, f *fakeBus) map[string]string {
	t.Helper()
	dir := filepath.Join(f.state, "attempts")
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	must(t, err)
	files := map[string]string{}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		must(t, err)
		files[filepath.Base(path)] = string(raw)
	}
	return files
}

// Risk guarded: attach returned while one of its own tool calls was running,
// and the cancelled call then still wrote its attempt record. The CI failure
// of TestAttachWaitSlowAcknowledgement was such a write during the clean-up.
func TestAttachWaitsForRunningToolCalls(t *testing.T) {
	f := startBus(t, true)
	sent := make(chan struct{}, 1)
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Operation == "message.send" {
			sent <- struct{}{}
			<-r.Context().Done() // the reply never comes
			return
		}
		f.normal(w, r, req)
	})
	// An attach second of 10 s: the grace at the end is a limit that a slow
	// machine doesn't reach. Attach returns as soon as the call has ended.
	p := f.startPeer(t, 10*time.Second)
	p.handshake()
	f.await("message.read", "", 1) // the tools are bound to the session
	p.send(toolCallJSON(t, 2, "message_send", object{"kind": "question", "to": []string{"role:lead"}, "body": "hello"}))
	ctx, cancel := testContext(t, t.Context())
	defer cancel()
	awaitEvent(t, ctx, sent, "the tool call to reach the bus")
	must(t, p.input.Close())
	p.finish(0, f)

	returned := attemptFiles(t, f)
	if len(returned) != 1 {
		t.Fatalf("%d attempt records, want the call's one", len(returned))
	}
	for _, raw := range returned {
		var record struct{ State string }
		must(t, json.Unmarshal([]byte(raw), &record))
		if record.State != "unknown" {
			t.Errorf("attach returned with its cancelled tool call recorded as %q, want unknown", record.State)
		}
	}
	time.Sleep(200 * time.Millisecond)
	if !maps.Equal(attemptFiles(t, f), returned) {
		t.Error("a tool call wrote to the attempts folder after attach had returned")
	}
}

// stuckStdin gives one line and then blocks. It can't be closed, like an
// inherited pipe that a read is blocked on.
type stuckStdin struct {
	line    io.Reader
	release chan struct{}
}

func (s stuckStdin) Read(p []byte) (int, error) {
	if n, err := s.line.Read(p); err == nil {
		return n, nil
	}
	<-s.release
	return 0, io.EOF
}

type brokenStdout struct{}

func (brokenStdout) Write([]byte) (int, error) { return 0, errors.New("example: closed") }

// Risk guarded: the wait for tool calls must not become a wait for the reader.
// With none running, attach ends without using up its grace.
func TestAttachWithoutToolCallsDoesNotWaitForStdin(t *testing.T) {
	startLocal(t)
	stdin := stuckStdin{strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n"), make(chan struct{})}
	t.Cleanup(func() { close(stdin.release) })
	const second = 20 * time.Second // the grace
	start := time.Now()
	code := attachWithTiming([]string{"attach", "--conversation", conversation}, stdin, brokenStdout{}, io.Discard, second, AttachTiming{})
	if took := time.Since(start); code != 0 || took >= second/2 {
		t.Fatalf("attach exited %d after %v, want 0 well within its grace of %v", code, took, second)
	}
}

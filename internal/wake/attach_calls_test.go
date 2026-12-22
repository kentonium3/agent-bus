package wake

import (
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// attemptFiles reads the client's attempt records, by file name.
func attemptFiles(t *testing.T, f *fakeBus) map[string]string {
	t.Helper()
	dir := filepath.Join(f.state, "attempts")
	entries, err := os.ReadDir(dir)
	must(t, err)
	files := map[string]string{}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if os.IsNotExist(err) {
			continue // a temporary file, renamed since it was listed
		}
		must(t, err)
		files[entry.Name()] = string(raw)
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
	running := attemptFiles(t, f)

	must(t, p.input.Close())
	p.finish(0, f)

	returned := attemptFiles(t, f)
	if maps.Equal(returned, running) {
		t.Error("attach returned before its cancelled tool call had updated the attempt record")
	}
	time.Sleep(200 * time.Millisecond)
	if !maps.Equal(attemptFiles(t, f), returned) {
		t.Error("a tool call wrote to the attempts folder after attach had returned")
	}
}

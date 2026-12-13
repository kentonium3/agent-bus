package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// Unrelated traffic during a held program read can push the reply past its
// declared wait (NFR-004). This test owns the deadline; the former full scan
// does more work but stays within the bound at this scale.
func TestHeldProgramReadUnrelatedCommits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newWiringFixture(t)
		const (
			program   = "example-program"
			reader    = "example-program-reader"
			sender    = "example-project-sender"
			workspace = "example-workspace"
			wait      = time.Second
			commits   = 100
		)
		readerID := f.mint(f.join(reader, workspace), reader)
		senderID := f.mint(f.join(sender, workspace), sender)
		var configured struct{ Program struct{ Digest string } }
		f.ok(f.post("program/configure", wiringOperator, "configure-program", map[string]any{
			"program": program, "projects": []string{wiringProject}, "directives": []string{"Example program instructions."},
		}), http.StatusOK, &configured)
		f.ok(f.post("governance/acknowledge", reader, "ack-program", map[string]any{
			"scope": "program:" + program, "digest": configured.Program.Digest,
		}), http.StatusOK, nil)

		send := func(index int) uint64 {
			t.Helper()
			var sent struct{ Message struct{ Sequence uint64 } }
			f.ok(f.post("message/send", sender, fmt.Sprintf("project-message-%d", index), map[string]any{
				"session": senderID, "project": wiringProject, "kind": "progress",
				"to": []string{readerID}, "body": "Example project message.",
			}), http.StatusCreated, &sent)
			return sent.Message.Sequence
		}
		after := send(0)
		if after == 0 {
			t.Fatal("initial message did not provide a cursor")
		}

		const path = "/v1/program/read"
		read := f.h.routes[path]
		handle := read.Handle
		var scans atomic.Int32
		read.Handle = func(c *op.Call) (contract.Result, error) {
			scans.Add(1)
			return handle(c)
		}
		f.h.routes[path] = read
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan *httptest.ResponseRecorder, 1)
		started := time.Now()
		go func() {
			req := request(http.MethodGet, fmt.Sprintf("%s?program=%s&after=%d&wait_seconds=%d", path, program, after, wait/time.Second), "", reader)
			done <- respond(f.h, req.WithContext(ctx))
		}()
		synctest.Wait()
		if scans.Load() == 0 {
			t.Fatal("poll did not take its initial snapshot")
		}
		last := after
		for i := 1; i <= commits; i++ {
			time.Sleep(wait / (2 * commits))
			before := scans.Load()
			seq := send(i)
			if seq <= last {
				t.Fatalf("commit %d returned sequence %d at or before the previous sequence %d", i, seq, last)
			}
			last = seq
			synctest.Wait()
			if scans.Load() <= before {
				t.Fatalf("commit %d did not wake the held read", i)
			}
			select {
			case w := <-done:
				t.Fatalf("poll ended after commit %d: HTTP %d, %s", i, w.Code, w.Body)
			default:
			}
		}

		var w *httptest.ResponseRecorder
		select {
		case w = <-done:
		case <-time.After(time.Until(started.Add(wait + time.Second))):
			t.Fatal("poll exceeded its declared wait plus one second")
		}
		if elapsed := time.Since(started); elapsed < wait || elapsed > wait+time.Second {
			t.Fatalf("poll returned after %s, want %s to %s", elapsed, wait, wait+time.Second)
		}
		var envelope struct {
			Code contract.Code
			Data struct {
				Items  []json.RawMessage
				Cursor uint64
			}
		}
		f.ok(w, http.StatusOK, nil)
		if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		page := envelope.Data
		if envelope.Code != contract.CodeOK || page.Items == nil || len(page.Items) != 0 || page.Cursor != after {
			t.Fatalf("want an empty page at cursor %d, got %s", after, w.Body)
		}
	})
}

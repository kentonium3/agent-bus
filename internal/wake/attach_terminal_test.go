package wake

import (
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// terminalLine is the D99 report: the stderr line and the final channel
// notification's content.
func terminalLine(code contract.Code) string {
	return "agent-bus: " + string(code) + ": " + contract.Message(code) + " Next: " + contract.NextStepText(code)
}

func checkTerminalNotice(t *testing.T, msg peerMessage, code contract.Code) {
	t.Helper()
	want := object{"code": string(code), "message": contract.Message(code), "next_step": contract.NextStepText(code)}
	if msg.ID != nil || msg.Method != "notifications/claude/channel" || msg.Params.Content != terminalLine(code) ||
		!reflect.DeepEqual(msg.Params.Meta, want) {
		t.Fatalf("final notification did not carry the refusal: %q %v", msg.Params.Content, msg.Params.Meta)
	}
}

// Risk guarded (agent-bus#231 defect 4, FR-006, D99): a terminal attach
// refusal must reach the conversation as one final channel notification and
// stderr must carry the message and next step, not just the bare code. A
// refusal that attach recovers (session_expired) must not take this path.
func TestAttachTerminalReport(t *testing.T) {
	for _, tc := range []struct {
		name          string
		lateHandshake bool
	}{
		{"after handshake", false},
		// The supervisor starts only once the provider has finished the
		// handshake, so a slow provider still gets the refusal notice.
		{"late handshake", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := startBus(t, true)
			f.policy(2, 4)
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				if req.Operation == "session.refresh" {
					f.reply(w, req, contract.CodeNotMember, nil)
					return
				}
				f.normal(w, r, req)
			})
			p := f.startPeer(t, 40*time.Millisecond)
			if tc.lateHandshake {
				p.send(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
				if string(p.next().ID) != "1" {
					t.Fatal("initialize was not answered")
				}
				p.quiet(100 * time.Millisecond)
				if len(f.snapshot()) != 0 {
					t.Fatal("attach called the bus before the handshake completed")
				}
				p.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
			} else {
				p.handshake()
			}
			checkTerminalNotice(t, p.next(), contract.CodeNotMember)
			stderr := p.finish(2, f)
			if !strings.Contains(stderr, terminalLine(contract.CodeNotMember)+"\n") {
				t.Fatalf("stderr did not carry the full refusal: %q", stderr)
			}
			if strings.Count(p.stdout.String(), `"code":"not_member"`) != 1 {
				t.Fatal("the final notification was not sent exactly once")
			}
		})
	}

	t.Run("session_expired recovers", func(t *testing.T) {
		f := startBus(t, true)
		f.policy(2, 4)
		var refreshes atomic.Int32
		f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
			switch {
			case req.Operation == "session.refresh" && refreshes.Add(1) == 1:
				f.reply(w, req, contract.CodeSessionExpired, nil)
			case req.Operation == "session.join":
				f.reply(w, req, contract.CodeOK, joinedWithExpiry(2, 4))
			default:
				f.normal(w, r, req)
			}
		})
		p := f.startPeer(t, 40*time.Millisecond)
		p.handshake()
		confirmation(t, p.next())
		p.input.Close()
		if stderr := p.finish(0, f); strings.Contains(stderr, " Next: ") || strings.Contains(p.stdout.String(), `"next_step"`) {
			t.Fatal("a recovered session_expired took the terminal path")
		}
	})
}

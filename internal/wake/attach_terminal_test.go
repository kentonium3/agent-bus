package wake

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// terminalLine is the D100 report: the stderr line and the final channel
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

// Risk guarded (agent-bus#231 defect 4, FR-006, D100): a terminal attach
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

// retiredCommand is the enrol command a session_retired refusal carries (A-6).
const retiredCommand = "agent-bus enroll advance --conversation " + conversation + " --project example --role worker"

func sessionRetired() *contract.Refusal {
	return contract.Refuse(contract.CodeNotMember).WithData(object{"reason": "session_retired"}).WithCommand(retiredCommand)
}

// Risk guarded (FR-012, K-11, quickstart row 19): attach stops on a refusal
// and shows the catalogue's general next step instead of the exact command the
// bus returned, so the agent has to work the command out. The command must
// arrive unchanged from the attach-time refresh and from the running
// heartbeat and poll workers, on the channel and on stderr.
func TestAttachTerminalReportCarriesCommand(t *testing.T) {
	for _, source := range []string{"attach", "heartbeat", "poll"} {
		t.Run(source, func(t *testing.T) {
			f := startBus(t, true)
			f.policy(2, 4)
			var refreshes atomic.Int32
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				switch {
				case req.Operation == "session.refresh" && (source == "attach" || source == "heartbeat" && refreshes.Add(1) > 1),
					req.Operation == "message.read" && source == "poll":
					f.refuse(w, req, sessionRetired())
				default:
					f.normal(w, r, req)
				}
			})
			p := f.startPeer(t, 40*time.Millisecond)
			p.handshake()
			if source != "attach" {
				confirmation(t, p.next()) // the binding was live before the refusal
			}
			message := contract.Message(contract.CodeNotMember)
			line := "agent-bus: not_member: " + message + " Next: " + retiredCommand
			want := object{"code": "not_member", "message": message, "next_step": retiredCommand}
			if msg := p.next(); msg.Params.Content != line || !reflect.DeepEqual(msg.Params.Meta, want) {
				t.Fatalf("final notification did not carry the bus's command: %q %v", msg.Params.Content, msg.Params.Meta)
			}
			if stderr := p.finish(2, f); !strings.Contains(stderr, line+"\n") {
				t.Fatalf("stderr did not carry the bus's command: %q", stderr)
			}
		})
	}
}

// Risk guarded (FR-011, D-6 and analyze F5, quickstart row 5): wake joins
// again or sends a second confirmation prompt for a seat the bus returned from
// away in place. The bus answers such a heartbeat OK (membership owns and tests
// the return itself), so this fake models no lapse: it checks only that
// heartbeats answered OK send no join and no prompt. The resume half (a heartbeat
// answered session_expired joins again with one prompt) is owned by
// TestAttendedRejoinsKeepOnePrompt.
func TestAwayReturnHeartbeatSendsNoJoin(t *testing.T) {
	f := startBus(t, true)
	f.policy(1, 1)
	p := f.startPeer(t, 50*time.Millisecond)
	p.handshake()
	confirmation(t, p.next())
	f.await("session.refresh", "", 4)
	p.quiet(p.quietWindow())
	p.input.Close()
	if stderr := p.finish(0, f); len(f.requestsFor("session.join", "")) != 0 || strings.Contains(stderr, " Next: ") {
		t.Fatalf("an in-place return joined again or stopped attach: %q", stderr)
	}
}

// stallingStdout passes the first write (the initialize answer) to the peer
// and then blocks every later write until released: a provider that stopped
// reading a full stdout pipe.
type stallingStdout struct {
	mu      sync.Mutex
	writes  int
	peer    io.Writer
	release chan struct{}
}

func (w *stallingStdout) Write(p []byte) (int, error) {
	w.mu.Lock()
	w.writes++
	first := w.writes == 1
	w.mu.Unlock()
	if first {
		return w.peer.Write(p)
	}
	<-w.release
	return 0, io.ErrClosedPipe
}

// Risk guarded (WP08 review r1, post-merge review F2): with a stalled stdout
// the confirmation prompt and the final notification time out, but neither
// they nor a writer still blocked in Encode may keep attach (and its
// conversation lock, D92) alive. The first refresh succeeds, so live is
// writing the prompt when a later refresh is refused: attach writes the
// refusal to stderr and exits 2.
func TestAttachTerminalReportStalledStdout(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	var refreshes atomic.Int32
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Operation == "session.refresh" && refreshes.Add(1) > 1 {
			f.reply(w, req, contract.CodeNotMember, nil)
			return
		}
		f.normal(w, r, req)
	})
	in, input := io.Pipe()
	answers, answerWriter := io.Pipe()
	stdout := &stallingStdout{peer: answerWriter, release: make(chan struct{})}
	t.Cleanup(func() { close(stdout.release); input.Close(); answers.Close() })
	var stderr bytes.Buffer
	result := make(chan int, 1)
	go func() {
		result <- attachWithTiming([]string{"attach", "--conversation", conversation}, in, stdout, &stderr, 40*time.Millisecond, AttachTiming{})
	}()
	go func() { _, _ = io.Copy(io.Discard, answers) }()
	ctx, cancel := testContext(t, t.Context())
	defer cancel()
	write := func(line string) {
		done := make(chan error, 1)
		go func() { _, err := io.WriteString(input, line+"\n"); done <- err }()
		must(t, awaitEvent(t, ctx, done, "peer stdin write"))
	}
	write(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	write(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	// The notice bound is 400 ms here (10 attach seconds of 40 ms); allow 5 s.
	exited, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	if code := awaitEvent(t, exited, result, "attach exit with a blocked stdout writer"); code != 2 {
		t.Fatalf("attach exit %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), terminalLine(contract.CodeNotMember)+"\n") {
		t.Fatalf("stderr did not carry the refusal: %q", stderr.String())
	}
}

// Risk guarded (WP08 review r1): a saved awaiting_acknowledgement receipt whose
// policy notification stalls must still print the acknowledge command and end
// with acknowledgement_required, not wait forever on the provider.
func TestSavedReceiptStalledNotice(t *testing.T) {
	local, config, _ := startLocal(t)
	makeOwnerDirs(t, config)
	writeBusBearers(t, config, "https://bus.example.test", nil, true)
	synctest.Test(t, func(t *testing.T) {
		waiting := continuityWaiting(t, time.Now().Add(time.Hour), digest)
		waiting.Replayed = true
		client := continuityTestClient{
			bind:    func(ctx context.Context, _ string) (context.Context, error) { return ctx, nil },
			recover: func(context.Context) (cli.Reply, error) { return waiting, nil },
		}
		var log bytes.Buffer
		// Nobody reads the peer's output: every notification stalls.
		s := supervisor{local: local, client: client, conversation: conversation, second: time.Second,
			log: &diagnostic{out: &log}, peer: mcpPeer{out: make(chan outputLine)}}
		ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
		defer cancel()
		if code := s.run(ctx).code; code != contract.CodeAcknowledgementRequired || ctx.Err() != nil ||
			!strings.Contains(log.String(), continuityCommand(scopedIntent, digest)) {
			t.Fatalf("code %q, context %v, diagnostics %q", code, ctx.Err(), log.String())
		}
	})
}

func continuityCommand(intent, digest string) string {
	return "agent-bus governance acknowledge --conversation " + conversation + " --intent " + intent + " --digest " + digest
}

// Risk guarded (post-merge review round 2): a prompt the writer accepted but
// could not finish within the bound must keep its handle, or a stdout that
// resumes delivers a prompt whose answer attach would discard.
func TestPromptKeepsAcceptedHandle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		out := make(chan outputLine)
		go func() {
			line := <-out
			time.Sleep(2 * terminalNoticeSeconds * time.Second) // stdout stalls past the bound, then resumes
			close(line.written)
		}()
		s := supervisor{conversation: conversation, second: time.Second, log: &diagnostic{out: io.Discard},
			peer: mcpPeer{out: out}}
		if handle := s.prompt(t.Context()); handle == "" {
			t.Fatal("an accepted prompt lost its handle")
		}
		time.Sleep(2 * terminalNoticeSeconds * time.Second) // let the writer finish
	})
}

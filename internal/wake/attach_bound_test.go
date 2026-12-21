package wake

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

const (
	boundSecond   = 10 * time.Millisecond
	providerBound = 60 * boundSecond
	timeoutLine   = "agent-bus: handshake_timeout: The provider did not complete the MCP handshake within 60 seconds. Next: Restart the agent session; if it recurs, check the provider.\n"
)

func stalledPeer(t *testing.T, bus *fakeBus, initialize bool) {
	t.Helper()
	held := make(chan time.Time, 1)
	originalHold := holdConversation
	holdConversation = func(local *cli.Local, conv string, wait time.Duration) (func() error, error) {
		release, err := originalHold(local, conv, wait)
		if err == nil {
			held <- time.Now()
		}
		return release, err
	}
	t.Cleanup(func() { holdConversation = originalHold })
	var p *testPeer
	if bus == nil {
		p = startPeer(t, boundSecond)
	} else {
		p = bus.startPeer(t, boundSecond)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	start := awaitEvent(t, ctx, held, "conversation lock")
	deadline := start.Add(providerBound + 2*time.Second)
	wantLines := 0
	if initialize {
		p.send(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
		msg := p.next()
		if string(msg.ID) != "1" || msg.Error != nil || len(msg.Result) == 0 {
			t.Fatal("missing initialize result")
		}
		wantLines++
	}
	select {
	case <-p.scanned:
	case <-time.After(time.Until(deadline)):
		t.Fatal("attach still running after handshake deadline")
	}
	if end := time.Now(); end.Before(start.Add(providerBound)) || end.After(deadline) {
		t.Fatal("attach exited outside the expected handshake window")
	}
	if p.finish(2) != timeoutLine {
		t.Fatal("stderr did not contain exactly the catalogue timeout line")
	}
	if bytes.Count(p.stdout.Bytes(), []byte{'\n'}) != wantLines {
		t.Fatal("unexpected output on stalled handshake")
	}
}

func TestHandshakeBoundStall(t *testing.T) {
	for _, name := range []string{"silent", "initialize-only"} {
		t.Run(name, func(t *testing.T) {
			startLocal(t)
			stalledPeer(t, nil, name == "initialize-only")
		})
	}
}

func TestHandshakeBoundNoBusRequest(t *testing.T) {
	for _, name := range []string{"silent", "initialize-only"} {
		t.Run(name, func(t *testing.T) {
			f := startBus(t, true)
			before := len(f.snapshot())
			stalledPeer(t, f, name == "initialize-only")
			if len(f.snapshot()) != before {
				t.Fatal("stalled handshake contacted the bus")
			}
		})
	}
}

func TestHandshakeBoundPrompt(t *testing.T) {
	f := startBus(t, true)
	f.policy(30, 30)
	p := f.startPeer(t, boundSecond)
	p.handshake()
	confirmation(t, p.next())
	p.quiet(providerBound)
	p.send(`{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if string(p.next().ID) != "2" {
		t.Fatal("missing ping reply after bound")
	}
	must(t, p.input.Close())
	p.finish(0, f)
}

func TestHandshakeBoundEarlyEOF(t *testing.T) {
	startLocal(t)
	p := startPeer(t, boundSecond)
	p.send(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	p.next()
	must(t, p.input.Close())
	if p.finish(0) != "" {
		t.Fatal("early stdin close produced a diagnostic")
	}
}

func TestHandshakeBoundHeldPipe(t *testing.T) {
	const scaleEnv = "AGENT_BUS_TEST_HELD_PIPE_SECOND"
	if scale := os.Getenv(scaleEnv); scale != "" {
		second, err := time.ParseDuration(scale)
		must(t, err)
		os.Exit(attachWithTiming([]string{"attach", "--conversation", conversation}, os.Stdin, os.Stdout, os.Stderr, second, AttachTiming{}))
	}

	local, _, _ := startLocal(t)
	in, writer, err := os.Pipe()
	must(t, err)
	defer in.Close()
	defer writer.Close() // remains open across Wait and the final lock check
	ctx, cancel := context.WithTimeout(t.Context(), providerBound+3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestHandshakeBoundHeldPipe$")
	cmd.Env = append(os.Environ(), scaleEnv+"="+boundSecond.String())
	cmd.Stdin = in
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	must(t, cmd.Start())
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	for {
		release, err := local.HoldConversation(conversation, 0)
		if codeOf(cli.Reply{}, err) == contract.CodeConversationHeld {
			break
		}
		must(t, err)
		must(t, release())
		if ctx.Err() != nil {
			t.Fatal("never observed the child holding the conversation")
		}
		time.Sleep(5 * time.Millisecond)
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		t.Fatal("child did not exit with stdin held open")
	}
	if err == nil || cmd.ProcessState.ExitCode() != 2 || stderr.String() != timeoutLine {
		t.Fatal("child did not exit 2 with the timeout diagnostic")
	}
	release, err := local.HoldConversation(conversation, 0)
	must(t, err)
	must(t, release())
}

// Exercise the timer-selected arm directly. The interface also lets the
// black-box tests in this file run against the unmodified attach binary.
func TestHandshakeBoundOrderings(t *testing.T) {
	for _, name := range []string{"already-initialized", "already-exited"} {
		t.Run(name, func(t *testing.T) {
			ready := make(chan struct{})
			var once sync.Once
			var stderr bytes.Buffer
			if name == "already-initialized" {
				close(ready)
			} else {
				once.Do(func() {}) // EOF settled the exit before the timer fired.
			}
			peer, ok := any(mcpPeer{ready: ready}).(interface {
				handshakeExpired(*sync.Once, *diagnostic, func(int)) bool
			})
			if !ok {
				t.Fatal("missing handshake timeout arbitration")
			}
			expired := peer.handshakeExpired(&once, &diagnostic{out: &stderr}, func(int) {
				t.Error("timeout claimed an already settled handshake or exit")
			})
			if expired != (name == "already-exited") || stderr.Len() != 0 {
				t.Fatal("timeout overrode the earlier event")
			}
		})
	}
}

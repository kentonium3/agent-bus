package wake

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func confirmation(t *testing.T, msg peerMessage) string {
	t.Helper()
	nonce, ok := msg.Params.Meta["channel_nonce"].(string)
	if !ok || !nonceForm.MatchString(nonce) || len(msg.Params.Meta) != 1 ||
		msg.Method != "notifications/claude/channel" || msg.ID != nil ||
		msg.Params.Content != "Confirm this wake channel by running: agent-bus attach --conversation "+conversation+" --channel-nonce "+nonce {
		t.Fatal("incorrect confirmation notification")
	}
	return nonce
}

// Risk guarded: a backlog of outdated confirmation answers must not make the
// listener issue more prompts or report readiness, and the current answer must
// still confirm after them (agent-bus#192, D93).
func TestWrongNonce(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	p := f.startPeer(t, 40*time.Millisecond)
	p.handshake()
	first := confirmation(t, p.next())
	window := p.quietWindow()
	for range 5 {
		wrong, err := cli.GenerateSecret()
		must(t, err)
		runCandidate(t, wrong)
		awaitCandidateConsumed(t, f.state, window)
	}
	// Prompts are buffered, so one window after the backlog catches any.
	p.quiet(window)
	if len(f.requestsFor("observation.report", "wake_readiness")) != 0 {
		t.Fatal("an outdated answer produced a readiness report")
	}
	runCandidate(t, first)
	f.await("observation.report", "wake_readiness", 1)
	assertCandidateAbsent(t, f)
	p.quiet(window)
	p.input.Close()
	p.finish(0, f)
}

// Risk guarded: once confirmed, a late answer (a fresh guess or a replay of
// the consumed handle) must not withdraw readiness or restart prompting (D93).
func TestConfirmedListenerIgnoresLaterAnswers(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 1)
	p := f.startPeer(t, 40*time.Millisecond)
	p.handshake()
	first := confirmation(t, p.next())
	runCandidate(t, first)
	f.await("observation.report", "wake_readiness", 1)
	window := p.quietWindow()
	wrong, err := cli.GenerateSecret()
	must(t, err)
	for _, answer := range []string{wrong, first} {
		runCandidate(t, answer)
		awaitCandidateConsumed(t, f.state, window)
	}
	reported := len(f.requestsFor("observation.report", "wake_readiness"))
	f.await("observation.report", "wake_readiness", reported+1)
	p.quiet(window)
	p.input.Close()
	p.finish(0, f)
}

func TestCandidateCommand(t *testing.T) {
	_, _, state := startLocal(t)
	nonce, err := cli.GenerateSecret()
	must(t, err)
	runCandidate(t, nonce)
	file := filepath.Join(state, "channel", conversation+".nonce")
	must(t, ownerOnly(file, 0600))
	raw, err := platform.ReadFile(file)
	must(t, err)
	if string(raw) != nonce+"\n" {
		t.Fatal("candidate file has incorrect mode or contents")
	}
	var stdout, stderr bytes.Buffer
	if Main([]string{"attach", "--conversation", conversation, "--channel-nonce", "bad-example-value"}, nil, &stdout, &stderr) != 2 ||
		stdout.Len() != 0 || strings.Contains(stderr.String(), "bad-example-value") || strings.Count(stderr.String(), "\n") != 1 {
		t.Fatal("invalid nonce was accepted or echoed")
	}
}

func TestAcknowledgeNonce(t *testing.T) {
	for _, mode := range []string{"matching", "wrong", "outside"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := joinBus(t)
			client := cli.NewClient(f.local, nil)
			reply, err := client.Join(t.Context(), conversation, &cli.JoinScope{Project: "example", Role: "worker"})
			must(t, err)
			if reply.Code != contract.CodeOK {
				t.Fatalf("fixture join returned %s", reply.Code)
			}
			p := f.startPeer(t, 45*time.Millisecond)
			p.handshake()
			msg := p.next()
			nonce, _ := msg.Params.Meta["channel_nonce"].(string)
			if !nonceForm.MatchString(nonce) || !reflect.DeepEqual(msg.Params.Meta, object{"intent": scopedIntent, "digest": digest, "channel_nonce": nonce}) ||
				msg.Method != "notifications/claude/channel" ||
				msg.Params.Content != fixtureInstructionsPrompt+
					"\nAcknowledge them by running:\nagent-bus governance acknowledge --conversation "+conversation+" --intent "+scopedIntent+" --digest "+digest+" --channel-nonce "+nonce {
				t.Fatal("incorrect instructions notification")
			}
			var candidate *string
			switch mode {
			case "matching":
				candidate = &nonce
			case "wrong":
				wrong := strings.Repeat("b", 43)
				candidate = &wrong
			}
			ctx, cancel := p.outputContext(1, 0)
			defer cancel()
			reply, err = client.Acknowledge(ctx, conversation, scopedIntent, digest, candidate)
			must(t, err)
			if reply.Code != contract.CodeOK {
				t.Fatalf("acknowledge returned %s", reply.Code)
			}
			if mode == "matching" {
				f.await("observation.report", "wake_readiness", 1)
			} else {
				if confirmation(t, p.next()) == nonce {
					t.Fatal("acknowledgement triggered a reused challenge")
				}
				f.await("session.refresh", "", 1)
				if len(f.requestsFor("observation.report", "wake_readiness")) != 0 {
					t.Fatal("uncertified acknowledgement created readiness")
				}
			}
			assertCandidateAbsent(t, f)
			p.input.Close()
			p.finish(0, f)
		})
	}
}

func assertCandidateAbsent(t *testing.T, f *fakeBus) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(f.state, "channel", conversation+".nonce")); !os.IsNotExist(err) {
		t.Fatal("the candidate file remained after comparison")
	}
}

// Risk guarded (FR-012, C-9, quickstart 16; vector entry-attach-pointers): a
// seat attaches without learning where its repos keep their instructions, or
// the pointers enter the quoted text and digest that the seat acknowledges.
func TestAttachRepoPointers(t *testing.T) {
	t.Run("stream", func(t *testing.T) {
		f, policy := joinBus(t)
		policy["policy"].(object)["repos"] = []object{
			{"repo": "example-org/alpha", "agents_md": "docs/AGENTS.md", "charter": ".kittify/charter/charter.md"},
			{"repo": "example-org/zeta", "agents_md": "AGENTS.md"},
		}
		reply, err := cli.NewClient(f.local, nil).Join(t.Context(), conversation, &cli.JoinScope{Project: "example", Role: "worker"})
		must(t, err)
		if reply.Code != contract.CodeOK {
			t.Fatalf("fixture join returned %s", reply.Code)
		}
		p := f.startPeer(t, 45*time.Millisecond)
		p.handshake()
		msg := p.next()
		nonce, _ := msg.Params.Meta["channel_nonce"].(string)
		// The quote, the digest and the acknowledgement command are exactly
		// those of a policy with no repos (TestAcknowledgeNonce).
		want := fixtureInstructionsPrompt +
			"\nAcknowledge them by running:\nagent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + digest + " --channel-nonce " + nonce +
			"\n\nProject repos (pointers only, not part of the instructions you acknowledge):" +
			"\n- example-org/alpha: instructions in docs/AGENTS.md, charter in .kittify/charter/charter.md" +
			"\n- example-org/zeta: instructions in AGENTS.md"
		if !reflect.DeepEqual(msg.Params.Meta, object{"intent": scopedIntent, "digest": digest, "channel_nonce": nonce}) || msg.Params.Content != want {
			t.Fatalf("instructions notification = %q, want %q", msg.Params.Content, want)
		}
		p.input.Close()
		p.finish(0, f)
	})
}

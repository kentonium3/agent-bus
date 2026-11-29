package wake

import (
	"bytes"
	"context"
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

func TestWrongNonce(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	p := startPeer(t, 40*time.Millisecond)
	p.handshake()
	first := confirmation(t, p.next())
	wrong, err := cli.GenerateSecret()
	must(t, err)
	runCandidate(t, wrong)
	second := confirmation(t, p.next())
	if second == first || second == wrong {
		t.Fatal("new confirmation reused a previous nonce")
	}
	assertCandidateAbsent(t, f)
	f.await("session.refresh", "", 3, time.Second)
	if len(f.requestsFor("observation.report", "wake_readiness")) != 0 {
		t.Fatal("wrong nonce produced a readiness report")
	}
	runCandidate(t, second)
	f.await("observation.report", "wake_readiness", 1, time.Second)
	assertCandidateAbsent(t, f)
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
			p := startPeer(t, 45*time.Millisecond)
			p.handshake()
			msg := p.next()
			nonce, _ := msg.Params.Meta["channel_nonce"].(string)
			if !nonceForm.MatchString(nonce) || !reflect.DeepEqual(msg.Params.Meta, object{"intent": scopedIntent, "digest": digest, "channel_nonce": nonce}) ||
				msg.Method != "notifications/claude/channel" ||
				msg.Params.Content != "agent-bus: your instructions as worker in example follow. "+instructionsText+
					" Acknowledge them by running: agent-bus governance acknowledge --conversation "+conversation+" --intent "+scopedIntent+" --digest "+digest+" --channel-nonce "+nonce {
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
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			reply, err = client.Acknowledge(ctx, conversation, scopedIntent, digest, candidate)
			must(t, err)
			if reply.Code != contract.CodeOK {
				t.Fatalf("acknowledge returned %s", reply.Code)
			}
			if mode == "matching" {
				f.await("observation.report", "wake_readiness", 1, time.Second)
			} else {
				if confirmation(t, p.next()) == nonce {
					t.Fatal("acknowledgement triggered a reused challenge")
				}
				f.await("session.refresh", "", 1, time.Second)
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

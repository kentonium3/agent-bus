package wake

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestRunningAttachResumesAfterApproval(t *testing.T) {
	f, original := joinBus(t)
	replacementDigest := strings.Repeat("b", 64)
	originalRole := original["policy"].(object)["role"].(object)
	replacement := object{"digest": replacementDigest, "policy": object{
		"schema_version": 1, "project": "example", "expiry": policyFixture(2, 4),
		"role": object{"role": "worker", "instructions": "Follow the new policy.", "limit": 2,
			"capacity": 1, "needs_approval": true, "grants": originalRole["grants"]},
	}}
	operatorCommand := "agent-bus project configure --project example --approve-intent " + scopedIntent + " --role worker"
	choices := []object{
		{"number": 1, "label": "Operator approves this join", "command": operatorCommand, "approver": "operator"},
		{"number": 2, "label": "Wait for approval", "command": nil, "approver": "agent"},
	}
	const (
		optional = iota
		requiresApproval
		approved
	)
	var stage atomic.Int32
	waitSeen := make(chan struct{}, 1)
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		current := stage.Load()
		switch req.Operation {
		case "session.join":
			if req.Body["project"] != "example" || req.Body["role"] != "worker" || req.Body["from_intent"] != nil {
				t.Error("attach did not reread the scoped pending join")
			}
			switch current {
			case optional:
				f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture, []object{}, original, nil))
			case requiresApproval:
				f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "awaiting_approval", scopeFixture, choices, nil, nil))
				select {
				case waitSeen <- struct{}{}:
				default:
				}
			case approved:
				f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture, []object{}, replacement, nil))
			}
		case "governance.acknowledge":
			if current == requiresApproval && req.Body["digest"] == digest {
				f.reply(w, req, contract.CodeChoiceRequired, object{"intent": intentFixture(scopedIntent, "awaiting_approval", scopeFixture), "choices": choices})
				return
			}
			if current != approved || req.Body["intent"] != scopedIntent || req.Body["digest"] != replacementDigest {
				t.Error("mint did not use the approved replacement digest")
				f.reply(w, req, contract.CodeStateConflict, nil)
				return
			}
			f.reply(w, req, contract.CodeOK, object{"intent": intentFixture(scopedIntent, "joined", scopeFixture),
				"session": sessionFixture(), "acknowledgement": object{"state": "current", "digest": replacementDigest, "acknowledged_at": wireTime}})
		default:
			f.normal(w, r, req)
		}
	})

	client := cli.NewClient(f.local, nil)
	joined, err := client.Join(t.Context(), conversation, &cli.JoinScope{Project: "example", Role: "worker"})
	must(t, err)
	if joined.Code != contract.CodeOK {
		t.Fatalf("scoped join = %s", joined.Code)
	}
	p := startPeer(t, 30*time.Millisecond)
	p.handshake()
	first := p.next().Params.Meta
	if first["intent"] != scopedIntent || first["digest"] != digest {
		t.Fatal("attach did not present the original policy")
	}

	stage.Store(requiresApproval)
	oldNonce := first["channel_nonce"].(string)
	refused, err := client.Acknowledge(t.Context(), conversation, scopedIntent, digest, &oldNonce)
	must(t, err)
	var refusal struct {
		Intent  struct{ ID, State string }
		Choices []struct{ Command, Label string }
	}
	if refused.Code != contract.CodeChoiceRequired || json.Unmarshal(refused.Data, &refusal) != nil ||
		refusal.Intent.ID != scopedIntent || refusal.Intent.State != "awaiting_approval" || len(refusal.Choices) != 2 ||
		refusal.Choices[0].Command != operatorCommand || refusal.Choices[1].Label != "Wait for approval" {
		t.Fatalf("old acknowledgement = %s, recovery = %+v", refused.Code, refusal)
	}
	awaitSignal(t, waitSeen)
	// The operator approves the same intent and scope without changing local conversation state.
	stage.Store(approved)
	next := p.next()
	newNonce, _ := next.Params.Meta["channel_nonce"].(string)
	if next.Params.Meta["intent"] != scopedIntent || next.Params.Meta["digest"] != replacementDigest ||
		newNonce == "" || newNonce == oldNonce || !strings.Contains(next.Params.Content, "Follow the new policy.") {
		t.Fatal("attach did not present the replacement policy with a fresh nonce")
	}
	// Let attach reread the approved policy before using the nonce it presented.
	f.await("session.join", "", len(f.requestsFor("session.join", ""))+2, time.Second)
	minted, err := client.Acknowledge(t.Context(), conversation, scopedIntent, replacementDigest, &newNonce)
	must(t, err)
	if minted.Code != contract.CodeOK {
		t.Fatalf("replacement acknowledgement = %s", minted.Code)
	}
	state, err := f.local.ReadConversation(conversation)
	must(t, err)
	if state.Session != sessionID {
		t.Fatal("the approved join did not mint a session")
	}
	f.await("observation.report", "wake_readiness", 1, time.Second)
	p.input.Close()
	p.finish(0, f)
	if count := strings.Count(p.stdout.String(), "Follow the new policy."); count != 1 {
		t.Fatalf("attach presented the replacement policy %d times", count)
	}
}

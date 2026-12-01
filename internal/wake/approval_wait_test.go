package wake

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func acknowledgementChoice(policyDigest string, number int) object {
	return object{"number": number, "label": "Acknowledge the presented instructions", "approver": "agent",
		"command": "agent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + policyDigest}
}

func pinnedAcknowledgement(policyDigest string) object {
	return object{"intent": intentFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture), "choices": []object{
		{"number": 1, "label": "Read the presented instructions", "command": scopedJoinCommand, "approver": "agent"},
		acknowledgementChoice(policyDigest, 2),
	}}
}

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
	var joinMu sync.Mutex
	var joins, approvedScopedReads int
	var previousPinnedAck bool
	waitSeen := make(chan struct{}, 1)
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		current := stage.Load()
		switch req.Operation {
		case "session.join":
			joinMu.Lock()
			defer joinMu.Unlock()
			joins++
			pinned := req.Body["from_intent"] != nil
			switch {
			case pinned:
				if joins <= 2 || req.Body["from_intent"] != scopedIntent || req.Body["project"] != nil || req.Body["role"] != nil {
					t.Error("waiting attach did not poll the original intent by ID")
				}
			default:
				// The CLI seeds the intent and attach enters the scope before waiting.
				if req.Body["project"] != "example" || req.Body["role"] != "worker" || (joins > 2 && !previousPinnedAck) {
					t.Error("scoped join lacked an immediately preceding pinned acknowledgement read in the local scope")
				}
			}
			previousPinnedAck = false
			if current == requiresApproval {
				if pinned {
					f.reply(w, req, contract.CodeChoiceRequired, object{
						"intent": intentFixture(scopedIntent, "awaiting_approval", scopeFixture), "choices": choices,
					})
					select {
					case waitSeen <- struct{}{}:
					default:
					}
				} else {
					f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "awaiting_approval", scopeFixture, choices, nil, nil))
				}
				return
			}
			view, policyDigest := original, digest
			if current == approved {
				view, policyDigest = replacement, replacementDigest
			}
			if pinned {
				previousPinnedAck = req.Body["from_intent"] == scopedIntent
				f.reply(w, req, contract.CodeChoiceRequired, pinnedAcknowledgement(policyDigest))
				return
			}
			f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture,
				[]object{acknowledgementChoice(policyDigest, 1)}, view, nil))
			if current == approved {
				approvedScopedReads++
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
	joinMu.Lock()
	defer joinMu.Unlock()
	if approvedScopedReads < 2 {
		t.Fatalf("attach read the approved policy %d times, want at least two scoped reads", approvedScopedReads)
	}
	if count := strings.Count(p.stdout.String(), "Follow the new policy."); count != 1 {
		t.Fatalf("attach presented the replacement policy %d times", count)
	}
}

func TestRunningAttachKeepsApprovedIntentAfterSlotLoss(t *testing.T) {
	local, configDir, state := startLocal(t)
	(&fakeBus{t: t, state: state}).policy(2, 4)
	// Model the local pending conversation retained across slot loss.
	must(t, os.MkdirAll(configDir, 0700))
	pending, err := json.Marshal(object{
		"schema_version": 1, "origin": "https://bus.example.test", "hat": "example",
		"trust_root_sha256": digest, "operator": nil, "base": nil, "sessions": []object{},
		"pending": []object{{"attempt": "example123", "kind": "session", "intent": scopedIntent,
			"conversation_ref": conversation, "scope": scopeFixture, "bearer": sessionBearer, "replaces_session": nil}},
	})
	must(t, err)
	must(t, platform.WriteAtomic(filepath.Join(configDir, "bearers.json"), pending, 0600))
	localState, err := local.ReadConversation(conversation)
	must(t, err)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		peer := mcpPeer{out: make(chan outputLine, 1)}
		menu := []object{{"command": scopedJoinCommand + " --from-intent " + scopedIntent}}
		offer := []object{{"command": "agent-bus session join --conversation " + conversation +
			" --from-intent " + scopedIntent + " --choice accept_offer"}}
		policy := object{"digest": digest, "policy": object{"project": "example",
			"role": object{"role": "worker", "instructions": instructionsText}, "expiry": policyFixture(2, 4)}}
		reply := func(code contract.Code, body object) (cli.Reply, error) {
			data, err := json.Marshal(body)
			return cli.Reply{Code: code, Data: data}, err
		}
		var joins []string
		var availableReads, offeredReads, scopedRereads, created int
		var accepted bool
		scoped := func() (cli.Reply, error) {
			return reply(contract.CodeOK, joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture,
				[]object{acknowledgementChoice(digest, 1)}, policy, nil))
		}
		client := wakeTestClient{
			join: func(ref string, scope *cli.JoinScope) (cli.Reply, error) {
				joins = append(joins, "scoped join")
				if ref != conversation || scope == nil || *scope != (cli.JoinScope{Project: localState.Project, Role: localState.Role}) {
					t.Error("scoped join did not use the local scope")
				}
				if len(joins) == 1 {
					return scoped()
				}
				if joins[len(joins)-2] == "awaiting_acknowledgement" {
					scopedRereads++
					return scoped()
				}
				t.Error("scoped join lacked an immediately preceding pinned acknowledgement read in the local scope")
				// A scoped join during slot loss would supersede the available intent.
				created++
				return reply(contract.CodeStateConflict, object{"intent": intentFixture(intentID, "cancelled", nil)})
			},
			call: func(_ context.Context, req cli.Request) (cli.Reply, error) {
				var body object
				if err := json.Unmarshal(req.Body, &body); err != nil {
					return cli.Reply{}, err
				}
				if req.Operation != "session.join" || body["from_intent"] != scopedIntent || body["project"] != nil || body["role"] != nil {
					t.Error("request did not poll or answer the original intent by ID")
				}
				if body["choice"] == "accept_offer" {
					joins = append(joins, "accept_offer")
					// The fake's existing approval grant belongs to this intent and scope.
					if body["from_intent"] != scopedIntent || offeredReads == 0 || created != 0 {
						return reply(contract.CodeStateConflict, object{"intent": intentFixture(intentID, "cancelled", nil)})
					}
					accepted = true
					return scoped()
				}
				if accepted {
					joins = append(joins, "awaiting_acknowledgement")
					return reply(contract.CodeChoiceRequired, pinnedAcknowledgement(digest))
				}
				if availableReads < 3 {
					joins = append(joins, "available")
					availableReads++
					return reply(contract.CodeOK, joinFixture(scopedIntent, "available", nil, menu, nil, nil))
				}
				joins = append(joins, "offered")
				offeredReads++
				return reply(contract.CodeChoiceRequired, object{"intent": intentFixture(scopedIntent, "offered", scopeFixture), "choices": offer})
			},
		}
		s := supervisor{local: local, client: client, conversation: conversation, second: time.Second,
			peer: peer, log: &diagnostic{out: io.Discard}}
		go s.join(ctx, localState)
		next := func(want string) {
			t.Helper()
			synctest.Wait()
			select {
			case line := <-peer.out:
				close(line.written)
				params := line.message.Params.(object)
				if !strings.Contains(params["content"].(string), want) || params["meta"].(object)["intent"] != scopedIntent {
					t.Fatalf("unexpected attach notification, want %q for %s", want, scopedIntent)
				}
			default:
				t.Fatalf("attach did not notify %q", want)
			}
		}
		next(instructionsText)
		time.Sleep(time.Second)
		synctest.Wait()
		if len(joins) != 1 {
			t.Fatal("attach reread before the heartbeat")
		}
		time.Sleep(time.Second)
		next(menu[0]["command"].(string))
		time.Sleep(3 * time.Second)
		next(offer[0]["command"].(string))
		time.Sleep(time.Second)
		synctest.Wait()
		if len(peer.out) != 0 || availableReads != 3 || offeredReads != 2 {
			t.Fatal("attach repeated a menu or stopped polling through slot loss and re-offer")
		}

		answer, err := cli.AttachPollRequest(conversation, scopedIntent)
		must(t, err)
		var body object
		must(t, json.Unmarshal(answer.Body, &body))
		body["choice"] = "accept_offer"
		answer.Body, err = json.Marshal(body)
		must(t, err)
		joined, err := client.Call(ctx, answer)
		must(t, err)
		var result joinResult
		must(t, json.Unmarshal(joined.Data, &result))
		if joined.Code != contract.CodeOK || result.Intent.ID != scopedIntent || result.Intent.State != "awaiting_acknowledgement" {
			t.Fatal("same-scope re-offer did not use the original intent's grant")
		}
		time.Sleep(4 * time.Second)
		synctest.Wait()
		if len(peer.out) != 0 || scopedRereads != 2 || created != 0 {
			t.Fatal("attach repeated a notification, missed a guarded read, or created a new intent")
		}
	})
}

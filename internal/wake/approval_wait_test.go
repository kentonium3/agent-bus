package wake

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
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
	var joins atomic.Int32
	waitSeen := make(chan struct{}, 1)
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		current := stage.Load()
		switch req.Operation {
		case "session.join":
			if joins.Add(1) <= 2 {
				// The CLI seeds the scoped intent, then attach enters from local state.
				if req.Body["project"] != "example" || req.Body["role"] != "worker" || req.Body["from_intent"] != nil {
					t.Error("initial join did not use the worker scope")
				}
			} else if req.Body["from_intent"] != scopedIntent || req.Body["project"] != nil || req.Body["role"] != nil {
				t.Error("waiting attach did not poll the original intent by ID")
			}
			switch current {
			case optional:
				f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture, []object{}, original, nil))
			case requiresApproval:
				f.reply(w, req, contract.CodeChoiceRequired, object{
					"intent": intentFixture(scopedIntent, "awaiting_approval", scopeFixture), "choices": choices,
				})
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

func TestRunningAttachKeepsApprovedIntentAfterSlotLoss(t *testing.T) {
	local, _, state := startLocal(t)
	(&fakeBus{t: t, state: state}).policy(2, 4)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		peer := mcpPeer{out: make(chan outputLine, 1)}
		menu := []object{{"command": scopedJoinCommand + " --from-intent " + scopedIntent}}
		offer := []object{{"command": "agent-bus session join --conversation " + conversation +
			" --from-intent " + scopedIntent + " --choice accept_offer"}}
		policy := object{"digest": digest, "policy": object{"project": "example",
			"role": object{"role": "worker", "instructions": instructionsText}, "expiry": policyFixture(2, 4)}}
		reply := func(code contract.Code, id, status string, scope any, choices []object, policy any) (cli.Reply, error) {
			data, err := json.Marshal(joinFixture(id, status, scope, choices, policy, nil))
			return cli.Reply{Code: code, Data: data}, err
		}
		var requests []object
		var created int
		var accepted bool
		client := wakeTestClient{
			join: func(ref string, scope *cli.JoinScope) (cli.Reply, error) {
				requests = append(requests, object{"conversation_ref": ref, "scope": scope})
				if len(requests) == 1 {
					return reply(contract.CodeOK, scopedIntent, "awaiting_acknowledgement", scopeFixture, nil, policy)
				}
				// A scoped join after slot loss would supersede the available intent.
				created++
				return reply(contract.CodeStateConflict, intentID, "cancelled", nil, nil, nil)
			},
			call: func(_ context.Context, req cli.Request) (cli.Reply, error) {
				var body object
				if err := json.Unmarshal(req.Body, &body); err != nil {
					return cli.Reply{}, err
				}
				requests = append(requests, body)
				if body["choice"] == "accept_offer" {
					// The fake's existing approval grant belongs to this intent and scope.
					if body["from_intent"] != scopedIntent || created != 0 {
						return reply(contract.CodeStateConflict, intentID, "cancelled", nil, nil, nil)
					}
					accepted = true
					return reply(contract.CodeOK, scopedIntent, "awaiting_acknowledgement", scopeFixture, nil, policy)
				}
				if accepted {
					return reply(contract.CodeChoiceRequired, scopedIntent, "awaiting_acknowledgement", scopeFixture, nil, nil)
				}
				if len(requests) <= 3 {
					return reply(contract.CodeOK, scopedIntent, "available", nil, menu, nil)
				}
				return reply(contract.CodeChoiceRequired, scopedIntent, "offered", scopeFixture, offer, nil)
			},
		}
		s := supervisor{local: local, client: client, conversation: conversation, second: time.Second,
			peer: peer, log: &diagnostic{out: io.Discard}}
		go s.join(ctx, cli.Conversation{Project: "example", Role: "worker", Intent: scopedIntent})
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
		if len(requests) != 1 {
			t.Fatal("attach reread before the heartbeat")
		}
		time.Sleep(time.Second)
		next(menu[0]["command"].(string))
		time.Sleep(2 * time.Second)
		next(offer[0]["command"].(string))
		synctest.Wait()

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
		time.Sleep(3 * time.Second)
		synctest.Wait()
		if len(peer.out) != 0 || len(requests) < 7 || created != 0 {
			t.Fatal("attach repeated a notification, stopped polling, or created a new intent")
		}
		for _, req := range requests[1:] {
			if req["from_intent"] != scopedIntent {
				t.Error("session.join after waiting began did not pin the original intent")
			}
		}
	})
}

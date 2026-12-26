package wake

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

const (
	retainedOldPinKey = "retainold1234567"
	olderPinKey       = "olderpin12345678"
)

type pinRecorder struct {
	known, confirmedCancellation bool
}

func (p *pinRecorder) attach(t *testing.T, pin string) {
	t.Helper()
	if pin == "" && p.known && !p.confirmedCancellation {
		t.Error("unpinned attach read after an intent was known")
	}
	p.known = pin != "" || p.known && !p.confirmedCancellation
	p.confirmedCancellation = false
}

func TestAttachPinsAfterSelectionCommitsBeforeReply(t *testing.T) {
	f, _ := joinBusWithResponseTimeout(t, 12)
	handleJoin := f.handler
	committed := make(chan struct{})
	stale := make(chan struct{}, 1)
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Key == retainedOldPinKey {
			// This agent-issued read loses its reply. The CLI must retain A
			// under this unresolved attempt, even after attach adopts B.
			handleJoin(httptest.NewRecorder(), r, req)
			dropReply(t, w)
			return
		}
		if isRoleSelection(req) {
			response := httptest.NewRecorder()
			handleJoin(response, r, req)
			close(committed)
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
			w.WriteHeader(response.Code)
			_, _ = w.Write(response.Body.Bytes())
			return
		}
		handleJoin(w, r, req)
		select {
		case <-committed:
			if req.Operation == "session.join" && req.Body["from_intent"] == intentID {
				select {
				case stale <- struct{}{}:
				default:
				}
			}
		default:
		}
	})
	p := f.startPeer(t, 50*time.Millisecond)
	p.handshake()
	if p.next().Params.Meta["intent"] != intentID {
		t.Fatal("attach did not learn A")
	}
	client := cli.NewClient(f.local, nil)
	old, err := cli.AttachPollRequest(conversation, intentID)
	must(t, err)
	old.RetryKey = retainedOldPinKey
	reply, err := client.Call(t.Context(), old)
	must(t, err)
	if reply.Code != contract.CodeOutcomeUnknown {
		t.Fatalf("old attempt was not retained: %s", reply.Code)
	}
	done := make(chan struct{})
	var selection cli.Reply
	var selectionErr error
	go func() {
		defer close(done)
		selection, selectionErr = client.Call(t.Context(), cli.Request{Operation: "session.join", Conversation: conversation,
			Body: []byte(`{"schema_version":1,"conversation_ref":"` + conversation + `","project":"example","role":"worker","from_intent":"` + intentID + `"}`)})
	}()
	t.Cleanup(func() {
		unblock()
		shutdown, stop := p.shutdownContext()
		defer stop()
		awaitEvent(t, shutdown, done, "scoped selection shutdown")
	})
	ctx, cancel := p.outputContext(3, defaultSeconds*f.second)
	defer cancel()
	awaitEvent(t, ctx, committed, "scoped selection commit")
	awaitEvent(t, ctx, stale, "stale response on previous pin")
	state, err := f.local.ReadConversation(conversation)
	must(t, err)
	if state.Intent != intentID {
		t.Fatal("B became local before the selection response was released")
	}
	unblock()
	awaitEvent(t, ctx, done, "scoped selection response")
	must(t, selectionErr)
	if selection.Code != contract.CodeOK || p.next().Params.Meta["intent"] != scopedIntent {
		t.Fatal("attach did not present B after the selection response")
	}
	p.input.Close()
	p.finish(0, f)

	found, err := f.local.AdoptJoinCandidate(conversation, intentID, "", "")
	must(t, err)
	if !found {
		t.Fatal("handoff retired A despite its retained attempt")
	}
	before := len(f.snapshot())
	restarted := f.startPeer(t, 50*time.Millisecond)
	restarted.handshake()
	if restarted.next().Params.Meta["intent"] != scopedIntent {
		t.Fatal("restart did not present B")
	}
	restarted.input.Close()
	restarted.finish(0, f)
	for _, req := range f.snapshot()[before:] {
		if req.Operation == "session.join" && req.Body["from_intent"] != scopedIntent {
			t.Fatal("restart did not stay pinned to B")
		}
	}
	assertPinnedJoinHandoff(t, f)

}

func TestAttachPinsThroughApprovalChanges(t *testing.T) {
	for _, change := range []string{"approval after demotion", "requirement drop"} {
		t.Run(change, func(t *testing.T) {
			f := startBus(t, false)
			f.policy(2, 4)
			policy := object{"digest": digest, "policy": object{"schema_version": 1, "project": "example",
				"expiry": policyFixture(2, 4), "role": object{"role": "worker", "instructions": instructionsText,
					"limit": 2, "capacity": 1, "needs_approval": change == "approval after demotion",
					"grants": []string{"observe", "wake"}}}}
			const seedKey = "seedapproval1234"
			var hash string
			var mu sync.Mutex
			var approved, minted bool
			waiting := make(chan struct{}, 8)
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				mu.Lock()
				switch req.Operation {
				case "session.join":
					pin := req.Body["from_intent"]
					gotHash, _ := req.Body["bearer_sha256"].(string)
					seed := req.Key == seedKey
					if seed {
						hash = gotHash
					}
					switch {
					case req.Bearer != baseBearer:
						f.reply(w, req, contract.CodeForbidden, object{"capability": "base"})
					case minted && gotHash == hash:
						f.reply(w, req, contract.CodeStateConflict, nil)
					case minted:
						f.reply(w, req, contract.CodeChoiceRequired, object{
							"intent": intentFixture(intentID, "joined", scopeFixture), "choices": []object{},
						})
					case !seed && pin != intentID && pin != nil:
						f.reply(w, req, contract.CodeNotFound, nil)
					case gotHash != hash:
						state, choices := "awaiting_approval", approvalFixture(intentID)
						if approved {
							state, choices = "awaiting_acknowledgement", staleAcknowledgementFixture(intentID)
						}
						f.reply(w, req, contract.CodeChoiceRequired, object{"intent": intentFixture(intentID, state, scopeFixture), "choices": choices})
					case approved || seed && change == "approval after demotion":
						f.reply(w, req, contract.CodeOK, joinFixture(intentID, "awaiting_acknowledgement", scopeFixture,
							acknowledgementFixture(intentID), policy, nil))
					default:
						f.reply(w, req, contract.CodeOK, joinFixture(intentID, "awaiting_approval", scopeFixture,
							approvalFixture(intentID), nil, nil))
						if !seed {
							select {
							case waiting <- struct{}{}:
							default:
							}
						}
					}
				case "governance.acknowledge":
					if !approved || req.Bearer != baseBearer || req.Body["intent"] != intentID || req.Body["digest"] != digest {
						t.Error("acknowledgement did not mint the original approved intent")
					}
					minted = true
					f.reply(w, req, contract.CodeOK, object{"intent": intentFixture(intentID, "joined", scopeFixture),
						"session": sessionFixture(), "acknowledgement": object{"state": "current", "digest": digest, "acknowledged_at": wireTime}})
				case "session.status":
					f.reply(w, req, contract.CodeOK, object{"sessions": []object{sessionFixture()}})
				default:
					mu.Unlock()
					f.normal(w, r, req)
					return
				}
				mu.Unlock()
			})
			client := cli.NewClient(f.local, nil)
			seed, err := client.Call(t.Context(), cli.Request{Operation: "session.join", Conversation: conversation,
				RetryKey: seedKey, Body: []byte(`{"schema_version":1,"conversation_ref":"` + conversation + `","project":"example","role":"worker"}`)})
			must(t, err)
			if seed.Code != contract.CodeOK {
				t.Fatalf("seed join: %s", seed.Code)
			}
			p := f.startPeer(t, 40*time.Millisecond)
			p.handshake()
			ctx, cancel := p.outputContext(2, 2*defaultSeconds*f.second)
			defer cancel()
			awaitEvent(t, ctx, waiting, "first pinned approval poll")
			awaitEvent(t, ctx, waiting, "second pinned approval poll")
			mu.Lock()
			approved = true
			mu.Unlock()
			if waitingShown := p.next(); !strings.Contains(waitingShown.Params.Content, "--approve-intent "+intentID) {
				t.Fatal("attach did not show the approval state first")
			}
			shown := p.next()
			nonce, _ := shown.Params.Meta["channel_nonce"].(string)
			if shown.Params.Meta["intent"] != intentID || shown.Params.Meta["digest"] != digest || nonce == "" {
				t.Fatal("attach did not present the original intent's policy with a nonce")
			}
			f.await("session.join", "", 6)
			mintedReply, err := client.Acknowledge(t.Context(), conversation, intentID, digest, &nonce)
			must(t, err)
			if mintedReply.Code != contract.CodeOK {
				t.Fatalf("acknowledgement: %s", mintedReply.Code)
			}
			f.await("observation.report", "wake_readiness", 1)
			p.input.Close()
			p.finish(0, f)
			if strings.Count(p.stdout.String(), instructionsText[:16]) != 1 {
				t.Fatal("attach repeated policy instructions")
			}
			recorder := pinRecorder{known: true}
			keys := map[string]bool{seedKey: true}
			for _, req := range f.requestsFor("session.join", "")[1:] {
				pin, _ := req.Body["from_intent"].(string)
				recorder.attach(t, pin)
				if pin != intentID || req.Key == "" || keys[req.Key] {
					t.Fatal("heartbeat did not use the original pin and a fresh retry key")
				}
				keys[req.Key] = true
			}
		})
	}
}

func TestAttachNotifiesReofferAfterAcceptance(t *testing.T) {
	local, _, _ := startLocal(t)
	ctx, cancel := testContext(t, t.Context())
	defer cancel()
	const accept = choiceCommand + " --choice accept_offer"
	// Risk (FR-009, D134): the offer line carries an internal approver tag.
	const menu = "agent-bus: accept or decline the offer of worker in example.\n1. Accept the offer\n" + accept
	offer := []object{{"number": 1, "label": "Accept the offer", "command": accept, "approver": "agent"}}
	policy := object{"digest": digest, "policy": object{"project": "example", "expiry": policyFixture(1, 2),
		"role": object{"role": "worker", "instructions": instructionsText}}}
	initialRelease := make(chan struct{})
	close(initialRelease)
	recorder := &acknowledgeRecorder{entered: make(chan string, 2), release: initialRelease, code: contract.CodeOK}
	reoffer := make(chan struct{})
	resume := make(chan struct{})
	polls := 0
	s := supervisor{local: local, conversation: conversation, second: 5 * time.Millisecond,
		peer: mcpPeer{out: make(chan outputLine), tools: &channelTools{client: recorder, conversation: conversation}},
		log:  &diagnostic{out: io.Discard},
		client: wakeTestClient{call: func(ctx context.Context, _ cli.Request) (cli.Reply, error) {
			polls++
			switch polls {
			case 1, 3:
				// The slot is lost and re-offered between polls 2 and 3.
				if polls == 3 {
					select {
					case <-reoffer:
					case <-ctx.Done():
						return cli.Reply{}, ctx.Err()
					}
				}
				return fakeJoinReply(contract.CodeChoiceRequired, joinFixture(intentID, "offered", scopeFixture, offer, nil, nil))
			case 2, 4, 5:
				return fakeJoinReply(contract.CodeOK, joinFixture(intentID, "awaiting_acknowledgement",
					scopeFixture, acknowledgementFixture(intentID), policy, nil))
			default:
				select {
				case <-resume:
				case <-ctx.Done():
					return cli.Reply{}, ctx.Err()
				}
				return fakeJoinReply(contract.CodeOK, joinFixture(intentID, "joined", scopeFixture, nil, nil, sessionFixture()))
			}
		}},
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.join(ctx, cli.Conversation{Intent: intentID, Pending: true})
	}()
	var notifications []string
	var first map[string]string
	for {
		select {
		case line := <-s.peer.out:
			params := line.message.Params.(object)
			notifications = append(notifications, params["content"].(string))
			meta := params["meta"].(map[string]string)
			if meta["intent"] != intentID {
				t.Error("notification changed the intent ID")
			}
			close(line.written)
			switch len(notifications) {
			case 2:
				first = meta
				assertToolResult(t, readToolCall(t, s.peer, acknowledgeTool, first), contract.CodeOK)
				assertToolResult(t, readToolCall(t, s.peer, acknowledgeTool, first), contract.CodeForbidden)
				close(reoffer)
			case 4:
				if meta["digest"] != digest || meta["channel_nonce"] == first["channel_nonce"] {
					t.Fatal("re-offer did not issue a fresh challenge for the same policy")
				}
				assertToolResult(t, readToolCall(t, s.peer, acknowledgeTool, first), contract.CodeForbidden)
				assertToolResult(t, readToolCall(t, s.peer, acknowledgeTool, meta), contract.CodeOK)
				close(resume)
			}
		case <-done:
			if len(notifications) < 2 || notifications[0] != menu || !strings.HasPrefix(notifications[1], fixtureInstructionsPrompt+"\n") {
				t.Fatal("wake did not show the first offer followed by the accepted offer's policy")
			}
			if len(notifications) != 4 || notifications[2] != menu || recorder.count.Load() != 2 {
				t.Fatalf("re-offer produced %d notifications and %d acknowledgement writes", len(notifications), recorder.count.Load())
			}
			return
		case <-ctx.Done():
			t.Fatalf("wake did not finish observing the scripted polls (%d notifications)", len(notifications))
		}
	}
}

func TestAttachMintRefusalsRetainDisplayedNonce(t *testing.T) {
	for _, test := range []struct {
		name string
		code contract.Code
		data object
	}{
		{"registered hash", contract.CodeStateConflict, nil},
		{"live bearer", contract.CodeForbidden, object{"capability": "base"}},
		{"held heartbeat", "", nil},
		{"candidate removed after bearer selection", contract.CodeChoiceRequired, object{
			"intent": intentFixture(intentID, "joined", scopeFixture), "choices": []object{},
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			local, config, _ := startLocal(t)
			const heartbeatSeconds = 1
			// Use a one-second cached heartbeat instead of the 30-second default.
			must(t, local.WritePolicy(conversation, core.Expiry{SessionLeaseSeconds: 90, HeartbeatSeconds: heartbeatSeconds,
				RetirementSeconds: 300, ObservationIntervalSeconds: 2, HandoverLeaseSeconds: 30,
				JoinIntentSeconds: 90, LaunchJoinSeconds: 90, StallNotBegunSeconds: 180}))
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				policy := object{"digest": digest, "policy": object{"project": "example", "expiry": policyFixture(heartbeatSeconds, 2),
					"role": object{"role": "worker", "instructions": instructionsText}}}
				mintRace := make(chan struct{})
				var reads atomic.Int32
				recorder := pinRecorder{known: true}
				const second = 400 * time.Millisecond
				s := supervisor{local: local, conversation: conversation, second: second,
					peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: io.Discard},
					client: wakeTestClient{
						join: func(string, *cli.JoinScope) (cli.Reply, error) {
							recorder.attach(t, "")
							return cli.Reply{Code: contract.CodeResponseInvalid}, nil
						},
						call: func(callCtx context.Context, req cli.Request) (cli.Reply, error) {
							var body object
							if json.Unmarshal(req.Body, &body) != nil {
								t.Error("invalid request")
							}
							pin, _ := body["from_intent"].(string)
							recorder.attach(t, pin)
							switch reads.Add(1) {
							case 1:
								return fakeJoinReply(contract.CodeOK, joinFixture(intentID, "awaiting_acknowledgement",
									scopeFixture, acknowledgementFixture(intentID), policy, nil))
							case 2:
								close(mintRace)
								if test.code == "" {
									<-callCtx.Done()
									return cli.Reply{}, callCtx.Err()
								}
								return fakeJoinReply(test.code, test.data)
							default:
								t.Error("mint reconciliation sent another network request")
								return cli.Reply{Code: contract.CodeResponseInvalid}, nil
							}
						},
					}}
				type result struct {
					session, nonce string
					code           contract.Code
				}
				done := make(chan result, 1)
				go func() {
					session, reply, _, nonce := s.join(ctx, cli.Conversation{Pending: true, Intent: intentID})
					done <- result{session.ID, nonce, reply.Code}
				}()
				// Allow one heartbeat to reach the second poll, one to reconcile,
				// and one of slack. This timeout runs on the bubble's virtual clock.
				watchdog, stop := context.WithTimeout(ctx, 3*heartbeatSeconds*second)
				defer stop()
				line := awaitEvent(t, watchdog, s.peer.out, "policy notification")
				nonce := line.message.Params.(object)["meta"].(map[string]string)["channel_nonce"]
				close(line.written)
				awaitEvent(t, watchdog, mintRace, "mint reconciliation poll")
				// Publish after the first ticker reread and before reconciliation
				// expires. The bubble advances only while the goroutines block.
				if !wait(watchdog, second*3/8) {
					t.Fatal("test cancelled before local mint")
				}
				writeConversationFixture(t, config, []object{}, []object{{
					"conversation_ref": conversation, "session": sessionID, "project": "example", "role": "worker", "bearer": sessionBearer,
				}})
				got := awaitEvent(t, watchdog, done, "mint reconciliation")
				if got.session != sessionID || got.nonce != nonce || got.code != "" {
					t.Fatal("attach did not bind the durable mint with the displayed nonce")
				}
			})
		})
	}
}

func TestAttachRechecksLocalIntentBeforeFreshRetry(t *testing.T) {
	local, config, _ := startLocal(t)
	recorder := pinRecorder{}
	fresh, pinned := 0, 0
	s := supervisor{local: local, conversation: conversation, second: time.Millisecond, log: &diagnostic{out: io.Discard},
		client: wakeTestClient{
			join: func(string, *cli.JoinScope) (cli.Reply, error) {
				recorder.attach(t, "")
				fresh++
				if fresh != 1 {
					return cli.Reply{Code: contract.CodeResponseInvalid}, nil
				}
				// Another CLI publishes a join after an attach request fails before sending.
				writeConversationFixture(t, config, []object{{
					"attempt": "example123", "kind": "session", "intent": intentID, "conversation_ref": conversation,
					"scope": scopeFixture, "replaces_session": nil, "bearer": "example-candidate",
				}}, []object{})
				recorder.known = true
				return cli.Reply{}, contract.Refuse(contract.CodeBusUnreachable)
			},
			call: func(_ context.Context, req cli.Request) (cli.Reply, error) {
				var body object
				if json.Unmarshal(req.Body, &body) != nil {
					t.Error("invalid request")
				}
				pin, _ := body["from_intent"].(string)
				recorder.attach(t, pin)
				if pin != intentID {
					t.Error("fresh retry did not pin the newly published intent")
				}
				pinned++
				return fakeJoinReply(contract.CodeStateConflict, object{
					"intent":  intentFixture(intentID, "awaiting_acknowledgement", scopeFixture),
					"choices": staleAcknowledgementFixture(intentID),
				})
			},
		}}
	_, reply, _, _ := s.join(t.Context(), cli.Conversation{})
	if reply.Code != contract.CodeStateConflict || fresh != 1 || pinned != 1 {
		t.Fatalf("fresh retry got %s, %d scoped and %d pinned calls", reply.Code, fresh, pinned)
	}
}

func writeConversationFixture(t *testing.T, config string, pending, sessions []object) {
	t.Helper()
	raw, err := json.Marshal(object{"schema_version": 1, "origin": "https://bus.example.test", "hat": "example",
		"trust_root_sha256": strings.Repeat("0", 64), "operator": nil,
		"base":    object{"id": "c-" + zeroID, "agent": agentID, "bearer": baseBearer},
		"pending": pending, "sessions": sessions})
	must(t, err)
	writeOwnerFile(t, filepath.Join(config, "bearers.json"), raw)
}

func TestRunningMenuPollSelectsLocallyCommittedScopedIntent(t *testing.T) {
	local, config, _ := startLocal(t)
	pending := func(id, attempt string, scope any) object {
		return object{"attempt": attempt, "kind": "session", "intent": id, "conversation_ref": conversation,
			"scope": scope, "replaces_session": nil, "bearer": "example-candidate"}
	}
	a := pending(intentID, "example123", nil)
	writeConversationFixture(t, config, []object{a}, []object{})

	pollStarted, release := make(chan struct{}), make(chan struct{})
	ctx, cancel := testContext(t, t.Context())
	defer cancel()
	var polls int
	var nextPin string
	s := supervisor{local: local, conversation: conversation, second: 5 * time.Millisecond,
		log: &diagnostic{out: io.Discard}, peer: mcpPeer{out: make(chan outputLine)},
		client: wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
			var body object
			if err := json.Unmarshal(req.Body, &body); err != nil {
				return cli.Reply{}, err
			}
			polls++
			if polls == 2 {
				close(pollStarted)
				select {
				case <-release:
				case <-ctx.Done():
					return cli.Reply{}, ctx.Err()
				}
			}
			pin, _ := body["from_intent"].(string)
			if polls <= 2 {
				if pin != intentID {
					t.Errorf("menu poll %d did not select A", polls)
				}
				return fakeJoinReply(contract.CodeOK, joinFixture(intentID, "available", nil, menuFixture(), nil, nil))
			}
			if polls == 3 {
				nextPin = pin
			}
			if pin != scopedIntent {
				return fakeJoinReply(contract.CodeChoiceRequired, object{
					"intent":  intentFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture),
					"choices": staleAcknowledgementFixture(scopedIntent),
				})
			}
			return fakeJoinReply(contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, sessionFixture()))
		}}}
	done := make(chan cli.Reply, 1)
	go func() {
		_, reply, _, _ := s.join(ctx, cli.Conversation{Pending: true, Intent: intentID})
		done <- reply
	}()
	select {
	case line := <-s.peer.out:
		close(line.written)
	case <-ctx.Done():
		t.Fatal("attach did not show the menu")
	}
	awaitEvent(t, ctx, pollStarted, "interleaved menu poll")
	writeConversationFixture(t, config, []object{a, pending(scopedIntent, "example456", scopeFixture)}, []object{})
	close(release)
	select {
	case reply := <-done:
		if nextPin != scopedIntent || reply.Code != contract.CodeOK {
			t.Fatalf("first poll after B committed selected %q, want B without a stale poll (final code %s)", nextPin, reply.Code)
		}
	case <-ctx.Done():
		t.Fatal("attach did not complete the first poll after B committed")
	}
}

func TestRestartMenuPollSelectsLocallyCommittedScopedIntent(t *testing.T) {
	f, _ := joinBus(t)
	client := cli.NewClient(f.local, nil)
	reply, err := client.AttachJoin(t.Context(), conversation, nil)
	must(t, err)
	if reply.Code != contract.CodeOK {
		t.Fatalf("menu join returned %s", reply.Code)
	}
	old, err := cli.AttachPollRequest(conversation, intentID)
	must(t, err)
	handler := f.handler
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Key == retainedOldPinKey {
			dropReply(t, w)
			return
		}
		handler(w, r, req)
	})
	old.RetryKey = retainedOldPinKey
	reply, err = client.Call(t.Context(), old)
	must(t, err)
	if reply.Code != contract.CodeOutcomeUnknown {
		t.Fatalf("lost menu poll returned %s", reply.Code)
	}
	reply, err = client.Call(t.Context(), cli.Request{Operation: "session.join", Conversation: conversation,
		Body: []byte(`{"schema_version":1,"conversation_ref":"` + conversation + `","project":"example","role":"worker","from_intent":"` + intentID + `"}`)})
	must(t, err)
	if reply.Code != contract.CodeOK {
		t.Fatalf("scoped join returned %s", reply.Code)
	}
	old.RetryKey = olderPinKey
	reply, err = client.Call(t.Context(), old)
	must(t, err)
	if reply.Code != contract.CodeChoiceRequired {
		t.Fatalf("late menu poll returned %s", reply.Code)
	}
	before := len(f.requestsFor("session.join", ""))
	p := f.startPeer(t, 10*time.Millisecond)
	p.handshake()
	shown := p.next()
	p.input.Close()
	p.finish(0, f)
	first := f.requestsFor("session.join", "")[before]
	if shown.Params.Meta["intent"] != scopedIntent || first.Body["from_intent"] != scopedIntent {
		t.Fatalf("restart selected %v on its first poll, want B", first.Body["from_intent"])
	}
}

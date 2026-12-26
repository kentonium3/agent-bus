package wake

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const scopedJoinCommand = "agent-bus session join --conversation " + conversation + " --project example --role worker"
const choiceCommand = scopedJoinCommand + " --from-intent " + intentID

func TestRestartedAttachPollUsesCurrentClone(t *testing.T) {
	local, _, _ := startLocal(t)
	clone := func() string {
		t.Helper()
		dir, err := filepath.EvalSymlinks(t.TempDir())
		must(t, err)
		must(t, os.Mkdir(filepath.Join(dir, ".git"), 0700))
		t.Chdir(dir)
		hash := sha256.Sum256([]byte(dir))
		return base64.RawURLEncoding.EncodeToString(hash[:])
	}
	originalRef, currentRef := clone(), clone()
	recorder := pinRecorder{known: true}
	called := false
	s := supervisor{local: local, conversation: conversation, second: time.Millisecond,
		log: &diagnostic{out: io.Discard}, client: wakeTestClient{
			join: func(string, *cli.JoinScope) (cli.Reply, error) {
				recorder.attach(t, "")
				return cli.Reply{Code: contract.CodeResponseInvalid}, nil
			},
			call: func(_ context.Context, req cli.Request) (cli.Reply, error) {
				called = true
				var body map[string]any
				must(t, json.Unmarshal(req.Body, &body))
				pin, _ := body["from_intent"].(string)
				recorder.attach(t, pin)
				if req.Operation != "session.join" || body["conversation_ref"] != conversation || pin != intentID {
					t.Fatalf("restart did not poll the pending unscoped intent: %s", req.Operation)
				}
				if body["workspace_ref"] == originalRef || body["workspace_ref"] != currentRef {
					t.Errorf("restart poll did not carry the current clone's workspace_ref")
				}
				return fakeJoinReply(contract.CodeStateConflict, object{
					"intent":  intentFixture(intentID, "awaiting_acknowledgement", scopeFixture),
					"choices": staleAcknowledgementFixture(intentID),
				})
			},
		}}
	_, reply, _, _ := s.join(t.Context(), cli.Conversation{Intent: intentID, Pending: true, Project: "stale", Role: "stale"})
	if !called || reply.Code != contract.CodeStateConflict {
		t.Fatalf("restart poll = %s, called=%t", reply.Code, called)
	}
}

func TestRestartedAttachRecoversCancelledJoin(t *testing.T) {
	local, _, _ := startLocal(t)
	var stderr bytes.Buffer
	recorder := pinRecorder{known: true}
	polls, joins := 0, 0
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := supervisor{local: local, conversation: conversation, second: time.Millisecond,
		log: &diagnostic{out: &stderr}, client: wakeTestClient{
			call: func(context.Context, cli.Request) (cli.Reply, error) {
				recorder.attach(t, intentID)
				polls++
				// The CLI has already removed the refused pending bearer.
				recorder.confirmedCancellation = true
				return fakeJoinReply(contract.CodeStateConflict, object{"intent": intentFixture(intentID, "cancelled", nil)})
			},
			join: func(ref string, scope *cli.JoinScope) (cli.Reply, error) {
				recorder.attach(t, "")
				joins++
				if ref != conversation || scope != nil {
					t.Fatal("restart did not start a fresh unscoped join")
				}
				cancel()
				return fakeJoinReply(contract.CodeOK, joinFixture(scopedIntent, "available", nil, menuFixture(), nil, nil))
			},
		}}
	_, reply, _, _ := s.join(ctx, cli.Conversation{Intent: intentID, Pending: true})
	if reply.Code != "" || recorder.confirmedCancellation || polls != 1 || joins != 1 || !strings.Contains(stderr.String(), "cancelled") {
		t.Fatalf("restart reply %s, polls=%d, fresh joins=%d, stderr=%q", reply.Code, polls, joins, &stderr)
	}
}

// Risk guarded (K-11, Directive 6): a cancelled join ends attach with wake's
// own "Run session join" prose, which is not a runnable command. The bus's
// command leaves join unchanged for the terminal report, and wake adds none.
func TestCancelledJoinKeepsBusCommand(t *testing.T) {
	local, _, _ := startLocal(t)
	const command = "agent-bus session join --conversation " + conversation
	var stderr bytes.Buffer
	s := supervisor{local: local, conversation: conversation, second: time.Millisecond,
		log: &diagnostic{out: &stderr}, client: wakeTestClient{
			call: func(context.Context, cli.Request) (cli.Reply, error) {
				reply, err := fakeJoinReply(contract.CodeStateConflict, object{"intent": intentFixture(intentID, "cancelled", nil)})
				reply.Command = command
				return reply, err
			},
		}}
	_, reply, _, _ := s.join(t.Context(), cli.Conversation{Intent: intentID})
	if reply.Code != contract.CodeStateConflict || reply.Command != command || strings.Contains(stderr.String(), "session join") {
		t.Fatalf("cancelled join = %s, command %q, stderr %q", reply.Code, reply.Command, &stderr)
	}
}

func TestAttachPollsOffer(t *testing.T) {
	const answer = choiceCommand + " --choice "
	const accept, decline = answer + "accept_offer", answer + "decline_offer"
	for _, outcome := range []string{"accepted", "declined", "cancelled", "context cancelled"} {
		t.Run(outcome, func(t *testing.T) {
			local, _, _ := startLocal(t)
			ctx, cancel := testContext(t, t.Context())
			// Cancellation ends the operation. Cleanup has its own context
			// under the same test-runner deadline.
			shutdown, stop := testContext(t, context.WithoutCancel(t.Context()))
			defer stop()
			menu := menuFixture()
			offer := []object{
				{"number": 1, "label": "Accept the offer", "command": accept, "approver": "agent"},
				{"number": 2, "label": "Decline the offer", "command": decline, "approver": "agent"},
			}
			policy := object{"digest": digest, "policy": object{"project": "example", "expiry": policyFixture(2, 4),
				"role": object{"role": "worker", "instructions": instructionsText}}}
			reply := func(code contract.Code, state string, scope any, choices []object, policy any) (cli.Reply, error) {
				data := joinFixture(intentID, state, scope, choices, policy, nil)
				if code != contract.CodeOK {
					delete(data, "policy")
					delete(data, "session")
				}
				if state == "cancelled" {
					delete(data, "choices")
				}
				return fakeJoinReply(code, data)
			}
			polled := make(chan struct{})
			polls := 0
			recorder := pinRecorder{}
			s := supervisor{local: local, conversation: conversation, second: 5 * time.Millisecond,
				peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: io.Discard},
				client: wakeTestClient{
					join: func(ref string, scope *cli.JoinScope) (cli.Reply, error) {
						if ref != conversation {
							t.Error("join changed the conversation")
						}
						recorder.attach(t, "")
						if scope != nil {
							t.Error("initial join unexpectedly scoped")
						}
						recorder.known = true
						return reply(contract.CodeOK, "available", nil, menu, nil)
					},
					call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
						var body map[string]any
						if req.Operation != "session.join" || req.Conversation != conversation ||
							json.Unmarshal(req.Body, &body) != nil || body["from_intent"] != intentID || body["choice"] != nil {
							t.Error("poll is not pinned to the waiting intent")
						}
						recorder.attach(t, intentID)
						polls++
						if outcome == "accepted" {
							switch polls {
							case 1, 4:
								return reply(contract.CodeOK, "awaiting_acknowledgement", scopeFixture, acknowledgementFixture(intentID), policy)
							case 2:
								return reply(contract.CodeOK, "available", nil, menu, nil)
							case 3:
								return reply(contract.CodeChoiceRequired, "offered", scopeFixture, offer, nil)
							}
						} else if polls <= 2 {
							return reply(contract.CodeChoiceRequired, "offered", scopeFixture, offer, nil)
						}
						switch outcome {
						case "declined":
							if polls == 3 {
								return reply(contract.CodeOK, "available", nil, menu, nil)
							}
						case "cancelled":
							return reply(contract.CodeStateConflict, "cancelled", scopeFixture, nil, nil)
						}
						close(polled)
						<-ctx.Done()
						return cli.Reply{}, ctx.Err()
					},
				}}
			done := make(chan struct{})
			var code contract.Code
			go func() {
				defer close(done)
				var state cli.Conversation
				if outcome == "accepted" {
					state = cli.Conversation{Intent: intentID, Pending: true, Project: "example", Role: "worker"}
					recorder.known = true
				}
				_, reply, _, _ := s.join(ctx, state)
				code = reply.Code
			}()
			defer func() {
				cancel()
				awaitEvent(t, shutdown, done, "join worker shutdown")
			}()
			next := func() string {
				t.Helper()
				line := awaitEvent(t, ctx, s.peer.out, "attach notification")
				close(line.written)
				return line.message.Params.(map[string]any)["content"].(string)
			}
			if outcome == "accepted" && !strings.HasPrefix(next(), fixtureInstructionsPrompt+"\n") {
				t.Fatal("did not show the original policy before slot loss")
			}
			// Risk (FR-009, D134): the wait is numbered, or a line carries a tag.
			const waitingMenu = "1. Join example as worker\n" + choiceCommand + "\nWait to be assigned"
			if _, choices, _ := strings.Cut(next(), "\n"); choices != waitingMenu {
				t.Fatal("waiting menu changed its choices")
			}
			if _, choices, _ := strings.Cut(next(), "\n"); choices != "1. Accept the offer\n"+accept+"\n2. Decline the offer\n"+decline {
				t.Fatalf("offer changed its choices: %q", choices)
			}
			switch outcome {
			case "accepted":
				if !strings.Contains(next(), "--channel-nonce ") {
					t.Fatal("accepting the offer did not reissue the acknowledgement challenge")
				}
				awaitEvent(t, ctx, polled, "attach pinned poll")
				cancel()
			case "declined":
				if _, choices, _ := strings.Cut(next(), "\n"); choices != waitingMenu {
					t.Fatal("declining the offer did not restore the menu")
				}
				fallthrough
			case "context cancelled":
				awaitEvent(t, ctx, polled, "attach pinned poll")
				cancel()
			}
			awaitEvent(t, shutdown, done, "attach polling shutdown")
			want := contract.Code("")
			if outcome == "cancelled" {
				want = contract.CodeStateConflict
			}
			if code != want {
				t.Fatalf("attach exited with %s, want %s", code, want)
			}
		})
	}
}

func TestFirstJoinResumesAfterInterleavedPoll(t *testing.T) {
	const responseTimeoutSeconds = 15
	f, _ := joinBusWithResponseTimeout(t, responseTimeoutSeconds)
	reached := make(chan int, 1)
	release := make(chan struct{})
	releaseOnce := sync.OnceFunc(func() { close(release) })
	handleJoin := f.handler
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Operation == "session.join" && req.Body["project"] == "example" && req.Body["from_intent"] != nil {
			select {
			case reached <- len(f.snapshot()):
			default:
			}
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		handleJoin(w, r, req)
	})
	p := f.startPeer(t, 125*time.Millisecond)
	p.handshake()
	menu := p.next()
	if menu.Params.Meta["intent"] != intentID || !strings.Contains(menu.Params.Content, choiceCommand) {
		t.Fatal("attach did not show the join menu")
	}
	client := cli.NewClient(f.local, nil)
	// The held selection must be released before its transport read deadline.
	ctx, cancel := context.WithTimeout(t.Context(), f.transport)
	defer cancel()
	done := make(chan struct{})
	t.Cleanup(func() {
		releaseOnce()
		shutdown, stop := p.shutdownContext()
		defer stop()
		awaitEvent(t, shutdown, done, "interleaved scoped join shutdown")
	})
	var reply cli.Reply
	var joinErr error
	go func() {
		defer close(done)
		reply, joinErr = client.Call(ctx, cli.Request{Operation: "session.join", Conversation: conversation,
			Body: []byte(`{"schema_version":1,"conversation_ref":"example-conversation","project":"example","role":"worker","from_intent":"` + intentID + `"}`)})
	}()
	var baseline int
	select {
	case baseline = <-reached:
	case <-ctx.Done():
		t.Fatal("CLI scoped join did not reach the gate")
	}
	// The first poll may have prepared its pending entry before the scoped join.
	// The second poll must prepare its entry while the scoped reply is held.
	for {
		polls := 0
		for _, req := range f.snapshot()[baseline:] {
			if req.Operation == "session.join" && req.Body["project"] == nil && req.Body["from_intent"] != nil {
				polls++
			}
		}
		if polls >= 2 {
			break
		}
		select {
		case <-f.changed:
		case <-ctx.Done():
			t.Fatalf("saw %d of 2 menu polls after the scoped join reached the gate", polls)
		}
	}
	releaseOnce()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("CLI scoped join did not settle before the deadline")
	}
	must(t, joinErr)
	if reply.Code != contract.CodeOK {
		t.Fatalf("operator choice returned %s", reply.Code)
	}
	instructions := p.nextEvent(ctx, "scoped join instructions after interleaved poll")
	if instructions.Method != "notifications/claude/channel" || instructions.Params.Meta["intent"] != scopedIntent ||
		!strings.HasPrefix(instructions.Params.Content, fixtureInstructionsPrompt+"\n") {
		t.Fatal("interleaved poll did not lead to scoped join instructions")
	}
	assertPinnedJoinHandoff(t, f)
	p.input.Close()
	p.finish(0, f)
}

func assertPinnedJoinHandoff(t *testing.T, f *fakeBus) {
	t.Helper()
	var selection busRequest
	var adopted bool
	recorder := pinRecorder{}
	for _, req := range f.requestsFor("session.join", "") {
		pin, _ := req.Body["from_intent"].(string)
		switch {
		case isRoleSelection(req):
			selection = req
		case req.Key == agentRereadKey || req.Key == retainedOldPinKey || req.Key == olderPinKey:
			// Explicit agent-issued reads.
		default:
			recorder.attach(t, pin)
			if pin == scopedIntent {
				if selection.Key == "" || req.Key == selection.Key || req.Key == "" ||
					req.Body["bearer_sha256"] != selection.Body["bearer_sha256"] || req.Bearer != baseBearer {
					t.Fatal("B poll did not use the selected candidate hash, base bearer and a fresh key")
				}
				adopted = true
			} else if adopted {
				t.Fatal("attach returned to an older pin")
			}
			recorder.known = true
		}
	}
	if !adopted {
		t.Fatal("never saw attach pinned to B")
	}
}

const agentRereadKey = "agentreread123456"

// joinBus serves the join menu and scoped policy. After a scoped join arrives,
// stale menu polls receive choice_required with the scoped intent and its choices.
// Choice 2 mirrors the server's acknowledge command in membership/choices.go's
// staleChoices, as checked by TestJoinStaleAwaitingAck.
func joinBus(t *testing.T) (*fakeBus, object) {
	t.Helper()
	return joinBusWithResponseTimeout(t, defaultBusResponseTimeoutSeconds)
}

func joinBusWithResponseTimeout(t *testing.T, responseTimeoutSeconds int) (*fakeBus, object) {
	t.Helper()
	f := startBusWithResponseTimeout(t, false, responseTimeoutSeconds)
	policy := object{"digest": digest, "policy": object{"schema_version": 1, "project": "example", "expiry": policyFixture(2, 4),
		"role": object{"role": "worker", "instructions": instructionsText, "limit": 2, "capacity": 1, "needs_approval": false, "grants": []string{"observe", "wake"}}}}
	var mu sync.Mutex
	var newest, hash string
	var minted bool
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		switch req.Operation {
		case "session.join":
			mu.Lock()
			defer mu.Unlock()
			pin, _ := req.Body["from_intent"].(string)
			gotHash, _ := req.Body["bearer_sha256"].(string)
			scoped := req.Body["project"] == "example" && req.Body["role"] == "worker"
			switch {
			case req.Bearer != baseBearer:
				f.reply(w, req, contract.CodeForbidden, object{"capability": "base"})
			case minted && gotHash == hash:
				f.reply(w, req, contract.CodeStateConflict, nil)
			case minted && pin == scopedIntent:
				f.reply(w, req, contract.CodeChoiceRequired, object{
					"intent": intentFixture(newest, "joined", scopeFixture), "choices": []object{},
				})
			case newest == "" && pin == "" && scoped, newest == intentID && isRoleSelection(req):
				newest, hash = scopedIntent, gotHash
				f.reply(w, req, contract.CodeOK, joinFixture(newest, "awaiting_acknowledgement", scopeFixture, acknowledgementFixture(newest), policy, nil))
			case newest == scopedIntent && (pin == intentID || pin == scopedIntent && gotHash != hash):
				f.reply(w, req, contract.CodeChoiceRequired, object{
					"intent":  intentFixture(newest, "awaiting_acknowledgement", scopeFixture),
					"choices": staleAcknowledgementFixture(newest),
				})
			case newest == scopedIntent && (pin == scopedIntent || pin == "" && scoped && gotHash == hash):
				f.reply(w, req, contract.CodeOK, joinFixture(newest, "awaiting_acknowledgement", scopeFixture, acknowledgementFixture(newest), policy, nil))
			case newest == scopedIntent && pin == "" && scoped:
				f.reply(w, req, contract.CodeStateConflict, object{"intent": intentFixture(newest, "awaiting_acknowledgement", scopeFixture)})
			case newest == "" && pin == "":
				newest, hash = intentID, gotHash
				f.reply(w, req, contract.CodeOK, joinFixture(newest, "available", nil, menuFixture(), nil, nil))
			case newest == intentID && (pin == "" || pin == intentID) && gotHash == hash:
				f.reply(w, req, contract.CodeOK, joinFixture(newest, "available", nil, menuFixture(), nil, nil))
			case newest == intentID && (pin == "" || pin == intentID):
				f.reply(w, req, contract.CodeStateConflict, object{"intent": intentFixture(newest, "available", nil)})
			default:
				f.reply(w, req, contract.CodeNotFound, nil)
			}
		case "governance.acknowledge":
			mu.Lock()
			defer mu.Unlock()
			minted = true
			f.reply(w, req, contract.CodeOK, object{"intent": intentFixture(scopedIntent, "joined", scopeFixture),
				"session": sessionFixture(), "acknowledgement": object{"state": "current", "digest": digest, "acknowledged_at": wireTime}})
		case "session.status":
			f.reply(w, req, contract.CodeOK, object{"sessions": []object{sessionFixture()}})
		default:
			f.normal(w, r, req)
		}
	})
	return f, policy
}

func TestFirstJoinAndResume(t *testing.T) {
	f, _ := joinBus(t)
	p := f.startPeer(t, 125*time.Millisecond)
	p.handshake()
	menu := p.next()
	// The command is the line after the first choice's label.
	choices := strings.Split(menu.Params.Content, "\n")[2]
	if menu.Method != "notifications/claude/channel" || choices != choiceCommand ||
		!reflect.DeepEqual(menu.Params.Meta, object{"intent": intentID}) {
		t.Fatal("menu omitted the scoped command or changed its shape")
	}
	req := f.requestsFor("session.join", "")[0]
	if req.Bearer != baseBearer || req.Body["project"] != nil || req.Body["bearer_sha256"] == nil {
		t.Fatal("first join used incorrect scope or credentials")
	}
	client := cli.NewClient(f.local, nil)
	reply, err := client.Call(t.Context(), cli.Request{Operation: "session.join", Conversation: conversation,
		RetryKey: agentRereadKey, Body: []byte(`{"schema_version":1,"conversation_ref":"` + conversation + `"}`)})
	must(t, err)
	var reread joinResult
	must(t, json.Unmarshal(reply.Data, &reread))
	var repeated busRequest
	for _, join := range f.requestsFor("session.join", "") {
		if join.Key != req.Key && join.Body["project"] == nil && join.Body["from_intent"] == nil {
			repeated = join
			break
		}
	}
	if reply.Code != contract.CodeOK || repeated.Key == "" || repeated.Body["bearer_sha256"] != req.Body["bearer_sha256"] ||
		reread.Intent.ID != menu.Params.Meta["intent"] || len(reread.Choices) == 0 ||
		reread.Choices[0].Command == nil || *reread.Choices[0].Command != choices {
		t.Fatal("CLI reread did not preserve the notified menu and pending secret")
	}
	reply, err = client.Call(t.Context(), cli.Request{Operation: "session.join", Conversation: conversation,
		Body: []byte(`{"schema_version":1,"conversation_ref":"example-conversation","project":"example","role":"worker","from_intent":"` + intentID + `"}`)})
	must(t, err)
	if reply.Code != contract.CodeOK {
		t.Fatalf("operator choice returned %s", reply.Code)
	}
	if p.next().Params.Meta["intent"] != scopedIntent {
		t.Fatal("scoped join did not trigger instructions")
	}
	assertPinnedJoinHandoff(t, f)
	p.input.Close()
	p.finish(0, f)
}

func TestSessionExitCodes(t *testing.T) {
	for _, tc := range []struct {
		name        string
		seedSession bool
		op          string
		code        contract.Code
	}{
		{"join refused", false, "session.join", contract.CodeForbidden},
		{"recovery missing", true, "session.refresh", contract.CodeUnauthenticated},
		{"heartbeat ended", true, "session.refresh", contract.CodeNotMember},
		{"read ended", true, "message.read", contract.CodeNotMember},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := startBus(t, tc.seedSession)
			f.policy(2, 4)
			var refreshes atomic.Int32
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				if req.Operation == tc.op && (tc.name != "heartbeat ended" || refreshes.Add(1) > 1) {
					var data any
					if tc.code == contract.CodeForbidden {
						data = object{"capability": "base"}
					}
					f.reply(w, req, tc.code, data)
					return
				}
				f.normal(w, r, req)
			})
			p := f.startPeer(t, 40*time.Millisecond)
			p.handshake()
			if !strings.Contains(p.finish(2, f), terminalLine(tc.code)+"\n") {
				t.Fatal("exit diagnostic did not carry the full refusal (D100)")
			}
			if tc.seedSession {
				st, err := f.local.ReadConversation(conversation)
				must(t, err)
				if st.Session != sessionID || len(f.requestsFor("session.join", "")) != 0 {
					t.Fatal("ended session was removed or attach tried to join using the base bearer")
				}
			}
		})
	}
}

func TestContinuity(t *testing.T) {
	for _, duringLive := range []bool{false, true} {
		name := "on reconnect"
		if duringLive {
			name = "while live"
		}
		t.Run(name, func(t *testing.T) {
			f := startBus(t, true)
			const heartbeat = 2
			const second = 75 * time.Millisecond
			f.policy(heartbeat, 4)
			expireAt := int32(1)
			if duringLive {
				expireAt = 2
			}
			var refreshes atomic.Int32
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				switch req.Operation {
				case "session.refresh":
					if refreshes.Add(1) == expireAt {
						f.reply(w, req, contract.CodeSessionExpired, nil)
						return
					}
				case "session.join":
					f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, []object{}, nil, sessionFixture()))
					return
				}
				f.normal(w, r, req)
			})
			p := f.startPeer(t, second)
			p.handshake()
			// The process prompts once, at its first live check, whether that
			// follows a startup rejoin or precedes a later one (D102).
			initial, cancel := p.outputContext(2, 0)
			defer cancel()
			confirmation(t, p.nextEvent(initial, "the process's confirmation"))
			rejoin := f.await("session.join", "", 1)[0]
			if rejoin.Bearer != sessionBearer || rejoin.Body["project"] != "example" || rejoin.Body["role"] != "worker" {
				t.Fatal("continuity did not use the session bearer and its scope")
			}
			req := f.await("session.refresh", "", int(expireAt)+1)[expireAt]
			hash := sha256.Sum256([]byte(req.Bearer))
			if req.Bearer == sessionBearer || hex.EncodeToString(hash[:]) != rejoin.Body["bearer_sha256"] {
				t.Fatal("continuity did not install the replacement bearer")
			}
			st, err := f.local.ReadConversation(conversation)
			must(t, err)
			if st.Session != sessionID {
				t.Fatal("continuity changed the session id")
			}
			p.input.Close()
			p.finish(0, f)
		})
	}
}

func TestRotationReplayOnRestart(t *testing.T) {
	for _, replayOK := range []bool{true, false} {
		name := "promoted"
		if !replayOK {
			name = "refused"
		}
		t.Run(name, func(t *testing.T) {
			f := startBus(t, true)
			f.policy(2, 4)
			var attempts atomic.Int32
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				if req.Operation != "session.join" {
					f.normal(w, r, req)
					return
				}
				switch attempts.Add(1) {
				case 1:
					dropReply(t, w)
				case 2:
					f.reply(w, req, contract.CodeUnauthenticated, nil)
				default:
					if replayOK {
						f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, []object{}, nil, sessionFixture()))
					} else {
						f.reply(w, req, contract.CodeUnauthenticated, nil)
					}
				}
			})
			reply, err := cli.NewClient(f.local, nil).AttachRejoin(t.Context(), conversation)
			must(t, err)
			if reply.Code != contract.CodeOutcomeUnknown {
				t.Fatalf("lost reply setup returned %s", reply.Code)
			}
			p := f.startPeer(t, 75*time.Millisecond)
			p.handshake()
			if replayOK {
				confirmation(t, p.next())
				refresh := f.await("session.refresh", "", 1)[0]
				if refresh.Bearer == sessionBearer || refresh.Bearer == baseBearer {
					t.Fatal("refresh did not use the promoted bearer")
				}
				p.input.Close()
				p.finish(0, f)
				// The refused replay carries only the CLI's attempt command, which
				// is not the bus's: the report keeps the catalogue next step (K-11).
			} else if got := p.finish(2, f); !strings.Contains(got, terminalLine(contract.CodeUnauthenticated)+"\n") {
				t.Fatalf("refused replay did not report its code: %q", got)
			}
			got := f.snapshot()
			if len(got) < 3 {
				t.Fatal("expected two retained replay requests")
			}
			for _, request := range got[:3] {
				if request.Operation != "session.join" || request.Key == "" || request.Key != got[0].Key ||
					!reflect.DeepEqual(request.Body, got[0].Body) {
					t.Fatal("startup did not replay the recorded rotation before refreshing")
				}
			}
			if got[1].Bearer != sessionBearer || got[2].Bearer != baseBearer {
				t.Fatal("rotation replay used the wrong bearer sequence")
			}
			st, err := f.local.ReadConversation(conversation)
			must(t, err)
			if st.Session != sessionID {
				t.Fatal("rotation did not keep the session entry")
			}
		})
	}
}

func TestHandoverRecoveryOnStartup(t *testing.T) {
	const wire = "wake.handover-confirm"
	seed := func(t *testing.T, f *fakeBus, client *cli.Client, ctx context.Context) {
		t.Helper()
		f.setHandler(func(w http.ResponseWriter, _ *http.Request, _ busRequest) { dropReply(t, w) })
		reply, err := client.Call(ctx, cli.Request{Operation: "wake.handover_confirm", Conversation: conversation,
			Body: []byte(`{"schema_version":1,"delivery":"` + deliveryID + `","handover_epoch":1}`)})
		must(t, err)
		if reply.Code != contract.CodeOutcomeUnknown || len(f.requestsFor(wire, "")) != 1 {
			t.Fatalf("confirmation setup did not retain one sent attempt: %s", reply.Code)
		}
	}
	t.Run("replay", func(t *testing.T) {
		f := startBus(t, true)
		f.policy(2, 4)
		client := cli.NewClient(f.local, nil)
		ctx, err := client.BindSession(t.Context(), conversation, sessionID)
		must(t, err)
		seed(t, f, client, ctx)
		f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
			if req.Operation == wire {
				f.reply(w, req, contract.CodeStateConflict, nil)
			} else {
				f.normal(w, r, req)
			}
		})
		p := f.startPeer(t, 75*time.Millisecond)
		p.handshake()
		read := f.await("message.read", "", 1)[0]
		p.input.Close()
		log := p.finish(0, f)
		confirms := f.requestsFor(wire, "")
		if len(confirms) != 2 || f.snapshot()[1].Operation != "session.refresh" || !confirms[1].At.Before(read.At) ||
			confirms[1].Bearer != sessionBearer || confirms[1].Key != confirms[0].Key ||
			!reflect.DeepEqual(confirms[1].Body, confirms[0].Body) || strings.Contains(log, handoverRecoveryDiagnostic) {
			t.Fatal("confirmation recovery order, intent, or diagnostic changed")
		}
	})
	for _, tc := range []struct {
		name         string
		startupCode  contract.Code
		confirms     int
		polls        int
		recoveryLogs int
	}{
		{"client_recovery_error", contract.CodeOK, 0, 1, 1},
		{"client_startup_refusal", contract.CodeNotMember, 1, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := startBus(t, true)
			client := cli.NewClient(f.local, nil)
			wait, cancel := testContext(t, t.Context())
			defer cancel()
			ctx, err := client.BindSession(wait, conversation, sessionID)
			must(t, err)
			if tc.startupCode != contract.CodeOK {
				seed(t, f, client, ctx)
			} else {
				// Block the local recovery scan without affecting the challenge or poll.
				must(t, os.MkdirAll(filepath.Join(f.state, "attempts", "candidate.json"), 0700))
			}
			writeOwnerFile(t, filepath.Join(filepath.Dir(f.local.ConfigFile()), "launches", testLaunch, "proof"), []byte(strings.Repeat("P", 43)))
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				switch req.Operation {
				case "session.join":
					if tc.startupCode != contract.CodeOK {
						f.reply(w, req, tc.startupCode, nil)
						return
					}
					data := joinFixture(scopedIntent, "joined", scopeFixture, []object{}, nil, sessionFixture())
					data["readiness_challenge"] = strings.Repeat("C", 43)
					f.reply(w, req, contract.CodeOK, data)
				case wire:
					f.reply(w, req, contract.CodeStateConflict, nil)
				case "message.read":
					f.reply(w, req, contract.CodeNotMember, nil) // Stop after observing the first poll.
				default:
					f.normal(w, r, req)
				}
			})
			var log bytes.Buffer
			s := supervisor{local: f.local, client: client, conversation: conversation, second: time.Second,
				peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: &log}}
			done := make(chan contract.Code, 1)
			go func() {
				done <- s.live(ctx, sessionView{ID: sessionID, launch: testLaunch}, intervals{heartbeat: time.Hour}, "").code
			}()
			if tc.startupCode == contract.CodeOK {
				close(awaitEvent(t, wait, s.peer.out, "confirmation notice").written)
			}
			if code := awaitEvent(t, wait, done, "live exit"); code != contract.CodeNotMember {
				t.Fatalf("live exit = %s, want not_member", code)
			}
			if checks, confirms, polls, logs := len(f.requestsFor("session.join", "")), len(f.requestsFor(wire, "")),
				len(f.requestsFor("message.read", "")), strings.Count(log.String(), handoverRecoveryDiagnostic); checks != 1 || confirms != tc.confirms || polls != tc.polls || logs != tc.recoveryLogs {
				t.Fatalf("startup check/confirm/poll/recovery log counts = %d/%d/%d/%d, want 1/%d/%d/%d",
					checks, confirms, polls, logs, tc.confirms, tc.polls, tc.recoveryLogs)
			}
		})
	}
	t.Run("fake_success", func(t *testing.T) { checkLiveConfirmationRecovery(t, "", nil) })
	t.Run("recovery_error", func(t *testing.T) { checkLiveConfirmationRecovery(t, "", context.DeadlineExceeded) })
	t.Run("startup_refusal", func(t *testing.T) { checkLiveConfirmationRecovery(t, contract.CodeNotMember, nil) })
}

func TestRetryRefresh(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	var count atomic.Int32
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Operation == "session.refresh" && count.Add(1) <= 2 {
			dropReply(t, w)
			return
		}
		f.normal(w, r, req)
	})
	p := f.startPeer(t, 60*time.Millisecond)
	p.handshake()
	confirmation(t, p.next())
	got := f.requestsFor("session.refresh", "")
	if len(got) < 3 || got[0].Key != got[1].Key || got[0].Key != got[2].Key ||
		got[1].At.Sub(got[0].At) < 100*time.Millisecond {
		t.Fatal("uncertain refresh did not retry at the heartbeat interval with its retained key")
	}
	p.input.Close()
	if log := p.finish(0, f); strings.Count(log, "outcome_unknown") != 1 {
		t.Fatal("transport episode did not produce exactly one diagnostic")
	}
}

func TestRetryBeforeWrite(t *testing.T) {
	startLocal(t)
	s := supervisor{second: time.Millisecond, log: &diagnostic{out: &strings.Builder{}}}
	calls := 0
	r := s.retry(t.Context(), time.Millisecond, func(context.Context) (cli.Reply, error) {
		calls++
		if calls == 1 {
			return cli.Reply{}, contract.Refuse(contract.CodeBusUnreachable)
		}
		return cli.Reply{Code: contract.CodeOK}, nil
	})
	if calls != 2 || r.Code != contract.CodeOK {
		t.Fatal("bus_unreachable did not retry")
	}
}

func dropReply(t *testing.T, w http.ResponseWriter) {
	conn, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		t.Error("could not simulate a dropped reply")
		return
	}
	conn.Close()
}

func TestApprovalPollingBeforeIntentDeadline(t *testing.T) {
	for _, cache := range []string{"cold", "warm"} {
		t.Run(cache, func(t *testing.T) {
			local, _, state := startLocal(t)
			if cache == "warm" {
				f := fakeBus{t: t, state: state}
				f.policy(5, 2)
			}
			synctest.Test(t, func(t *testing.T) {
				const second = 20 * time.Millisecond
				clock := wakeTestClock{start: time.Now(), second: second}
				deadline := clock.start.Add(4 * time.Second)
				approval := clock.start.Add(time.Second)
				waiting := intentFixture(intentID, "awaiting_approval", scopeFixture)
				waiting["deadline"] = contract.FormatTime(deadline)
				policy := object{"digest": digest, "policy": object{"project": "example",
					"role": object{"role": "worker", "instructions": instructionsText}}}
				polls := 0
				var observed time.Time
				s := supervisor{local: local, conversation: conversation, second: second, now: clock.Now,
					peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: io.Discard},
					client: wakeTestClient{call: func(_ context.Context, _ cli.Request) (cli.Reply, error) {
						polls++
						at := clock.Now()
						switch {
						case !at.Before(deadline):
							return fakeJoinReply(contract.CodeStateConflict, nil)
						case !at.Before(approval):
							observed = at
							data := joinFixture(intentID, "awaiting_acknowledgement", scopeFixture, nil, policy, nil)
							data["intent"].(object)["deadline"] = contract.FormatTime(deadline)
							return fakeJoinReply(contract.CodeOK, data)
						default:
							return fakeJoinReply(contract.CodeOK, object{"intent": waiting, "choices": approvalFixture(intentID)})
						}
					}}}
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				done := make(chan cli.Reply, 1)
				go func() {
					_, reply, _, _ := s.join(ctx, cli.Conversation{Pending: true, Intent: intentID})
					done <- reply
				}()
				shown := <-s.peer.out // The approval state, sent on the first poll.
				close(shown.written)
				select {
				case line := <-s.peer.out:
					meta := line.message.Params.(object)["meta"].(map[string]string)
					close(line.written)
					cancel()
					<-done
					if meta["digest"] != digest || polls != 2 || observed.Before(approval) || !observed.Before(deadline) {
						t.Fatalf("approval observed at %v after %d polls, want before %v on the second poll", observed, polls, deadline)
					}
				case reply := <-done:
					t.Fatalf("attach ended with %s before presenting the approval", reply.Code)
				}
			})
		})
	}
}

func TestApprovalFinalPollStopsAtIntentDeadline(t *testing.T) {
	for _, hold := range []bool{false, true} {
		name := "completed"
		if hold {
			name = "in_flight"
		}
		t.Run(name, func(t *testing.T) {
			local, _, _ := startLocal(t)
			synctest.Test(t, func(t *testing.T) {
				clock := wakeTestClock{start: time.Now(), second: time.Second}
				deadline := clock.start.Add(time.Second)
				waiting := intentFixture(intentID, "awaiting_approval", scopeFixture)
				waiting["deadline"] = contract.FormatTime(deadline)
				var polls []time.Time
				ctx, cancel := context.WithDeadline(t.Context(), deadline.Add(clock.second))
				defer cancel()
				out := make(chan outputLine)
				go func() {
					for line := range out { // The approval state is shown once.
						close(line.written)
					}
				}()
				defer close(out)
				s := supervisor{local: local, conversation: conversation, second: time.Second, now: clock.Now,
					peer: mcpPeer{out: out}, log: &diagnostic{out: io.Discard}, client: wakeTestClient{
						call: func(ctx context.Context, _ cli.Request) (cli.Reply, error) {
							polls = append(polls, clock.Now())
							if hold && len(polls) == 2 {
								<-ctx.Done()
								return cli.Reply{}, ctx.Err()
							}
							return fakeJoinReply(contract.CodeOK, object{"intent": waiting, "choices": approvalFixture(intentID)})
						}}}
				_, reply, _, _ := s.join(ctx, cli.Conversation{Pending: true, Intent: intentID})
				if len(polls) != 2 || !polls[1].Equal(clock.start.Add(500*time.Millisecond)) ||
					!clock.Now().Equal(deadline) || reply.Code != contract.CodeStateConflict {
					t.Fatalf("poll times %v, ended at %v with %s, want one final poll and stop at %v", polls, clock.Now(), reply.Code, deadline)
				}
			})
		})
	}
}

// joinedWithExpiry is a D97 continuity rejoin result: the session resumes
// whatever its acknowledgement standing, and carries the current expiry (D103).
func joinedWithExpiry(heartbeat, observation int) object {
	data := joinFixture(scopedIntent, "joined", scopeFixture, []object{}, nil, sessionFixture())
	data["expiry"] = policyFixture(heartbeat, observation)
	return data
}

// Risk guarded: an attended seat whose session lapses and rejoins repeatedly
// (lid close, sleep) piles up confirmation prompts, one per rejoin, and the
// operator's answer to the first one no longer confirms (FR-008, NFR-001,
// SC-005, AD-9). A stale continuity rejoin must also resume without an
// acknowledgement wait or an implicit acknowledgement (FR-002, AD-4, D97).
// This is also the resume half of FR-011 (D-6, analyze F5): a heartbeat
// answered session_expired, for a gone or a resumable rule-retired session,
// drives the continuity join and carries on with no new prompt.
func TestAttendedRejoinsKeepOnePrompt(t *testing.T) {
	const cycles = 10
	f := startBus(t, true)
	f.policy(1, 1)
	var refreshes, joins atomic.Int32
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		switch req.Operation {
		case "session.refresh":
			if refreshes.Add(1) > 1 && joins.Load() < cycles {
				// The bus's join command (D109) is followed, not reported:
				// the command passes through only when attach stops.
				f.refuse(w, req, contract.Refuse(contract.CodeSessionExpired).WithCommand("agent-bus session join --conversation "+conversation))
				return
			}
			f.reply(w, req, contract.CodeOK, object{"session": sessionFixture(), "expiry": policyFixture(1, 1)})
			return
		case "session.join":
			joins.Add(1)
			f.reply(w, req, contract.CodeOK, joinedWithExpiry(1, 1))
			return
		}
		f.normal(w, r, req)
	})
	p := f.startPeer(t, 50*time.Millisecond)
	p.handshake()
	first := confirmation(t, p.next())
	f.await("session.join", "", cycles)
	f.await("session.refresh", "", int(refreshes.Load())+1)
	window := p.quietWindow()
	time.Sleep(window)
	prompts := 1
	for drained := false; !drained; {
		select {
		case msg := <-p.messages:
			if _, ok := msg.Params.Meta["channel_nonce"]; ok {
				prompts++
			}
		default:
			drained = true
		}
	}
	if prompts != 1 {
		t.Fatalf("%d rejoins emitted %d confirmation prompts, want 1", cycles, prompts)
	}
	runCandidate(t, first, accepted)
	f.await("observation.report", "wake_readiness", 1)
	p.quiet(window)
	p.input.Close()
	if stderr := p.finish(0, f); strings.Contains(stderr, " Next: ") || strings.Contains(p.stdout.String(), `"next_step"`) {
		t.Fatal("a recovered session_expired took the terminal path")
	}
	if len(f.requestsFor("governance.acknowledge", "")) != 0 {
		t.Fatal("a stale continuity rejoin sent an acknowledgement")
	}
}

// launchHarness drives live bindings of one launch-bound supervisor in a
// synctest bubble: each call to bind is one binding (start, or a continuity
// rejoin), and every server challenge read returns the next challenge.
type launchHarness struct {
	s            *supervisor
	local        *cli.Local
	proof        string
	challenges   []string
	reads        []bool // fresh flag of each challenge read
	prompts      chan string
	observations chan cli.Request
}

func newLaunchHarness(t *testing.T, challenges ...string) *launchHarness {
	local, config, _ := startLocal(t)
	proof, err := cli.GenerateSecret()
	must(t, err)
	root := filepath.Join(config, "launches", testLaunch)
	must(t, os.MkdirAll(root, 0700))
	must(t, platform.WriteAtomic(filepath.Join(root, "proof"), []byte(proof), 0600))
	h := &launchHarness{local: local, proof: proof, challenges: challenges,
		prompts: make(chan string, 16), observations: make(chan cli.Request, 64)}
	client := wakeTestClient{confirm: func(_ string, fresh bool) (cli.Reply, error) {
		challenge := strings.Repeat("Z", 43) // any read beyond one per binding
		if len(h.reads) < len(h.challenges) {
			challenge = h.challenges[len(h.reads)]
		}
		h.reads = append(h.reads, fresh)
		return cli.Reply{Code: contract.CodeOK, Data: json.RawMessage(`{"readiness_challenge":"` + challenge + `"}`)}, nil
	}, call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
		switch req.Operation {
		case "message.read":
			<-ctx.Done()
		case "observation.report":
			h.observations <- req
		}
		return cli.Reply{Code: contract.CodeOK}, nil
	}}
	h.s = &supervisor{local: local, client: client, conversation: conversation, second: time.Second,
		peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: io.Discard}}
	go func() {
		for {
			select {
			case line := <-h.s.peer.out:
				meta, _ := line.message.Params.(map[string]any)["meta"].(map[string]string)
				h.prompts <- meta["channel_nonce"]
				close(line.written)
			case <-t.Context().Done():
				return
			}
		}
	}()
	return h
}

func (h *launchHarness) bind(t *testing.T, rejoin bool) (stop func()) {
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.s.live(ctx, sessionView{ID: sessionID, Seat: new(string), launch: testLaunch, currentChallenge: rejoin},
			intervals{time.Second, 2 * time.Second, 2}, "")
	}()
	return func() {
		cancel()
		<-done
	}
}

// Risk guarded: a launch-bound seat left unanswered across launch deadlines
// and continuity rejoins piles up prompts (one per deadline and per rejoin),
// and the one outstanding answer must still restore readiness for the
// current binding's server challenge, not an earlier one (FR-008, FR-008a,
// AD-9, D102).
func TestLaunchDeadlinesAndRejoinsKeepOnePrompt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		challenges := []string{strings.Repeat("A", 43), strings.Repeat("B", 43), strings.Repeat("C", 43)}
		h := newLaunchHarness(t, challenges...)
		stop := h.bind(t, false)
		time.Sleep(3*defaultSeconds*time.Second + time.Second) // three launch deadlines
		synctest.Wait()
		for range 2 {
			stop()
			stop = h.bind(t, true)
			time.Sleep(defaultSeconds * time.Second)
			synctest.Wait()
		}
		defer stop()
		if got := len(h.prompts); got != 1 {
			t.Fatalf("three deadlines and two rejoins emitted %d prompts, want 1", got)
		}
		if len(h.observations) != 0 {
			t.Fatal("readiness was reported before confirmation")
		}
		if want := []bool{true, false, false}; !reflect.DeepEqual(h.reads, want) {
			t.Fatalf("challenge reads (fresh) = %v, want one per binding %v", h.reads, want)
		}
		must(t, h.local.WriteNonce(conversation, <-h.prompts))
		time.Sleep(time.Second)
		synctest.Wait()
		req := <-h.observations
		digest := sha256.Sum256([]byte(h.proof))
		expected, err := core.LaunchReadinessConfirmation(hex.EncodeToString(digest[:]), testLaunch, sessionID, challenges[2], req.Body)
		must(t, err)
		if req.Query["launch_nonce"] != challenges[2] || req.Query["launch_confirmation"] != expected {
			t.Fatal("readiness did not authenticate the current binding's challenge")
		}
		if len(h.prompts) != 0 {
			t.Fatal("answering the outstanding prompt produced another prompt")
		}
	})
}

// expiryClient answers refreshes from a script of expiries and records the
// time of every refresh and readiness report.
type expiryClient struct {
	start     time.Time
	expiries  []object // the expiry carried by each refresh; the last repeats
	refreshes []time.Duration
	readiness []time.Duration
	intervals []int
}

func (c *expiryClient) call(ctx context.Context, req cli.Request) (cli.Reply, error) {
	switch req.Operation {
	case "message.read":
		<-ctx.Done()
	case "session.refresh":
		expiry := c.expiries[min(len(c.refreshes), len(c.expiries)-1)]
		c.refreshes = append(c.refreshes, time.Since(c.start))
		raw, err := json.Marshal(object{"session": sessionFixture(), "expiry": expiry})
		return cli.Reply{Code: contract.CodeOK, Data: raw}, err
	case "observation.report":
		var report observation
		if json.Unmarshal(req.Body, &report) == nil && report.Subject == "wake_readiness" {
			c.readiness = append(c.readiness, time.Since(c.start))
			c.intervals = append(c.intervals, report.Interval)
		}
	}
	return cli.Reply{Code: contract.CodeOK}, nil
}

// Risk guarded: a timer-only publish reaches a running seat only through the
// heartbeat response (AD-10, B2 client half). If the supervisor kept its old
// timers, heartbeat and readiness would run at the old cadence forever; if it
// replaced workers carelessly, a heartbeat could double or a readiness report
// could be dropped. An unchanged expiry must not churn the workers.
func TestHeartbeatExpiryRestartsTimedWorkers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		local, _, _ := startLocal(t)
		c := &expiryClient{start: time.Now(), expiries: []object{policyFixture(2, 3), policyFixture(5, 7)}}
		s := supervisor{local: local, client: wakeTestClient{call: c.call}, conversation: conversation, second: time.Second,
			peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: io.Discard}}
		nonce, err := cli.GenerateSecret()
		must(t, err)
		must(t, local.WriteNonce(conversation, nonce)) // the enrolment answer confirms at the first check
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			defer close(done)
			s.live(ctx, sessionView{ID: sessionID}, intervals{2 * time.Second, 3 * time.Second, 3}, nonce)
		}()
		time.Sleep(12*time.Second + time.Second/2)
		synctest.Wait()
		cancel()
		<-done
		// Refresh 1 (t=2) repeats the timers: no restart. Refresh 2 (t=4) changes
		// them: heartbeat moves to 5 s and readiness reports at once, then every 7 s.
		if want := []time.Duration{2 * time.Second, 4 * time.Second, 9 * time.Second}; !reflect.DeepEqual(c.refreshes, want) {
			t.Fatalf("refreshes at %v, want %v", c.refreshes, want)
		}
		if want := []time.Duration{0, 3 * time.Second, 4 * time.Second, 11 * time.Second}; !reflect.DeepEqual(c.readiness, want) {
			t.Fatalf("readiness at %v, want %v", c.readiness, want)
		}
		if want := []int{3, 3, 7, 7}; !reflect.DeepEqual(c.intervals, want) {
			t.Fatalf("readiness interval_seconds %v, want %v", c.intervals, want)
		}
	})
}

// Risk guarded: a timer-only publish while the seat was gone reaches it only
// through the continuity rejoin response (AD-10, D103). A rejoined seat that
// kept its cached timers would heartbeat at the old cadence.
func TestRejoinExpiryRestartsHeartbeat(t *testing.T) {
	f := startBus(t, true)
	f.policy(1, 1)
	var refreshes atomic.Int32
	var rejoined atomic.Bool
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		switch req.Operation {
		case "session.refresh":
			if refreshes.Add(1) == 2 {
				f.reply(w, req, contract.CodeSessionExpired, nil)
				return
			}
			expiry := policyFixture(1, 1)
			if rejoined.Load() {
				expiry = policyFixture(6, 6)
			}
			f.reply(w, req, contract.CodeOK, object{"session": sessionFixture(), "expiry": expiry})
			return
		case "session.join":
			rejoined.Store(true)
			f.reply(w, req, contract.CodeOK, joinedWithExpiry(6, 6))
			return
		}
		f.normal(w, r, req)
	})
	p := f.startPeer(t, 50*time.Millisecond)
	p.handshake()
	confirmation(t, p.next())
	joined := f.await("session.join", "", 1)[0]
	f.heartbeat = 6
	after := f.await("session.refresh", "", 3)[2]
	if gap := after.At.Sub(joined.At); gap < 250*time.Millisecond {
		t.Fatalf("first refresh after the rejoin came %v later, want the rejoin's 6-second heartbeat", gap)
	}
	p.input.Close()
	p.finish(0, f)
}

// Risk guarded: a timer change (AD-10) must not disturb deliveries the binding
// already handled. Replacing the poller would forget presented program
// deliveries and repeat their event (slice-4a one event per delivery), or
// cancel an emitted hint's wake_notification report so last_notified_at stays
// stale. Each delivery here stays pending across the change.
func TestExpiryChangeKeepsDeliveryState(t *testing.T) {
	for _, program := range []bool{true, false} {
		name := "project wake"
		if program {
			name = "program delivery"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				local, _, _ := startLocal(t)
				item := itemFixture(deliveryID, "pending", 1)
				if program {
					message := item["message"].(object)
					message["conversation"] = "program:example-program"
					message["to"] = []string{"example:worker"}
				}
				page, err := json.Marshal(object{"items": []object{item}})
				must(t, err)
				release := make(chan struct{})
				var refreshes, reports int
				client := wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
					switch req.Operation {
					case "session.refresh":
						refreshes++
						raw, err := json.Marshal(object{"session": sessionFixture(), "expiry": policyFixture(5, 7)})
						return cli.Reply{Code: contract.CodeOK, Data: raw}, err
					case "message.read":
						return cli.Reply{Code: contract.CodeOK, Data: page}, nil
					case "wake.status":
						return cli.Reply{Code: contract.CodeOK, Data: fmt.Appendf(nil,
							`{"sessions":[{"session":%q,"preferences":{"wake":"on"}}]}`, sessionID)}, nil
					case "observation.report":
						select { // the report is in flight when the timers change
						case <-release:
							reports++
						case <-ctx.Done():
							return cli.Reply{}, ctx.Err()
						}
					}
					return cli.Reply{Code: contract.CodeOK}, nil
				}}
				s := supervisor{local: local, client: client, conversation: conversation, second: time.Second, hinted: make(map[string]bool),
					peer: mcpPeer{out: make(chan outputLine), tools: &channelTools{}}, log: &diagnostic{out: io.Discard}}
				events := map[string]int{}
				ctx, cancel := context.WithCancel(t.Context())
				done := make(chan struct{})
				go func() {
					defer close(done)
					s.live(ctx, sessionView{ID: sessionID}, intervals{2 * time.Second, 3 * time.Second, 3}, "")
				}()
				go func() {
					for {
						select {
						case line := <-s.peer.out:
							meta, _ := line.message.Params.(map[string]any)["meta"].(map[string]string)
							switch {
							case meta["delivery"] != "":
								events["program "+meta["delivery"]]++
							case meta["deliveries"] != "":
								events["hint "+meta["deliveries"]]++
							}
							close(line.written)
						case <-done:
							return
						}
					}
				}()
				time.Sleep(3 * time.Second) // the refresh at 2 s changes the timers
				synctest.Wait()
				close(release)
				time.Sleep(20 * time.Second)
				synctest.Wait()
				cancel()
				<-done
				want := map[string]int{"hint " + deliveryID: 1}
				if program {
					want = map[string]int{"program " + deliveryID: 1}
				}
				if refreshes == 0 || !reflect.DeepEqual(events, want) {
					t.Fatalf("events %v after %d refreshes, want %v", events, refreshes, want)
				}
				if reports != 1 {
					t.Fatalf("%d wake_notification reports completed, want 1", reports)
				}
			})
		})
	}
}

// menuRun is what attach sent and when it polled during one pinned join.
type menuRun struct {
	sent  []string
	polls []time.Time
}

// runMenuPolls answers a pinned join's polls with replies in order, each with
// code, and returns once attach asks for one more.
func runMenuPolls(t *testing.T, ctx context.Context, local *cli.Local, second time.Duration, code contract.Code, replies ...object) menuRun {
	t.Helper()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var run menuRun
	drained := make(chan struct{})
	s := supervisor{local: local, conversation: conversation, second: second,
		peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: io.Discard},
		client: wakeTestClient{call: func(ctx context.Context, _ cli.Request) (cli.Reply, error) {
			if len(run.polls) == len(replies) {
				close(drained)
				<-ctx.Done()
				return cli.Reply{}, ctx.Err()
			}
			run.polls = append(run.polls, time.Now())
			return fakeJoinReply(code, replies[len(run.polls)-1])
		}}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.join(ctx, cli.Conversation{Intent: intentID, Pending: true})
	}()
	for {
		select {
		case line := <-s.peer.out:
			params := line.message.Params.(object)
			if meta := params["meta"].(map[string]string); len(meta) != 1 || meta["intent"] != intentID {
				t.Errorf("menu meta is %v, want only the intent", meta)
			}
			run.sent = append(run.sent, params["content"].(string))
			close(line.written)
		case <-drained:
			cancel()
			<-done
			return run
		case <-ctx.Done():
			t.Fatalf("attach stopped polling after %d of %d replies", len(run.polls), len(replies))
		}
	}
}

func fullRoleFixture(role string, holders, limit int) object {
	return object{"project": "example", "role": role, "limit": limit, "holders": holders, "approver": "operator",
		"message": fmt.Sprintf("All slots for %s in example are held (%d of %d). The limit is an admin setting.", role, holders, limit),
		"command": "agent-bus session status --project example"}
}

// allFullFixture is a menu on which every published role is full.
func allFullFixture(workerHolders, workerLimit int) object {
	data := joinFixture(intentID, "available", nil,
		[]object{{"number": 1, "label": "Wait to be assigned", "command": nil, "approver": "agent"}}, nil, nil)
	data["full_roles"] = []object{fullRoleFixture("lead", 1, 1), fullRoleFixture("worker", workerHolders, workerLimit)}
	return data
}

// Risk (FR-009, D134, agent-bus#430 items 1 and 2): the wake menu numbers a
// wait as a choice, shows an internal tag, or drops who runs an operator's
// command. Risk (FR-011): what decides a repeat changes on every poll, or does
// not change when a command does.
func TestJoinMenuStatusLines(t *testing.T) {
	const approve, status = "agent-bus project configure --project example --approve-intent " + intentID + " --role worker", "agent-bus session status --project example"
	menu := func(command string, holders int) (string, string) {
		raw, err := json.Marshal(object{"intent": intentFixture(intentID, "available", nil), "choices": []object{
			{"number": 1, "label": "Join example as worker", "command": command, "approver": "agent"},
			{"number": 2, "label": "Wait to be assigned", "command": nil, "approver": "agent"},
			{"number": 3, "label": "Operator approves this join", "command": approve, "approver": "operator"},
		}, "full_roles": []object{fullRoleFixture("lead", holders, 1)}})
		must(t, err)
		var joined joinResult
		must(t, json.Unmarshal(raw, &joined))
		return joinMenu(joined)
	}
	text, shown := menu(choiceCommand, 1)
	want := strings.Join([]string{"agent-bus: choose a role by running one of these commands.",
		"1. Join example as worker", choiceCommand, "Wait to be assigned", "2. Operator approves this join", approve, operatorRunsLine,
		"All slots for lead in example are held (1 of 1). The limit is an admin setting.", status, operatorRunsLine}, "\n")
	if text != want {
		t.Fatalf("the menu is:\n%s\nwant:\n%s", text, want)
	}
	if _, again := menu(choiceCommand, 1); again != shown {
		t.Fatal("the same menu must not be sent again")
	}
	if _, held := menu(choiceCommand, 2); held != shown {
		t.Fatal("a changed holder count alone must not send the menu again")
	}
	if _, changed := menu(choiceCommand+" --choice other", 1); changed == shown {
		t.Fatal("a changed command must send the menu again")
	}
}

// Risk (FR-010, SC-005): a seat joining through the wake channel sees fewer
// choices, reasons or operator instructions than the raw session join reply
// holds. Risk (FR-009, D134): a status entry is numbered, or a line shows an
// internal approver tag.
func TestWakeMenuMatchesRawJoinReply(t *testing.T) {
	const answer = choiceCommand + " --choice "
	open := joinFixture(intentID, "available", nil, menuFixture(), nil, nil)
	open["full_roles"] = []object{}
	states := []struct {
		name, title string
		code        contract.Code
		data        object
	}{
		{"open", "agent-bus: choose a role by running one of these commands.", contract.CodeOK, open},
		{"all full", "agent-bus: join choices.", contract.CodeOK, allFullFixture(1, 1)},
		// The states below carry no full_roles list: a missing list is empty.
		// A pinned poll of an offer or a workspace choice is refused with
		// choice_required, and its data holds only the intent and the choices.
		{"offered", "agent-bus: accept or decline the offer of worker in example.", contract.CodeChoiceRequired,
			object{"intent": intentFixture(intentID, "offered", scopeFixture), "choices": []object{
				{"number": 1, "label": "Accept the offer", "command": answer + "accept_offer", "approver": "agent"},
				{"number": 2, "label": "Decline the offer", "command": answer + "decline_offer", "approver": "agent"},
			}}},
		{"workspace", "agent-bus: choose a workspace.", contract.CodeChoiceRequired,
			object{"intent": intentFixture(intentID, "choosing_workspace", scopeFixture), "choices": []object{
				{"number": 1, "label": "Map this clone", "approver": "operator",
					"command": "agent-bus project configure --project example --approve-workspace " + intentID},
				{"number": 2, "label": "Use the approved clone", "command": scopedJoinCommand, "approver": "agent"},
				{"number": 3, "label": "Cancel", "command": "agent-bus session cancel --intent " + intentID, "approver": "agent"},
			}}},
		{"approval", "agent-bus: this join is waiting for operator approval.", contract.CodeOK,
			joinFixture(intentID, "awaiting_approval", scopeFixture, approvalFixture(intentID), nil, nil)},
	}
	for _, state := range states {
		t.Run(state.name, func(t *testing.T) {
			local, _, _ := startLocal(t)
			raw, err := json.Marshal(state.data)
			must(t, err)
			var reply struct {
				Choices   []object
				FullRoles []object `json:"full_roles"`
			}
			must(t, json.Unmarshal(raw, &reply))
			want := []string{state.title}
			number := 0
			for _, choice := range reply.Choices {
				command, ok := choice["command"].(string)
				if !ok {
					want = append(want, choice["label"].(string)) // A status line.
					continue
				}
				number++
				want = append(want, fmt.Sprintf("%d. %v", number, choice["label"]), command)
				if choice["approver"] == "operator" {
					want = append(want, operatorRunsLine) // D126
				}
			}
			for _, role := range reply.FullRoles {
				want = append(want, role["message"].(string), role["command"].(string), operatorRunsLine)
			}
			ctx, cancel := testContext(t, t.Context())
			defer cancel()
			sent := runMenuPolls(t, ctx, local, 5*time.Millisecond, state.code, state.data).sent
			if len(sent) != 1 || sent[0] != strings.Join(want, "\n") {
				t.Fatalf("attach sent %q, want one notification:\n%s", sent, strings.Join(want, "\n"))
			}
		})
	}
}

// Risk (R2-9, review B7): a seat waiting for approval is never told, or is
// told on every poll, or showing the state changes how often attach polls.
func TestApprovalMenuSentOncePerEntry(t *testing.T) {
	local, _, _ := startLocal(t)
	synctest.Test(t, func(t *testing.T) {
		const second = 20 * time.Millisecond
		approval := joinFixture(intentID, "awaiting_approval", scopeFixture, approvalFixture(intentID), nil, nil)
		menu := joinFixture(intentID, "available", nil, menuFixture(), nil, nil)
		run := runMenuPolls(t, t.Context(), local, second, contract.CodeOK, approval, approval, approval, menu, approval)
		if len(run.sent) != 3 || !strings.Contains(run.sent[0], "--approve-intent "+intentID) ||
			run.sent[1] == run.sent[0] || run.sent[2] != run.sent[0] {
			t.Fatalf("attach sent %q, want the approval state once per entry around one menu", run.sent)
		}
		var gaps []time.Duration
		for i := 1; i < len(run.polls); i++ {
			gaps = append(gaps, run.polls[i].Sub(run.polls[i-1]))
		}
		heartbeat := defaultSeconds * second
		if want := []time.Duration{heartbeat, heartbeat, heartbeat, second}; !reflect.DeepEqual(gaps, want) {
			t.Fatalf("polls were %v apart, want %v: approval keeps the heartbeat interval", gaps, want)
		}
	})
}

// Risk (FR-011): another session taking or leaving a slot of a role that
// stays full wakes a waiting seat, or a slot that opens does not.
func TestMenuRepeatsOnlyWhenChoicesChange(t *testing.T) {
	local, _, _ := startLocal(t)
	opened := joinFixture(intentID, "available", nil, []object{
		{"number": 1, "label": "Join example as worker", "command": choiceCommand, "approver": "agent"},
		{"number": 2, "label": "Wait to be assigned", "command": nil, "approver": "agent"},
	}, nil, nil)
	opened["full_roles"] = []object{fullRoleFixture("lead", 1, 1)}
	ctx, cancel := testContext(t, t.Context())
	defer cancel()
	sent := runMenuPolls(t, ctx, local, 5*time.Millisecond, contract.CodeOK, allFullFixture(2, 2), allFullFixture(3, 2), allFullFixture(3, 2), opened).sent
	if len(sent) != 2 || !strings.Contains(sent[0], "(2 of 2)") || !strings.Contains(sent[1], "1. Join example as worker\n"+choiceCommand+"\nWait to be assigned\n") {
		t.Fatalf("attach sent %d notifications, want the full menu once and the opened slot once:\n%s", len(sent), strings.Join(sent, "\n---\n"))
	}
}

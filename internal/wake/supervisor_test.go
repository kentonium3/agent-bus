package wake

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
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
	called := false
	s := supervisor{local: local, conversation: conversation, second: time.Millisecond,
		log: &diagnostic{out: io.Discard}, client: wakeTestClient{
			call: func(_ context.Context, req cli.Request) (cli.Reply, error) {
				called = true
				var body map[string]any
				must(t, json.Unmarshal(req.Body, &body))
				if req.Operation != "session.join" || body["conversation_ref"] != conversation || body["from_intent"] != intentID {
					t.Fatalf("restart did not poll the pending unscoped intent: %s", req.Operation)
				}
				if body["workspace_ref"] == originalRef || body["workspace_ref"] != currentRef {
					t.Errorf("restart poll did not carry the current clone's workspace_ref")
				}
				return cli.Reply{Code: contract.CodeStateConflict}, nil
			},
		}}
	_, reply, _, _ := s.join(t.Context(), cli.Conversation{Intent: intentID, Pending: true})
	if !called || reply.Code != contract.CodeStateConflict {
		t.Fatalf("restart poll = %s, called=%t", reply.Code, called)
	}
}

func TestRestartedAttachRecoversCancelledJoin(t *testing.T) {
	local, _, _ := startLocal(t)
	var stderr bytes.Buffer
	polls, joins := 0, 0
	s := supervisor{local: local, conversation: conversation, second: time.Millisecond,
		log: &diagnostic{out: &stderr}, client: wakeTestClient{
			call: func(context.Context, cli.Request) (cli.Reply, error) {
				polls++
				// The CLI has already removed the refused pending bearer.
				raw, err := json.Marshal(object{"intent": intentFixture(intentID, "cancelled", nil)})
				return cli.Reply{Code: contract.CodeStateConflict, Data: raw}, err
			},
			join: func(ref string, scope *cli.JoinScope) (cli.Reply, error) {
				joins++
				if ref != conversation || scope != nil {
					t.Fatal("restart did not start a fresh unscoped join")
				}
				raw, err := json.Marshal(joinFixture(scopedIntent, "joined", nil, nil, nil, sessionFixture()))
				return cli.Reply{Code: contract.CodeOK, Data: raw}, err
			},
		}}
	_, reply, _, _ := s.join(t.Context(), cli.Conversation{Intent: intentID, Pending: true})
	if reply.Code != contract.CodeOK || polls != 1 || joins != 1 || !strings.Contains(stderr.String(), "cancelled") {
		t.Fatalf("restart reply %s, polls=%d, fresh joins=%d, stderr=%q", reply.Code, polls, joins, &stderr)
	}
}

func TestAttachPollsOffer(t *testing.T) {
	const answer = "agent-bus session join --conversation " + conversation + " --from-intent " + intentID + " --choice "
	const accept, decline = answer + "accept_offer", answer + "decline_offer"
	for _, outcome := range []string{"accepted", "declined", "cancelled", "context cancelled"} {
		t.Run(outcome, func(t *testing.T) {
			local, _, _ := startLocal(t)
			ctx, cancel := context.WithCancel(t.Context())
			menu := []object{{"command": choiceCommand}, {"command": nil}}
			offer := []object{{"command": accept}, {"command": decline}}
			policy := object{"digest": digest, "policy": object{"project": "example", "expiry": policyFixture(2, 4),
				"role": object{"role": "worker", "instructions": instructionsText}}}
			reply := func(code contract.Code, state string, scope any, choices []object, policy any) (cli.Reply, error) {
				raw, err := json.Marshal(joinFixture(intentID, state, scope, choices, policy, nil))
				return cli.Reply{Code: code, Data: raw}, err
			}
			polled := make(chan struct{})
			polls := 0
			s := supervisor{local: local, conversation: conversation, second: 5 * time.Millisecond,
				peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: io.Discard},
				client: wakeTestClient{
					join: func(ref string, scope *cli.JoinScope) (cli.Reply, error) {
						if ref != conversation {
							t.Error("join changed the conversation")
						}
						if scope == nil {
							return reply(contract.CodeOK, "available", nil, menu, nil)
						}
						if outcome != "accepted" || scope.Project != "example" || scope.Role != "worker" {
							t.Errorf("unexpected scoped join: %+v", scope)
						}
						return reply(contract.CodeOK, "awaiting_acknowledgement", scopeFixture, nil, policy)
					},
					call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
						var body map[string]any
						if req.Operation != "session.join" || req.Conversation != conversation ||
							json.Unmarshal(req.Body, &body) != nil || body["from_intent"] != intentID || body["choice"] != nil {
							t.Error("poll is not pinned to the waiting intent")
						}
						polls++
						if polls <= 2 {
							return reply(contract.CodeChoiceRequired, "offered", scopeFixture, offer, nil)
						}
						switch outcome {
						case "accepted":
							return reply(contract.CodeChoiceRequired, "awaiting_acknowledgement", scopeFixture, nil, nil)
						case "declined":
							if polls == 3 {
								return reply(contract.CodeOK, "available", nil, menu, nil)
							}
						case "cancelled":
							return reply(contract.CodeChoiceRequired, "cancelled", nil, nil, nil)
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
				_, reply, _, _ := s.join(ctx, cli.Conversation{})
				code = reply.Code
			}()
			t.Cleanup(func() {
				cancel()
				<-done
			})
			next := func() string {
				t.Helper()
				select {
				case line := <-s.peer.out:
					close(line.written)
					return line.message.Params.(map[string]any)["content"].(string)
				case <-time.After(time.Second):
					t.Fatal("no attach notification")
				}
				return ""
			}
			if _, commands, _ := strings.Cut(next(), "\n"); commands != choiceCommand {
				t.Fatal("waiting menu changed its command")
			}
			if _, commands, _ := strings.Cut(next(), "\n"); commands != accept+"\n"+decline {
				t.Fatalf("offer changed its commands: %q", commands)
			}
			switch outcome {
			case "accepted":
				if !strings.Contains(next(), instructionsText) {
					t.Fatal("accepting the offer did not show the policy")
				}
				cancel()
			case "declined":
				if _, commands, _ := strings.Cut(next(), "\n"); commands != choiceCommand {
					t.Fatal("declining the offer did not restore the menu")
				}
				fallthrough
			case "context cancelled":
				awaitSignal(t, polled)
				cancel()
			}
			select {
			case <-done:
				if code != "" {
					t.Fatalf("attach exited with %s", code)
				}
			case <-time.After(time.Second):
				t.Fatal("attach kept polling after cancellation")
			}
		})
	}
}

func TestFirstJoinResumesAfterInterleavedPoll(t *testing.T) {
	const budget = 10 * time.Second
	f, _ := joinBusWithResponseTimeout(t, int(budget/time.Second)+5)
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
	p := startPeer(t, 125*time.Millisecond)
	p.handshake()
	menu := p.next()
	if menu.Params.Meta["intent"] != intentID || !strings.Contains(menu.Params.Content, choiceCommand) {
		t.Fatal("attach did not show the join menu")
	}
	client := cli.NewClient(f.local, nil)
	ctx, cancel := context.WithTimeout(t.Context(), budget)
	defer cancel()
	reread, err := client.Join(ctx, conversation, nil)
	must(t, err)
	if reread.Code != contract.CodeOK {
		t.Fatalf("CLI reread returned %s", reread.Code)
	}
	done := make(chan struct{})
	t.Cleanup(func() {
		releaseOnce()
		awaitSignal(t, done)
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
	instructions := p.nextWithContext(ctx)
	if instructions.Method != "notifications/claude/channel" || instructions.Params.Meta["intent"] != scopedIntent ||
		!strings.Contains(instructions.Params.Content, instructionsText) {
		t.Fatal("interleaved poll did not lead to scoped join instructions")
	}
	assertScopedJoinResume(t, f)
	p.input.Close()
	p.finish(0, f)
}

func assertScopedJoinResume(t *testing.T, f *fakeBus) {
	t.Helper()
	var firstScoped busRequest
	found := false
	for _, req := range f.requestsFor("session.join", "") {
		if !found {
			if req.Body["project"] == "example" && req.Body["from_intent"] == intentID {
				firstScoped = req
				found = true
			}
			continue
		}
		if req.Body["project"] == nil && req.Body["from_intent"] != nil {
			continue
		}
		hash, _ := firstScoped.Body["bearer_sha256"].(string)
		if req.Body["project"] != "example" || req.Body["from_intent"] != nil ||
			hash == "" || req.Body["bearer_sha256"] != hash || req.Bearer != baseBearer ||
			req.Key == firstScoped.Key || req.Key == "" {
			t.Fatal("resume did not reuse the pending secret with a fresh retry key and no menu reference")
		}
		return
	}
	t.Fatal("did not see a scoped join from the menu followed by a scoped resume")
}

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
	var scopedArrived atomic.Bool
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		switch req.Operation {
		case "session.join":
			if req.Body["project"] == "example" {
				scopedArrived.Store(true)
				f.reply(w, req, contract.CodeOK, joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture, []object{}, policy, nil))
			} else if req.Body["project"] == nil && req.Body["from_intent"] != nil && scopedArrived.Load() {
				f.reply(w, req, contract.CodeChoiceRequired, object{
					"intent": intentFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture),
					"choices": []object{
						{"number": 1, "label": "Read the presented instructions", "command": scopedJoinCommand, "approver": "agent"},
						{"number": 2, "label": "Acknowledge the presented instructions", "command": "agent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + digest, "approver": "agent"},
					},
				})
			} else {
				f.reply(w, req, contract.CodeOK, joinFixture(intentID, "available", nil,
					[]object{
						{"number": 1, "label": "Choose worker", "command": choiceCommand, "approver": "agent"},
						{"number": 2, "label": "Wait to be assigned", "command": nil, "approver": "agent"},
					}, nil, nil))
			}
		case "governance.acknowledge":
			f.reply(w, req, contract.CodeOK, object{"intent": intentFixture(scopedIntent, "joined", scopeFixture),
				"session": sessionFixture(), "acknowledgement": object{"state": "current", "digest": digest, "acknowledged_at": wireTime}})
		default:
			f.normal(w, r, req)
		}
	})
	return f, policy
}

func TestFirstJoinAndResume(t *testing.T) {
	f, _ := joinBus(t)
	p := startPeer(t, 125*time.Millisecond)
	p.handshake()
	menu := p.next()
	_, choices, _ := strings.Cut(menu.Params.Content, "\n")
	if menu.Method != "notifications/claude/channel" || choices != choiceCommand ||
		!reflect.DeepEqual(menu.Params.Meta, object{"intent": intentID}) {
		t.Fatal("menu omitted the scoped command or changed its shape")
	}
	req := f.requestsFor("session.join", "")[0]
	if req.Bearer != baseBearer || req.Body["project"] != nil || req.Body["bearer_sha256"] == nil {
		t.Fatal("first join used incorrect scope or credentials")
	}
	client := cli.NewClient(f.local, nil)
	reply, err := client.Join(t.Context(), conversation, nil)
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
	assertScopedJoinResume(t, f)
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
			p := startPeer(t, 40*time.Millisecond)
			p.handshake()
			if !strings.Contains(p.finish(2, f), "agent-bus: "+string(tc.code)+"\n") {
				t.Fatal("exit diagnostic did not name the refusal code")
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
			f.policy(2, 4)
			var refreshes atomic.Int32
			f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
				switch req.Operation {
				case "session.refresh":
					expireAt := int32(1)
					if duringLive {
						expireAt = 2
					}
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
			p := startPeer(t, 75*time.Millisecond)
			p.handshake()
			var previous string
			if duringLive {
				previous = confirmation(t, p.next())
			}
			if confirmation(t, p.next()) == previous {
				t.Fatal("continuity did not request fresh confirmation")
			}
			rejoin := f.await("session.join", "", 1, time.Second)[0]
			if rejoin.Bearer != sessionBearer || rejoin.Body["project"] != "example" || rejoin.Body["role"] != "worker" {
				t.Fatal("continuity did not use the session bearer and its scope")
			}
			after := f.await("session.refresh", "", int(refreshes.Load())+1, time.Second)
			req := after[len(after)-1]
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
			p := startPeer(t, 75*time.Millisecond)
			p.handshake()
			if replayOK {
				confirmation(t, p.next())
				refresh := f.await("session.refresh", "", 1, time.Second)[0]
				if refresh.Bearer == sessionBearer || refresh.Bearer == baseBearer {
					t.Fatal("refresh did not use the promoted bearer")
				}
				p.input.Close()
				p.finish(0, f)
			} else if got := p.finish(2, f); !strings.Contains(got, "unauthenticated\n") {
				t.Fatal("refused replay did not report its code")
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
	p := startPeer(t, 60*time.Millisecond)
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

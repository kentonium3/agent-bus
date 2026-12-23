package wake

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

func TestAttachPolicyWait(t *testing.T) {
	t.Run("expiry", testPolicyWaitOnExpiry)
	t.Run("startup_replay", testPolicyWaitOnStartupReplay)
}

func policyWaitFixture(policyDigest string) object {
	policy := object{"digest": policyDigest, "policy": object{"schema_version": 1, "project": "example",
		"expiry": policyFixture(2, 4), "role": object{"role": "worker", "instructions": instructionsText,
			"limit": 2, "capacity": 1, "needs_approval": false, "grants": []string{"observe", "wake"}}}}
	// The reply carries the acknowledge choice: attach shows the bus's command and never builds one (D109, K-11).
	choices := []object{{"number": 1, "label": "Acknowledge the presented instructions", "approver": "agent",
		"command": "agent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + policyDigest}}
	return joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture, choices, policy, nil)
}

func testPolicyWaitOnExpiry(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	standing := object{"scope": "project", "state": "current", "digest": digest, "acknowledged_at": wireTime}
	waiting := policyWaitFixture(digest)
	rotated := sessionFixture()
	rotated["incarnation"] = 2
	type savedReceipt struct {
		request busRequest
		result  contract.Result
	}
	receipts := make(map[string]savedReceipt)
	var mu sync.Mutex
	var acknowledged, joined bool
	var candidateHash string
	liveRefresh := make(chan struct{}, 1)
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Operation == "message.read" {
			<-r.Context().Done()
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if saved, ok := receipts[req.Key]; ok {
			if req.Operation != saved.request.Operation || req.Bearer != saved.request.Bearer ||
				!reflect.DeepEqual(req.Body, saved.request.Body) {
				t.Error("replay changed the recorded request")
				w.WriteHeader(400)
				return
			}
			result := saved.result
			result.Replayed = true
			f.receipt(w, req, result)
			return
		}
		result := contract.Result{Code: contract.CodeOK}
		switch req.Operation {
		case "session.refresh":
			if !joined && req.Bearer == sessionBearer {
				f.reply(w, req, contract.CodeSessionExpired, nil)
				return
			}
			hash := sha256.Sum256([]byte(req.Bearer))
			if !joined || hex.EncodeToString(hash[:]) != candidateHash {
				t.Error("live refresh did not authenticate with the rotated candidate")
				f.reply(w, req, contract.CodeUnauthenticated, nil)
				return
			}
			f.reply(w, req, contract.CodeOK, object{"session": rotated, "expiry": policyFixture(f.heartbeat, f.observation)})
			select {
			case liveRefresh <- struct{}{}:
			default:
			}
			return
		case "session.join":
			hash, _ := req.Body["bearer_sha256"].(string)
			if req.Bearer != sessionBearer || !policyDigest.MatchString(hash) ||
				req.Body["conversation_ref"] != conversation || req.Body["project"] != "example" || req.Body["role"] != "worker" {
				t.Error("continuity join did not carry the predecessor and its scope")
				w.WriteHeader(400)
				return
			}
			if candidateHash == "" {
				candidateHash = hash
			}
			if hash != candidateHash {
				t.Error("continuity join discarded the candidate")
				w.WriteHeader(400)
				return
			}
			if acknowledged {
				joined = true
				result.Data = joinFixture(scopedIntent, "joined", scopeFixture, []object{}, nil, rotated)
			} else {
				result.Data = waiting
			}
		case "governance.acknowledge":
			if req.Bearer != baseBearer || req.Body["intent"] != scopedIntent || req.Body["digest"] != digest ||
				candidateHash == "" || joined || acknowledged {
				t.Error("acknowledgement did not use the base and the waiting intent")
				w.WriteHeader(400)
				return
			}
			acknowledged, result.Data = true, standing
		default:
			t.Error("unexpected operation", req.Operation)
			w.WriteHeader(400)
			return
		}
		if req.Key == "" {
			t.Error("missing idempotency key")
			w.WriteHeader(400)
			return
		}
		receipts[req.Key] = savedReceipt{req, result}
		f.receipt(w, req, result)
	})

	peer := f.startPeer(t, 40*time.Millisecond)
	peer.handshake()
	notice := peer.next()
	want := "agent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + digest
	if notice.Method != launcher.ClaudeChannelMethod || notice.Params.Content != fixtureInstructionsPrompt ||
		len(notice.Params.Meta) != 2 || notice.Params.Meta["intent"] != scopedIntent || notice.Params.Meta["digest"] != digest {
		t.Fatal("unexpected MCP instructions notification")
	}
	// The third fresh request starts only after the first two polls finish.
	f.await("session.join", "", 4)
	if len(f.requestsFor("session.refresh", "")) != 1 {
		t.Fatal("expiry did not start continuity after the failed refresh")
	}

	var stdout, stderr bytes.Buffer
	args := append(strings.Fields(want)[1:], "--json")
	if exit := cli.Main(args, nil, &stdout, &stderr); exit != 0 {
		t.Fatalf("displayed command returned exit %d\nenvelope: %s\nstderr: %q", exit, stdout.String(), stderr.String())
	}
	var envelope map[string]any
	must(t, json.Unmarshal(stdout.Bytes(), &envelope))
	must(t, f.schemas["cli.governance.acknowledge"].Validate(envelope))
	_, replayed := envelope["replayed"]
	if envelope["code"] != "ok" || replayed || !reflect.DeepEqual(envelope["data"], standing) {
		t.Fatalf("displayed command did not return the standing receipt\nenvelope: %s\nstderr: %q", stdout.String(), stderr.String())
	}

	confirmation(t, peer.next())
	ctx, cancel := peer.outputContext(1, 0)
	defer cancel()
	awaitEvent(t, ctx, liveRefresh, "refresh of original session with the candidate")
	peer.input.Close()
	log := peer.finish(0, f)
	if strings.Count(log, want) != 1 || strings.Count(peer.stdout.String(), "your instructions as worker in example are quoted below") != 1 {
		t.Fatal("attach did not show the policy and exact command once")
	}
	state, err := f.local.ReadConversation(conversation)
	must(t, err)
	if state.Session != sessionID {
		t.Fatal("attach did not keep the original session id")
	}
	var writes []busRequest
	for _, req := range f.snapshot() {
		if req.Operation == "session.join" || req.Operation == "governance.acknowledge" {
			writes = append(writes, req)
		}
	}
	fresh := make(map[string]bool)
	acks := 0
	for _, req := range writes[1:] {
		if req.Operation == "governance.acknowledge" {
			acks++
			continue
		}
		if req.Bearer != sessionBearer || req.Body["bearer_sha256"] != writes[0].Body["bearer_sha256"] ||
			req.Key == writes[0].Key || fresh[req.Key] {
			t.Fatal("continuity recovery changed the bearer or candidate, or reused a waiting key")
		}
		fresh[req.Key] = true
	}
	if acks != 1 || writes[len(writes)-1].Operation != "session.join" {
		t.Fatal("continuity did not join after exactly one acknowledgement")
	}
}

// Seed a lost join response before starting the listener. Only the attach
// under test can settle that attempt, rotate the bearer and wake the delivery.
func testPolicyWaitOnStartupReplay(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	savedDigest, currentDigest := digest, strings.Repeat("b", 64)
	waiting := policyWaitFixture(savedDigest)
	rotated := sessionFixture()
	rotated["incarnation"] = 2
	inspect := "agent-bus governance inspect --conversation " + conversation
	var refreshed sync.Once
	liveRefresh := make(chan struct{})
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		joins := f.requestsFor("session.join", "")
		switch req.Operation {
		case "session.join":
			switch len(joins) {
			case 1:
				dropReply(t, w)
			case 2:
				if req.Key == "" || req.Key != joins[0].Key || req.Bearer != joins[0].Bearer ||
					!reflect.DeepEqual(req.Body, joins[0].Body) {
					t.Error("replay changed the saved join")
				}
				f.receipt(w, req, contract.Result{Code: contract.CodeOK, Data: waiting, Replayed: true})
			case 3:
				if req.Key == "" || req.Key == joins[0].Key || req.Bearer != sessionBearer ||
					req.Body["bearer_sha256"] != joins[0].Body["bearer_sha256"] {
					t.Error("fresh join lost the predecessor or candidate, or reused the saved key")
				}
				joined := joinFixture(scopedIntent, "joined", scopeFixture, []object{}, nil, rotated)
				joined["expiry"] = policyFixture(2, 4)
				f.reply(w, req, contract.CodeOK, joined)
			default:
				t.Error("unexpected extra join")
				f.reply(w, req, contract.CodeNotMember, nil)
			}
		case "session.refresh":
			if len(joins) == 2 && req.Bearer == sessionBearer {
				f.reply(w, req, contract.CodeSessionExpired, nil)
				return
			}
			hash := sha256.Sum256([]byte(req.Bearer))
			if len(joins) != 3 || req.Bearer == sessionBearer || hex.EncodeToString(hash[:]) != joins[0].Body["bearer_sha256"] {
				t.Error("live refresh did not use the promoted bearer")
				f.reply(w, req, contract.CodeUnauthenticated, nil)
				return
			}
			f.reply(w, req, contract.CodeOK, object{"session": rotated, "expiry": policyFixture(2, 4)})
			refreshed.Do(func() { close(liveRefresh) })
		case "message.read":
			select {
			case <-liveRefresh:
			case <-r.Context().Done():
				return
			}
			result := contract.Result{Code: contract.CodeOK, Data: object{"cursor": 0, "more": false,
				"items": []object{itemFixture(deliveryID, "pending", 1)}}}
			// The seat previously acknowledged A. A fresh join on B leaves that standing stale.
			if savedDigest != currentDigest {
				result.Warnings = []contract.Warning{{Code: contract.WarnAcknowledgementStale, Command: inspect}}
			}
			f.receipt(w, req, result)
		case "session.status":
			if req.Query.Get("project") != "example" || req.Query.Get("session") != sessionID {
				t.Error("stale scope lookup did not name the original session")
			}
			data := object{"sessions": []object{rotated}, "stale_acknowledgements": []object{{"scope": "project", "next_step": inspect}}}
			f.receipt(w, req, contract.Result{Code: contract.CodeOK, Data: data,
				Scope: &contract.Scope{Origin: "https://bus.example.test", Project: "example", Session: sessionID}})
		default:
			f.normal(w, r, req)
		}
	})

	reply, err := cli.NewClient(f.local, nil).AttachRejoin(t.Context(), conversation)
	must(t, err)
	if reply.Code != contract.CodeOutcomeUnknown {
		t.Fatalf("dropped waiting reply returned %s", reply.Code)
	}
	peer := f.startPeer(t, 40*time.Millisecond)
	peer.handshake()
	first := peer.next()
	if first.Params.Meta["digest"] == savedDigest {
		t.Fatal("attach presented the saved digest before resuming the session")
	}
	confirmation(t, first)
	ctx, cancel := peer.outputContext(1, 2*f.second)
	defer cancel()
	awaitEvent(t, ctx, liveRefresh, "refresh of original session with the promoted bearer")
	hint := peer.next()
	want := "agent-bus: new deliveries are pending; run agent-bus message read --conversation " + conversation + "\n" +
		contract.Message(contract.WarnAcknowledgementStale) + "\n" + inspect
	if hint.Method != launcher.ClaudeChannelMethod || hint.Params.Content != want || !reflect.DeepEqual(hint.Params.Meta, object{"deliveries": deliveryID}) {
		t.Fatalf("unexpected stale delivery reminder: %q %v", hint.Params.Content, hint.Params.Meta)
	}
	peer.input.Close()
	log := peer.finish(0, f)
	if strings.Contains(log, savedDigest) || strings.Contains(peer.stdout.String(), savedDigest) {
		t.Fatal("saved digest reached diagnostics or MCP output")
	}
	state, err := f.local.ReadConversation(conversation)
	must(t, err)
	if state.Session != sessionID || state.Pending {
		t.Fatal("resume did not keep the original session and promote its candidate")
	}
	var lifecycle []string
	for _, req := range f.snapshot() {
		if req.Operation == "governance.acknowledge" {
			t.Fatal("resume attempted to acknowledge policy")
		}
		body, err := json.Marshal(req.Body)
		must(t, err)
		if bytes.Contains(body, []byte(savedDigest)) || strings.Contains(req.Query.Encode(), savedDigest) {
			t.Fatal("saved digest reached a request")
		}
		if req.Operation == "session.join" || req.Operation == "session.refresh" {
			lifecycle = append(lifecycle, req.Operation)
		}
	}
	wantOrder := []string{"session.join", "session.join", "session.refresh", "session.join", "session.refresh"}
	if len(lifecycle) < len(wantOrder) || !reflect.DeepEqual(lifecycle[:len(wantOrder)], wantOrder) {
		t.Fatalf("join and refresh order %v, want prefix %v", lifecycle, wantOrder)
	}
}

type continuityTestClient struct {
	wakeTestClient
	recover, rejoin, replay call
	bind                    func(context.Context, string) (context.Context, error)
}

func (c continuityTestClient) BindSession(ctx context.Context, _ string, id string) (context.Context, error) {
	return c.bind(ctx, id)
}

func (c continuityTestClient) AttachRecover(ctx context.Context, _ string) (cli.Reply, error) {
	return c.recover(ctx)
}

func (c continuityTestClient) AttachRejoin(ctx context.Context, _ string) (cli.Reply, error) {
	return c.rejoin(ctx)
}

func (c continuityTestClient) ReplayAttempt(ctx context.Context, _ string) (cli.Reply, error) {
	return c.replay(ctx)
}

func continuityWaiting(t *testing.T, deadline time.Time, digest string) cli.Reply {
	t.Helper()
	policy := object{"digest": digest, "policy": object{"project": "example",
		"role": object{"role": "worker", "instructions": instructionsText}}}
	// The bus returns the acknowledgement choice; wake prints its command.
	choices := acknowledgementFixture(scopedIntent)
	choices[0]["command"] = "agent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + digest
	data := joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture, choices, policy, nil)
	data["intent"].(object)["deadline"] = contract.FormatTime(deadline)
	return continuityReply(t, contract.CodeOK, data)
}

func continuityReply(t *testing.T, code contract.Code, data object) cli.Reply {
	t.Helper()
	reply, err := fakeJoinReply(code, data)
	must(t, err)
	reply.Operation, reply.Status = "session.join", contract.Status(code)
	return reply
}

// Only a settled replay warrants another rejoin. A refusal ends the run, and
// a fresh wait presents its own policy even when a saved wait preceded it.
func TestContinuitySavedWait(t *testing.T) {
	for _, tc := range []struct {
		name    string
		rejoins int
		code    contract.Code
	}{
		{"loop_replay", 2, ""},
		{"startup_then_live_wait", 2, ""},
		{"rejoin_expired", 1, contract.CodeSessionExpired},
		{"invalid_replay", 1, contract.CodeResponseInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local, config, _ := startLocal(t)
			makeOwnerDirs(t, config)
			writeBusBearers(t, config, "https://bus.example.test", nil, true)
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
				defer cancel()
				deadline := time.Now().Add(time.Minute)
				currentDigest := strings.Repeat("b", 64)
				saved := continuityWaiting(t, deadline, digest)
				saved.Replayed = true
				joined := continuityReply(t, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, sessionFixture()))
				var rejoins, refreshes int
				type boundSession struct{}
				client := continuityTestClient{
					bind: func(ctx context.Context, id string) (context.Context, error) {
						return context.WithValue(ctx, boundSession{}, id), nil
					},
					recover: func(context.Context) (cli.Reply, error) {
						if tc.name == "startup_then_live_wait" {
							return saved, nil
						}
						return cli.Reply{}, nil
					},
					rejoin: func(context.Context) (cli.Reply, error) {
						rejoins++
						if rejoins > tc.rejoins {
							t.Error("unexpected extra rejoin")
							return cli.Reply{Code: contract.CodeNotMember}, nil
						}
						if rejoins == 2 {
							return joined, nil
						}
						switch tc.name {
						case "rejoin_expired":
							return cli.Reply{Code: contract.CodeSessionExpired}, nil
						case "invalid_replay":
							invalid := continuityWaiting(t, deadline, "invalid")
							invalid.Replayed = true
							return invalid, nil
						case "startup_then_live_wait":
							return continuityWaiting(t, deadline, currentDigest), nil
						default:
							return saved, nil
						}
					},
					wakeTestClient: wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
						raw, err := json.Marshal(req)
						if err != nil || bytes.Contains(raw, []byte(digest)) {
							t.Error("request could not be checked or carried the saved digest")
						}
						switch req.Operation {
						case "session.refresh":
							if ctx.Value(boundSession{}) != sessionID {
								t.Error("refresh did not use the original session")
							}
							refreshes++
							if refreshes == 1 {
								return cli.Reply{Code: contract.CodeSessionExpired}, nil
							}
							return cli.Reply{Code: contract.CodeOK, Data: joined.Data}, nil
						case "message.read":
							<-ctx.Done()
							return cli.Reply{}, ctx.Err()
						default:
							t.Errorf("unexpected request %s", req.Operation)
							return cli.Reply{Code: contract.CodeInternalError}, nil
						}
					}},
				}
				var stderr, stdout bytes.Buffer
				s := supervisor{local: local, client: client, conversation: conversation, second: time.Second,
					peer: mcpPeer{out: make(chan outputLine)}, log: &diagnostic{out: &stderr}}
				// heartbeat calls onRefresh again after it receives a successful reply.
				var liveRefresh bool
				s.onRefresh = func(time.Time) {
					if refreshes == 2 {
						liveRefresh = true
						cancel()
					}
				}
				writer := startWorker(ctx, func(ctx context.Context) { s.peer.write(ctx, &stdout, func(int) { cancel() }) })
				code := s.run(ctx).code
				writer.stop()
				if code != tc.code || rejoins != tc.rejoins || liveRefresh != (tc.code == "") {
					t.Fatalf("code %q, rejoins %d, completed live refresh %t; want %q, %d, %t",
						code, rejoins, liveRefresh, tc.code, tc.rejoins, tc.code == "")
				}
				if strings.Contains(stderr.String(), digest) || strings.Contains(stdout.String(), digest) {
					t.Fatal("saved digest escaped to diagnostics or MCP output")
				}
				if tc.name == "startup_then_live_wait" {
					var notice peerMessage
					must(t, json.NewDecoder(&stdout).Decode(&notice))
					if notice.Method != launcher.ClaudeChannelMethod || notice.Params.Content != fixtureInstructionsPrompt ||
						!reflect.DeepEqual(notice.Params.Meta, object{"intent": scopedIntent, "digest": currentDigest}) {
						t.Fatal("live policy notice did not carry the current instructions and digest")
					}
					command := "agent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + currentDigest
					if strings.Count(stderr.String(), command) != 1 {
						t.Fatal("live acknowledge command was not printed exactly once")
					}
				}
			})
		})
	}
}

func TestContinuityTerminalOutcomes(t *testing.T) {
	for _, test := range []struct {
		name, diagnostic string
		want             contract.Code
		warm             bool
	}{
		{"deadline_cold", "expired", contract.CodeSessionExpired, false},
		{"deadline_warm", "expired", contract.CodeSessionExpired, true},
		{"deadline_before_retry", "expired", contract.CodeSessionExpired, false},
		{"server_expiry", "expired", contract.CodeSessionExpired, false},
		{"cancelled", "cancelled", contract.CodeStateConflict, false},
		{"fresh_wrong_intent", "replaced", contract.CodeNotMember, false},
		{"replayed_wrong_intent", "replaced", contract.CodeNotMember, false},
		{"wrong_session", "replaced", contract.CodeNotMember, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			local, config, state := startLocal(t)
			makeOwnerDirs(t, config)
			writeBusBearers(t, config, "https://bus.example.test", nil, true)
			if test.warm {
				(&fakeBus{t: t, state: state}).policy(30, 30)
			}
			synctest.Test(t, func(t *testing.T) {
				clock := wakeTestClock{start: time.Now(), second: time.Second}
				deadline := clock.start.Add(time.Second)
				if test.name == "replayed_wrong_intent" {
					deadline = clock.start.Add(90 * time.Second)
				}
				waiting := continuityWaiting(t, deadline, digest)
				ctx, cancel := context.WithTimeout(t.Context(), 2*(deadline.Sub(clock.start))+time.Second)
				defer cancel()
				var log bytes.Buffer
				var pollAt, cancelledAt time.Time
				binds, replays := 0, 0
				newIntent := continuityReply(t, contract.CodeOK, joinFixture(intentID, "joined", scopeFixture, nil, nil, sessionFixture()))
				client := continuityTestClient{
					bind: func(ctx context.Context, _ string) (context.Context, error) {
						binds++
						return ctx, nil
					},
					recover: func(context.Context) (cli.Reply, error) { return waiting, nil },
					rejoin: func(ctx context.Context) (cli.Reply, error) {
						pollAt = clock.Now()
						switch test.name {
						case "deadline_cold", "deadline_warm":
							<-ctx.Done()
							cancelledAt = clock.Now()
							return cli.Reply{}, ctx.Err()
						case "server_expiry":
							return continuityReply(t, contract.CodeStateConflict, object{"intent": intentFixture(scopedIntent, "expired", scopeFixture)}), nil
						case "cancelled":
							return continuityReply(t, contract.CodeStateConflict, object{"intent": intentFixture(scopedIntent, "cancelled", scopeFixture)}), nil
						case "fresh_wrong_intent":
							return newIntent, nil
						case "replayed_wrong_intent", "deadline_before_retry":
							return cli.Reply{Code: contract.CodeOutcomeUnknown, Attempt: json.RawMessage(`"retained12"`)}, nil
						case "wrong_session":
							session := sessionFixture()
							session["id"] = "s-" + strings.Repeat("2", 26)
							return continuityReply(t, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, session)), nil
						}
						panic("unknown test case")
					},
					replay: func(context.Context) (cli.Reply, error) {
						replays++
						return newIntent, nil
					},
				}
				s := supervisor{local: local, client: client, conversation: conversation, second: clock.second,
					now: clock.Now, log: &diagnostic{out: &log}, peer: mcpPeer{out: make(chan outputLine)}}
				writerDone := make(chan struct{})
				go func() {
					defer close(writerDone)
					s.peer.write(ctx, io.Discard, func(int) { cancel() })
				}()
				code := s.run(ctx).code
				if code != test.want || binds != 1 || !strings.Contains(log.String(), test.diagnostic) ||
					strings.Count(log.String(), "agent-bus governance acknowledge --conversation ") != 2 {
					t.Fatalf("code %s, binds %d, diagnostics %s", code, binds, log.String())
				}
				if strings.HasPrefix(test.name, "deadline") {
					if !pollAt.Equal(clock.start.Add(500*time.Millisecond)) || !clock.Now().Equal(deadline) || replays != 0 {
						t.Fatalf("poll at %v, exit at %v, deadline %v, replays %d", pollAt, clock.Now(), deadline, replays)
					}
					if test.name != "deadline_before_retry" && !cancelledAt.Equal(deadline) {
						t.Fatalf("in-flight poll cancelled at %v, deadline %v", cancelledAt, deadline)
					}
				}
				if test.name == "replayed_wrong_intent" && replays != 1 {
					t.Fatalf("got %d retained replays, want one", replays)
				}
				cancel()
				<-writerDone
			})
		})
	}
}

func TestContinuityResumesOnOriginalBinding(t *testing.T) {
	for _, trigger := range []string{"startup", "refresh_expiry", "republished"} {
		t.Run(trigger, func(t *testing.T) {
			local, config, _ := startLocal(t)
			makeOwnerDirs(t, config)
			writeBusBearers(t, config, "https://bus.example.test", nil, true)
			synctest.Test(t, func(t *testing.T) {
				clock := wakeTestClock{start: time.Now(), second: time.Second}
				deadline := clock.start.Add(16 * time.Second)
				waiting := continuityWaiting(t, deadline, digest)
				newDigest := strings.Repeat("b", 64)
				republishedDeadline := deadline.Add(time.Minute)
				newPolicy := continuityWaiting(t, republishedDeadline, newDigest)
				joined := continuityReply(t, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, sessionFixture()))
				ctx, cancel := context.WithDeadline(t.Context(), republishedDeadline)
				defer cancel()
				type boundKey struct{}
				binds, rejoins := 0, 0
				var polls []time.Duration
				liveRead := make(chan struct{})
				client := continuityTestClient{
					bind: func(parent context.Context, id string) (context.Context, error) {
						if parent != ctx || id != sessionID {
							t.Error("BindSession did not use the parent context and original session")
						}
						binds++
						return context.WithValue(parent, boundKey{}, binds), nil
					},
					recover: func(context.Context) (cli.Reply, error) {
						if trigger == "refresh_expiry" {
							return cli.Reply{}, nil
						}
						return waiting, nil
					},
					rejoin: func(ctx context.Context) (cli.Reply, error) {
						if ctx.Value(boundKey{}) != 1 {
							t.Error("continuity did not poll with the original binding")
						}
						rejoins++
						if trigger == "refresh_expiry" && rejoins == 1 {
							return waiting, nil
						}
						polls = append(polls, clock.Now().Sub(clock.start))
						switch len(polls) {
						case 1, 2:
							return waiting, nil
						case 3:
							if trigger == "republished" {
								return newPolicy, nil
							}
						case 4:
							return newPolicy, nil
						}
						return joined, nil
					},
					wakeTestClient: wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
						switch req.Operation {
						case "session.refresh":
							if ctx.Value(boundKey{}) == 1 && trigger == "refresh_expiry" {
								return cli.Reply{Code: contract.CodeSessionExpired}, nil
							}
							if ctx.Value(boundKey{}) != 2 {
								t.Error("refresh did not use the rebound session")
							}
							return cli.Reply{Code: contract.CodeOK, Data: json.RawMessage(`{"session":{"id":"` + sessionID + `"}}`)}, nil
						case "message.read":
							if ctx.Value(boundKey{}) != 2 {
								t.Error("live read did not use the rebound session")
							}
							close(liveRead)
							<-ctx.Done()
							return cli.Reply{}, ctx.Err()
						}
						t.Errorf("unexpected live request %s", req.Operation)
						return cli.Reply{}, nil
					}},
				}
				var stderr bytes.Buffer
				recorder := &acknowledgeRecorder{entered: make(chan string, 1), release: make(chan struct{})}
				s := supervisor{local: local, client: client, conversation: conversation, second: clock.second, now: clock.Now,
					log:  &diagnostic{out: &stderr},
					peer: mcpPeer{out: make(chan outputLine), tools: &channelTools{client: recorder, conversation: conversation}}}
				done := make(chan contract.Code, 1)
				go func() { done <- s.run(ctx).code }()
				var digests []string
				for {
					select {
					case line := <-s.peer.out:
						meta := line.message.Params.(object)["meta"].(map[string]string)
						close(line.written)
						if nonce, confirmed := meta["channel_nonce"]; confirmed {
							if !nonceForm.MatchString(nonce) {
								t.Fatal("live challenge has an invalid nonce")
							}
							synctest.Wait()
							select {
							case <-liveRead:
							default:
								t.Fatal("attach sent a challenge without starting the live poll")
							}
							cancel()
							if code := <-done; code != "" {
								t.Fatalf("resumed attach ended with %s", code)
							}
							wantDigests := []string{digest}
							wantPolls := []time.Duration{4 * time.Second, 7 * time.Second, 9250 * time.Millisecond}
							if trigger == "republished" {
								wantDigests = append(wantDigests, newDigest)
								wantPolls = append(wantPolls, 10937500*time.Microsecond, 12203125*time.Microsecond)
							}
							if !reflect.DeepEqual(digests, wantDigests) || !reflect.DeepEqual(polls, wantPolls) || binds != 2 {
								t.Fatalf("digests %v, polls %v, binds %d", digests, polls, binds)
							}
							for _, displayed := range wantDigests {
								command := "agent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + displayed
								if strings.Count(stderr.String(), command) != 1 {
									t.Fatalf("expected command exactly once, got %s", stderr.String())
								}
							}
							return
						}
						got := meta["digest"]
						if len(meta) != 2 || meta["intent"] != scopedIntent || got == "" {
							t.Fatalf("unexpected continuity metadata %v", meta)
						}
						digests = append(digests, got)
						args := object{"intent": scopedIntent, "digest": got, "channel_nonce": strings.Repeat("a", 43)}
						synctest.Wait()
						s.peer.tools.mu.Lock()
						presentation := s.peer.tools.presentation
						s.peer.tools.mu.Unlock()
						if presentation != nil {
							t.Fatal("continuity armed an MCP acknowledge presentation")
						}
						assertToolResult(t, invokeTool(ctx, s.peer, acknowledgeTool, args), contract.CodeForbidden)
						if recorder.count.Load() != 0 {
							t.Fatal("continuity acknowledge reached the MCP write path")
						}
					case code := <-done:
						t.Fatalf("attach ended with %s before the live challenge", code)
					}
				}
			})
		})
	}
}

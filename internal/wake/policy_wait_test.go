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

type policyWaitOutput struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (o *policyWaitOutput) Write(data []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buffer.Write(data)
}

func runPolicyWait(t *testing.T) string {
	t.Helper()
	in, input := io.Pipe()
	t.Cleanup(func() {
		input.Close()
		in.Close()
	})
	// Record MCP and diagnostics in one transcript to check their write order.
	var output policyWaitOutput
	exit := make(chan int, 1)
	go func() {
		exit <- attach([]string{"attach", "--conversation", conversation}, in, &output, &output, 40*time.Millisecond)
	}()
	p := testPeer{t: t, input: input}
	p.send(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	p.send(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	select {
	case code := <-exit:
		if code != 2 {
			t.Fatalf("attach exit %d, want 2", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("attach did not exit promptly")
	}
	return output.buffer.String()
}

func TestAttachPolicyWait(t *testing.T) {
	for _, trigger := range []string{"expiry", "startup_replay"} {
		t.Run(trigger, func(t *testing.T) {
			f := startBus(t, true)
			f.policy(2, 4)
			dropWait := trigger == "startup_replay"
			standing := object{"scope": "project", "state": "current", "digest": digest, "acknowledged_at": wireTime}
			policy := object{"digest": digest, "policy": object{"schema_version": 1, "project": "example",
				"expiry": policyFixture(2, 4), "role": object{"role": "worker", "instructions": instructionsText,
					"limit": 2, "capacity": 1, "needs_approval": false, "grants": []string{"observe", "wake"}}}}
			waiting := joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture, []object{}, policy, nil)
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
					f.reply(w, req, contract.CodeOK, object{"session": rotated})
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
				if dropWait && req.Operation == "session.join" {
					dropWait = false
					dropReply(t, w)
					return
				}
				f.receipt(w, req, result)
			})

			if trigger == "startup_replay" {
				reply, err := cli.NewClient(f.local, nil).AttachRejoin(t.Context(), conversation)
				must(t, err)
				if reply.Code != contract.CodeOutcomeUnknown {
					t.Fatalf("dropped waiting reply returned %s", reply.Code)
				}
			}
			log := runPolicyWait(t)
			want := "agent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + digest
			wantInstructions := "agent-bus: your instructions as worker in example follow. " + instructionsText
			presented := false
			var displayed string
			for line := range strings.SplitSeq(log, "\n") {
				var msg peerMessage
				if strings.HasPrefix(line, "{") {
					must(t, json.Unmarshal([]byte(line), &msg))
					if msg.Method == launcher.ClaudeChannelMethod {
						if msg.Params.Content != wantInstructions || len(msg.Params.Meta) != 2 ||
							msg.Params.Meta["intent"] != scopedIntent || msg.Params.Meta["digest"] != digest {
							t.Fatal("unexpected MCP instructions notification")
						}
						presented = true
					}
				}
				if strings.HasPrefix(line, "agent-bus governance acknowledge ") {
					if !presented {
						t.Fatal("acknowledge command appeared before the MCP instructions")
					}
					displayed = line
				}
			}
			if displayed != want || !strings.Contains(log, "project policy changed") ||
				!strings.Contains(log, string(contract.CodeAcknowledgementRequired)) || strings.Contains(log, "outcome_unknown") {
				t.Fatalf("attach did not exit with the manual recovery command: %s", log)
			}
			waitJoins := f.requestsFor("session.join", "")
			if trigger == "startup_replay" {
				if len(waitJoins) != 2 || waitJoins[0].Key != waitJoins[1].Key || len(f.requestsFor("session.refresh", "")) != 0 {
					t.Fatal("startup did not replay the waiting receipt before refresh")
				}
			} else if len(waitJoins) != 1 || len(f.requestsFor("session.refresh", "")) != 1 {
				t.Fatal("expiry did not issue one continuity join after refresh")
			}

			var stdout, stderr bytes.Buffer
			args := append(strings.Fields(displayed)[1:], "--json")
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

			restarted := startPeer(t, 40*time.Millisecond)
			restarted.handshake()
			confirmation(t, restarted.next())
			select {
			case <-liveRefresh:
			case <-time.After(2 * time.Second):
				t.Fatal("restarted attach never refreshed the original session with the candidate")
			}
			restarted.input.Close()
			restarted.finish(0, f)
			state, err := f.local.ReadConversation(conversation)
			must(t, err)
			if state.Session != sessionID {
				t.Fatal("restarted attach did not keep the original session id")
			}
			var writes []busRequest
			for _, req := range f.snapshot() {
				if req.Operation == "session.join" || req.Operation == "governance.acknowledge" {
					writes = append(writes, req)
				}
			}
			if len(writes) != len(waitJoins)+2 {
				t.Fatal("restart replayed the settled waiting join or repeated the acknowledgement")
			}
			first, ack, last := writes[0], writes[len(writes)-2], writes[len(writes)-1]
			if first.Operation != "session.join" || ack.Operation != "governance.acknowledge" || last.Operation != "session.join" ||
				first.Bearer != sessionBearer || ack.Bearer != baseBearer || last.Bearer != sessionBearer ||
				last.Key == first.Key || last.Body["bearer_sha256"] != first.Body["bearer_sha256"] {
				t.Fatal("continuity recovery changed the bearer sequence, fresh key, or candidate hash")
			}
		})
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
	data := joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture, nil, policy, nil)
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

func TestContinuityTerminalOutcomes(t *testing.T) {
	for _, test := range []struct {
		name, diagnostic string
		want             contract.Code
		warm             bool
	}{
		{"deadline_cold", "expired", contract.CodeSessionExpired, false},
		{"deadline_warm", "expired", contract.CodeSessionExpired, true},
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
				waiting := continuityWaiting(t, deadline, digest)
				ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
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
						case "replayed_wrong_intent":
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
				// Leave time for the bounded retry to observe a retained reply.
				if test.name == "replayed_wrong_intent" {
					deadline = clock.start.Add(90 * time.Second)
					waiting = continuityWaiting(t, deadline, digest)
				}
				s := supervisor{local: local, client: client, conversation: conversation, second: clock.second,
					now: clock.Now, log: &diagnostic{out: &log}, peer: mcpPeer{out: make(chan outputLine)}}
				if test.name == "replayed_wrong_intent" {
					cancel()
					ctx, cancel = context.WithTimeout(t.Context(), 2*time.Minute)
					defer cancel()
				}
				writerDone := make(chan struct{})
				go func() {
					defer close(writerDone)
					s.peer.write(ctx, io.Discard, func(int) { cancel() })
				}()
				code := s.run(ctx)
				if code != test.want || binds != 1 || !strings.Contains(log.String(), test.diagnostic) ||
					strings.Count(log.String(), "agent-bus governance acknowledge --conversation ") != 2 {
					t.Fatalf("code %s, binds %d, diagnostics %s", code, binds, log.String())
				}
				if strings.HasPrefix(test.name, "deadline") && (!pollAt.Equal(clock.start.Add(500*time.Millisecond)) ||
					!cancelledAt.Equal(deadline) || !clock.Now().Equal(deadline)) {
					t.Fatalf("poll at %v, cancellation at %v, exit at %v, deadline %v", pollAt, cancelledAt, clock.Now(), deadline)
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
				newPolicy := continuityWaiting(t, deadline.Add(time.Minute), newDigest)
				joined := continuityReply(t, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, sessionFixture()))
				ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
				defer cancel()
				type boundKey struct{}
				binds, rejoins := 0, 0
				var polls []time.Duration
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
					hold: seatless{}, log: &diagnostic{out: &stderr},
					peer: mcpPeer{out: make(chan outputLine), tools: &channelTools{client: recorder, conversation: conversation}}}
				done := make(chan contract.Code, 1)
				go func() { done <- s.run(ctx) }()
				var digests []string
				for {
					select {
					case line := <-s.peer.out:
						meta := line.message.Params.(object)["meta"].(object)
						close(line.written)
						if nonce, confirmed := meta["channel_nonce"]; confirmed {
							if !nonceForm.MatchString(nonce.(string)) {
								t.Fatal("live challenge has an invalid nonce")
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
						got, _ := meta["digest"].(string)
						if len(meta) != 2 || meta["intent"] != scopedIntent || got == "" {
							t.Fatalf("unexpected continuity metadata %v", meta)
						}
						digests = append(digests, got)
						args := object{"intent": scopedIntent, "digest": got, "channel_nonce": strings.Repeat("a", 43)}
						synctest.Wait()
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

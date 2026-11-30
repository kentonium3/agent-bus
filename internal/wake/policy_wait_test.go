package wake

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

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
			p := startPeer(t, 40*time.Millisecond)
			p.handshake()
			log := p.finish(2, f)
			want := "agent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + digest
			var displayed string
			for line := range strings.SplitSeq(log, "\n") {
				if strings.HasPrefix(line, "agent-bus governance acknowledge ") {
					displayed = line
				}
			}
			if displayed != want || !strings.Contains(log, "project policy changed") || strings.Contains(log, "outcome_unknown") {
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

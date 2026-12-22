package cli

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

const continuityTime = "2026-11-30T00:00:00.000Z"

func TestContinuityStandingAcknowledgement(t *testing.T) {
	pkg, findings := load.Load(filepath.Join("..", "..", "docs", "design", "slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli.governance.acknowledge.response:1")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"delivered", "lost", "lost_then_rotated"} {
		t.Run(mode, func(t *testing.T) {
			digest := strings.Repeat("a", 64)
			nonce := strings.Repeat("N", 43)
			candidate := strings.Repeat("C", 43)
			hash := sha256Hex([]byte(candidate))
			standing := map[string]string{"scope": "project", "state": "current", "digest": digest, "acknowledged_at": continuityTime}
			oldID := "s-" + strings.Repeat("0", 26)
			var keys []string
			var ackKey string
			var ackReceipt contract.Result
			view := wpSessionView(oldID, "idle")
			view.Incarnation, view.LeaseDeadline = 2, continuityTime
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				body := wpBody(t, r)
				key := r.Header.Get("Idempotency-Key")
				authorization := r.Header.Get("Authorization")
				switch r.URL.Path {
				case "/v1/governance/acknowledge":
					if authorization != "Bearer example-base" || key == "" || fieldString(body, "digest") != digest ||
						fieldString(body, "intent") != wpIntent || body["channel_nonce"] != nil {
						t.Fatal("acknowledgement did not use the expected base and intent")
					}
					keys = append(keys, key)
					if ackKey == "" {
						ackKey = key
						ackReceipt = contract.Result{Code: contract.CodeOK, Data: standing}
						if mode != "delivered" {
							return 0, nil
						}
					} else if key != ackKey {
						t.Fatal("acknowledgement changed its receipt key")
					}
					result := ackReceipt
					result.Replayed = len(keys) > 1
					return 200, contract.Envelope("governance.acknowledge", result)
				case "/v1/session/join":
					if mode != "lost_then_rotated" || authorization != "Bearer example-session" ||
						key == "" || key == ackKey || fieldString(body, "bearer_sha256") != hash {
						t.Fatal("rotation did not use the retained candidate with a fresh key")
					}
					return 200, wpOK("session.join", wpJoinResult("joined", &JoinScope{Project: "project", Role: "worker"}, &view, nil))
				default:
					t.Fatal("unexpected continuity operation")
					return 500, nil
				}
			})
			wpSetBase(t, f.local, true)
			if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
				st.Pending = append(st.Pending, pendingEntry{
					Attempt: "waiting123", Kind: "session", Intent: &wpIntent, ConversationRef: optionalString(wpConversation),
					Scope: &JoinScope{Project: "project", Role: "worker"}, ReplacesSession: &oldID, Bearer: candidate,
				})
				return true, nil
			}); err != nil {
				t.Fatal(err)
			}
			exit, raw, stderr := wpMain(t, "", "governance", "acknowledge", "--conversation", wpConversation,
				"--intent", wpIntent, "--digest", digest, "--channel-nonce", nonce)
			wpAssertRedacted(t, raw, stderr, nonce, candidate, ackKey, "example-base", "example-session")
			if mode != "delivered" {
				if exit != 3 || !bytes.Contains(raw, []byte(`"code":"outcome_unknown"`)) || len(keys) != 1 {
					t.Fatalf("expected one uncertain acknowledgement, exit %d, output %s", exit, raw)
				}
				a := wpAttempt(t, f.local, raw)
				if !bytes.Contains(raw, []byte("agent-bus governance acknowledge --attempt "+a.Ref)) {
					t.Fatal("uncertain acknowledgement omitted its replay command")
				}
				if mode == "lost_then_rotated" {
					reply, err := NewClient(f.local, nil).AttachRejoin(t.Context(), wpConversation)
					if err != nil || reply.Code != contract.CodeOK {
						t.Fatalf("rotation before replay returned %s: %v", reply.Code, err)
					}
				}
				exit, raw, stderr = wpMain(t, "", "governance", "acknowledge", "--attempt", a.Ref)
				wpAssertRedacted(t, raw, stderr, nonce, candidate, ackKey)
				if _, err := f.local.readAttempt(a.Ref); !os.IsNotExist(err) {
					t.Fatalf("replayed acknowledgement journal was not settled: %v", err)
				}
			}
			var got Reply
			var gotStanding map[string]string
			if exit != 0 || json.Unmarshal(raw, &got) != nil || got.Code != contract.CodeOK ||
				got.Replayed != (mode != "delivered") || json.Unmarshal(got.Data, &gotStanding) != nil ||
				!maps.Equal(gotStanding, standing) {
				t.Fatalf("standing acknowledgement exit %d, output %s", exit, raw)
			}
			var envelope any
			if err := json.Unmarshal(raw, &envelope); err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(envelope); err != nil {
				t.Fatal(err)
			}
			st, err := f.local.loadBearers()
			if err != nil {
				t.Fatal(err)
			}
			current, found := st.sessionFor(wpConversation)
			if !found || current.Session != oldID {
				t.Fatal("acknowledgement changed the original session id")
			}
			if mode == "lost_then_rotated" {
				if len(st.Pending) != 0 || current.Bearer != candidate {
					t.Fatal("late acknowledgement replay disturbed the rotated session")
				}
			} else if len(st.Pending) != 1 || st.Pending[0].Bearer != candidate || current.Bearer != "example-session" {
				t.Fatal("acknowledgement failed to preserve the candidate and predecessor")
			}
			var gotNonce string
			found = false
			err = f.local.CompareNonce(wpConversation, func(n string) string { gotNonce, found = n, true; return "accepted" })
			if err != nil || !found || gotNonce != nonce {
				t.Fatal("acknowledgement did not publish its retained nonce")
			}
		})
	}
}

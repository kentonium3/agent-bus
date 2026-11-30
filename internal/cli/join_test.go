package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

func wpSetBase(t *testing.T, l *Local, active bool) {
	t.Helper()
	if err := l.mutateBearers(func(st *bearerStore) (bool, error) {
		st.Base = &baseEntry{wpBase, wpAgent, "example-base"}
		if !active {
			st.Sessions = nil
		}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
}

func wpSessionView(id, state string) core.SessionView {
	return core.SessionView{ID: id, State: state, Agent: wpAgent, ConversationRef: wpConversation,
		Project: "project", Role: "worker", Presence: "idle", LeaseDeadline: "example", Incarnation: 1}
}

func wpJoinResult(state string, scope *JoinScope, session *core.SessionView, policy any) map[string]any {
	return map[string]any{"intent": core.IntentView{ID: wpIntent, State: state, Scope: scope},
		"session": session, "choices": []any{}, "policy": policy}
}

func wpAckResult(session core.SessionView) map[string]any {
	return map[string]any{"intent": core.IntentView{ID: wpIntent, State: "joined"},
		"session": session, "acknowledgement": map[string]string{"state": "acknowledged", "digest": "example", "acknowledged_at": "example"}}
}

func TestJoinLostReplyAndAcknowledgeCrash(t *testing.T) {
	for _, stage := range []string{"nonce", "session_entry"} {
		t.Run(stage, func(t *testing.T) {
			nonce := strings.Repeat("N", 43)
			var joins, acks int
			var joinKey, ackKey, hash string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				if r.Header.Get("Authorization") != "Bearer example-base" {
					t.Error("wrong base bearer")
				}
				body := wpBody(t, r)
				key := r.Header.Get("Idempotency-Key")
				for _, v := range body {
					if bytes.Contains(v, []byte(nonce)) {
						t.Error("nonce reached server")
					}
				}
				switch r.URL.Path {
				case "/v1/session/join":
					joins++
					if joins == 1 {
						joinKey, hash = key, fieldString(body, "bearer_sha256")
						return 0, nil
					}
					if key != joinKey || fieldString(body, "bearer_sha256") != hash {
						t.Error("join replay changed secret or key")
					}
					return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", &JoinScope{Project: "project", Role: "worker"}, nil, nil))
				case "/v1/governance/acknowledge":
					acks++
					if acks == 1 {
						ackKey = key
					} else if key != ackKey {
						t.Error("acknowledge replay changed key")
					}
					return 200, wpOK("governance.acknowledge", wpAckResult(wpSessionView(wpSession, "idle")))
				default:
					t.Errorf("unexpected operation")
					return 500, nil
				}
			})
			wpSetBase(t, f.local, false)
			exit, raw, stderr := wpMain(t, "", "session", "join", "--conversation", wpConversation, "--project", "project", "--role", "worker")
			if exit != 3 {
				t.Fatal("first join reply was not lost")
			}
			a := wpAttempt(t, f.local, raw)
			wpAssertRedacted(t, raw, stderr, joinKey, "example-base", nonce)
			restart := NewLocal(f.local.configDir, f.local.stateDir)
			reply, err := NewClient(restart, nil).ReplayAttempt(context.Background(), a.Ref)
			if err != nil || reply.Code != contract.CodeOK {
				t.Fatalf("join replay failed with %s, %v", reply.Code, err)
			}
			wpAddPending(t, restart, "anotherconv")
			bound, err := restart.ReadConversation(wpConversation)
			if err != nil || bound.Intent != wpIntent {
				t.Fatal("unrelated locked write swept the acknowledged intent")
			}
			crashWP12At(t, stage, func() {
				wpMain(t, "", "governance", "acknowledge", "--conversation", wpConversation, "--intent", wpIntent, "--digest", "example", "--channel-nonce", nonce)
			})
			bound, err = restart.ReadConversation(wpConversation)
			if err != nil || (bound.Session == "") != (stage == "nonce") {
				t.Fatal("session publication occurred in the wrong order")
			}
			noncePath, err := restart.stateFile("channel", wpConversation, ".nonce", false)
			if err != nil {
				t.Fatal(err)
			}
			data, err := readOwnerFile(noncePath)
			if err != nil || strings.TrimSuffix(string(data), "\n") != nonce {
				t.Fatal("nonce was not durably published before session")
			}
			a = wpSingleAttempt(t, restart)
			exit, raw, stderr = wpMain(t, "", "governance", "acknowledge", "--attempt", a.Ref)
			st, err := restart.loadBearers()
			s, found := st.sessionFor(wpConversation)
			if exit != 0 || !found || err != nil || len(st.Sessions) != 1 || len(st.Pending) != 1 ||
				sha256Hex([]byte(s.Bearer)) != hash || acks != 2 {
				t.Fatal("acknowledgement replay did not promote retained secret")
			}
			wpAssertRedacted(t, raw, stderr, nonce, s.Bearer, ackKey, joinKey, "example-base")
		})
	}
}

func TestStaleJoinKeepsChangedEntry(t *testing.T) {
	for _, changed := range []bool{false, true} {
		name := "cleared"
		if changed {
			name = "changed"
		}
		t.Run(name, func(t *testing.T) {
			var local *Local
			var requests int
			var key string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				if requests == 1 {
					key = r.Header.Get("Idempotency-Key")
					if changed {
						err := local.mutateBearers(func(st *bearerStore) (bool, error) {
							st.Sessions[0].Bearer = "example-new"
							return true, nil
						})
						if err != nil {
							t.Error(err)
						}
					}
					return 403, wpRefused("session.join", contract.CodeNotMember)
				}
				if r.Header.Get("Idempotency-Key") != key || r.Header.Get("Authorization") != "Bearer example-base" {
					t.Error("stale join changed retry key or selected wrong bearer")
				}
				if st, err := local.loadBearers(); err != nil || len(st.Sessions) != 0 || len(st.Pending) != 1 || st.Pending[0].ReplacesSession != nil {
					t.Error("stale membership was not cleared before retry")
				}
				return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", nil, nil, nil))
			})
			local = f.local
			wpSetBase(t, local, true)
			exit, raw, stderr := wpMain(t, "", "session", "join", "--conversation", wpConversation)
			if changed && (exit != 2 || requests != 1) || !changed && (exit != 0 || requests != 2) {
				t.Fatal("stale join handled a changed entry incorrectly")
			}
			if st, err := local.loadBearers(); changed && (err != nil || len(st.Sessions) != 1 || st.Sessions[0].Bearer != "example-new") {
				t.Fatal("stale join discarded concurrent replacement")
			}
			wpAssertRedacted(t, raw, stderr, key, "example-session", "example-base", "example-new")
		})
	}
}

func TestJoinN6TLS(t *testing.T) {
	for _, tc := range []struct {
		name, state     string
		other, departed bool
	}{
		{name: "live", state: "working"},
		{name: "gone", state: "gone"},
		{name: "other", state: "idle", other: true},
		{name: "departed", departed: true},
		{name: "probe-error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			var key string
			forbidden := contract.RefusalEnvelope("session.join", contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "base"}))
			old := "s-" + strings.Repeat("0", 26)
			var sequence []string
			var mu sync.Mutex
			f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				sequence = append(sequence, r.URL.Path)
				switch r.URL.Path {
				case "/v1/session/join":
					if r.Header.Get("Authorization") == "Bearer example-base" {
						if !tc.departed || r.Header.Get("Idempotency-Key") != key {
							t.Error("unexpected base-bearer retry")
						}
						w.Write(wpOK("session.join", wpJoinResult("awaiting_acknowledgement", nil, nil, nil)))
						return
					}
					key = r.Header.Get("Idempotency-Key")
					w.WriteHeader(403)
					w.Write(forbidden)
				case "/v1/session/status":
					if r.Header.Get("Authorization") != "Bearer example-session" || r.URL.Query().Get("session") != old ||
						r.URL.Query().Get("project") != "project" {
						t.Error("status probe changed bearer or membership")
					}
					if tc.departed {
						w.WriteHeader(403)
						w.Write(wpRefused("session.status", contract.CodeNotMember))
						return
					}
					if tc.state == "" {
						w.WriteHeader(500)
						return
					}
					id := old
					if tc.other {
						id = wpSession
					}
					w.Write(wpOK("session.status", map[string]any{"sessions": []core.SessionView{wpSessionView(id, tc.state)}}))
				}
			}))
			wpSetBase(t, f.local, true)
			exit, raw, stderr := wpMain(t, "", "session", "join", "--conversation", wpConversation)
			mu.Lock()
			defer mu.Unlock()
			line := ""
			if tc.name == "live" {
				line = "agent-bus: this conversation still has a live session " + old + "; run agent-bus session leave with the same --conversation before joining another scope.\n"
			}
			if stderr != line || !tc.departed && (exit != 2 || !bytes.Equal(bytes.TrimSpace(raw), forbidden) || len(sequence) != 2) ||
				tc.departed && (exit != 0 || len(sequence) != 3) {
				t.Fatal("wrong join result, probe count or N6 diagnostic")
			}
			wpAssertRedacted(t, raw, stderr, key, "example-base", "example-session")
		})
	}
}

func TestJoinLaunchIDIsPassedWithoutProof(t *testing.T) {
	var requests int
	wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		body := wpBody(t, r)
		if fieldString(body, "launch_id") == "" || body["launch_proof"] != nil {
			t.Error("unexpected launch request")
		}
		return 422, wpRefused("session.join", contract.CodeUnsupported)
	})
	exit, raw, stderr := wpMain(t, "", "session", "join", "--conversation", wpConversation, "--launch-id", "l-"+strings.Repeat("0", 26))
	if exit != 2 || requests != 1 || stderr != "" || !bytes.Equal(bytes.TrimSpace(raw), wpRefused("session.join", contract.CodeUnsupported)) {
		t.Fatal("launch refusal was changed")
	}
}

func TestJoinWorkspaceReference(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	clone, other := filepath.Join(parent, "clone"), filepath.Join(parent, "other")
	subdir, link := filepath.Join(clone, "nested"), filepath.Join(parent, "linked")
	for _, dir := range []string{subdir, other} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(clone, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, ".git"), nil, 0600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ name, cwd, root string }{
		{"root", clone, clone},
		{"subdirectory", subdir, clone},
		{"worktree with a git file", other, other},
		{"symlink to a subdirectory", link, clone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.cwd == link {
				if err := os.Symlink(subdir, link); err != nil {
					t.Skipf("cannot create symlink: %v", err)
				}
			}
			t.Chdir(tc.cwd)
			hash := sha256.Sum256([]byte(tc.root))
			want := base64.RawURLEncoding.EncodeToString(hash[:])
			client := NewClient(wpFake(t, func(r *http.Request) (int, []byte) {
				if got := fieldString(wpBody(t, r), "workspace_ref"); got != want {
					t.Errorf("workspace_ref = %q, want %q", got, want)
				}
				return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", nil, nil, nil))
			}).local, nil)
			wpSetBase(t, client.local, false)
			if reply, err := client.Join(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOK {
				t.Fatalf("join: %s, %v", reply.Code, err)
			}
		})
	}
}

func TestFindWorkspaceRootFallsBackToCWD(t *testing.T) {
	cwd := t.TempDir()
	// A test's temp directory may itself sit inside a checkout.
	stat := func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	if root, err := findWorkspaceRoot(cwd, stat); err != nil || root != cwd {
		t.Fatalf("workspace root = %q, error = %v, want cwd %q", root, err, cwd)
	}
}

func TestJoinWorkspaceReferenceOnWire(t *testing.T) {
	var requests int
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	hash := sha256.Sum256([]byte(dir))
	derived := base64.RawURLEncoding.EncodeToString(hash[:])
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		want := derived
		if requests == 3 {
			want = "clone_A-1"
		}
		if got := fieldString(wpBody(t, r), "workspace_ref"); got != want {
			t.Errorf("request %d workspace_ref = %q, want %q", requests, got, want)
		}
		if requests == 1 {
			session := wpSessionView("s-"+strings.Repeat("0", 26), "idle")
			return 200, wpOK("session.join", wpJoinResult("joined", nil, &session, nil))
		}
		return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", nil, nil, nil))
	})
	client := NewClient(f.local, nil)
	wpSetBase(t, f.local, true)
	if reply, err := client.AttachRejoin(t.Context(), wpConversation); err != nil || reply.Code != contract.CodeOK {
		t.Fatalf("attach rejoin: %s, %v", reply.Code, err)
	}
	wpSetBase(t, f.local, false)
	if reply, err := client.AttachJoin(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOK {
		t.Fatalf("attach join: %s, %v", reply.Code, err)
	}
	exit, raw, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation, "--workspace-ref", "clone_A-1")
	if exit != 0 || requests != 3 {
		t.Fatalf("explicit workspace: exit %d, %d requests, reply %s", exit, requests, raw)
	}
}

func TestReadOfferAndRunDisplayedAnswer(t *testing.T) {
	for _, choice := range []string{"accept_offer", "decline_offer", "different_intent", "same_intent_conflict"} {
		t.Run(choice, func(t *testing.T) {
			const operation = "session.join"
			command := "agent-bus session join --conversation " + wpConversation + " --from-intent " + wpIntent + " --choice "
			scope := &JoinScope{Project: "project", Role: "worker"}
			offer := wpJoinResult("offered", scope, nil, nil)
			offer["choices"] = []map[string]any{
				{"number": 1, "label": "Accept", "command": command + "accept_offer", "approver": "agent"},
				{"number": 2, "label": "Decline", "command": command + "decline_offer", "approver": "agent"},
			}
			var hash string
			requests := 0
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				body := wpBody(t, r)
				requestHash := fieldString(body, "bearer_sha256")
				if requests == 1 {
					hash = requestHash
					return 200, wpOK(operation, offer)
				}
				if choice == "different_intent" {
					if requestHash == hash {
						t.Error("an unrelated intent reused the pending bearer")
					}
					return 409, wpRefused(operation, contract.CodeStateConflict)
				}
				wantChoice := choice
				if choice == "same_intent_conflict" {
					wantChoice = "accept_offer"
				}
				if requestHash != hash || fieldString(body, "choice") != wantChoice || fieldString(body, "from_intent") != wpIntent {
					return 409, wpRefused(operation, contract.CodeStateConflict)
				}
				switch choice {
				case "decline_offer":
					return 200, wpOK(operation, wpJoinResult("available", nil, nil, nil))
				case "same_intent_conflict":
					return 409, wpRefused(operation, contract.CodeStateConflict)
				}
				return 200, wpOK(operation, wpJoinResult("awaiting_acknowledgement", scope, nil, nil))
			})
			wpSetBase(t, f.local, false)
			exit, raw, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation)
			var displayed struct {
				Data struct{ Choices []struct{ Command string } }
			}
			if exit != 0 || json.Unmarshal(raw, &displayed) != nil || len(displayed.Data.Choices) != 2 {
				t.Fatalf("reading offer: exit %d, %s", exit, raw)
			}
			args, wantExit := displayed.Data.Choices[0].Command, 0
			switch choice {
			case "decline_offer":
				args = displayed.Data.Choices[1].Command
			case "different_intent":
				args = strings.Replace(args, wpIntent, "j-"+strings.Repeat("7", 26), 1)
				wantExit = 2
			case "same_intent_conflict":
				wantExit = 2
			}
			exit, raw, _ = wpMain(t, "", strings.Fields(args)[1:]...)
			if exit != wantExit || requests != 2 {
				t.Fatalf("answer: exit %d, requests %d, %s", exit, requests, raw)
			}
			if wantExit == 2 {
				pending, err := f.local.ReadConversation(wpConversation)
				if err != nil || pending.Intent != wpIntent || pending.Project != scope.Project || pending.Role != scope.Role {
					t.Fatalf("offer conflict changed the pending intent: %+v, %v", pending, err)
				}
			}
		})
	}
}

func TestJoinConflictKeepsOrDropsPendingBearer(t *testing.T) {
	for _, form := range []string{"join", "acknowledge"} {
		for _, state := range []string{"cancelled", "awaiting_acknowledgement", "other_cancelled_intent"} {
			t.Run(form+"/"+state, func(t *testing.T) {
				const join = "session.join"
				requests := 0
				var hash string
				f := wpFake(t, func(r *http.Request) (int, []byte) {
					requests++
					body := wpBody(t, r)
					switch requests {
					case 1:
						hash = fieldString(body, "bearer_sha256")
						return 200, wpOK(join, wpJoinResult("available", nil, nil, nil))
					case 2:
						operation := join
						if form == "acknowledge" {
							operation = "governance.acknowledge"
						} else if fieldString(body, "bearer_sha256") != hash {
							t.Error("conflicted join did not use the pending bearer")
						}
						intent := core.IntentView{ID: wpIntent, State: state}
						if state == "other_cancelled_intent" {
							intent.ID, intent.State = "j-"+strings.Repeat("8", 26), "cancelled"
						}
						return 409, contract.RefusalEnvelope(operation, contract.Refuse(contract.CodeStateConflict).
							WithData(map[string]any{"intent": intent}))
					default:
						if reused := fieldString(body, "bearer_sha256") == hash; reused != (state != "cancelled") {
							t.Errorf("restarted attach reused pending bearer: %t", reused)
						}
						return 200, wpOK(join, wpJoinResult("available", nil, nil, nil))
					}
				})
				wpSetBase(t, f.local, false)
				client := NewClient(f.local, nil)
				if reply, err := client.AttachJoin(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOK {
					t.Fatalf("initial attach: %s, %v", reply.Code, err)
				}
				args := []string{"session", "join", "--conversation", wpConversation}
				if form == "acknowledge" {
					args = []string{"governance", "acknowledge", "--conversation", wpConversation, "--intent", wpIntent,
						"--digest", strings.Repeat("a", 64)}
				}
				exit, _, stderr := wpMain(t, "", args...)
				wantGuidance := state == "cancelled"
				if exit != 2 || strings.Contains(stderr, "cancelled") != wantGuidance ||
					strings.Contains(stderr, "start a new join") != wantGuidance {
					t.Fatalf("conflict: exit %d, stderr %q", exit, stderr)
				}
				pending, err := f.local.ReadConversation(wpConversation)
				if err != nil || pending.Pending == wantGuidance {
					t.Fatalf("pending after conflict = %t, error = %v", pending.Pending, err)
				}
				client = NewClient(f.local, nil)
				if reply, err := client.AttachJoin(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOK || requests != 3 {
					t.Fatalf("restarted attach: %s, %v, requests=%d", reply.Code, err, requests)
				}
			})
		}
	}
}

package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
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
			data, err := platform.ReadOwnerFile(noncePath)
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

// Risk: a stale saved session's join falls back to a first join that the bus
// cannot place, or whose replay sends another body. The saved-session join
// omits the workspace; the fallback restores the first-join default and
// journals the body it sent (Codex r1 finding 4). A changed entry is kept.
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
					if _, sent := wpBody(t, r)["workspace_ref"]; sent {
						t.Error("the saved session's join sent workspace_ref")
					}
					return 403, wpRefused("session.join", contract.CodeNotMember)
				}
				sent := wpBody(t, r)["workspace_ref"]
				if len(sent) < 3 {
					t.Error("the fallback first join sent no workspace_ref")
				}
				// The journal already holds this body, so a replay sends it
				// again; reading the record checks its digest.
				var journaled map[string]json.RawMessage
				entries, _ := os.ReadDir(filepath.Dir(local.attemptFile("")))
				if len(entries) != 1 {
					t.Errorf("attempts = %d", len(entries))
				} else if a, err := local.readAttempt(strings.TrimSuffix(entries[0].Name(), ".json")); err != nil ||
					json.Unmarshal(a.Intent.Body, &journaled) != nil || !bytes.Equal(journaled["workspace_ref"], sent) {
					t.Errorf("journaled body %s, %v", a.Intent.Body, err)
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

// Risk (R-17 fix 5, A-6): the join fallback swallows the bus's deliberate
// session_retired refusal and silently enrols a fresh identity with the base
// bearer, or a delayed refusal clears a newer binding. The refusal is handled
// before the stale-entry rule: one request, the reply unchanged, and only the
// exact entry that sent it is cleared. A direct join and the wake heartbeat
// (session refresh) both take this path.
func TestSessionRetiredRefusalClearsOnlyItsBinding(t *testing.T) {
	const enrol = "agent-bus enroll advance --conversation " + wpConversation + " --project project --role worker"
	for _, c := range []struct {
		name, operation string
		args            []string
		changed         bool
	}{
		{"direct join", "session.join", []string{"session", "join", "--conversation", wpConversation}, false},
		{"heartbeat", "session.refresh", []string{"session", "refresh", "--conversation", wpConversation}, false},
		{"newer binding", "session.join", []string{"session", "join", "--conversation", wpConversation}, true},
		// Fix round 2, finding 2: a session-authenticated renewal skipped the cleanup.
		{"session renewal", "identity.renew", []string{"identity", "renew", "--conversation", wpConversation}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var local *Local
			requests := 0
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				if r.Header.Get("Authorization") != "Bearer example-session" {
					t.Error("the refused request was sent again with another bearer")
				}
				// The printed join command works from any directory: with a saved
				// session the workspace is omitted and taken from the session.
				if _, sent := wpBody(t, r)["workspace_ref"]; sent {
					t.Error("a join from a saved session sent workspace_ref")
				}
				if c.changed {
					if err := local.mutateBearers(func(st *bearerStore) (bool, error) {
						st.Sessions[0].Bearer = "example-new"
						return true, nil
					}); err != nil {
						t.Error(err)
					}
				}
				return 403, contract.RefusalEnvelope(c.operation, contract.Refuse(contract.CodeNotMember).
					WithData(map[string]any{"reason": "session_retired"}).WithCommand(enrol))
			})
			local = f.local
			wpSetBase(t, local, true)
			exit, raw, _ := wpMain(t, "", c.args...)
			var reply struct {
				Code     string
				Data     struct{ Reason string }
				NextStep struct{ Command string } `json:"next_step"`
			}
			if err := json.Unmarshal(raw, &reply); err != nil || exit != 2 || requests != 1 || reply.Code != "not_member" ||
				reply.Data.Reason != "session_retired" || reply.NextStep.Command != enrol {
				t.Fatalf("exit %d after %d requests: %s (%v)", exit, requests, raw, err)
			}
			st, err := local.loadBearers()
			if err != nil || st.Base == nil {
				t.Fatalf("store: base %v, %v", st.Base, err)
			}
			if c.changed && (len(st.Sessions) != 1 || st.Sessions[0].Bearer != "example-new") {
				t.Fatal("a delayed refusal cleared the newer binding")
			}
			if !c.changed && len(st.Sessions) != 0 {
				t.Fatal("the binding that received session_retired was kept")
			}
		})
	}
}

// Risk (surfaces.md Sessions, D109; fix round 2, finding 2): an unkeyed read
// that gets session_retired keeps the binding that sent it, so the next
// command sends the retired credential again. Only that exact entry is
// cleared: the promoted one after a rotation retry, never a newer binding. The
// refusal and its command come back unchanged.
func TestUnkeyedSessionRetiredClearsTheBindingThatSentIt(t *testing.T) {
	const enrol = "agent-bus enroll advance --conversation " + wpConversation + " --project project --role worker"
	read := []string{"message", "read", "--conversation", wpConversation}
	for _, c := range []struct {
		name, path       string
		args             []string
		changed, retried bool
	}{
		{"message read", "/v1/message/read", read, false, false},
		{"wake status", "/v1/wake/status", []string{"wake", "status", "--conversation", wpConversation}, false, false},
		{"newer binding", "/v1/message/read", read, true, false},
		{"retried read", "/v1/message/read", read, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			var mu sync.Mutex
			var local *Local
			var seen []string
			view := wpSessionView("s-"+strings.Repeat("0", 26), "idle")
			f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				stored := bearer == "example-session" || bearer == "example-base"
				seen = append(seen, r.URL.Path)
				switch {
				case r.URL.Path == "/v1/session/join" && len(seen) == 1:
					// The rotation's reply is lost: its attempt stays pending.
					if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
						conn.Close()
					}
				case r.URL.Path == "/v1/session/join" && bearer == "example-base":
					w.Write(wpOK("session.join", wpJoinResult("joined", nil, &view, nil)))
				case c.retried && stored:
					w.WriteHeader(401)
					w.Write(wpRefused(strings.ReplaceAll(r.URL.Path[4:], "/", "."), contract.CodeUnauthenticated))
				case r.URL.Path == c.path && stored != c.retried:
					if c.changed {
						if err := local.mutateBearers(func(st *bearerStore) (bool, error) {
							st.Sessions[0].Bearer = "example-new"
							return true, nil
						}); err != nil {
							t.Error(err)
						}
					}
					w.WriteHeader(403)
					w.Write(contract.RefusalEnvelope(strings.ReplaceAll(c.path[4:], "/", "."), contract.Refuse(contract.CodeNotMember).
						WithData(map[string]any{"reason": "session_retired"}).WithCommand(enrol)))
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
				}
			}))
			local = f.local
			wpSetBase(t, local, true)
			want := []string{c.path}
			if c.retried {
				if reply, err := NewClient(local, nil).Join(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOutcomeUnknown {
					t.Fatalf("the lost rotation was not retained: %s, %v", reply.Code, err)
				}
				want = []string{"/v1/session/join", c.path, "/v1/session/join", "/v1/session/join", c.path}
			}
			exit, raw, _ := wpMain(t, "", c.args...)
			var reply struct {
				Code     string
				Data     struct{ Reason string }
				NextStep struct{ Command string } `json:"next_step"`
			}
			mu.Lock()
			defer mu.Unlock()
			if err := json.Unmarshal(raw, &reply); err != nil || exit != 2 || !slices.Equal(seen, want) || reply.Code != "not_member" ||
				reply.Data.Reason != "session_retired" || reply.NextStep.Command != enrol {
				t.Fatalf("exit %d after requests %q: %s (%v)", exit, seen, raw, err)
			}
			st, err := local.loadBearers()
			if err != nil || st.Base == nil {
				t.Fatalf("store: base %v, %v", st.Base, err)
			}
			if c.changed && (len(st.Sessions) != 1 || st.Sessions[0].Bearer != "example-new") {
				t.Fatal("a delayed refusal cleared the newer binding")
			}
			if !c.changed && len(st.Sessions) != 0 {
				t.Fatal("the binding that received session_retired was kept")
			}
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
				line = "agent-bus: this conversation still has a live session " + old + "; run agent-bus session leave --conversation " + wpConversation + " before joining another scope.\n"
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
	refusal := contract.RefusalEnvelope("session.join", contract.Refuse(contract.CodeRequestInvalid).
		WithData(map[string]string{"pointer": "/launch_proof", "reason": "missing"}))
	var requests int
	wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		body := wpBody(t, r)
		if fieldString(body, "launch_id") == "" || body["launch_proof"] != nil {
			t.Error("unexpected launch request")
		}
		return 400, refusal
	})
	exit, raw, stderr := wpMain(t, "", "session", "join", "--conversation", wpConversation, "--launch-id", "l-"+strings.Repeat("0", 26))
	if exit != 2 || requests != 1 || stderr != "" || !bytes.Equal(bytes.TrimSpace(raw), refusal) {
		t.Fatal("launch refusal was changed")
	}
}

func TestAttachLaunchJoinRequestBodies(t *testing.T) {
	ctx := t.Context()
	scope := &JoinScope{Project: "project", Role: "worker"}
	launch, proof := "l-"+strings.Repeat("z", 26), strings.Repeat("P", 43)
	workspace, err := workspaceReference()
	if err != nil {
		t.Fatal(err)
	}
	wantBody := func(intent string, bound, scoped bool) map[string]any {
		body := map[string]any{"schema_version": 1, "conversation_ref": wpConversation}
		if !bound {
			body["workspace_ref"] = workspace
		}
		if intent != "" {
			body["from_intent"] = intent
		}
		if bound {
			body["launch_id"], body["launch_proof"] = launch, proof
		}
		if scoped {
			body["project"], body["role"] = "project", "worker"
		}
		return body
	}
	requests := 0
	want := []map[string]any{wantBody("", false, true), wantBody("", true, true), wantBody("", false, true)}
	seated := wantBody("", false, true)
	delete(seated, "workspace_ref")
	want = append(want, seated, seated)
	fixture := wpFake(t, func(req *http.Request) (int, []byte) {
		body := wpBody(t, req)
		if digest := fieldString(body, "bearer_sha256"); len(digest) != 64 {
			t.Error("join did not supply its candidate digest")
		}
		delete(body, "bearer_sha256")
		if req.URL.Path != "/v1/session/join" || requests >= len(want) || !bytes.Equal(jsonValue(body), jsonValue(want[requests])) {
			t.Error("wire request differs from the expected join body")
		}
		requests++
		if requests == 4 {
			session := wpSessionView(wpSession, "idle")
			seat := "example-seat"
			session.Seat = &seat
			return 200, wpOK("session.join", wpJoinResult("joined", scope, &session, nil))
		}
		return 400, contract.RefusalEnvelope("session.join", contract.Refuse(contract.CodeRequestInvalid).
			WithData(map[string]string{"pointer": "/workspace_ref", "reason": "test"}))
	})
	wpSetBase(t, fixture.local, false)
	client := NewClient(fixture.local, nil)
	bound := WithLaunch(ctx, launch)
	assertMissing := func(err error) {
		t.Helper()
		if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeCredentialMissing || requests != 0 {
			t.Fatalf("missing proof returned %v after %d wire requests", err, requests)
		}
	}
	_, err = client.AttachJoin(bound, wpConversation, nil)
	assertMissing(err)
	_, err = client.AttachLaunchPollRequest(bound, wpConversation, wpIntent)
	assertMissing(err)
	dir := launchMaterial(fixture.local, launch)
	if err := ensureDirectory(dir, "config"); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(filepath.Join(dir, "proof"), []byte(proof), 0600); err != nil {
		t.Fatal(err)
	}
	for i, join := range []func() (Reply, error){
		func() (Reply, error) { return client.Join(ctx, wpConversation, scope) },
		func() (Reply, error) { return client.AttachJoin(bound, wpConversation, scope) },
		func() (Reply, error) {
			if err := fixture.local.updateBearers(func(st *bearerStore) error {
				st.Sessions = []sessionEntry{{wpConversation, wpSession, "project", "worker", "example-session", ""}}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			return client.AttachRejoin(ctx, wpConversation)
		},
		func() (Reply, error) {
			bound, err := client.BindSession(ctx, wpConversation, wpSession)
			if err != nil {
				t.Fatal(err)
			}
			return client.AttachRejoin(WithSeatedReconnect(bound), wpConversation)
		},
		func() (Reply, error) {
			return NewClient(fixture.local, nil).AttachRejoin(ctx, wpConversation)
		},
	} {
		wantCode := contract.CodeRequestInvalid
		if i == 3 {
			wantCode = contract.CodeOK
		}
		if reply, err := join(); err != nil || reply.Code != wantCode {
			t.Fatalf("join sequence returned %s, %v", reply.Code, err)
		}
	}
	if requests != len(want) {
		t.Fatalf("got %d wire requests", requests)
	}
	for _, ctx := range []context.Context{ctx, bound} {
		req, err := client.AttachLaunchPollRequest(ctx, wpConversation, wpIntent)
		if err != nil || !bytes.Equal(req.Body, jsonValue(wantBody(wpIntent, ctx == bound, false))) {
			t.Fatalf("pinned attach request lost its scope, intent or launch binding: %v", err)
		}
	}
}

func TestLaunchChannelConfirmationUsesBoundSession(t *testing.T) {
	const launch = "l-00000000000000000000000001"
	const key = "example-confirmation-key"
	proof, challenge := strings.Repeat("P", 43), strings.Repeat("C", 43)
	requests := 0
	f := wpFake(t, func(req *http.Request) (int, []byte) {
		requests++
		body := wpBody(t, req)
		if req.URL.Path != "/v1/session/join" || req.Header.Get("Authorization") != "Bearer example-session" ||
			req.Header.Get("Idempotency-Key") != key || fieldString(body, "channel_confirmation") != "fresh" ||
			fieldString(body, "launch_id") != launch || fieldString(body, "launch_proof") != proof ||
			fieldString(body, "conversation_ref") != wpConversation || body["bearer_sha256"] != nil {
			t.Error("challenge request did not use the private join form and bound session")
		}
		session := wpSessionView(wpSession, "idle")
		data := wpJoinResult("joined", nil, &session, nil)
		data["readiness_challenge"] = challenge
		return 200, wpOK("session.join", data)
	})
	oldDial := readDial
	readDial = writeDial
	t.Cleanup(func() { readDial = oldDial })
	wpSetBase(t, f.local, false)
	if err := f.local.updateBearers(func(st *bearerStore) error {
		st.Sessions = []sessionEntry{{wpConversation, wpSession, "project", "worker", "example-session", ""}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	dir := launchMaterial(f.local, launch)
	if err := ensureDirectory(dir, "config"); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(filepath.Join(dir, "proof"), []byte(proof), 0600); err != nil {
		t.Fatal(err)
	}
	client := NewClient(f.local, nil)
	if _, err := client.LaunchChannelConfirmation(t.Context(), wpConversation, launch, key, true); err == nil {
		t.Fatal("unbound caller reached the challenge request")
	}
	ctx, err := client.BindSession(t.Context(), wpConversation, wpSession)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := client.LaunchChannelConfirmation(ctx, wpConversation, launch, key, true)
	var data map[string]json.RawMessage
	if err != nil || reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &data) != nil ||
		fieldString(data, "readiness_challenge") != challenge || requests != 1 {
		t.Fatal("attach did not receive the challenge through its bound session")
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
			assertJoinWorkspaceReference(t, tc.root)
		})
	}
}

func joinWorkspaceReference(t *testing.T) string {
	t.Helper()
	request, err := joinRequest(wpConversation, nil, "", "", "", true, "")
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(request.Body, &body); err != nil {
		t.Fatal(err)
	}
	return fieldString(body, "workspace_ref")
}

func assertJoinWorkspaceReference(t *testing.T, root string) {
	t.Helper()
	hash := sha256.Sum256([]byte(root))
	want := base64.RawURLEncoding.EncodeToString(hash[:])
	if got := joinWorkspaceReference(t); got != want {
		t.Fatalf("workspace_ref = %q, want %q", got, want)
	}
}

func TestJoinLinkedWorktreeWorkspaceReference(t *testing.T) {
	for _, tc := range []struct {
		name, config, worktreeConfig, fallback string
		relative, crlf                         bool
	}{
		{name: "absolute paths and spaces"},
		{name: "relative paths and CRLF", relative: true, crlf: true},
		{name: "separate git dir or submodule", fallback: "missing commondir"},
		{name: "common target deleted", fallback: "deleted"},
		{name: "main marker replaced by file", fallback: "replaced"},
		{name: "bare uppercase", config: "[CORE]\n  BARE = TRUE  # example\n", fallback: "config"},
		{name: "bare valueless", config: "[core]\n  bare  ; example\n", fallback: "config"},
		{name: "bare yes", config: "[core]\n  bare = yes\n", fallback: "config"},
		{name: "bare on", config: "[core]\n  bare = \"On\"\n", fallback: "config"},
		{name: "bare one", config: "[core]\n  bare = 1\n", fallback: "config"},
		{name: "redirected", config: "[core]\n\tWoRkTrEe = ../other\n", fallback: "config"},
		{name: "worktree config redirects", worktreeConfig: "[core]\n  worktree = ../other\n", fallback: "config.worktree"},
		{name: "worktree config sets bare", worktreeConfig: "[core]\n  bare = false\n", fallback: "config.worktree"},
		{name: "worktree config unrelated", worktreeConfig: "[core]\n  filemode = true\n"},
		{name: "worktree config includes another file", worktreeConfig: "[includeIf \"gitdir:example/\"]\n  path = more-config\n", fallback: "config.worktree"},
		{name: "ambiguous bare", config: "[core]\n  bare = maybe\n", fallback: "config"},
		{name: "unreadable config", fallback: "missing config"},
		{name: "wrong back reference", fallback: "wrong back reference"},
		{name: "malformed marker", fallback: "malformed marker"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			main := filepath.Join(parent, "main clone")
			common := filepath.Join(main, ".git")
			linked := filepath.Join(parent, "linked tree")
			gitdir := filepath.Join(common, "worktrees", "linked")
			if tc.fallback == "deleted" || tc.fallback == "replaced" {
				// Keep the per-worktree metadata readable when the common target breaks.
				gitdir = filepath.Join(parent, "retained metadata")
			}
			write := func(path, data string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			config := tc.config
			if config == "" {
				config = "[core]\n\tbare = false\n[remote \"example\"]\n\tworktree = ../ignored\n"
			}
			write(filepath.Join(common, "config"), config)
			if tc.worktreeConfig != "" {
				write(filepath.Join(common, "config.worktree"), tc.worktreeConfig)
			}

			linkWorktree := func(root, metadata string) {
				t.Helper()
				marker := filepath.Join(root, ".git")
				adminPath, commonPath, backPath := metadata, common, marker
				if tc.relative {
					adminPath, err = filepath.Rel(root, metadata)
					if err != nil {
						t.Fatal(err)
					}
					commonPath = filepath.Join("..", "..")
					backPath, err = filepath.Rel(metadata, marker)
					if err != nil {
						t.Fatal(err)
					}
				}
				if tc.fallback == "wrong back reference" {
					backPath = filepath.Join(main, ".git")
				}
				lineEnd := "\n"
				if tc.crlf {
					lineEnd = "\r\n"
				}
				if tc.fallback == "malformed marker" {
					write(marker, "invalid: "+adminPath+lineEnd)
				} else {
					write(marker, "gitdir: "+adminPath+lineEnd)
				}
				write(filepath.Join(metadata, "gitdir"), backPath+lineEnd)
				if tc.fallback != "missing commondir" {
					write(filepath.Join(metadata, "commondir"), commonPath+lineEnd)
				}
			}
			linkWorktree(linked, gitdir)
			if tc.fallback == "deleted" || tc.fallback == "replaced" {
				if err := os.RemoveAll(common); err != nil {
					t.Fatal(err)
				}
				if tc.fallback == "replaced" {
					write(common, "")
				}
			}
			if tc.fallback == "missing config" {
				if err := os.Remove(filepath.Join(common, "config")); err != nil {
					t.Fatal(err)
				}
			}
			if tc.worktreeConfig != "" {
				var reads int
				got, err := findWorkspaceRoot(linked, os.Stat, func(path string) ([]byte, error) {
					reads++
					return os.ReadFile(path)
				}, filepath.EvalSymlinks)
				want := main
				if tc.fallback != "" {
					want = linked
				}
				if err != nil || got != want || reads != 5 {
					t.Fatalf("workspace root = %q with %d reads and error %v, want %q with 5 reads", got, reads, err, want)
				}
			}
			if tc.fallback != "" {
				t.Chdir(linked)
				assertJoinWorkspaceReference(t, linked)
				return
			}

			t.Chdir(main)
			assertJoinWorkspaceReference(t, main)
			want := joinWorkspaceReference(t)
			// A worktree created from the linked worktree still uses the same common dir.
			second := filepath.Join(linked, "nested worktree")
			linkWorktree(second, filepath.Join(common, "worktrees", "second"))
			for _, root := range []string{linked, second} {
				t.Chdir(root)
				if got := joinWorkspaceReference(t); got != want {
					t.Fatalf("workspace_ref for %q = %q, want main reference %q", root, got, want)
				}
			}
		})
	}
}

func TestFindWorkspaceRootWindowsPaths(t *testing.T) {
	temp := t.TempDir()
	dirInfo, err := os.Stat(temp)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(temp, "marker")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	fileInfo, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{`C:\example`, `\\server\share\example`} {
		t.Run(prefix, func(t *testing.T) {
			linked, main := filepath.Join(prefix, "linked"), filepath.Join(prefix, "main")
			marker, common := filepath.Join(linked, ".git"), filepath.Join(main, ".git")
			gitdir := filepath.Join(common, "worktrees", "linked")
			adminPath, backPath := gitdir, marker
			adminInput, backInput := gitdir, marker
			if !filepath.IsAbs(prefix) {
				// On Unix the fake returns Windows-form roots for relative metadata.
				adminPath, backPath = "admin", "marker"
				adminInput, backInput = filepath.Join(linked, adminPath), filepath.Join(gitdir, backPath)
			}
			// The fake distinguishes the uncleaned path from a lexically collapsed one.
			commonPath := filepath.FromSlash("alias/../../..")
			files := map[string]string{
				marker:                             "gitdir: " + adminPath + "\r\n",
				filepath.Join(gitdir, "commondir"): commonPath + "\r\n",
				filepath.Join(gitdir, "gitdir"):    backPath + "\r\n",
				filepath.Join(common, "config"):    "[core]\n\tbare = false\n",
			}
			realPaths := map[string]string{
				adminInput: gitdir,
				gitdir + string(filepath.Separator) + commonPath: common,
				backInput: marker,
				common:    common,
				main:      main,
			}
			stat := func(path string) (os.FileInfo, error) {
				switch path {
				case marker:
					return fileInfo, nil
				case common, main:
					return dirInfo, nil
				default:
					return nil, os.ErrNotExist
				}
			}
			read := func(path string) ([]byte, error) {
				value, ok := files[path]
				if !ok {
					return nil, os.ErrNotExist
				}
				return []byte(value), nil
			}
			realpath := func(path string) (string, error) {
				resolved, ok := realPaths[path]
				if !ok {
					return "", os.ErrNotExist
				}
				return resolved, nil
			}
			if got, err := findWorkspaceRoot(linked, stat, read, realpath); err != nil || got != main {
				t.Fatalf("workspace root = %q, error = %v, want %q", got, err, main)
			}
		})
	}
}

func TestFindWorkspaceRootFallsBackToCWD(t *testing.T) {
	cwd := t.TempDir()
	// A test's temp directory may itself sit inside a checkout.
	stat := func(string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	if root, err := findWorkspaceRoot(cwd, stat, nil, nil); err != nil || root != cwd {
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
			command := "agent-bus session join --conversation " + wpConversation + " --project project --role worker --from-intent " + wpIntent + " --choice "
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
				if requestHash != hash || fieldString(body, "choice") != wantChoice || fieldString(body, "from_intent") != wpIntent ||
					fieldString(body, "project") != scope.Project || fieldString(body, "role") != scope.Role {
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
		// other_cancelled_intent names the newest join, with choices, as the bus
		// does for a request with from_intent. cancelled_credential is the bus's
		// refusal of the credential that was sent: it has no choices, and the
		// entry may name another join, for example a menu whose answer was lost.
		for _, state := range []string{"cancelled", "awaiting_acknowledgement", "other_cancelled_intent", "cancelled_credential"} {
			t.Run(form+"/"+state, func(t *testing.T) {
				wantGuidance := state == "cancelled" || state == "cancelled_credential" && form == "join"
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
						data := map[string]any{"intent": &intent}
						if state == "other_cancelled_intent" || state == "cancelled_credential" {
							intent.ID, intent.State = "j-"+strings.Repeat("8", 26), "cancelled"
						}
						if state == "other_cancelled_intent" {
							data["choices"] = nil // the bus sends null when the join has no choices
						}
						return 409, contract.RefusalEnvelope(operation, contract.Refuse(contract.CodeStateConflict).WithData(data))
					default:
						if reused := fieldString(body, "bearer_sha256") == hash; reused == wantGuidance {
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
				guidance := ""
				if wantGuidance {
					guidance = "agent-bus: the join ended (cancelled or expired). Run agent-bus session join --conversation " + wpConversation + " to start a new join.\n"
				}
				if exit != 2 || stderr != guidance {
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

func TestLaunchResumeRetainsCandidateWhileAwaitingApproval(t *testing.T) {
	launch, proof := "l-"+strings.Repeat("z", 26), strings.Repeat("P", 43)
	scope := &JoinScope{Project: "project", Role: "worker"}
	var hash string
	requests := 0
	f := wpFake(t, func(req *http.Request) (int, []byte) {
		body := wpBody(t, req)
		if fieldString(body, "launch_id") != launch || fieldString(body, "launch_proof") != proof {
			t.Error("resume request lost its launch binding")
		}
		requests++
		if requests == 1 {
			hash = fieldString(body, "bearer_sha256")
			pending := wpJoinResult("awaiting_approval", scope, nil, nil)
			intent := pending["intent"].(core.IntentView)
			intent.LaunchID = &launch
			pending["intent"] = intent
			return 200, wpOK("session.join", pending)
		}
		if fieldString(body, "bearer_sha256") != hash {
			t.Error("approval poll changed the retained candidate")
		}
		session := wpSessionView(wpSession, "idle")
		return 200, wpOK("session.join", wpJoinResult("joined", scope, &session, nil))
	})
	wpSetBase(t, f.local, false)
	if err := f.local.updateBearers(func(st *bearerStore) error {
		st.Sessions = []sessionEntry{{wpConversation, wpSession, scope.Project, scope.Role, "example-session", ""}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	dir := launchMaterial(f.local, launch)
	if err := ensureDirectory(dir, "config"); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(filepath.Join(dir, "proof"), []byte(proof), 0600); err != nil {
		t.Fatal(err)
	}
	client := NewClient(f.local, nil)
	ctx, err := client.BindSession(WithLaunch(t.Context(), launch), wpConversation, wpSession)
	if err != nil {
		t.Fatal(err)
	}
	if reply, err := client.AttachRejoin(ctx, wpConversation); err != nil || reply.Code != contract.CodeOK {
		t.Fatalf("resume approval wait = %s, %v", reply.Code, err)
	}
	if reply, err := client.AttachRejoin(WithAttachIntent(ctx, wpIntent), wpConversation); err != nil || reply.Code != contract.CodeOK {
		t.Fatalf("resume approval poll = %s, %v", reply.Code, err)
	}
	if requests != 2 {
		t.Fatalf("resume requests = %d, want 2", requests)
	}
}

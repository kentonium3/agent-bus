package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestReplayMembershipBindingSendsNothing(t *testing.T) {
	var requests int
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		return 0, nil
	})
	exit, raw, stderr := wpMain(t, "", "session", "refresh", "--conversation", wpConversation)
	a := wpAttempt(t, f.local, raw)
	wpAssertRedacted(t, raw, stderr, a.Key, "example-session")
	if exit != 3 || a.Scope.Session == nil {
		t.Fatal("missing membership binding")
	}
	if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
		st.Sessions[0].Session = wpSession
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	// Risk: the reply offers a command that deletes the only record of an uncertain write (D111).
	exit, raw, stderr = wpMain(t, "", "session", "refresh", "--attempt", a.Ref)
	var env struct {
		Code     contract.Code
		Attempt  string
		Data     map[string]string
		NextStep struct {
			Text    string
			Command *string
		} `json:"next_step"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	if exit != 2 || requests != 1 || env.Code != contract.CodeNotMember || env.Attempt != a.Ref ||
		env.NextStep.Command != nil || env.NextStep.Text != contract.NextStepText(contract.CodeNotMember) ||
		len(env.Data) != 2 || env.Data["reason"] != "membership_changed" || env.Data["actor"] != "operator" ||
		bytes.Contains(raw, []byte("--discard")) {
		t.Fatalf("replay under a replacement membership returned %s", raw)
	}
	wpAssertRedacted(t, raw, stderr, a.Key, "example-session")
	if kept := wpAttempt(t, f.local, raw); kept.State != "pending_reconciliation" || kept.Key != a.Key {
		t.Fatal("refused replay did not keep the attempt pending")
	}
	// Risk: without a command, plain text gives the operator no attempt id to reconcile.
	var text bytes.Buffer
	exit = Main([]string{"session", "refresh", "--attempt", a.Ref}, strings.NewReader(""), &text, io.Discard)
	if exit != 2 || requests != 1 || !strings.Contains(text.String(), "\nattempt: "+a.Ref+"\n") ||
		strings.Contains(text.String(), "--discard") {
		t.Fatalf("plain-text replay printed %q", text.String())
	}
	// A deliberate discard still ends the kept attempt.
	if exit, _, _ := wpMain(t, "", "session", "refresh", "--attempt", a.Ref, "--discard"); exit != 0 || requests != 1 {
		t.Fatal("deliberate discard failed")
	}
	if _, err := f.local.readAttempt(a.Ref); !os.IsNotExist(err) {
		t.Fatal("deliberate discard kept the attempt")
	}
}

func TestRotationRecoveryBeforeKeyedRetry(t *testing.T) {
	var rotationKey, rotationHash string
	var joins, refreshes int
	old := "s-" + strings.Repeat("0", 26)
	view := wpSessionView(old, "idle")
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch r.URL.Path {
		case "/v1/session/join":
			joins++
			body := wpBody(t, r)
			key, hash := r.Header.Get("Idempotency-Key"), fieldString(body, "bearer_sha256")
			if joins == 1 {
				rotationKey, rotationHash = key, hash
				return 0, nil
			}
			if rotationKey != key || rotationHash != hash {
				t.Error("rotation replay changed the original request")
			}
			if joins == 2 && bearer == "example-session" {
				return 401, wpRefused("session.join", contract.CodeUnauthenticated)
			}
			if joins != 3 || bearer != "example-base" {
				t.Error("rotation replay selected wrong bearer")
			}
			return 200, wpOK("session.join", wpJoinResult("joined", nil, &view, nil))
		case "/v1/session/refresh":
			refreshes++
			if refreshes == 1 && bearer == "example-session" {
				return 401, wpRefused("session.refresh", contract.CodeUnauthenticated)
			}
			if sha256Hex([]byte(bearer)) != rotationHash {
				t.Error("refresh retry did not use promoted bearer")
			}
			return 200, wpOK("session.refresh", map[string]any{"session": view, "expiry": wpExpiry})
		default:
			t.Error("unexpected operation")
			return 500, nil
		}
	})
	wpSetBase(t, f.local, true)
	c := NewClient(f.local, nil)
	reply, err := c.Join(context.Background(), wpConversation, &JoinScope{Project: "project", Role: "worker"})
	if err != nil || reply.Code != contract.CodeOutcomeUnknown {
		t.Fatal("did not retain lost rotation")
	}
	attempt := wpSingleAttempt(t, f.local)
	exit, raw, stderr := wpMain(t, "", "session", "refresh", "--conversation", wpConversation)
	st, err := f.local.loadBearers()
	if exit != 0 || joins != 3 || refreshes != 2 || err != nil || len(st.Pending) != 0 ||
		sha256Hex([]byte(st.Sessions[0].Bearer)) != rotationHash {
		t.Fatal("triggering command did not recover the rotation")
	}
	wpAssertRedacted(t, raw, stderr, attempt.Key, st.Sessions[0].Bearer, "example-session", "example-base")
}

func TestUnkeyedRotationRecoveryTLS(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	old := "s-" + strings.Repeat("0", 26)
	view := wpSessionView(old, "idle")
	var mu sync.Mutex
	var requests int
	var fixtureBearerPath string
	var key, hash string
	f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		requests++
		n := requests
		bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch n {
		case 1:
			if r.URL.Path != "/v1/session/join" || bearer != "example-session" {
				t.Error("wrong first join bearer")
			}
			key, hash = r.Header.Get("Idempotency-Key"), fieldString(wpBody(t, r), "bearer_sha256")
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
			} else {
				conn.Close()
			}
		case 2, 3, 4, 5:
			op := "session.status"
			if n == 5 {
				op = "session.join"
				if r.Header.Get("Idempotency-Key") != key {
					t.Error("recovery changed the retry key")
				}
			}
			if bearer != "example-session" {
				t.Error("recovery skipped the stored bearer")
			}
			if n == 3 {
				if err := os.Truncate(fixtureBearerPath, 0); err != nil {
					t.Error(err)
				}
			}
			w.WriteHeader(401)
			w.Write(wpRefused(op, contract.CodeUnauthenticated))
		case 6:
			if r.URL.Path != "/v1/session/join" || bearer != "example-base" || r.Header.Get("Idempotency-Key") != key {
				t.Error("rotation replay did not fall back to base")
			}
			w.Write(wpOK("session.join", wpJoinResult("joined", nil, &view, nil)))
		case 7:
			if r.URL.Path != "/v1/session/status" || sha256Hex([]byte(bearer)) != hash || r.Header.Get("Idempotency-Key") != "" {
				t.Error("unkeyed retry did not use promoted bearer")
			}
			w.Write(wpOK("session.status", map[string]any{"sessions": []core.SessionView{view}}))
		default:
			t.Error("unexpected retry")
		}
	}))
	wpSetBase(t, f.local, true)
	c := NewClient(f.local, nil)
	reply, err := c.Join(context.Background(), wpConversation, nil)
	if err != nil || reply.Code != contract.CodeOutcomeUnknown {
		t.Fatal("rotation did not retain the lost attempt")
	}
	mu.Lock()
	fixtureBearerPath = f.local.bearerFile()
	mu.Unlock()
	fixtureStore, err := os.ReadFile(fixtureBearerPath)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := c.BindSession(t.Context(), wpConversation, old)
	if err != nil {
		t.Fatal(err)
	}
	input := Request{Operation: "session.status", Conversation: wpConversation, Query: map[string]string{"project": "project"}}
	checkFirst := func(ctx context.Context, wantCalls int) {
		t.Helper()
		reply, err := c.Call(ctx, input)
		mu.Lock()
		defer mu.Unlock()
		if err != nil || reply.Code != contract.CodeUnauthenticated || requests != wantCalls {
			t.Fatalf("first reply = %s, error = %v, calls = %d", reply.Code, err, requests)
		}
	}
	checkFirst(bound, 2)
	checkFirst(t.Context(), 3)
	_, err = f.local.loadBearers()
	wantRefusal(t, err, contract.CodeUnsafeLocation, "bearer_store")
	if err := os.WriteFile(fixtureBearerPath, fixtureStore, 0600); err != nil {
		t.Fatal(err)
	}
	exit, raw, stderr := wpMain(t, "", "session", "status", "--project", "project", "--conversation", wpConversation)
	mu.Lock()
	defer mu.Unlock()
	if exit != 0 || requests != 7 {
		t.Fatal("unkeyed call did not recover and retry once")
	}
	wpAssertRedacted(t, raw, stderr, key, "example-base", "example-session")
}

func TestJoinReturnsRecoveredRotation(t *testing.T) {
	for _, code := range []contract.Code{contract.CodeOK, contract.CodeUnchanged} {
		t.Run(string(code), func(t *testing.T) { testJoinReturnsRecoveredRotation(t, code) })
	}
}

func testJoinReturnsRecoveredRotation(t *testing.T, code contract.Code) {
	t.Helper()
	view := wpSessionView("s-"+strings.Repeat("0", 26), "idle")
	view.Incarnation = 2
	var requests int
	var rotationKey, rotationHash string
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		if r.URL.Path != "/v1/session/join" {
			t.Fatalf("unexpected route %s", r.URL.Path)
		}
		bearer := r.Header.Get("Authorization")
		key := r.Header.Get("Idempotency-Key")
		hash := fieldString(wpBody(t, r), "bearer_sha256")
		switch requests {
		case 1:
			rotationKey, rotationHash = key, hash
			if bearer != "Bearer example-session" {
				t.Fatal("initial join did not use the stored session bearer")
			}
			return 0, nil
		case 2:
			if key == rotationKey || hash == rotationHash || bearer != "Bearer example-session" {
				t.Fatal("triggering join did not use its own attempt and the stored bearer")
			}
		case 3, 4:
			if key != rotationKey || hash != rotationHash {
				t.Fatal("recovery did not replay the retained request")
			}
			if requests == 4 {
				if bearer != "Bearer example-base" {
					t.Fatal("recovery did not fall back to the base bearer")
				}
				return 200, contract.Envelope("session.join", contract.Result{
					Code: code, Replayed: true, Data: wpJoinResult("joined", nil, &view, nil),
				})
			}
			if bearer != "Bearer example-session" {
				t.Fatal("recovery skipped the stored session bearer")
			}
		default:
			t.Fatal("triggering join was resent after recovery")
		}
		return 401, wpRefused("session.join", contract.CodeUnauthenticated)
	})
	wpSetBase(t, f.local, true)
	c := NewClient(f.local, nil)
	if reply, err := c.Join(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOutcomeUnknown {
		t.Fatalf("initial join: code %s, error %v", reply.Code, err)
	}
	wpSingleAttempt(t, f.local)

	reply, err := c.Join(t.Context(), wpConversation, &JoinScope{Project: "project", Role: "worker"})
	if err != nil || reply.Code != code || !reply.Replayed || requests != 4 {
		t.Fatalf("triggering join: code %s, replayed %t, %d requests, error %v", reply.Code, reply.Replayed, requests, err)
	}
	var membership membershipView
	if err := json.Unmarshal(reply.Data, &membership); err != nil || membership.Session == nil ||
		membership.Session.ID != view.ID || membership.Session.Incarnation != 2 {
		t.Fatalf("triggering join did not return the recovered session: %v", err)
	}
	st, err := f.local.loadBearers()
	if err != nil || len(st.Pending) != 0 || len(st.Sessions) != 1 || sha256Hex([]byte(st.Sessions[0].Bearer)) != rotationHash {
		t.Fatalf("recovery did not settle both pending entries and keep the promoted bearer: %v", err)
	}
	attempts, err := os.ReadDir(filepath.Dir(f.local.attemptFile("")))
	if err != nil || len(attempts) != 0 {
		t.Fatalf("expected both attempts to be removed, got %d remaining: %v", len(attempts), err)
	}
}

func TestWaitingReceiptRotationRecovery(t *testing.T) {
	for _, tc := range []struct {
		name    string
		attach  bool
		invalid bool
	}{
		{name: "attach_recovery", attach: true},
		{name: "ordinary_recovery"},
		{name: "wrong_project", attach: true, invalid: true},
		{name: "wrong_role", attach: true, invalid: true},
		{name: "wrong_digest", attach: true, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope := &JoinScope{Project: "project", Role: "worker"}
			project, role, digest := scope.Project, scope.Role, strings.Repeat("a", 64)
			switch tc.name {
			case "wrong_project":
				project = "other-project"
			case "wrong_role":
				role = "other-role"
			case "wrong_digest":
				digest = strings.Repeat("z", 64)
			}
			policy := map[string]any{"digest": digest, "policy": map[string]any{
				"schema_version": 1, "project": project,
				"expiry": core.Expiry{SessionLeaseSeconds: 90, HeartbeatSeconds: 2, RetirementSeconds: 300,
					ObservationIntervalSeconds: 4, HandoverLeaseSeconds: 30, JoinIntentSeconds: 90,
					LaunchJoinSeconds: 90, StallNotBegunSeconds: 180},
				"role": core.RoleEntry{Role: role, Limit: 2, Capacity: 1, Instructions: "Read the example policy.",
					Grants: []string{"observe"}},
			}}
			waiting := wpJoinResult("awaiting_acknowledgement", scope, nil, policy)
			var key, hash string
			var calls int
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				calls++
				bearer := r.Header.Get("Authorization")
				body := wpBody(t, r)
				gotKey := r.Header.Get("Idempotency-Key")
				gotHash := fieldString(body, "bearer_sha256")
				if r.URL.Path != "/v1/session/join" || gotKey == "" || !hexDigest.Pattern.MatchString(gotHash) {
					t.Fatal("expected a keyed continuity join")
				}
				if calls == 1 {
					if bearer != "Bearer example-session" {
						t.Fatal("first request did not use the old bearer")
					}
					key, hash = gotKey, gotHash
					return 0, nil
				}
				if gotKey != key || gotHash != hash {
					t.Fatal("recovery did not replay the retained request")
				}
				if calls == 2 && bearer == "Bearer example-session" {
					return 401, wpRefused("session.join", contract.CodeUnauthenticated)
				}
				if calls != 3 || bearer != "Bearer example-base" {
					t.Fatal("recovery did not fall back to the base bearer")
				}
				return 200, contract.Envelope("session.join", contract.Result{
					Code: contract.CodeOK, Replayed: true, Data: waiting,
				})
			})
			wpSetBase(t, f.local, true)
			client := NewClient(f.local, nil)
			reply, err := client.AttachRejoin(t.Context(), wpConversation)
			if err != nil || reply.Code != contract.CodeOutcomeUnknown {
				t.Fatalf("initial lost wait returned %s: %v", reply.Code, err)
			}
			a := wpSingleAttempt(t, f.local)
			before, err := f.local.loadBearers()
			if err != nil {
				t.Fatal(err)
			}
			reply, promoted, err := client.replayRotation(t.Context(), before.Sessions[0], before.Pending, tc.attach)
			if promoted != (sessionEntry{}) {
				t.Fatal("waiting reply promoted a session")
			}
			verified := tc.attach && !tc.invalid
			if verified {
				if err != nil || reply.Code != contract.CodeOK || !reply.Replayed {
					t.Fatalf("attach did not recover the waiting receipt: %s, %v", reply.Code, err)
				}
			} else if err != nil || reply.Code != contract.CodeOutcomeUnknown {
				t.Fatalf("recovery accepted an unverified waiting receipt: %s, %v", reply.Code, err)
			}
			after, err := f.local.loadBearers()
			if err != nil {
				t.Fatal(err)
			}
			if calls != 3 || after.Sessions[0] != before.Sessions[0] || len(after.Pending) != 1 {
				t.Fatal("recovery changed the predecessor or discarded the candidate")
			}
			p := after.pending(a.Ref)
			if p == nil || sha256Hex([]byte(p.Bearer)) != hash || !sameString(p.ReplacesSession, &after.Sessions[0].Session) {
				t.Fatal("recovery did not keep the original candidate")
			}
			retained, err := f.local.readAttempt(a.Ref)
			if verified {
				if !os.IsNotExist(err) || !sameString(p.Intent, &wpIntent) || !sameScope(p.Scope, scope) {
					t.Fatal("verified wait did not retain the intent and settle the join journal")
				}
			} else if err != nil || retained.Key != key || p.Intent != nil {
				t.Fatal("recovery accepted the intent or settled an unverified join")
			}
		})
	}
}

func TestReplayToolOperationBindingSendsNothing(t *testing.T) {
	var requests int
	f := wpFake(t, func(*http.Request) (int, []byte) {
		requests++
		return 0, nil
	})
	exit, raw, _ := wpMain(t, "", "session", "refresh", "--conversation", wpConversation)
	if exit != 3 {
		t.Fatalf("wanted an uncertain refresh, exit %d", exit)
	}
	attempt := wpAttempt(t, f.local, raw)
	c := NewClient(f.local, nil)
	ctx, err := c.BindSession(t.Context(), wpConversation, *attempt.Scope.Session)
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.ReplayToolAttempt(ctx, attempt.Ref, "wake.configure", wpConversation)
	refusal, _ := err.(*contract.Refusal)
	if refusal == nil || refusal.Code != contract.CodeUsageInvalid || requests != 1 {
		t.Fatal("a replay for another operation was not refused before dispatch")
	}
	exit, _, _ = wpMain(t, "", "session", "refresh", "--attempt", attempt.Ref)
	if exit != 3 || requests != 2 {
		t.Fatal("the named CLI replay did not dispatch the retained write")
	}
}

func TestHandoverReconcileAttempt(t *testing.T) {
	for _, facet := range []string{"consumption", "handover"} {
		t.Run(facet, func(t *testing.T) {
			requests := 0
			var wire []byte
			var key string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
				if requests == 1 {
					wire, key = body, r.Header.Get("Idempotency-Key")
					return 0, nil
				}
				if string(wire) != string(body) || key != r.Header.Get("Idempotency-Key") {
					t.Fatal("attempt did not recover the original body and key")
				}
				return 200, contract.Envelope("message.reconcile", contract.Result{
					Code: contract.CodeOK, Replayed: true, Data: map[string]any{"delivery": map[string]any{
						"id": "d-" + strings.Repeat("1", 26), "message": "m-" + strings.Repeat("1", 26),
						"recipient": wpSession, "consumption": "pending", "handover": "not_handed", "claim_epoch": 0,
						"handover_epoch": 1, "effect_key": strings.Repeat("0", 64), "evidence": []any{},
						"external_effect": nil, "updated_at": "2026-01-01T00:00:00.000Z",
					}},
				})
			})
			args := []string{"message", "reconcile", "--conversation", wpConversation, "--delivery", "d-" + strings.Repeat("1", 26),
				"--facet", facet, "--outcome", "safe_to_retry"}
			if exit, raw, _ := wpMain(t, "", args...); exit != 2 || !strings.Contains(string(raw), "usage_invalid") || requests != 0 {
				t.Fatal("omitted evidence should fail locally")
			}
			exit, raw, _ := wpMain(t, "", append(args, "--evidence", "provider_rejected")...)
			if exit != 3 || requests != 1 {
				t.Fatalf("expected a retained attempt, exit %d", exit)
			}
			a := wpAttempt(t, f.local, raw)
			client := NewClient(f.local, nil)
			ctx, err := client.BindSession(t.Context(), wpConversation, *a.Scope.Session)
			if err != nil {
				t.Fatal(err)
			}
			reply, err := client.ReplayToolAttempt(ctx, a.Ref, "message.reconcile", wpConversation)
			if facet == "consumption" {
				if err != nil || !reply.Replayed || requests != 2 {
					t.Fatalf("consumption replay: %+v, %v, calls=%d", reply, err, requests)
				}
				return
			}
			if refusal, _ := err.(*contract.Refusal); refusal == nil || refusal.Code != contract.CodeUsageInvalid || requests != 1 {
				t.Errorf("stored handover intent reached the tool transport, calls=%d, err=%v", requests, err)
			}
			if exit, raw, _ := wpMain(t, "", "message", "reconcile", "--attempt", a.Ref); exit != 0 || requests != 2 {
				t.Fatalf("CLI did not recover by attempt alone: exit %d, calls=%d, %s", exit, requests, raw)
			}
		})
	}
}

// Risk: a discard marked its record and stopped before deleting it, and the
// request it gave up is sent after all (AD-10). A marked record is never sent,
// and its credential never reaches a later join.
func TestMarkedRecordIsNeverSent(t *testing.T) {
	// start loses the reply of a join and marks its record, as a discard does
	// before it cleans the store. It returns the hash that the join sent.
	start := func(t *testing.T, active bool, reply func(*http.Request) (int, []byte)) (tlsFixture, attemptRecord, string, *int) {
		t.Helper()
		joins, hash := 0, ""
		var f tlsFixture
		f = wpFake(t, func(r *http.Request) (int, []byte) {
			if r.URL.Path != "/v1/session/join" {
				return reply(r)
			}
			if joins++; joins == 1 {
				hash = fieldString(wpBody(t, r), "bearer_sha256")
				return 0, nil
			}
			return reply(r)
		})
		wpSetBase(t, f.local, active)
		exit, raw, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation)
		a := wpAttempt(t, f.local, raw)
		st, err := f.local.loadBearers()
		if exit != 3 || err != nil || st.pending(a.Ref) == nil {
			t.Fatalf("the join did not keep an attempt and its pending entry: exit %d, load error %v", exit, err)
		}
		if err := NewClient(f.local, nil).writeRecord(&a, "discarded"); err != nil {
			t.Fatal(err)
		}
		return f, a, hash, &joins
	}
	marked := func(t *testing.T, l *Local, ref string) bool {
		t.Helper()
		a, err := l.readAttempt(ref)
		return err == nil && a.State == "discarded"
	}

	t.Run("attempt", func(t *testing.T) {
		f, a, _, joins := start(t, false, func(*http.Request) (int, []byte) {
			t.Error("a request was sent for a marked record")
			return 500, nil
		})
		exit, raw, _ := wpMain(t, "", "session", "join", "--attempt", a.Ref)
		st, err := f.local.loadBearers()
		_, missing := os.Lstat(f.local.attemptFile(a.Ref))
		if exit != 2 || !bytes.Contains(raw, []byte(`"code":"usage_invalid"`)) || bytes.Contains(raw, []byte(a.Ref)) || *joins != 1 {
			t.Errorf("--attempt on a marked record did not answer as for an unknown attempt: exit %d, %d joins sent", exit, *joins)
		}
		if err != nil || st.pending(a.Ref) != nil || !os.IsNotExist(missing) {
			t.Errorf("--attempt on a marked record did not finish the clean-up: entry kept %t, record %v, load error %v", st.pending(a.Ref) != nil, missing, err)
		}
	})

	// The entry of the marked record is still in the store.
	t.Run("later join", func(t *testing.T) {
		later := ""
		_, _, hash, joins := start(t, false, func(r *http.Request) (int, []byte) {
			later = fieldString(wpBody(t, r), "bearer_sha256")
			return 0, nil
		})
		if exit, _, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation); exit != 3 || *joins != 2 {
			t.Fatalf("the later join returned exit %d after %d joins", exit, *joins)
		}
		if !hexDigest.Pattern.MatchString(later) || later == hash {
			t.Error("a later join sent the credential of a marked record")
		}
	})

	t.Run("rotation recovery", func(t *testing.T) {
		refreshes := 0
		f, a, _, joins := start(t, true, func(r *http.Request) (int, []byte) {
			if r.URL.Path != "/v1/session/refresh" {
				t.Errorf("unexpected request to %s", r.URL.Path)
				return 500, nil
			}
			refreshes++
			return 401, wpRefused("session.refresh", contract.CodeUnauthenticated)
		})
		before, err := os.ReadFile(f.local.attemptFile(a.Ref))
		if err != nil {
			t.Fatal(err)
		}
		exit, raw, _ := wpMain(t, "", "session", "refresh", "--conversation", wpConversation)
		after, err := os.ReadFile(f.local.attemptFile(a.Ref))
		if exit != 2 || !bytes.Contains(raw, []byte(`"code":"unauthenticated"`)) || *joins != 1 || refreshes != 1 {
			t.Errorf("rotation recovery did not treat the marked record as missing: exit %d, %d joins, %d refreshes", exit, *joins, refreshes)
		}
		if err != nil || !bytes.Equal(before, after) || !marked(t, f.local, a.Ref) {
			t.Errorf("rotation recovery changed the marked record: %v", err)
		}
	})
}

// Risk: discarding a poll ends the join it polled. The poll took over the
// only entry that names the waiting intent, and the bus refuses a new join
// while the live intent holds that credential's hash (AD-10). After a choice
// from a menu, the old menu entry has the same credential under another
// intent, and an acknowledgement can't use it. The choice's reply is a saved
// one here, because a fresh one removes the menu entry (D117).
func TestDiscardKeepsWaitingJoinEntry(t *testing.T) {
	scope := &JoinScope{Project: "project", Role: "worker"}
	session := wpSessionView(wpSession, "idle")
	scoped := []string{"session", "join", "--conversation", wpConversation, "--project", "project", "--role", "worker"}
	for _, tc := range []struct {
		name string
		// The joins that get a reply before the poll, and the intent that waits.
		joins   [][]string
		waiting string
	}{
		{"scoped join", [][]string{scoped}, wpIntent},
		{"choice from a menu", [][]string{{"session", "join", "--conversation", wpConversation},
			append(slices.Clone(scoped), "--from-intent", wpIntent)}, "j-" + strings.Repeat("9", 26)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			joins, hash := 0, ""
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				if r.URL.Path == "/v1/governance/acknowledge" {
					result := wpAckResult(session)
					result["intent"] = core.IntentView{ID: tc.waiting, State: "joined"}
					return 200, wpOK("governance.acknowledge", result)
				}
				if joins++; joins > len(tc.joins) {
					// The poll's reply is lost.
					return 0, nil
				}
				hash = fieldString(wpBody(t, r), "bearer_sha256")
				if joins < len(tc.joins) {
					return 200, wpOK("session.join", wpJoinResult("available", nil, nil, nil))
				}
				result := wpJoinResult("awaiting_acknowledgement", scope, nil, nil)
				result["intent"] = core.IntentView{ID: tc.waiting, State: "awaiting_acknowledgement", Scope: scope}
				return 200, contract.Envelope("session.join", contract.Result{Code: contract.CodeOK, Data: result, Replayed: len(tc.joins) > 1})
			})
			wpSetBase(t, f.local, false)
			for _, join := range tc.joins {
				if exit, _, _ := wpMain(t, "", join...); exit != 0 {
					t.Fatalf("join returned exit %d", exit)
				}
			}
			exit, raw, _ := wpMain(t, "", scoped...)
			poll := wpAttempt(t, f.local, raw)
			st, err := f.local.loadBearers()
			if p := st.pending(poll.Ref); exit != 3 || joins != len(tc.joins)+1 || err != nil || p == nil ||
				!sameString(p.Intent, &tc.waiting) || len(st.Pending) != len(tc.joins) {
				t.Fatalf("the poll did not take over the waiting join's entry: exit %d, %d joins, %d entries, load error %v", exit, joins, len(st.Pending), err)
			}
			if exit, _, _ := wpMain(t, "", "session", "join", "--attempt", poll.Ref, "--discard"); exit != 0 || joins != len(tc.joins)+1 {
				t.Fatalf("discard returned exit %d after %d joins", exit, joins)
			}
			if _, err := os.Lstat(f.local.attemptFile(poll.Ref)); !os.IsNotExist(err) {
				t.Fatalf("the discard kept the poll's record: %v", err)
			}
			exit, _, _ = wpMain(t, "", "governance", "acknowledge", "--conversation", wpConversation, "--intent", tc.waiting, "--digest", "example")
			st, err = f.local.loadBearers()
			saved, found := st.sessionFor(wpConversation)
			if exit != 0 || err != nil || !found || saved.Session != wpSession || sha256Hex([]byte(saved.Bearer)) != hash {
				t.Fatalf("the waiting join could not be acknowledged after its poll was discarded: exit %d, session saved %t, load error %v", exit, found, err)
			}
		})
	}
}

// Risk: the rule that keeps a waiting join's entry keeps every entry with an
// intent, so a discarded scoped choice stays and pins the menu's intent
// (AD-10). The menu entry holds the same credential, so the scoped entry goes.
func TestDiscardDropsScopedChoiceAndKeepsMenu(t *testing.T) {
	joins := 0
	f := wpFake(t, func(*http.Request) (int, []byte) {
		if joins++; joins == 1 {
			return 200, wpOK("session.join", wpJoinResult("available", nil, nil, nil))
		}
		return 0, nil
	})
	wpSetBase(t, f.local, false)
	if exit, _, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation); exit != 0 {
		t.Fatalf("menu join returned exit %d", exit)
	}
	st, err := f.local.loadBearers()
	if err != nil || len(st.Pending) != 1 || !sameString(st.Pending[0].Intent, &wpIntent) {
		t.Fatalf("the menu join left no entry with its intent: %v", err)
	}
	menu := st.Pending[0]
	exit, raw, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation, "--project", "project", "--role", "worker", "--from-intent", wpIntent)
	choice := wpAttempt(t, f.local, raw)
	st, err = f.local.loadBearers()
	if p := st.pending(choice.Ref); exit != 3 || err != nil || p == nil || p.Bearer != menu.Bearer || !sameString(p.Intent, &wpIntent) || st.pending(menu.Attempt) == nil {
		t.Fatalf("the scoped choice did not get its own entry with the menu's credential and intent: exit %d, load error %v", exit, err)
	}
	if exit, _, _ := wpMain(t, "", "session", "join", "--attempt", choice.Ref, "--discard"); exit != 0 || joins != 2 {
		t.Fatalf("discard returned exit %d after %d joins", exit, joins)
	}
	st, err = f.local.loadBearers()
	if err != nil || st.pending(choice.Ref) != nil || st.pending(menu.Attempt) == nil || len(st.Pending) != 1 {
		t.Fatalf("the discard did not drop the scoped entry and keep the menu entry: scoped kept %t, menu kept %t, load error %v",
			st.pending(choice.Ref) != nil, st.pending(menu.Attempt) != nil, err)
	}
}

// Risk: a join that recovered an older rotation fails to clean up its own
// attempt, which the bus refused. It then hides the result, offers to send
// the refused request again, or leaves an entry with the credential that is
// now installed, which the next join reuses and the bus refuses (AD-10).
func TestRecoveredJoinKeepsReceiptWhenCleanupFails(t *testing.T) {
	failure := errors.New("simulated failure")
	// One row for each failing step. Between them they cover both receipt codes.
	for step, code := range map[string]contract.Code{"marking the record": contract.CodeOK, "cleaning the store": contract.CodeUnchanged} {
		t.Run(step, func(t *testing.T) {
			view := wpSessionView("s-"+strings.Repeat("0", 26), "idle")
			var hashes []string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				hashes = append(hashes, fieldString(wpBody(t, r), "bearer_sha256"))
				switch len(hashes) {
				case 1:
					// The rotation's reply is lost.
					return 0, nil
				case 4:
					// The rotation's replay with the base bearer returns its receipt.
					return 200, contract.Envelope("session.join", contract.Result{
						Code: code, Replayed: true, Data: wpJoinResult("joined", nil, &view, nil),
					})
				}
				return 401, wpRefused("session.join", contract.CodeUnauthenticated)
			})
			wpSetBase(t, f.local, true)
			join := []string{"session", "join", "--conversation", wpConversation}
			exit, raw, _ := wpMain(t, "", join...)
			rotation := wpAttempt(t, f.local, raw)
			if exit != 3 {
				t.Fatalf("the rotation returned exit %d", exit)
			}
			// The triggering join's own record, once it exists.
			own := func() string {
				entries, _ := os.ReadDir(filepath.Dir(f.local.attemptFile("")))
				for _, entry := range entries {
					if ref := strings.TrimSuffix(entry.Name(), ".json"); ref != rotation.Ref {
						return ref
					}
				}
				return ""
			}
			// The failure starts once the rotation is settled, so that it
			// hits only the triggering join's clean-up.
			var ref string
			var saved []byte
			t.Cleanup(func() { crashPoint, saveBearerStore = nil, platform.WriteAtomicStrict })
			crashPoint = func(point string) {
				if point != "settled" || ref != "" {
					return
				}
				ref = own()
				path := f.local.attemptFile(ref)
				if step == "cleaning the store" {
					saveBearerStore = func(string, []byte, os.FileMode) error { return failure }
					return
				}
				// A folder in the record's place refuses the save of the mark.
				var err error
				if saved, err = os.ReadFile(path); err != nil {
					t.Error(err)
				}
				if err := errors.Join(os.Remove(path), os.Mkdir(path, 0700)); err != nil {
					t.Error(err)
				}
			}
			exit, raw, stderr := wpMain(t, "", join...)
			crashPoint, saveBearerStore = nil, platform.WriteAtomicStrict
			var env struct {
				Code     contract.Code
				Replayed bool
				Attempt  *string
				Data     membershipView
				NextStep *struct{ Command *string } `json:"next_step"`
			}
			if err := json.Unmarshal(raw, &env); err != nil {
				t.Fatal(err)
			}
			if exit != 0 || len(hashes) != 4 || env.Code != code || !env.Replayed || env.Attempt != nil ||
				env.NextStep != nil && env.NextStep.Command != nil || env.Data.Session == nil || env.Data.Session.ID != view.ID {
				t.Fatalf("the recovered join did not return the older receipt unchanged: exit %d, code %s, replayed %t, %d requests", exit, env.Code, env.Replayed, len(hashes))
			}
			st, err := f.local.loadBearers()
			if err != nil || len(st.Sessions) != 1 || sha256Hex([]byte(st.Sessions[0].Bearer)) != hashes[0] {
				t.Fatalf("the recovered credential was not installed: %v", err)
			}
			wpAssertRedacted(t, raw, stderr, st.Sessions[0].Bearer, hashes[0], "example-session", "example-base")
			// The refused request is never offered again: only its discard is.
			discard := "agent-bus session join --attempt " + ref + " --discard"
			if rest := strings.ReplaceAll(stderr, discard, ""); strings.Contains(rest, "--attempt") || bytes.Contains(raw, []byte("--attempt")) {
				t.Error("the recovered join offered to send its refused request again")
			}
			if step == "marking the record" {
				if strings.Count(stderr, discard) != 1 || strings.Count(stderr, "\n") != 1 {
					t.Errorf("stderr did not give the discard command in one line: %d lines, command given %d times", strings.Count(stderr, "\n"), strings.Count(stderr, discard))
				}
				// Put the unmarked record back, as a failed save leaves it.
				path := f.local.attemptFile(ref)
				if err := errors.Join(os.Remove(path), os.WriteFile(path, saved, 0600)); err != nil {
					t.Fatal(err)
				}
			} else if kept, err := f.local.readAttempt(ref); err != nil || kept.State != "discarded" || stderr != "" {
				t.Errorf("the record was not left marked without a stderr line: state %q, error %v, %d stderr bytes", kept.State, err, len(stderr))
			}
			if st.pending(ref) == nil {
				t.Fatal("the failed clean-up left no pending entry to test the next join with")
			}
			// The next join must not send the installed credential's hash.
			wpMain(t, "", join...)
			if len(hashes) < 5 || !hexDigest.Pattern.MatchString(hashes[4]) || hashes[4] == hashes[0] {
				t.Errorf("the next join did not send a new hash (%d requests)", len(hashes))
			}
			// A skipped entry stays while its unmarked record can still need it.
			if st, err := f.local.loadBearers(); step == "marking the record" && (err != nil || st.pending(ref) == nil) {
				t.Errorf("the next join removed the entry of a record that still exists: %v", err)
			}
		})
	}
}

// overFiles reads every file in the client's config and state folders.
func overFiles(t *testing.T, l *Local) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, dir := range []string{l.configDir, l.stateDir} {
		if err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			raw, err := os.ReadFile(path)
			files[path] = string(raw)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	return files
}

// Risk (agent-bus#273, D117): a discard deletes the only way back to a session
// that the bus created or can still create. Only an unfinished acknowledgement
// of a first join without a saved session is refused: every other discard
// works as before.
func TestDiscardThatCanLoseASessionIsRefused(t *testing.T) {
	ack := []string{"governance", "acknowledge"}
	for _, tc := range []struct {
		name    string
		prepare func(*testing.T, *overBus, *attemptRecord) // changes the fixture, or names another record
		command []string
		refused bool
	}{
		{"a first join's acknowledgement without a saved session", func(*testing.T, *overBus, *attemptRecord) {}, ack, true},
		{"the session is saved", func(t *testing.T, bus *overBus, _ *attemptRecord) {
			if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
				st.Sessions = []sessionEntry{{ConversationRef: wpConversation, Session: wpSession, Project: "project", Role: "worker", Bearer: "example-session"}}
				return true, nil
			}); err != nil {
				t.Fatal(err)
			}
		}, ack, false},
		{"the record belongs to an earlier session", func(t *testing.T, bus *overBus, a *attemptRecord) {
			if err := bus.local.savePredecessor(a.Ref, wpSession); err != nil {
				t.Fatal(err)
			}
		}, ack, false},
		{"the credential copy is gone", func(t *testing.T, bus *overBus, a *attemptRecord) {
			if err := bus.local.mutateBearers(func(st *bearerStore) (bool, error) { return st.dropPending(a.Ref), nil }); err != nil {
				t.Fatal(err)
			}
		}, ack, false},
		{"another operation", func(t *testing.T, bus *overBus, a *attemptRecord) {
			*a = wpAttempt(t, bus.local, bus.join(t, 3, overLost))
		}, []string{"session", "join"}, false},
		{"the record is already marked discarded", func(t *testing.T, bus *overBus, a *attemptRecord) {
			if err := NewClient(bus.local, nil).writeRecord(a, "discarded"); err != nil {
				t.Fatal(err)
			}
		}, ack, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := overStart(t)
			a := bus.unfinished(t)
			tc.prepare(t, bus, &a)
			before, requests := overFiles(t, bus.local), 0
			exit := 0
			if tc.refused {
				exit = 2
			}
			raw := bus.run(t, exit, func(string, map[string]json.RawMessage) (int, []byte) {
				requests++
				return 0, nil
			}, append(slices.Clone(tc.command), "--attempt", a.Ref, "--discard")...)
			record, _ := bus.kept(t, a.Ref)
			if requests != 0 || record != tc.refused {
				t.Fatalf("the discard sent %d requests and kept the record: %t, want 0 and %t", requests, record, tc.refused)
			}
			if !tc.refused {
				return
			}
			after := overFiles(t, bus.local)
			for path, content := range after {
				if old, existed := before[path]; !existed || old != content {
					t.Errorf("the refused discard changed %s", filepath.Base(path))
				}
			}
			if len(after) != len(before) {
				t.Errorf("the refused discard left %d files, want %d", len(after), len(before))
			}
			advance := "agent-bus enroll advance --conversation " + wpConversation
			want := map[string]any{
				"schema_version": 1.0, "operation": "governance.acknowledge", "status": "refused", "code": "state_conflict",
				"message": contract.Message(contract.CodeStateConflict), "attempt": a.Ref, "warnings": []any{}, "exclusions": []any{},
				"next_step": map[string]any{"text": contract.NextStepText(contract.CodeStateConflict), "command": advance},
				"data": map[string]any{"reason": "unfinished_join", "choices": []any{
					map[string]any{"number": 1.0, "label": "Recover the session or continue the join", "command": advance, "approver": "agent"},
					map[string]any{"number": 2.0, "label": "Give up the join", "command": "agent-bus session cancel --intent " + wpIntent, "approver": "agent"},
				}},
			}
			var got map[string]any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if fields := differingFields(got, want); len(fields) != 0 {
				t.Errorf("the refusal has code %v and differs in %v", got["code"], fields)
			}
			if err := overResponseSchema(t, "governance.acknowledge").Validate(got); err != nil {
				t.Errorf("the refusal fails the frozen schema: %v", err)
			}
			// Each command that the refusal gives runs as it is printed.
			for command, path := range map[string]string{advance: "/v1/governance/acknowledge", "agent-bus session cancel --intent " + wpIntent: "/v1/session/cancel"} {
				var paths []string
				bus.reply = func(path string, _ map[string]json.RawMessage) (int, []byte) {
					paths = append(paths, path)
					return 0, nil
				}
				// The installed command wires enroll advance in the same way.
				args := append(strings.Fields(command)[1:], "--json")
				if exit := MainWithHandlers(args, strings.NewReader(""), io.Discard, io.Discard, Handlers{"enroll.advance": enrollAdvance}); exit != 3 || !slices.Equal(paths, []string{path}) {
					t.Errorf("%q returned exit %d after the requests %v, want one lost request to %s", command, exit, paths, path)
				}
			}
		})
	}
}

// overResponseSchema compiles the frozen schema of a command's CLI result.
func overResponseSchema(t *testing.T, operation string) *jsonschema.Schema {
	t.Helper()
	root := filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas")
	compiler, id := jsonschema.NewCompiler(), "urn:agent-bus:contract:cli."+operation+".response:1"
	for address, path := range map[string]string{
		"urn:agent-bus:contract:common:1": "common.schema.json", "urn:agent-bus:contract:envelope:1": "envelope.schema.json",
		id: filepath.Join("cli", operation+".response.schema.json"),
	} {
		f, err := os.Open(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(f)
		f.Close()
		if err == nil {
			err = compiler.AddResource(address, doc)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(id)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

// Risk (agent-bus#273, D117, AD-13): the bus refuses to cancel a join that has
// joined, expired or been replaced with a bare conflict, and the agent is left
// without a way on while this machine still holds the join's entry or record.
// A refusal about a join that this machine doesn't know stays as the bus sent it.
func TestRefusedCancelNamesTheWayOn(t *testing.T) {
	conflict := contract.RefusalEnvelope("session.cancel", contract.Refuse(contract.CodeStateConflict))
	for _, tc := range []struct {
		name    string
		prepare func(*overBus, attemptRecord) error
		intent  string
		status  int
		reply   []byte
		way     bool // the refusal names enroll advance
		gone    bool // the record and its copy go
	}{
		{"an entry names the join", func(bus *overBus, a attemptRecord) error { return bus.local.settle(a.Ref, true) }, wpIntent, 409, conflict, true, true},
		{"only a record names the join", func(bus *overBus, _ attemptRecord) error {
			return bus.local.mutateBearers(func(st *bearerStore) (bool, error) {
				st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool { return p.Intent != nil })
				return true, nil
			})
		}, wpIntent, 409, conflict, true, false},
		{"nothing on this machine names the join", nil, overOlder, 409, conflict, false, false},
		{"another refusal", nil, wpIntent, 404, contract.RefusalEnvelope("session.cancel", contract.Refuse(contract.CodeNotFound)), false, false},
		{"the cancel is accepted", nil, wpIntent, 200,
			wpOK("session.cancel", map[string]any{"intent": core.IntentView{ID: wpIntent, State: "cancelled", Scope: overScope}}), false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := overStart(t)
			a := bus.unfinished(t)
			if tc.prepare != nil {
				if err := tc.prepare(bus, a); err != nil {
					t.Fatal(err)
				}
			}
			exit := 2
			if tc.status == 200 {
				exit = 0
			}
			raw := bus.run(t, exit, func(string, map[string]json.RawMessage) (int, []byte) { return tc.status, tc.reply }, "session", "cancel", "--intent", tc.intent)
			if record, copy := bus.kept(t, a.Ref); record == tc.gone || copy == tc.gone || tc.status == 200 && bus.names(t, wpIntent) {
				t.Errorf("record kept %t, copy kept %t, want both gone %t; after an accepted cancel no entry may name the join", record, copy, tc.gone)
			}
			var got, sent map[string]any
			if err := errors.Join(json.Unmarshal(raw, &got), json.Unmarshal(tc.reply, &sent)); err != nil {
				t.Fatal(err)
			}
			if tc.way {
				sent["next_step"].(map[string]any)["command"] = "agent-bus enroll advance --conversation " + wpConversation
			}
			if fields := differingFields(got, sent); len(fields) != 0 {
				t.Errorf("the reply has code %v and differs from the bus's reply in %v; the way on is wanted: %t", got["code"], fields, tc.way)
			}
			if err := overResponseSchema(t, "session.cancel").Validate(got); tc.way && err != nil {
				t.Errorf("the reply fails the frozen schema: %v", err)
			}
		})
	}
}

// Risk (agent-bus#273, D117): the store can't be read for a moment, the
// discard takes that as a mark of an earlier session, and its next read works:
// the only record that recovers the session is deleted. The store is
// unreadable while the discard decides, and readable again once it waits for
// the store lock.
func TestDiscardIsNotAllowedByAnUnreadableStore(t *testing.T) {
	bus := overStart(t)
	a := bus.unfinished(t)
	store := bus.local.bearerFile()
	saved, err := os.ReadFile(store)
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := platform.Lock(store + ".lock")
	if err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(store, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	type result struct {
		code contract.Code
		err  error
	}
	done := make(chan result, 1)
	go func() {
		cmd, _ := commandFor("governance.acknowledge")
		reply, err := NewClient(NewLocal(bus.local.configDir, bus.local.stateDir), nil).replay(context.Background(), a.Ref, cmd, true, nil, sessionEntry{})
		done <- result{reply.Code, err}
	}()
	// A discard that got past its decision waits for the store lock now.
	var got result
	select {
	case got = <-done:
	case <-time.After(500 * time.Millisecond):
	}
	if err := errors.Join(platform.WriteAtomic(store, saved, 0600), unlock()); err != nil {
		t.Fatal(err)
	}
	if got == (result{}) {
		got = <-done
	}
	record, copy := bus.kept(t, a.Ref)
	if kept, _ := bus.local.readAttempt(a.Ref); got.err == nil && got.code != contract.CodeStateConflict || !record || !copy || kept.State == "discarded" {
		t.Fatalf("the discard returned code %q (error: %t); record kept %t, copy kept %t, marked discarded %t",
			got.code, got.err != nil, record, copy, kept.State == "discarded")
	}
}

// differingFields names the top-level fields in which two envelopes differ.
// A failure reports these names and never a value, which may be a secret.
func differingFields(got, want map[string]any) []string {
	var fields []string
	for key, value := range want {
		if !reflect.DeepEqual(got[key], value) {
			fields = append(fields, key)
		}
	}
	for key := range got {
		if _, ok := want[key]; !ok {
			fields = append(fields, key)
		}
	}
	slices.Sort(fields)
	return fields
}

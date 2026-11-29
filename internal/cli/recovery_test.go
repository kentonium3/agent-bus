package cli

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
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
	exit, raw, stderr = wpMain(t, "", "session", "refresh", "--attempt", a.Ref)
	if exit != 2 || requests != 1 || !bytes.Contains(raw, []byte("membership_changed")) ||
		!bytes.Contains(raw, []byte("agent-bus session refresh --attempt "+a.Ref+" --discard")) {
		t.Fatal("replay used a replacement membership")
	}
	wpAssertRedacted(t, raw, stderr, a.Key, "example-session")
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
			return 200, wpOK("session.refresh", map[string]any{"session": view})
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
		case 2, 3:
			op := "session.status"
			if n == 3 {
				op = "session.join"
				if r.Header.Get("Idempotency-Key") != key {
					t.Error("recovery changed the retry key")
				}
			}
			if bearer != "example-session" {
				t.Error("recovery skipped the stored bearer")
			}
			w.WriteHeader(401)
			w.Write(wpRefused(op, contract.CodeUnauthenticated))
		case 4:
			if r.URL.Path != "/v1/session/join" || bearer != "example-base" || r.Header.Get("Idempotency-Key") != key {
				t.Error("rotation replay did not fall back to base")
			}
			w.Write(wpOK("session.join", wpJoinResult("joined", nil, &view, nil)))
		case 5:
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
	exit, raw, stderr := wpMain(t, "", "session", "status", "--project", "project", "--conversation", wpConversation)
	mu.Lock()
	defer mu.Unlock()
	if exit != 0 || requests != 5 {
		t.Fatal("unkeyed call did not recover and retry once")
	}
	wpAssertRedacted(t, raw, stderr, key, "example-base", "example-session")
}

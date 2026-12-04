package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestPolicyCacheReadAndWrite(t *testing.T) {
	l := localFixture(t)
	t.Setenv("HOME", t.TempDir())
	expiry := core.Expiry{
		SessionLeaseSeconds: 120, HeartbeatSeconds: 30, RetirementSeconds: 600,
		ObservationIntervalSeconds: 30, HandoverLeaseSeconds: 120, JoinIntentSeconds: 120,
		LaunchJoinSeconds: 120, StallNotBegunSeconds: 120,
	}
	if _, err := l.ReadPolicy(wpConversation); !os.IsNotExist(err) {
		t.Fatal("missing cache did not report an error")
	}
	if err := l.WritePolicy(wpConversation, expiry); err != nil {
		t.Fatal(err)
	}
	got, err := l.ReadPolicy(wpConversation)
	if err != nil || got != expiry {
		t.Fatal("expiry did not round-trip")
	}
	path, err := l.stateFile("policy", wpConversation, ".json", false)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := platform.ReadOwnerFile(path)
	want, _ := contract.Canonical(expiry)
	if err != nil || !bytes.Equal(raw, want) {
		t.Fatal("cache did not hold canonical expiry")
	}
	if runtime.GOOS == "windows" {
		// Windows has no mode bits: a recreated file inherits an unprotected DACL.
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	} else if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReadPolicy(wpConversation); err == nil {
		t.Fatal("cache accepted unsafe mode")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReadPolicy(wpConversation); err == nil {
		t.Fatal("cache accepted corrupt data")
	}
}

func TestJoinAndAcknowledgeCachePolicy(t *testing.T) {
	expiry := core.Expiry{
		SessionLeaseSeconds: 120, HeartbeatSeconds: 30, RetirementSeconds: 600,
		ObservationIntervalSeconds: 30, HandoverLeaseSeconds: 120, JoinIntentSeconds: 120,
		LaunchJoinSeconds: 120, StallNotBegunSeconds: 120,
	}
	var requests int
	var previousHash string
	scope := &JoinScope{Project: "project", Role: "worker"}
	policy := func() any {
		return map[string]any{"digest": "example", "policy": map[string]any{
			"schema_version": 1, "project": "project", "expiry": expiry, "role": map[string]any{
				"role": "worker", "limit": 1, "capacity": 1, "needs_approval": false, "instructions": "example", "grants": []string{},
			},
		}}
	}
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		body := wpBody(t, r)
		hash := fieldString(body, "bearer_sha256")
		view := wpSessionView(wpSession, "idle")
		switch requests {
		case 1:
			previousHash = hash
			return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", scope, nil, policy()))
		case 2:
			if hash != previousHash {
				t.Error("same-scope join did not reuse the pending secret")
			}
			return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", scope, nil, policy()))
		case 3:
			result := wpAckResult(view)
			result["policy"] = policy()
			return 200, wpOK("governance.acknowledge", result)
		case 4:
			return 200, wpOK("session.join", wpJoinResult("joined", scope, &view, nil))
		default:
			t.Error("unexpected write")
			return 500, nil
		}
	})
	wpSetBase(t, f.local, false)
	c := NewClient(f.local, nil)
	for range 2 {
		reply, err := c.Join(context.Background(), wpConversation, scope)
		if err != nil || reply.Code != contract.CodeOK {
			t.Fatalf("join failed with %s, %v", reply.Code, err)
		}
		got, err := f.local.ReadPolicy(wpConversation)
		if err != nil || got != expiry {
			t.Fatal("verified join did not update cache")
		}
	}
	expiry.HeartbeatSeconds = 20
	reply, err := c.Acknowledge(context.Background(), wpConversation, wpIntent, "example", nil)
	if err != nil || reply.Code != contract.CodeOK {
		t.Fatalf("acknowledgement failed with %s, %v", reply.Code, err)
	}
	path, err := f.local.stateFile("policy", wpConversation, ".json", false)
	if err != nil {
		t.Fatal(err)
	}
	before, err := platform.ReadOwnerFile(path)
	var cached core.Expiry
	if err != nil || json.Unmarshal(before, &cached) != nil || cached != expiry {
		t.Fatal("acknowledge policy did not refresh the cache")
	}
	reply, err = c.Join(context.Background(), wpConversation, scope)
	after, readErr := platform.ReadOwnerFile(path)
	if err != nil || reply.Code != contract.CodeOK || readErr != nil || !bytes.Equal(before, after) {
		t.Fatal("continuity rejoin changed the cached policy")
	}
}

func TestPolicyCacheFailureKeepsVerifiedJoin(t *testing.T) {
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", nil, nil,
			map[string]any{"digest": "example", "policy": map[string]any{
				"schema_version": 1, "project": "project", "expiry": core.Expiry{}, "role": map[string]any{
					"role": "worker", "limit": 1, "capacity": 1, "needs_approval": false, "instructions": "example", "grants": []string{},
				},
			}}))
	})
	wpSetBase(t, f.local, false)
	exit, raw, stderr := wpMain(t, "", "session", "join", "--conversation", wpConversation)
	if exit != 0 || strings.Count(stderr, "\n") != 1 || !strings.Contains(stderr, "policy cache") {
		t.Fatal("cache error affected verified join")
	}
	wpAssertRedacted(t, raw, stderr, "example-base", f.local.stateDir)
}

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/wake"
)

// TestAttachManualContinuityAfterPolicyChange covers the manual continuity
// path (#29, #51). A gone session's continuity rejoin meets a republished
// policy: attach presents it and exits with the exact acknowledge command;
// the agent runs that command through the real CLI (base bearer, standing
// only); the restarted attach rejoins as the original session and reaches
// ready. The lost subtest drops the first waiting reply after the server
// committed it, so startup replays the retained attempt first.
// Automatic resume without the restart is slice-4 input (#51).
func TestAttachManualContinuityAfterPolicyChange(t *testing.T) {
	for _, scenario := range []struct {
		name string
		lost bool
	}{
		{"waiting_reply_delivered", false},
		{"waiting_reply_lost", true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var dropWait atomic.Bool
			f := newAttachAcceptanceWithIntercept(t, func(w http.ResponseWriter, r attachRequest) bool {
				if r.read() && r.code == contract.CodeOK && r.data.Intent.State == "awaiting_acknowledgement" &&
					dropWait.CompareAndSwap(true, false) {
					t.Log("dropping the first continuity wait after the real handler committed it")
					conn, _, err := http.NewResponseController(w).Hijack()
					if err != nil {
						t.Error(err)
						return false
					}
					if err := conn.Close(); err != nil {
						t.Error(err)
					}
					return true
				}
				return false
			})
			f.mapWorkspace()
			oldDigest := f.publishRole(1, 4, false)
			seed := f.agentJoin("seed", "", "")
			command := func(intent, digest string) string {
				return fmt.Sprintf("agent-bus governance acknowledge --conversation %s --intent %s --digest %s",
					attachConversation, intent, digest)
			}
			var minted attachResult
			attachMust(t, json.Unmarshal(continuityAcknowledge(t, command(seed.ID, oldDigest)), &minted))
			original := minted.Session.ID
			oldHash := f.agentRequest("seed").body.Hash
			if original == "" || oldHash == "" {
				t.Fatal("initial acknowledgement did not mint the original session and bearer")
			}
			t.Logf("original session=%s old_bearer_sha256=%s base_bearer_sha256=%s", original, oldHash, wiringHash(wiringBase))

			f.clock.step.Add(int64(attachExpiry.SessionLeaseSeconds + 1))
			ctx, cancel := context.WithTimeout(t.Context(), attachTimeout)
			defer cancel()
			expired, err := f.client.Call(ctx, cli.Request{
				Operation: "session.refresh", Conversation: attachConversation, Body: json.RawMessage(`{"schema_version":1}`),
			})
			attachMust(t, err)
			if expired.Code != contract.CodeSessionExpired {
				t.Fatalf("expiring the original session returned %s, want session_expired", expired.Code)
			}
			digest := f.publishRole(2, 4, false)
			t.Logf("republished policy after lease expiry: old digest=%s new digest=%s", oldDigest, digest)

			assertJoin := func(r attachRequest) {
				t.Helper()
				if r.code != contract.CodeOK || r.status != http.StatusOK || r.bearerHash != oldHash ||
					r.body.Pin != "" || r.body.Project != wiringProject || r.body.Role != attachRole ||
					r.key == "" || r.body.Hash == "" || r.body.Hash == oldHash {
					t.Fatalf("expected a successful scoped continuity join on the old bearer, got %+v", r)
				}
			}

			var lost attachRequest
			if scenario.lost {
				// Leave enough time to stop the first attach after it journals the
				// unknown outcome, before its next transport retry.
				slow := attachExpiry
				slow.HeartbeatSeconds = 30
				attachMust(t, f.local.WritePolicy(attachConversation, slow))
				dropWait.Store(true)
				first := f.start()
				lost = first.joinRead(1)
				assertJoin(lost)
				first.await("outcome_unknown after the dropped waiting reply", func() bool {
					return strings.Contains(first.stderr.String(), "outcome_unknown, retrying")
				})
				first.stop()
				if t.Failed() {
					t.FailNow()
				}
				t.Logf("interrupted attach exit=%d stderr=%q", first.code, first.stderr.String())
			}
			waiting := f.startExpecting(2)
			wait := waiting.joinRead(1)
			assertJoin(wait)
			if scenario.lost {
				// Recovery must replay the retained join before any other call.
				f.mu.Lock()
				firstPath := f.requests[waiting.first].path
				f.mu.Unlock()
				if firstPath != "/v1/session/join" {
					t.Fatalf("restarted attach sent %s before replaying the retained join", firstPath)
				}
			}
			var data struct{ Session json.RawMessage }
			attachMust(t, json.Unmarshal(wait.raw, &data))
			if wait.data.Intent.State != "awaiting_acknowledgement" || string(data.Session) != "null" ||
				wait.data.Policy == nil || wait.data.Policy.Digest != digest || wait.replay != scenario.lost {
				t.Fatalf("expected the replacement policy and a null session (replayed=%t), got %s", scenario.lost, wait.raw)
			}
			if scenario.lost && (wait.key != lost.key || wait.body.Hash != lost.body.Hash || !bytes.Equal(wait.raw, lost.raw)) {
				t.Fatal("startup replay did not preserve the lost join key, candidate and saved receipt")
			}
			intent := wait.data.Intent.ID
			select {
			case <-waiting.exited:
			case <-time.After(attachTimeout):
				t.Fatal("attach did not exit after presenting continuity policy")
			}
			// Stopping joins the MCP scanner, so every notification is recorded.
			waiting.stop()
			if t.Failed() {
				t.FailNow()
			}
			presented := 0
			for _, msg := range waiting.messages {
				if msg.Method == launcher.ClaudeChannelMethod && msg.Params.Meta.Intent == intent &&
					msg.Params.Meta.Digest == digest && strings.Contains(msg.Params.Content, "Attach instructions for revision 3.") {
					presented++
				}
			}
			if presented != 1 {
				t.Fatalf("attach presented the replacement policy %d times, want once", presented)
			}
			log := waiting.stderr.String()
			t.Logf("policy wait exit=%d stderr=%q", waiting.code, log)
			var displayed string
			for line := range strings.SplitSeq(log, "\n") {
				if strings.HasPrefix(line, "agent-bus governance acknowledge ") {
					displayed = line
				}
			}
			if displayed != command(intent, digest) || !strings.Contains(log, "agent-bus: acknowledgement_required\n") {
				t.Fatal("attach did not exit with the exact manual acknowledgement command")
			}

			var standing struct {
				Scope, State, Digest string
				AcknowledgedAt       string `json:"acknowledged_at"`
				Session              json.RawMessage
			}
			f.mu.Lock()
			before := len(f.requests)
			f.mu.Unlock()
			attachMust(t, json.Unmarshal(continuityAcknowledge(t, displayed), &standing))
			if standing.Scope != "project" || standing.State != "current" || standing.Digest != digest ||
				standing.AcknowledgedAt == "" || len(standing.Session) != 0 {
				t.Fatalf("expected standing-only acknowledgement, got %+v", standing)
			}
			f.mu.Lock()
			manual := slices.Clone(f.requests[before:])
			f.mu.Unlock()
			if len(manual) != 1 || manual[0].path != "/v1/governance/acknowledge" || manual[0].status != http.StatusOK ||
				manual[0].bearerHash != wiringHash(wiringBase) {
				t.Fatalf("the displayed command sent %d requests, want one acknowledgement on the base bearer", len(manual))
			}

			restarted := f.start()
			joined := restarted.joinRead(1)
			assertJoin(joined)
			if joined.replay || joined.key == wait.key || joined.body.Hash != wait.body.Hash ||
				joined.data.Intent.State != "joined" || joined.data.Intent.ID != intent || joined.data.Session.ID != original {
				t.Fatalf("restart did not freshly rejoin the original session with the same candidate: %s", joined.raw)
			}
			challenge := restarted.notification("", "", "Confirm this wake channel by running:")
			nonce := challenge.Params.Meta.Nonce
			t.Log("responding to the restarted live channel's confirmation")
			if nonce == "" || wake.Main([]string{"attach", "--conversation", attachConversation, "--channel-nonce", nonce},
				nil, nil, nil) != 0 {
				t.Fatal("live channel confirmation failed")
			}
			restarted.await("live refresh and wake_readiness=ready with the rotated candidate", func() bool {
				var liveRefresh, ready bool
				for _, r := range f.requests[restarted.first:] {
					if r.code != contract.CodeOK || r.bearerHash != wait.body.Hash {
						continue
					}
					liveRefresh = liveRefresh || r.path == "/v1/session/refresh" && r.data.Session.ID == original
					ready = ready || r.path == "/v1/observation/report" && r.body.Subject == "wake_readiness" && r.body.Value == "ready"
				}
				return liveRefresh && ready
			})
			attachMust(t, f.store.View(func(tx *storage.Tx) error {
				ready, err := f.h.app.Status.Readiness(tx, original, f.clock.Now())
				if err != nil {
					return err
				}
				if ready.Value == nil || *ready.Value != "ready" || !ready.Fresh {
					return fmt.Errorf("session %s did not reach fresh wake_readiness=ready", original)
				}
				return nil
			}))
			restarted.stop()
			if t.Failed() {
				t.FailNow()
			}
			state, err := f.local.ReadConversation(attachConversation)
			attachMust(t, err)
			if state.Session != original {
				t.Errorf("restart stored session %q, want original %q", state.Session, original)
			}
			f.mu.Lock()
			for _, r := range f.requests[restarted.first:restarted.last] {
				if r.path == "/v1/governance/acknowledge" {
					t.Errorf("restart sent another acknowledgement: HTTP %d %s", r.status, r.code)
				}
			}
			f.mu.Unlock()
			for _, msg := range restarted.messages {
				if msg.Method == launcher.ClaudeChannelMethod && (msg.Params.Meta.Digest != "" ||
					strings.Contains(msg.Params.Content, "governance acknowledge")) {
					t.Errorf("restart requested further acknowledgement: %s", msg.Params.Content)
				}
			}
			if strings.Contains(restarted.stderr.String(), "acknowledgement_required") {
				t.Errorf("restart still required acknowledgement: %s", restarted.stderr.String())
			}
		})
	}
}

func continuityAcknowledge(t *testing.T, command string) json.RawMessage {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := append(strings.Fields(command)[1:], "--json")
	exit := cli.Main(args, nil, &stdout, &stderr)
	t.Logf("CLI %s -> exit=%d reply=%s stderr=%q", command, exit, bytes.TrimSpace(stdout.Bytes()), stderr.String())
	var reply struct {
		Code contract.Code
		Data json.RawMessage
	}
	attachMust(t, json.Unmarshal(stdout.Bytes(), &reply))
	if exit != 0 || reply.Code != contract.CodeOK {
		t.Fatalf("acknowledgement failed with exit=%d code=%s", exit, reply.Code)
	}
	return reply.Data
}

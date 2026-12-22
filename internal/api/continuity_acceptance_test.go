package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/wake"
)

const acknowledgePath = "/v1/governance/acknowledge"

// Risk (agent-bus#231, D97, D103): after an instruction change, attach's
// automatic continuity rejoin parks the seat in acknowledgement wait, blesses
// the stale acknowledgement as current, or keeps the seat on old timers.
func TestAttachAutomaticContinuityAfterPolicyChange(t *testing.T) {
	f := newAttachAcceptance(t)
	// The republished export states another handover lease, which is no longer
	// a source. The admin then changes the lease and restarts, so the rejoin
	// has to present that third value: neither the one the session was first
	// shown nor the export's.
	exported, timers := attachExpiry, attachExpiry
	exported.HandoverLeaseSeconds++
	timers.HandoverLeaseSeconds += 5
	original, oldHash, digest := seedContinuity(t, f, exported)
	f.restart(func(file *adminsettings.File) { file.Defaults["handover_lease_seconds"] = timers.HandoverLeaseSeconds })

	p := f.start()
	joined := p.joinRead(1)
	assertContinuityJoin(t, joined, oldHash)
	var reply struct{ Expiry *core.Expiry }
	attachMust(t, json.Unmarshal(joined.raw, &reply))
	if joined.data.Intent.State != "joined" || joined.data.Session.ID != original || joined.data.Policy != nil ||
		reply.Expiry == nil || *reply.Expiry != timers {
		t.Fatalf("continuity rejoin did not resume the original session with the current expiry: %s", joined.raw)
	}
	assertContinuityReadiness(t, p, original, joined.body.Hash)
	p.stop()
	if t.Failed() {
		t.FailNow()
	}
	if log := p.stderr.String(); strings.Contains(log, "acknowledgement_required") {
		t.Errorf("attach required acknowledgement after resuming: %s", log)
	}
	for _, r := range requestWindow(f, p.first) {
		if r.path == acknowledgePath || r.read() && r.data.Intent.State == "awaiting_acknowledgement" {
			t.Errorf("attach entered acknowledgement after a stale rejoin: %s %s", r.path, r.code)
		}
	}
	assertContinuityPresentations(t, p, joined.data.Intent.ID)
	state, err := f.local.ReadConversation(attachConversation)
	attachMust(t, err)
	if state.Session != original {
		t.Errorf("attach stored session %q, want original %q", state.Session, original)
	}
	attachMust(t, f.store.View(func(tx *storage.Tx) error {
		standing, acknowledged, _, err := f.h.app.Membership.Standing(tx, original, "project")
		if err == nil && (standing != "stale" || acknowledged == digest) {
			t.Errorf("resumed acknowledgement = %s at %s, want stale against the current %s", standing, acknowledged, digest)
		}
		return err
	}))
}

func continuityCommand(intent, digest string) string {
	return fmt.Sprintf("agent-bus governance acknowledge --conversation %s --intent %s --digest %s", attachConversation, intent, digest)
}

func seedContinuity(t *testing.T, f *attachAcceptance, expiry core.Expiry) (original, oldHash, digest string) {
	t.Helper()
	f.mapWorkspace()
	oldDigest := f.publishRole(1, 4, false)
	seed := f.agentJoin("seed", "", "")
	var minted attachResult
	attachMust(t, json.Unmarshal(continuityAcknowledge(t, continuityCommand(seed.ID, oldDigest), contract.CodeOK), &minted))
	original, oldHash = minted.Session.ID, f.agentRequest("seed").body.Hash
	if original == "" || oldHash == "" {
		t.Fatal("initial acknowledgement did not mint the original session and bearer")
	}
	f.clock.step.Add(int64(attachExpiry.SessionLeaseSeconds + 1))
	assertExpiredSession(t, f)
	return original, oldHash, f.publishRoleWithExpiry(2, 4, false, expiry)
}

func assertExpiredSession(t *testing.T, f *attachAcceptance) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), attachTimeout)
	defer cancel()
	reply, err := f.client.Call(ctx, cli.Request{
		Operation: "session.refresh", Conversation: attachConversation, Body: json.RawMessage(`{"schema_version":1}`),
	})
	attachMust(t, err)
	if reply.Code != contract.CodeSessionExpired {
		t.Fatalf("refreshing the expired session returned %s, want session_expired", reply.Code)
	}
}

func assertContinuityJoin(t *testing.T, r attachRequest, oldHash string) {
	t.Helper()
	if r.code != contract.CodeOK || r.status != http.StatusOK || r.bearerHash != oldHash ||
		r.body.Pin != "" || r.body.Project != wiringProject || r.body.Role != attachRole ||
		r.key == "" || r.body.Hash == "" || r.body.Hash == oldHash {
		t.Fatalf("expected a successful scoped continuity join on the old bearer, got %+v", r)
	}
}

func requestCount(f *attachAcceptance) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func requestWindow(f *attachAcceptance, start int) []attachRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests[start:])
}

func assertContinuityReadiness(t *testing.T, p *runningAttach, original, candidateHash string) time.Duration {
	t.Helper()
	challenge := p.notification("", "", "Confirm this wake channel by running:")
	if challenge.Params.Meta.Nonce == "" {
		t.Fatal("rotated channel did not issue a fresh challenge")
	}
	afterChallenge := requestCount(p.f)
	p.await("completed session refresh on the rotated bearer", func() bool {
		for _, r := range p.f.requests[afterChallenge:] {
			if r.path == "/v1/session/refresh" && r.bearerHash == candidateHash &&
				r.status == http.StatusOK && r.code == contract.CodeOK && r.data.Session.ID == original {
				return true
			}
		}
		return false
	})
	isReadiness := func(r attachRequest) bool {
		return r.path == observationPath && r.bearerHash == candidateHash && r.body.Subject == "wake_readiness"
	}
	beforeEcho := requestWindow(p.f, p.first)
	if slices.ContainsFunc(beforeEcho, isReadiness) {
		t.Fatal("attach reported readiness on the rotated bearer before fresh confirmation")
	}
	start := time.Now()
	cutoff := p.readinessCutoff(start)
	if wake.Main([]string{"attach", "--conversation", attachConversation, "--channel-nonce", challenge.Params.Meta.Nonce},
		nil, nil, nil) != 0 {
		t.Fatal("fresh channel confirmation failed")
	}
	report := p.assertReady(p.first+len(beforeEcho), cutoff, original, candidateHash)
	return report.completedAt.Sub(start)
}

func assertContinuityPresentations(t *testing.T, p *runningAttach, intent string, expected ...[2]string) {
	t.Helper()
	presented := make(map[string]int)
	for _, msg := range p.messages {
		if msg.Method != launcher.ClaudeChannelMethod || (msg.Params.Meta.Digest == "" &&
			!strings.Contains(msg.Params.Content, "your instructions") &&
			!strings.Contains(msg.Params.Content, "governance acknowledge")) {
			continue
		}
		index := slices.IndexFunc(expected, func(want [2]string) bool {
			return msg.Params.Meta.Intent == intent && msg.Params.Meta.Digest == want[0] && strings.Contains(msg.Params.Content, want[1])
		})
		if index < 0 {
			t.Errorf("unexpected policy presentation or request for further acknowledgement: %s", msg.Params.Content)
			continue
		}
		presented[expected[index][0]]++
	}
	for _, want := range expected {
		if n := presented[want[0]]; n != 1 {
			t.Errorf("attach presented policy %s %d times, want once", want[0], n)
		}
	}
}

func continuityAcknowledge(t *testing.T, command string, want contract.Code) json.RawMessage {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := append(strings.Fields(command)[1:], "--json")
	exit := cli.Main(args, nil, &stdout, &stderr)
	var reply struct {
		Code contract.Code
		Data json.RawMessage
	}
	attachMust(t, json.Unmarshal(stdout.Bytes(), &reply))
	if exit != contract.ExitCode(want) || reply.Code != want {
		t.Fatalf("acknowledgement returned exit=%d code=%s, want %d %s; stderr=%q",
			exit, reply.Code, contract.ExitCode(want), want, stderr.String())
	}
	return reply.Data
}

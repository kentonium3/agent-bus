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
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/wake"
)

const acknowledgePath = "/v1/governance/acknowledge"

func TestAttachAutomaticContinuityAfterPolicyChange(t *testing.T) {
	for _, scenario := range []struct {
		name                           string
		lost, republish, slowReadiness bool
	}{
		{name: "waiting_reply_delivered"},
		{name: "waiting_reply_lost", lost: true},
		{name: "policy_republished", republish: true},
		{name: "policy_republished_slow_readiness", republish: true, slowReadiness: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			var dropWait, delayStatus, delayReport atomic.Bool
			responseSeconds := 4
			if scenario.slowReadiness {
				responseSeconds = 6 // Each delayed response fits its own read budget.
				delayStatus.Store(true)
				delayReport.Store(true)
			}
			f := newAttachAcceptanceWithTimeout(t, responseSeconds, func(w http.ResponseWriter, request *http.Request, r attachRequest) bool {
				if r.path == wakeStatusPath && delayStatus.CompareAndSwap(true, false) ||
					r.path == observationPath && r.body.Subject == "wake_readiness" && delayReport.CompareAndSwap(true, false) {
					timer := time.NewTimer(readinessPhaseDelay)
					defer timer.Stop()
					select {
					case <-request.Context().Done():
					case <-timer.C:
					}
					return false
				}
				if !r.read() || r.code != contract.CodeOK || r.data.Intent.State != "awaiting_acknowledgement" ||
					!dropWait.CompareAndSwap(true, false) {
					return false
				}
				conn, _, err := http.NewResponseController(w).Hijack()
				if err != nil {
					t.Error(err)
					return false
				}
				if err := conn.Close(); err != nil {
					t.Error(err)
				}
				return true
			})
			original, oldHash, digest := seedContinuity(t, f, attachExpiry)

			var lost attachRequest
			if scenario.lost {
				// Stop after the uncertain outcome is journaled, before its next transport retry.
				slow := attachExpiry
				slow.HeartbeatSeconds = 30
				attachMust(t, f.local.WritePolicy(attachConversation, slow))
				dropWait.Store(true)
				first := f.start()
				lost = first.joinRead(1)
				assertContinuityJoin(t, lost, oldHash)
				first.await("outcome_unknown after the dropped waiting reply", func() bool {
					return strings.Contains(first.stderr.String(), "outcome_unknown, retrying")
				})
				first.stop()
				if t.Failed() {
					t.FailNow()
				}
			}

			p := f.start()
			wait := p.joinRead(1)
			assertContinuityJoin(t, wait, oldHash)
			assertContinuityWaiting(t, wait, digest)
			if wait.replay != scenario.lost {
				t.Fatalf("initial continuity reply replayed=%t, want %t", wait.replay, scenario.lost)
			}
			if scenario.lost && (wait.key != lost.key || wait.body.Hash != lost.body.Hash || !bytes.Equal(wait.raw, lost.raw)) {
				t.Fatal("startup replay did not preserve the lost join key, candidate and saved receipt")
			}
			intent := wait.data.Intent.ID
			command := displayedContinuityCommand(t, p, intent, digest, 3)
			assertMCPContinuityRefused(t, p, intent, digest)
			presentation := [2]string{digest, "Attach instructions for revision 3."}

			keys := map[string]bool{wait.key: true}
			for n := 2; n <= 3; n++ {
				poll := p.joinRead(n)
				assertContinuityJoin(t, poll, oldHash)
				assertContinuityWaiting(t, poll, digest)
				if poll.replay || keys[poll.key] || poll.body.Hash != wait.body.Hash ||
					poll.data.Intent.ID != intent || poll.data.Intent.Deadline != wait.data.Intent.Deadline {
					t.Fatal("waiting poll did not preserve the captured intent, deadline and candidate under a fresh key")
				}
				keys[poll.key] = true
			}

			if scenario.republish {
				newDigest := f.publishRole(3, 4, false)
				// The presentation follows a completed poll of the new policy.
				newCommand := displayedContinuityCommand(t, p, intent, newDigest, 4)
				requests := requestWindow(f, p.first)
				index := slices.IndexFunc(requests, func(r attachRequest) bool {
					return r.read() && r.data.Policy != nil && r.data.Policy.Digest == newDigest
				})
				if index < 0 {
					t.Fatal("republished policy was presented without a completed join poll")
				}
				poll := requests[index]
				assertContinuityJoin(t, poll, oldHash)
				assertContinuityWaiting(t, poll, newDigest)
				if poll.data.Intent.ID != intent || poll.data.Intent.Deadline != wait.data.Intent.Deadline ||
					poll.body.Hash != wait.body.Hash || poll.replay || keys[poll.key] {
					t.Fatal("republished policy did not retain the original intent, deadline and candidate under a fresh key")
				}
				keys[poll.key] = true
				before := requestCount(f)
				continuityAcknowledge(t, command, contract.CodeStateConflict)
				assertContinuityAcknowledgement(t, requestWindow(f, before), http.StatusConflict, contract.CodeStateConflict)
				digest, command = newDigest, newCommand
			}

			before := requestCount(f)
			var standing struct {
				Scope, State, Digest string
				AcknowledgedAt       string `json:"acknowledged_at"`
				Session              json.RawMessage
			}
			attachMust(t, json.Unmarshal(continuityAcknowledge(t, command, contract.CodeOK), &standing))
			if standing.Scope != "project" || standing.State != "current" || standing.Digest != digest ||
				standing.AcknowledgedAt == "" || len(standing.Session) != 0 {
				t.Fatalf("expected standing-only acknowledgement, got %+v", standing)
			}
			manual := requestWindow(f, before)
			assertContinuityAcknowledgement(t, manual, http.StatusOK, contract.CodeOK)
			manualEnd := before + len(manual)

			var joined attachRequest
			p.await("completed continuity rejoin", func() bool {
				for _, r := range f.requests[before:] {
					if r.read() && r.data.Intent.State == "joined" {
						joined = r
						return true
					}
				}
				return false
			})
			assertContinuityJoin(t, joined, oldHash)
			if joined.replay || keys[joined.key] || joined.body.Hash != wait.body.Hash ||
				joined.data.Intent.ID != intent || joined.data.Session.ID != original {
				t.Fatalf("attach did not freshly rejoin the original session on the captured intent and candidate: %s", joined.raw)
			}

			elapsed := assertContinuityReadiness(t, p, original, wait.body.Hash)
			if scenario.slowReadiness && (delayStatus.Load() || delayReport.Load() || elapsed < 2*readinessPhaseDelay) {
				t.Fatalf("readiness completed in %s without both response delays", elapsed)
			}
			p.stop()
			if t.Failed() {
				t.FailNow()
			}
			if log := p.stderr.String(); strings.Contains(log, "acknowledgement_required") {
				t.Errorf("attach still required acknowledgement after resuming: %s", log)
			}
			if scenario.lost {
				requests := requestWindow(f, p.first)
				replay := slices.IndexFunc(requests, func(r attachRequest) bool {
					return r.path == "/v1/session/join" && r.replay && r.key == lost.key
				})
				refresh := slices.IndexFunc(requests, func(r attachRequest) bool { return r.path == "/v1/session/refresh" })
				if replay < 0 || refresh >= 0 && replay >= refresh {
					t.Fatalf("verified replay at position %d must precede first refresh at position %d", replay, refresh)
				}
			}

			state, err := f.local.ReadConversation(attachConversation)
			attachMust(t, err)
			if state.Session != original {
				t.Errorf("attach stored session %q, want original %q", state.Session, original)
			}
			for _, r := range requestWindow(f, manualEnd) {
				if r.path == acknowledgePath {
					t.Errorf("attach sent another acknowledgement: HTTP %d %s", r.status, r.code)
				}
			}
			presentations := [][2]string{presentation}
			if scenario.republish {
				presentations = append(presentations, [2]string{digest, "Attach instructions for revision 4."})
			}
			assertContinuityPresentations(t, p, intent, presentations...)
		})
	}
}

func TestAttachContinuityIntentExpires(t *testing.T) {
	const setupDelay = 3 * time.Second
	const schedulingSlack = time.Second
	const responseTimeoutSeconds = 4
	transport := responseTimeoutSeconds * time.Second
	pollStall := transport / 2
	// The scheduler reserves a final poll at twice the floor and uses half
	// the remaining time for the delay. Leave a full response budget plus
	// slack after simulating a transport stall longer than the old margin.
	finalPollFloor := transport + pollStall + schedulingSlack
	finalPollWindow := 2 * finalPollFloor
	var joinReads atomic.Int32
	var finalDispatch atomic.Bool
	releaseInitial := make(chan struct{})
	type completedPoll struct {
		reply attachRequest
		at    time.Time
		final bool
	}
	heldPoll := make(chan completedPoll, 1)
	cancelled := make(chan time.Time, 1)
	var f *attachAcceptance
	f = newAttachAcceptanceWithTimeout(t, responseTimeoutSeconds, func(_ http.ResponseWriter, request *http.Request, r attachRequest) bool {
		if !r.read() {
			return false
		}
		switch joinReads.Add(1) {
		case 1:
			select {
			case <-releaseInitial:
				return false
			case <-request.Context().Done():
			case <-t.Context().Done():
			}
		case 2:
			stall := time.NewTimer(pollStall)
			defer stall.Stop()
			select {
			case <-stall.C:
			case <-request.Context().Done():
				return true
			case <-t.Context().Done():
				return true
			}
			// The handler's response stays in flight until attach cancels it.
			heldPoll <- completedPoll{reply: r, at: f.clock.Now(), final: finalDispatch.Load()}
			select {
			case <-request.Context().Done():
				cancelled <- f.clock.Now()
			case <-t.Context().Done():
			}
		default:
			return false
		}
		return true
	})
	cfg, err := f.local.ReadConfig()
	attachMust(t, err)
	// Allow time for MCP setup plus the CLI's dial, write and read phases.
	intentLifetime := attachTimeout + 3*transport + finalPollWindow
	f.responseTimeoutSeconds = int((intentLifetime + attachTimeout) / time.Second)
	cfg.ResponseTimeoutSeconds = f.responseTimeoutSeconds
	attachMust(t, f.local.WriteConfig(cfg, nil))
	warm := attachExpiry
	warm.HeartbeatSeconds = 30
	warm.JoinIntentSeconds = int(intentLifetime / time.Second)
	original, oldHash, digest := seedContinuity(t, f, warm)
	attachMust(t, f.local.WritePolicy(attachConversation, warm))
	wallStart := time.Now()
	f.clock.wallStart.Store(&wallStart)
	p := f.startAttach(false, wake.AttachTiming{
		ContinuityPollFloor: finalPollFloor,
		OnContinuityPoll:    finalDispatch.Store,
	})
	wait := p.joinRead(1)
	assertContinuityJoin(t, wait, oldHash)
	assertContinuityWaiting(t, wait, digest)
	intent := wait.data.Intent.ID
	deadline, err := contract.ParseTime(wait.data.Intent.Deadline)
	attachMust(t, err)
	setup, stopSetup := context.WithTimeout(t.Context(), deadline.Sub(f.clock.Now()))
	defer stopSetup()
	delay := time.NewTimer(setupDelay)
	defer delay.Stop()
	select {
	case <-delay.C:
	case <-setup.Done():
		t.Fatal("continuity intent expired during setup")
	case <-p.exited:
		t.Fatalf("attach exited with code %d during setup", p.code)
	}
	stopSetup()
	// Release the initial reply inside the reservation window. Attach has
	// received no earlier waiting reply, so its first follow-up reserves
	// the final poll. Advance the fixture clock to skip the rest of the lease.
	reserveAt := deadline.Add(-finalPollWindow)
	now := f.clock.Now()
	if !now.Before(reserveAt) {
		t.Fatal("continuity setup exhausted the final poll reservation window")
	}
	advancedStart := wallStart.Add(now.Sub(reserveAt))
	f.clock.wallStart.Store(&advancedStart)
	handshake, stopHandshake := context.WithTimeout(t.Context(), deadline.Sub(f.clock.Now()))
	defer stopHandshake()
	close(releaseInitial)
	command := displayedContinuityCommandUntil(t, p, handshake, intent, digest, 3)
	var poll completedPoll
	select {
	case poll = <-heldPoll:
	case <-handshake.Done():
		t.Fatal("final poll did not reach the response hold before the returned deadline")
	}
	stopHandshake()
	if !poll.final {
		t.Fatal("held continuity poll was dispatched without the scheduler's final flag")
	}
	assertContinuityJoin(t, poll.reply, oldHash)
	assertContinuityWaiting(t, poll.reply, digest)
	if !poll.at.Before(deadline) || poll.reply.data.Intent.ID != intent ||
		poll.reply.data.Intent.Deadline != wait.data.Intent.Deadline ||
		poll.reply.replay || poll.reply.key == wait.key || poll.reply.body.Hash != wait.body.Hash {
		t.Fatal("final pre-deadline poll did not preserve the original intent and candidate under a fresh key")
	}
	// Keep stdin open so only natural expiry can produce the required exit.
	timeout := time.NewTimer(deadline.Add(schedulingSlack).Sub(f.clock.Now()))
	defer timeout.Stop()
	select {
	case <-p.exited:
		if p.code != 2 {
			t.Fatalf("attach exited with code %d, want 2", p.code)
		}
		if now := f.clock.Now(); now.Before(deadline) {
			t.Fatalf("attach exited at %s before the original deadline %s", now, deadline)
		}
	case <-timeout.C:
		t.Fatal("attach did not exit at the original deadline")
	}
	select {
	case at := <-cancelled:
		if at.Before(deadline) || at.After(deadline.Add(schedulingSlack)) {
			t.Fatalf("in-flight poll cancelled at %s, want original deadline %s", at, deadline)
		}
	case <-timeout.C:
		t.Fatal("the original deadline did not cancel the in-flight poll")
	}
	p.stop()
	log := p.stderr.String()
	if !strings.Contains(log, "agent-bus: the continuity intent expired.\n"+command+"\n") ||
		!strings.Contains(log, "agent-bus: session_expired\n") {
		t.Fatalf("attach did not report expiry with the manual command: %s", log)
	}
	for _, r := range requestWindow(f, p.first) {
		if r.bearerHash == wait.body.Hash || r.data.Intent.State == "joined" || r.path == acknowledgePath {
			t.Errorf("attach continued with acknowledgement or promotion after expiry: %s %s", r.path, r.code)
		}
	}
	if n := joinReads.Load(); n != 2 {
		t.Errorf("attach made %d waiting decisions, want the initial reply and final bounded poll", n)
	}
	state, err := f.local.ReadConversation(attachConversation)
	attachMust(t, err)
	if state.Session != original {
		t.Errorf("expiry stored session %q, want original %q", state.Session, original)
	}
	before := requestCount(f)
	assertExpiredSession(t, f)
	requests := requestWindow(f, before)
	if len(requests) != 1 || requests[0].bearerHash != oldHash {
		t.Fatal("expiry changed the locally stored bearer")
	}
	assertContinuityPresentations(t, p, intent, [2]string{digest, "Attach instructions for revision 3."})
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

func assertContinuityWaiting(t *testing.T, r attachRequest, digest string) {
	t.Helper()
	var data struct{ Session json.RawMessage }
	attachMust(t, json.Unmarshal(r.raw, &data))
	if r.data.Intent.ID == "" || r.data.Intent.State != "awaiting_acknowledgement" || string(data.Session) != "null" ||
		r.data.Policy == nil || r.data.Policy.Digest != digest {
		t.Fatalf("expected the replacement policy and a null session, got %s", r.raw)
	}
}

func displayedContinuityCommand(t *testing.T, p *runningAttach, intent, digest string, revision int) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), attachTimeout)
	defer cancel()
	return displayedContinuityCommandUntil(t, p, ctx, intent, digest, revision)
}

func displayedContinuityCommandUntil(t *testing.T, p *runningAttach, ctx context.Context, intent, digest string, revision int) string {
	t.Helper()
	instructions := fmt.Sprintf("Attach instructions for revision %d.", revision)
	expected := continuityCommand(intent, digest)
	var message *attachMessage
	if !p.awaitContext(ctx, func() bool {
		for _, candidate := range p.messages {
			if candidate.Method == launcher.ClaudeChannelMethod && candidate.Params.Meta.Intent == intent &&
				candidate.Params.Meta.Digest == digest && strings.Contains(candidate.Params.Content, instructions) {
				message = &candidate
				break
			}
		}
		if message == nil {
			return false
		}
		for line := range strings.SplitSeq(p.stderr.String(), "\n") {
			if line == expected {
				return true
			}
		}
		return false
	}) {
		t.Fatal("attach did not display continuity instructions and acknowledgement command before the deadline")
	}
	if message.Params.Meta.Nonce != "" {
		t.Fatal("continuity policy carried an enrollment nonce")
	}
	return expected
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

func assertMCPContinuityRefused(t *testing.T, p *runningAttach, intent, digest string) {
	t.Helper()
	before := requestCount(p.f)
	p.send(fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"governance_acknowledge","arguments":{"intent":%q,"digest":%q,"channel_nonce":%q}}}`,
		intent, digest, strings.Repeat("a", 43)))
	var response attachMessage
	p.await("MCP continuity acknowledgement refusal", func() bool {
		for _, msg := range p.messages {
			if string(msg.ID) == "2" {
				response = msg
				return true
			}
		}
		return false
	})
	if len(response.Error) != 0 || !response.Result.IsError || response.Result.StructuredContent.Code != contract.CodeForbidden {
		t.Fatalf("MCP continuity acknowledgement did not return a local forbidden envelope: %+v", response)
	}
	for _, r := range requestWindow(p.f, before) {
		// The attach supervisor can independently poll for continuity.
		if r.method != http.MethodGet && r.method != http.MethodHead && !r.read() {
			t.Fatalf("MCP continuity acknowledgement wrote to the bus: %s %s", r.method, r.path)
		}
	}
}

func assertContinuityAcknowledgement(t *testing.T, window []attachRequest, status int, code contract.Code) {
	t.Helper()
	var acknowledgements []attachRequest
	for _, r := range window {
		if r.path == acknowledgePath {
			acknowledgements = append(acknowledgements, r)
		}
	}
	if len(acknowledgements) != 1 || acknowledgements[0].status != status || acknowledgements[0].code != code ||
		acknowledgements[0].bearerHash != wiringHash(wiringBase) {
		t.Fatalf("want exactly one acknowledgement on the base bearer with HTTP %d %s, got %+v", status, code, acknowledgements)
	}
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

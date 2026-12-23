//go:build hostedintegration && (linux || darwin)

package cli

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
)

func init() { hostedAttachTestBuild = true }

func TestHostedCreateWithoutAttach(t *testing.T) {
	// Create-only still claims its command, with zero attach turns.
	for _, provider := range []string{"codex", "claude"} {
		t.Run(provider, func(t *testing.T) {
			f := newHostedFixture(t, provider, "fresh")
			f.expect(false, contract.CodeOK, hostedCreated)
			journal := f.saved(true)
			if f.claim != sha256Hex([]byte(journal.Hosted.Command)) {
				t.Fatal("create without attach did not claim the journaled command")
			}
			if len(f.TurnTexts()) != 0 || journal.HostedTurn != nil {
				t.Fatal("create without attach wrote or dispatched a turn")
			}
		})
	}
}

func TestHostedAttachTurnAndReadiness(t *testing.T) {
	for _, provider := range []string{"codex", "claude"} {
		t.Run(provider, func(t *testing.T) {
			f := newHostedFixture(t, provider, "fresh")
			InstallHostedAttach()
			var beforeWrite atomic.Bool
			f.fault.Store(&hostedFault{"upgrade": func() t3double.Action {
				if f.Counts().Projection == 1 {
					j, err := readDispatchJournal(f.journal, evidenceLaunch)
					beforeWrite.Store(err == nil && j.HostedTurn != nil && j.HostedTurn.Command != j.HostedTurn.Message)
				}
				return t3double.Action{}
			}})
			f.expect(false, contract.CodeOK, hostedCreated)
			if !beforeWrite.Load() {
				t.Fatal("turn identity was unavailable at dispatch upgrade")
			}
			f.fault.Store(nil)
			j := f.saved(true)
			p, err := f.lookup(j.Hosted.Thread)
			if err != nil || len(p.Runs) != 1 || p.Runs[0].UserMessageID != j.HostedTurn.Message {
				t.Fatal("projected run did not match the journaled message")
			}
			turns := f.TurnTexts()
			if len(turns) != 1 || f.Counts().Launch != 1 {
				t.Fatal("expected exactly one create and one attach turn")
			}
			instruction, handle, ok := strings.Cut(turns[0], "\n")
			if !ok || !strings.Contains(instruction, "agent-bus hosted attach "+wpConversation+" "+evidenceLaunch) ||
				handle != hostedHandle+strings.Repeat("a", 22) {
				t.Fatal("turn did not carry the attach command and handle")
			}
			assertHostedAttachFiles(t, f.local, handle, "")
			t.Setenv("T3CODE_THREAD_ID", j.Hosted.Thread)
			proof, challenge := strings.Repeat("P", 43), strings.Repeat("C", 43)
			wpSetBase(t, f.local, false)
			f.agent = hostedAgentFixture(t, f.local, handle, proof, challenge, j.Hosted.Thread, func() {
				f.view["state"] = "ready"
			})
			exit, output := runHostedAttachForAudit(t, handle, nil)
			bearers, err := f.local.loadBearers()
			session, _ := bearers.sessionFor(wpConversation)
			if exit != 0 || err != nil || session.Session != wpSession || session.Bearer == "" || f.view["state"] != "ready" ||
				f.Counts().Launch != 1 || len(f.TurnTexts()) != 1 {
				t.Fatalf("attach did not settle ready, exit %d", exit)
			}
			proofFile := filepath.Join(launchMaterial(f.local, evidenceLaunch), "proof")
			for _, canary := range []struct{ secret, allowed string }{
				{handle, ""}, {proof, proofFile}, {challenge, ""}, {session.Bearer, f.local.bearerFile()},
				{"example-operator", f.local.bearerFile()}, {"example-base", f.local.bearerFile()},
				{f.Code(), ""}, {f.Bearer(), ""},
			} {
				assertHostedAttachFiles(t, f.local, canary.secret, canary.allowed)
				plantHostedAttachFile(t, f.local, filepath.Join(filepath.Dir(f.journal), "audit-plant.journal"), canary.secret)
				if !t3double.CleanText(string(output), canary.secret) {
					t.Fatal("attach output exposed a credential")
				}
				for _, emit := range []func(io.Writer){
					func(io.Writer) { _, _ = io.WriteString(os.Stdout, canary.secret) },
					func(io.Writer) { _, _ = io.WriteString(os.Stderr, canary.secret) },
					func(io.Writer) { log.Print(canary.secret) },
				} {
					_, planted := runHostedAttachForAudit(t, "", emit)
					if t3double.CleanText(string(planted), canary.secret) {
						t.Fatal("attach output scan missed a planted credential")
					}
				}
			}
			secrets := []string{proof, challenge, session.Bearer, "example-operator", "example-base", f.Code(), f.Bearer()}
			if !t3double.CleanText(strings.Join(turns, "\n"), secrets...) {
				t.Fatal("attach turn exposed a reusable credential")
			}
			// Send a disposable turn through the same double after checking the
			// real flow's write count. Each secret must trip the turn scan.
			env, err := t3.Discover(t.Context(), f.runtimeBase, "")
			f.check(err == nil, "plant discovery failed")
			credential, err := t3.NewCredential(env.ID(), f.Bearer(), [2]string{t3.ReadGrant, t3.OperateGrant}, time.Now().Add(time.Minute))
			f.check(err == nil, "plant credential failed")
			f.fence.RLock()
			_, err = env.Dispatch(t.Context(), credential, t3.DispatchInput{ThreadID: j.Hosted.Thread,
				CommandID: rand.Text(), MessageID: rand.Text(), Text: strings.Join(secrets, "\n")})
			f.fence.RUnlock()
			f.check(err == nil, "plant dispatch failed")
			for _, secret := range secrets {
				if t3double.CleanText(strings.Join(f.TurnTexts(), "\n"), secret) {
					t.Fatal("turn capture missed a planted credential")
				}
			}
		})
	}
}

func TestHostedAttachAgentWire(t *testing.T) {
	// FR-006 guards against acknowledging a digest before the agent receives its instructions.
	handle, proof, challenge := strings.Repeat("H", 43), strings.Repeat("P", 43), strings.Repeat("C", 43)
	const thread = "example-thread"
	var agent func(*http.Request) (int, []byte)
	f := wpFake(t, func(req *http.Request) (int, []byte) { return agent(req) })
	wpSetBase(t, f.local, false)
	original := readDial
	readDial = writeDial
	t.Cleanup(func() { readDial = original })
	t.Setenv("T3CODE_THREAD_ID", thread)
	var ready bool
	reply := hostedAgentFixture(t, f.local, handle, proof, challenge, thread, func() { ready = true })
	proofFile := filepath.Join(launchMaterial(f.local, evidenceLaunch), "proof")
	step := 0
	agent = func(req *http.Request) (int, []byte) {
		step++
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatal(err)
		}
		req.Body = io.NopCloser(bytes.NewReader(raw))
		if bytes.Contains(raw, []byte(proof)) != (step == 3) {
			t.Fatalf("wrong proof exposure in request body at step %d", step)
		}
		wpAssertRedacted(t, jsonValue(req.Header), req.URL.String(), proof, handle)
		wantProof, wantHandle := proofFile, ""
		if step == 1 {
			wantProof = ""
			wantHandle = f.local.attemptFile(wpSingleAttempt(t, f.local).Ref)
		}
		if step == 2 {
			if wpSingleAttempt(t, f.local).Operation != "governance.acknowledge" {
				t.Fatal("acknowledgement attempt was unavailable for the proof scan")
			}
			output, err := os.ReadFile(os.Stderr.Name())
			const quoted = "agent-bus: your instructions as worker in project are quoted below, one \"> \" prefix per line.\n" +
				"> example\n> second line\n>\n\n(end of instructions)\n"
			if err != nil || !bytes.Contains(output, []byte(quoted)) {
				t.Error("role instructions were not delivered before acknowledgement of the joined digest")
			}
		}
		assertHostedAttachFiles(t, f.local, proof, wantProof)
		assertHostedAttachFiles(t, f.local, handle, wantHandle)
		status, data := reply(req)
		if bytes.Contains(data, []byte(proof)) != (step == 1) {
			t.Fatalf("wrong proof exposure in response at step %d", step)
		}
		wpAssertRedacted(t, data, "", handle)
		return status, data
	}
	exit, output := runHostedAttachForAudit(t, handle, nil)
	if exit != 0 || !ready || step != 4 {
		t.Fatalf("agent wire flow did not report readiness, exit %d", exit)
	}
	assertHostedAttachFiles(t, f.local, proof, proofFile)
	assertHostedAttachFiles(t, f.local, handle, "")
	wpAssertRedacted(t, output, "", proof, handle, challenge)
}

func TestHostedAttachUncertainJoinHandleOnlyInAttempt(t *testing.T) {
	// A retained handle stays private, including if a generic replay gets the first redemption proof.
	handle, proof := strings.Repeat("H", 43), strings.Repeat("P", 43)
	replay := false
	const thread = "example-thread"
	var wire []byte
	f := wpFake(t, func(req *http.Request) (int, []byte) {
		var err error
		if wire, err = io.ReadAll(req.Body); err != nil || req.URL.Path != "/v1/session/join" {
			t.Fatal("lost-reply fixture did not receive the attach join")
		}
		if replay {
			// The original request was lost before redemption. The replay is the first success.
			return 200, wpOK("session.join", hostedPendingJoin(proof))
		}
		return 0, nil
	})
	wpSetBase(t, f.local, false)
	t.Setenv("T3CODE_THREAD_ID", thread)
	// Seed the controller's D74/D76 journal in the shared state tree.
	journal := launchJournal{Version: 1, ID: evidenceLaunch, Attempt: "0000000000000001",
		Hosted:     &hostedCreate{"create", thread, "environment", strings.Repeat("a", 64), strings.Repeat("b", 64)},
		HostedTurn: &hostedTurn{"dispatch", "message"}}
	path, err := f.local.stateFile("launches", evidenceLaunch, ".journal", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, jsonValue(journal), 0600); err != nil {
		t.Fatal(err)
	}
	exit, output := runHostedAttachForAudit(t, handle, nil)
	var response decodedReply
	if json.Unmarshal(output, &response) != nil || exit != contract.ExitCode(contract.CodeOutcomeUnknown) ||
		response.Operation != "hosted.attach" || response.Code != contract.CodeOutcomeUnknown || response.Status != "uncertain" {
		t.Fatal("lost join reply did not render an uncertain outcome")
	}
	wpAssertRedacted(t, output, "", handle)
	a := wpSingleAttempt(t, f.local)
	var body map[string]json.RawMessage
	if a.Operation != "session.join" || a.State != "unknown" || !bytes.Equal(wire, a.Intent.Body) ||
		json.Unmarshal(a.Intent.Body, &body) != nil || fieldString(body, "attach_handle") != handle {
		t.Fatal("attempt did not retain the original attach intent for replay")
	}
	record := f.local.attemptFile(a.Ref)
	if ownerOnlyMode(record, 0600) != nil || ownerOnlyMode(filepath.Dir(record), 0700) != nil || ownerOnlyMode(f.local.stateDir, 0700) != nil {
		t.Fatal("retained attempt is outside owner-only state")
	}
	if _, err := readDispatchJournal(path, evidenceLaunch); err != nil {
		t.Fatal("launch journal could not be reopened")
	}
	assertHostedAttachFiles(t, f.local, handle, record)
	replay = true
	var stdout, stderr bytes.Buffer
	exit = Main([]string{"session", "join", "--attempt", a.Ref, "--json"}, nil, &stdout, &stderr)
	if exit != 0 {
		t.Fatalf("retained attach join replay exited %d", exit)
	}
	wpAssertRedacted(t, stdout.Bytes(), "", proof, handle)
	wpAssertRedacted(t, stderr.Bytes(), "", proof, handle)
	if bytes.Contains(stdout.Bytes(), []byte(`"launch_proof"`)) {
		t.Fatal("generic join replay printed the private proof field")
	}
}

func runHostedAttachForAudit(t *testing.T, handle string, plant func(io.Writer)) (int, []byte) {
	t.Helper()
	streams, err := os.CreateTemp(t.TempDir(), "attach-output-")
	if err != nil {
		t.Fatal(err)
	}
	defer streams.Close()
	stdout, stderr := os.Stdout, os.Stderr
	defer func() { os.Stdout, os.Stderr = stdout, stderr }()
	os.Stdout, os.Stderr = streams, streams
	defer log.SetOutput(log.Writer())
	log.SetOutput(streams)
	exit := 0
	if plant == nil {
		exit = HostedAttachCommand([]string{wpConversation, evidenceLaunch, "--json"}, strings.NewReader(handle), streams)
	} else {
		plant(streams)
	}
	raw, err := os.ReadFile(streams.Name())
	if err != nil {
		t.Fatal(err)
	}
	return exit, raw
}

func assertHostedAttachFiles(t *testing.T, local *Local, secret, allowed string) {
	t.Helper()
	found := false
	for _, path := range hostedAttachFileHits(t, local, secret) {
		if path != allowed {
			t.Errorf("unexpected credential in %s", path)
		}
		found = found || path == allowed
	}
	if allowed != "" && !found {
		t.Errorf("credential missing from %s", allowed)
	}
}

func plantHostedAttachFile(t *testing.T, local *Local, path, secret string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(secret), 0600); err != nil {
		t.Fatal(err)
	}
	hits := hostedAttachFileHits(t, local, secret)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(hits, path) {
		t.Fatal("file scan missed a planted credential")
	}
}

func hostedAttachFileHits(t *testing.T, local *Local, secret string) []string {
	t.Helper()
	var hits []string
	for _, root := range []string{local.stateDir, local.configDir} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if strings.Contains(entry.Name(), secret) {
				t.Fatal("a CLI path exposed a credential")
			}
			if entry.IsDir() {
				return nil
			}
			if !entry.Type().IsRegular() {
				t.Fatalf("cannot scan non-regular CLI path %s", path)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if !t3double.CleanText(string(raw), secret) {
				hits = append(hits, path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return hits
}

func TestHostedAttachRedemptionReplyDeadline(t *testing.T) {
	const deadline = time.Second
	f := wpFake(t, nil)
	wpSetBase(t, f.local, false)
	t.Setenv("T3CODE_THREAD_ID", "example-thread")
	f.config.ResponseTimeoutSeconds = int(deadline / time.Second)
	if err := f.local.WriteConfig(f.config, f.ca); err != nil {
		t.Fatal(err)
	}
	var received atomic.Bool
	writeDial = func(context.Context, target) (net.Conn, error) {
		client, server := net.Pipe()
		go func() {
			defer server.Close()
			req, err := http.ReadRequest(bufio.NewReader(server))
			if err == nil {
				_, err = io.Copy(io.Discard, req.Body)
				_ = req.Body.Close()
				received.Store(err == nil && req.URL.Path == "/v1/session/join")
			}
			_, _ = io.Copy(io.Discard, server)
		}()
		return client, nil
	}
	started := time.Now()
	exit, _ := runHostedAttachForAudit(t, strings.Repeat("H", 43), nil)
	if !received.Load() || exit != contract.ExitCode(contract.CodeOutcomeUnknown) || time.Since(started) > deadline+2*time.Second {
		t.Fatal("blocked redemption did not return outcome_unknown within its deadline plus two seconds")
	}
}

func TestHostedAttachTaggedCommand(t *testing.T) {
	bin := os.Getenv("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN")
	if bin == "" {
		t.Skip("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN is unset; tagged candidate required")
	}
	home, handle := t.TempDir(), strings.Repeat("H", 43)
	for _, tc := range []struct {
		name, stdin string
		extra       []string
		code        contract.Code
	}{
		{name: "stdin", stdin: handle + "\n", code: contract.CodeCredentialMissing},
		{name: "argv", extra: []string{handle}, code: contract.CodeUsageInvalid},
		{name: "env", code: contract.CodeRequestInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"hosted", "attach", wpConversation, evidenceLaunch, "--json"}, tc.extra...)
			cmd := exec.CommandContext(t.Context(), bin, args...)
			cmd.Env = []string{"HOME=" + home, "XDG_CONFIG_HOME=" + home, "XDG_STATE_HOME=" + home,
				"T3CODE_THREAD_ID=example-thread", "AGENT_BUS_ATTACH_HANDLE=" + handle}
			cmd.Stdin = strings.NewReader(tc.stdin)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			exit, failed := err.(*exec.ExitError)
			var reply decodedReply
			if !failed || exit.ExitCode() != contract.ExitCode(tc.code) ||
				json.Unmarshal(stdout.Bytes(), &reply) != nil || reply.Operation != "hosted.attach" || reply.Code != tc.code {
				t.Fatalf("tagged attach did not return hosted.attach %s", tc.code)
			}
			wpAssertRedacted(t, stdout.Bytes(), stderr.String(), handle)
		})
	}
}

func TestHostedAttachLostDispatchReply(t *testing.T) {
	for _, provider := range []string{"codex", "claude"} {
		t.Run(provider, func(t *testing.T) {
			f := newHostedFixture(t, provider, "fresh")
			InstallHostedAttach()
			f.fault.Store(&hostedFault{"dispatch-after-commit": func() t3double.Action { return t3double.Action{Mode: "drop"} }})
			if got := f.expect(false, contract.CodeOutcomeUnknown, hostedCreated); got.Status != "uncertain" {
				t.Fatal("lost dispatch reply did not return uncertain")
			}
			counts := f.Counts()
			f.expect(true, contract.CodeOutcomeUnknown, counts)
			if f.saved(true).HostedTurn == nil || len(f.TurnTexts()) != 1 || f.Counts() != counts {
				t.Fatal("lost reply discarded the journal or retried the turn")
			}
		})
	}
}

func TestHostedAttachRedactedReplay(t *testing.T) {
	handle := strings.Repeat("H", 43)
	const thread = "example-thread"
	requests := 0
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		return 200, contract.Envelope("session.join", contract.Result{Code: contract.CodeOK, Data: hostedPendingJoin(""), Replayed: true})
	})
	wpSetBase(t, f.local, false)
	t.Setenv("T3CODE_THREAD_ID", thread)
	var out bytes.Buffer
	exit := HostedAttachCommand([]string{wpConversation, evidenceLaunch, "--json"}, strings.NewReader(handle), &out)
	var reply struct {
		Code contract.Code
		Data struct{ Recovery string }
	}
	if err := json.Unmarshal(out.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	_, err := os.Stat(filepath.Join(launchMaterial(f.local, evidenceLaunch), "proof"))
	if exit != contract.ExitCode(contract.CodeCredentialMissing) || requests != 1 || !os.IsNotExist(err) ||
		reply.Code != contract.CodeCredentialMissing ||
		reply.Data.Recovery != "From the launching CLI home, run agent-bus session stop --seat <seat>; it releases once the attach run is shown ended." {
		t.Fatal("redacted replay did not fail with the release limit")
	}
	wpAssertRedacted(t, out.Bytes(), "", handle)
}

func hostedPendingJoin(proof string) map[string]any {
	policy := map[string]any{"digest": strings.Repeat("a", 64), "policy": map[string]any{
		"schema_version": 1, "project": "project",
		"expiry": core.Expiry{SessionLeaseSeconds: 60, HeartbeatSeconds: 5, RetirementSeconds: 120,
			ObservationIntervalSeconds: 10, HandoverLeaseSeconds: 30, JoinIntentSeconds: 60, LaunchJoinSeconds: 30, StallNotBegunSeconds: 60},
		"role": map[string]any{"role": "worker", "limit": 1, "capacity": 1, "needs_approval": false, "instructions": "example\r\nsecond line\u2028", "grants": []string{}},
	}}
	data := wpJoinResult("awaiting_acknowledgement", &JoinScope{Project: "project", Role: "worker"}, nil, policy)
	if proof != "" {
		data["launch_proof"] = proof
	}
	return data
}

func hostedAgentFixture(t *testing.T, local *Local, handle, proof, challenge, thread string, ready func()) func(*http.Request) (int, []byte) {
	step := 0
	session := wpSessionView(wpSession, "idle")
	return func(req *http.Request) (int, []byte) {
		step++
		body := wpBody(t, req)
		auth := req.Header.Get("Authorization")
		switch step {
		case 1:
			if req.URL.Path != "/v1/session/join" || auth != "Bearer example-base" ||
				fieldString(body, "attach_handle") != handle || fieldString(body, "thread_id") != thread ||
				fieldString(body, "launch_id") != evidenceLaunch || fieldString(body, "conversation_ref") != wpConversation ||
				!hexDigest.Pattern.MatchString(fieldString(body, "bearer_sha256")) || body["launch_proof"] != nil || body["workspace_ref"] != nil {
				t.Fatal("wrong authenticated redemption form")
			}
			return 200, wpOK("session.join", hostedPendingJoin(proof))
		case 2:
			dir := launchMaterial(local, evidenceLaunch)
			saved, err := local.launchProof(evidenceLaunch)
			if req.URL.Path != "/v1/governance/acknowledge" || auth != "Bearer example-base" ||
				fieldString(body, "intent") != wpIntent || fieldString(body, "digest") != strings.Repeat("a", 64) ||
				err != nil || string(saved) != proof || ownerOnlyMode(filepath.Join(dir, "proof"), 0600) != nil ||
				ownerOnlyMode(dir, 0700) != nil || ownerOnlyMode(filepath.Dir(dir), 0700) != nil {
				t.Fatal("governance was not acknowledged after publishing the private proof")
			}
			return 200, wpOK("governance.acknowledge", wpAckResult(session))
		case 3, 4:
			st, err := local.loadBearers()
			bound, _ := st.sessionFor(wpConversation)
			if err != nil || bound.Session != session.ID || auth != "Bearer "+bound.Bearer {
				t.Fatal("readiness did not use the bound session")
			}
			if step == 3 {
				if req.URL.Path != "/v1/session/join" || fieldString(body, "channel_confirmation") != "current" ||
					fieldString(body, "launch_proof") != proof {
					t.Fatal("D66 confirmation did not present the launch proof")
				}
				data := wpJoinResult("joined", nil, &session, nil)
				data["readiness_challenge"] = challenge
				return 200, wpOK("session.join", data)
			}
			query := req.URL.Query()
			confirmation, err := core.LaunchReadinessConfirmation(sha256Hex([]byte(proof)), evidenceLaunch, session.ID, challenge, jsonValue(body))
			if err != nil || req.URL.Path != "/v1/observation/report" || fieldString(body, "subject") != "wake_readiness" ||
				fieldString(body, "value") != "ready" || string(body["interval_seconds"]) != "10" ||
				query.Get("launch_id") != evidenceLaunch || query.Get("launch_nonce") != challenge || query.Get("launch_confirmation") != confirmation {
				t.Fatal("D65 report did not confirm the current launch")
			}
			ready()
			return 200, wpOK("observation.report", map[string]any{"observation": map[string]any{"id": "o-" + strings.ToLower(rand.Text()), "applied": true}, "readiness": nil})
		default:
			t.Fatal("attach retried a completed stage")
			return 0, nil
		}
	}
}

// Risk (FR-020): the instructions change between a hosted attach's join and
// its acknowledgement, in either order, and the attach exits: its handle is
// spent, so the seat never starts. Or it acknowledges the replacement without
// showing it, reads again without end, sends its proof anywhere but the read,
// or reports readiness on the interval of the instructions it joined with
// when the confirmation carries the current one.
func TestHostedAttachReadsChangedInstructionsOnce(t *testing.T) {
	const thread, status = "example-thread", "agent-bus seat status --seat example-seat"
	for _, test := range []struct {
		name   string
		code   contract.Code
		twice  bool
		finish int
		resume bool
		unread bool
	}{
		{"old digest", contract.CodeChoiceRequired, false, 6, false, false},
		{"replaced digest", contract.CodeStateConflict, false, 6, false, false},
		{"second change", contract.CodeStateConflict, true, 4, false, false},
		// A resume's read goes out with the retained session's bearer. What
		// the client does with the acknowledgement of a pending resume is
		// not this test's: it stops at that request.
		{"pending resume", contract.CodeChoiceRequired, false, 4, true, false},
		{"read refused", contract.CodeStateConflict, true, 3, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			handle, proof, challenge := strings.Repeat("H", 43), strings.Repeat("P", 43), strings.Repeat("C", 43)
			session := wpSessionView(wpSession, "idle")
			refused := func() (int, []byte) {
				refusal := contract.Refuse(test.code).WithCommand(status)
				if test.code == contract.CodeChoiceRequired {
					refusal = refusal.WithData(map[string]any{"choices": []any{}, "intent": core.IntentView{ID: wpIntent, State: "awaiting_acknowledgement"}})
				}
				return 409, contract.RefusalEnvelope("governance.acknowledge", refusal)
			}
			step, ready, hash, bearer := 0, false, "", "Bearer example-base"
			if test.resume {
				bearer = "Bearer example-retained"
			}
			f := wpFake(t, func(req *http.Request) (int, []byte) {
				if req.URL.Path == "/v1/seat/status" {
					return 200, wpOK("seat.status", map[string]any{"seat": map[string]any{"id": "example-seat", "backend": "hosted",
						"provider": "codex", "state": "starting", "hold_epoch": 3, "reservation": map[string]any{"launch_id": evidenceLaunch,
							"conversation_ref": wpConversation, "mode": "resume", "dispatch": "outstanding",
							"join_deadline": contract.FormatTime(time.Now().Add(time.Minute))}}})
				}
				step++
				body := wpBody(t, req)
				if (body["launch_proof"] != nil) != (step == 3 || step == 5) || step > 1 && body["attach_handle"] != nil {
					t.Fatalf("step %d sent the proof or the handle where it does not belong", step)
				}
				switch step {
				case 1:
					hash = fieldString(body, "bearer_sha256")
					return 200, wpOK("session.join", hostedPendingJoin(proof))
				case 2:
					return refused()
				case 3:
					if test.unread {
						return 409, contract.RefusalEnvelope("session.join", contract.Refuse(contract.CodeStateConflict).WithCommand(status))
					}
					if req.URL.Path != "/v1/session/join" || req.Header.Get("Authorization") != bearer ||
						fieldString(body, "launch_proof") != proof || fieldString(body, "launch_id") != evidenceLaunch ||
						fieldString(body, "from_intent") != wpIntent || fieldString(body, "bearer_sha256") != hash || body["workspace_ref"] != nil {
						t.Fatal("the second read did not name the pending intent with the saved proof and the same bearer")
					}
					data := hostedPendingJoin("")
					policy := data["policy"].(map[string]any)
					policy["digest"] = strings.Repeat("b", 64)
					policy["policy"].(map[string]any)["role"].(map[string]any)["instructions"] = "replacement"
					return 200, wpOK("session.join", data)
				case 4:
					output, err := os.ReadFile(os.Stderr.Name())
					if req.URL.Path != "/v1/governance/acknowledge" || fieldString(body, "digest") != strings.Repeat("b", 64) ||
						err != nil || !bytes.Contains(output, []byte("> replacement\n")) {
						t.Fatal("the replacement was not shown before its digest was acknowledged")
					}
					if test.twice {
						return refused()
					}
					return 200, wpOK("governance.acknowledge", wpAckResult(session))
				case 5:
					data := wpJoinResult("joined", nil, &session, nil)
					data["readiness_challenge"] = challenge
					data["expiry"] = core.Expiry{SessionLeaseSeconds: 90, HeartbeatSeconds: 5, RetirementSeconds: 120,
						ObservationIntervalSeconds: 25, HandoverLeaseSeconds: 30, JoinIntentSeconds: 60, LaunchJoinSeconds: 30, StallNotBegunSeconds: 60}
					return 200, wpOK("session.join", data)
				case 6:
					if string(body["interval_seconds"]) != "25" {
						t.Fatalf("readiness reported interval %s, want the confirmation's 25", body["interval_seconds"])
					}
					ready = true
					return 200, wpOK("observation.report", map[string]any{"observation": map[string]any{"id": "o-" + strings.ToLower(rand.Text()), "applied": true}, "readiness": nil})
				}
				t.Fatal("attach sent a request after it had finished")
				return 0, nil
			})
			wpSetBase(t, f.local, false)
			if test.resume {
				if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
					st.Sessions = []sessionEntry{{wpConversation, wpSession, "project", "worker", "example-retained", "example-seat"}}
					return true, nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			original := readDial
			readDial = writeDial
			t.Cleanup(func() { readDial = original })
			t.Setenv("T3CODE_THREAD_ID", thread)
			exit, output := runHostedAttachForAudit(t, handle, nil)
			if test.resume && step == test.finish {
				return
			}
			if step != test.finish || ready == test.twice || (exit == 0) == test.twice {
				t.Fatalf("exit %d after %d requests (ready %t): %s", exit, step, ready, output)
			}
			if test.twice && !bytes.Contains(output, []byte(`"command":"`+status+`"`)) {
				t.Fatalf("the refusal of a second change names no command: %s", output)
			}
			wpAssertRedacted(t, output, "", proof, handle, challenge)
		})
	}
}

func TestHostedTurnJournalReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "launch.journal")
	create := &hostedCreate{"create", "thread", "environment", strings.Repeat("a", 64), strings.Repeat("b", 64)}
	for _, tc := range []struct {
		name   string
		target *launchTarget
		create *hostedCreate
		turn   *hostedTurn
	}{
		{name: "D63"},
		{name: "D63-target", target: &launchTarget{Endpoint: "fixture"}},
		{name: "D74", create: create},
		{name: "D76", create: create, turn: &hostedTurn{"dispatch", "message"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			journal := launchJournal{Version: 1, ID: evidenceLaunch, Attempt: "0000000000000001", Target: tc.target, Hosted: tc.create, HostedTurn: tc.turn}
			raw := jsonValue(journal)
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			got, err := readDispatchJournal(path, journal.ID)
			if err != nil || !bytes.Equal(jsonValue(got), raw) {
				t.Fatal("journal did not round-trip")
			}
			if tc.turn != nil {
				raw = bytes.Replace(raw, []byte(`"message_id":`), []byte(`"extra":0,"message_id":`), 1)
				if err := os.WriteFile(path, raw, 0600); err != nil {
					t.Fatal(err)
				}
				if _, err := readDispatchJournal(path, journal.ID); err == nil {
					t.Fatal("hosted_turn accepted an unknown member")
				}
			}
		})
	}
}

// Risk: a launch redeemed after its deadline meets a full role, and attach
// prints only state_conflict, so the agent cannot see why or what to run. Or
// attach prints the whole refusal, and a proof in it reaches the transcript.
func TestHostedAttachFullRoleRefusal(t *testing.T) {
	handle, proof := strings.Repeat("H", 43), strings.Repeat("P", 43)
	const command = "agent-bus seat status --seat example-seat"
	f := wpFake(t, func(*http.Request) (int, []byte) {
		return 409, contract.RefusalEnvelope("session.join", contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{
			"reason": "role_full", "seat": "example-seat", "limit": 1, "occupancy": 1, "source": "admin_settings",
			"launch_proof": proof, "attach_handle": handle, "holders": []string{proof},
		}).WithCommand(command))
	})
	wpSetBase(t, f.local, false)
	t.Setenv("T3CODE_THREAD_ID", "example-thread")
	var out bytes.Buffer
	exit := HostedAttachCommand([]string{wpConversation, evidenceLaunch, "--json"}, strings.NewReader(handle), &out)
	var reply decodedReply
	var data map[string]any
	if err := json.Unmarshal(out.Bytes(), &reply); err != nil || json.Unmarshal(reply.Data, &data) != nil {
		t.Fatalf("attach output is not a reply with data: %s", out.Bytes())
	}
	want := map[string]any{"reason": "role_full", "seat": "example-seat", "limit": 1.0, "occupancy": 1.0, "source": "admin_settings"}
	if exit != contract.ExitCode(contract.CodeStateConflict) || reply.Code != contract.CodeStateConflict ||
		!reflect.DeepEqual(data, want) || reply.NextStep == nil || reply.NextStep.Command != command {
		t.Fatalf("full-role refusal lost its explanation or kept more than it: %s", out.Bytes())
	}
	wpAssertRedacted(t, out.Bytes(), "", proof, handle)
}

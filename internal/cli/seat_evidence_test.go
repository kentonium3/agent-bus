package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const evidenceLaunch = "l-00000000000000000000000001"
const evidenceAttempt = "proof1"

func seedLaunchJournal(t *testing.T, client *Client, journal launchJournal) {
	t.Helper()
	path, unlock, err := client.lockLaunch(journal.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if err := platform.WriteAtomic(path, jsonValue(journal), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSeatRecoveryKeepsReportFailureAndUncertainty(t *testing.T) {
	for _, tc := range []struct {
		name             string
		reportCode, want contract.Code
	}{
		{"report refusal", contract.CodeForbidden, contract.CodeForbidden},
		{"unresolved probe", contract.CodeOK, contract.CodeCouldNotCheck},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reads, reports := 0, 0
			view := map[string]any{"id": "seat", "state": "uncertain", "hold_epoch": 3, "reservation": map[string]any{
				"launch_id": evidenceLaunch, "dispatch": "outstanding",
			}}
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				if req.Method == http.MethodGet {
					reads++
					return 200, wpOK("seat.status", map[string]any{"seat": view})
				}
				reports++
				var body map[string]json.RawMessage
				if req.URL.Path != "/v1/seat/report" || json.NewDecoder(req.Body).Decode(&body) != nil ||
					body["dispatch"] != nil || fieldString(body, "process") != "unknown" ||
					fieldString(body, "launch_id") != evidenceLaunch {
					t.Fatalf("invalid process-only report: %s", jsonValue(body))
				}
				if tc.reportCode != contract.CodeOK {
					return 403, wpRefused("seat.report", tc.reportCode)
				}
				return 200, wpOK("seat.report", map[string]any{"seat": view})
			})
			previousRead := readDial
			readDial = writeDial
			t.Cleanup(func() { readDial = previousRead })
			client := NewClient(fixture.local, nil)
			reply, err := client.reconcileSeat(context.Background(), Request{Operation: "seat.status", Query: map[string]string{"seat": "seat"}})
			if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
				reply.Code = refusal.Code
			}
			if reply.Code != tc.want || reads != 2 || reports != 1 {
				t.Fatalf("recovery = %s, reads = %d, reports = %d", reply.Code, reads, reports)
			}
		})
	}
}

func TestSeatRecoveryAccountAndEndpointMismatchKeepLiveLaunch(t *testing.T) {
	for _, name := range []string{"account changed", "endpoint changed", "legacy journal"} {
		t.Run(name, func(t *testing.T) {
			checks, stops := 0, 0
			launch := map[string]any{"launch_id": evidenceLaunch, "conversation_ref": "original-conversation",
				"join_deadline": contract.FormatTime(time.Now().Add(time.Minute)), "dispatch": "completed"}
			view := map[string]any{"id": "seat", "state": "uncertain", "hold_epoch": 3, "machine": "machine", "reservation": launch}
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				if req.Method == http.MethodGet {
					return 200, wpOK("seat.status", map[string]any{"seat": view})
				}
				checks++
				var body map[string]json.RawMessage
				if json.NewDecoder(req.Body).Decode(&body) != nil || fieldString(body, "process") != "unknown" {
					t.Fatalf("cross-endpoint observation = %s", jsonValue(body))
				}
				if req.URL.Path == "/v1/seat/report" {
					return 200, wpOK("seat.report", map[string]any{"seat": view})
				}
				if req.URL.Path != "/v1/session/stop" {
					t.Fatal("unexpected write")
				}
				stops++
				return 200, wpOK("session.stop", map[string]any{"seat": view, "launch": launch, "current": nil})
			})
			previousRead, previousInvoke := readDial, invokeSeatChild
			readDial = writeDial
			invokes := 0
			invokeSeatChild = func(_ launcher.Child, _ context.Context, _ string, input launcher.ChildInput) launcher.ChildResult {
				invokes++
				if name == "endpoint changed" && input.Endpoint == "original-socket" {
					// The child sees a different current endpoint and rejects the pin.
					return launcher.ChildResult{Process: launcher.Unknown}
				}
				return launcher.ChildResult{Process: launcher.Absent}
			}
			t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
			client := NewClient(fixture.local, nil)
			target := &launchTarget{Endpoint: "original-socket"}
			switch name {
			case "account changed":
				target.Account = "previous-account"
			case "legacy journal":
				target = nil
			}
			seedLaunchJournal(t, client, launchJournal{Version: 1, ID: evidenceLaunch, Attempt: evidenceAttempt, Epoch: 2,
				Target: target, End: &dispatchEnd{"completed", contract.FormatTime(time.Now())}})
			_, err := client.reconcileSeat(context.Background(), Request{Operation: "seat.status", Query: map[string]string{"seat": "seat"}})
			if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeCouldNotCheck {
				t.Fatalf("reconcile returned %v", err)
			}
			// Replay after a stop pins the launch, but before it observes the process.
			ctx := context.Background()
			cmd, _ := commandFor("session.stop")
			run, cfg, err := client.writeTarget(ctx, cmd, nil, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			run.attempt = attemptRecord{Version: 1, Ref: evidenceAttempt, Operation: cmd.operation,
				Key: "example-stop-key-12345", Created: contract.FormatTime(time.Now()), Scope: attemptScope{Origin: cfg.Origin}}
			if _, err := client.local.stateFile("attempts", evidenceAttempt, ".json", true); err != nil {
				t.Fatal(err)
			}
			stop := writeCommand{Request: Request{Operation: "session.stop"}, Options: map[string]string{"seat": "seat"}}
			if reply, err := run.prepareSeatWrite(ctx, stop, seatChild(cfg), "", nil); err != nil || reply.Code != "" {
				t.Fatalf("pin stop = %s, %v", reply.Code, err)
			}
			// The server applied the stop but kept the launch: the provider may
			// still run, so neither the first answer nor its replay is ok (#331).
			for _, answer := range []string{"first answer", "replay"} {
				var stderr bytes.Buffer
				stop.Options, stop.Stderr = map[string]string{"attempt": evidenceAttempt}, &stderr
				reply, err := client.seatWrite(ctx, stop)
				assertStopCouldNotCheck(t, answer, reply, err, stderr.String())
				if saved, err := client.local.readAttempt(evidenceAttempt); err != nil || saved.State != "settled" {
					t.Fatalf("%s left the attempt %q, %v", answer, saved.State, err)
				}
			}
			if checks != 3 || stops != 2 || (invokes != 0 && name != "endpoint changed") || (invokes != 2 && name == "endpoint changed") {
				t.Fatalf("reports = %d, stops = %d, child invocations = %d", checks, stops, invokes)
			}
		})
	}
}

// assertStopCouldNotCheck checks the answer of a stop that left the launch reserved.
func assertStopCouldNotCheck(t *testing.T, name string, reply Reply, err error, stderr string) {
	t.Helper()
	refusal, ok := errors.AsType[*contract.Refusal](err)
	if !ok {
		t.Fatalf("%s = %s, %v, want could_not_check", name, reply.Code, err)
	}
	data, _ := refusal.Data.(map[string]string)
	if refusal.Code != contract.CodeCouldNotCheck || contract.ExitCode(refusal.Code) != 3 || contract.Status(refusal.Code) != "uncertain" ||
		data["seat"] != "seat" || len(data) != 1 || refusal.Command != "agent-bus seat status --seat seat" {
		t.Fatalf("%s = %s, data %v, command %q", name, refusal.Code, refusal.Data, refusal.Command)
	}
	want := "agent-bus: the provider of seat seat may still be running. Run the stop again on the seat's machine, as the same user and with the HOME that start used. On macOS, first close the terminal of an attended provider.\n"
	if stderr != want {
		t.Fatalf("%s wrote %q to stderr", name, stderr)
	}
}

// A stop answers by the reservation the server kept, not by the probe (#331).
func TestSessionStopAnswersByKeptReservation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		process launcher.Observation
		after   string // The launch the seat still reserves after the stop.
		kept    bool
	}{
		{"alive after the stop", launcher.Alive, evidenceLaunch, true},
		{"released", launcher.Absent, "", false},
		{"another launch reserved since", launcher.Absent, "l-00000000000000000000000002", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			launch := map[string]any{"launch_id": evidenceLaunch, "conversation_ref": "original-conversation",
				"join_deadline": contract.FormatTime(time.Now().Add(time.Minute)), "dispatch": "completed"}
			view := map[string]any{"id": "seat", "state": "uncertain", "hold_epoch": 3, "machine": "machine", "reservation": launch}
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				if req.Method == http.MethodGet {
					return 200, wpOK("seat.status", map[string]any{"seat": view})
				}
				var body map[string]json.RawMessage
				if req.URL.Path != "/v1/session/stop" || json.NewDecoder(req.Body).Decode(&body) != nil || fieldString(body, "process") != string(tc.process) {
					t.Fatalf("unexpected write %s: %s", req.URL.Path, jsonValue(body))
				}
				after := map[string]any{"id": "seat", "state": "vacant", "hold_epoch": 3, "machine": "machine"}
				if tc.after != "" {
					after["state"], after["reservation"] = "uncertain", map[string]any{"launch_id": tc.after, "dispatch": "completed"}
				}
				return 200, wpOK("session.stop", map[string]any{"seat": after, "launch": launch, "current": nil})
			})
			previousRead, previousInvoke := readDial, invokeSeatChild
			readDial = writeDial
			invokeSeatChild = func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
				return launcher.ChildResult{Process: tc.process}
			}
			t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
			client := NewClient(fixture.local, nil)
			seedLaunchJournal(t, client, launchJournal{Version: 1, ID: evidenceLaunch, Attempt: evidenceAttempt, Epoch: 2,
				Target: &launchTarget{Endpoint: "original-socket"}, End: &dispatchEnd{"completed", contract.FormatTime(time.Now())}})
			var stderr bytes.Buffer
			reply, err := client.seatWrite(context.Background(), writeCommand{Request: Request{Operation: "session.stop", RetryKey: "example-stop-key-12345"},
				Options: map[string]string{"seat": "seat"}, Stderr: &stderr})
			if tc.kept {
				assertStopCouldNotCheck(t, "stop", reply, err, stderr.String())
			} else if err != nil || reply.Code != contract.CodeOK || stderr.Len() != 0 {
				t.Fatalf("stop = %s, %v, stderr %q", reply.Code, err, stderr.String())
			}
		})
	}
}

func TestSeatReceiptPollTransportPreservesAttemptWithoutJournalWrites(t *testing.T) {
	for _, failure := range []string{"pre-cancelled", "zero bytes", "truncated"} {
		t.Run(failure, func(t *testing.T) {
			calls := 0
			body := jsonValue(map[string]string{"seat": "seat"})
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				calls++
				got, _ := io.ReadAll(req.Body)
				if req.Header.Get("Idempotency-Key") != "example-start-key-12345" || string(got) != string(body) {
					t.Fatal("poll changed the original receipt key or request")
				}
				if failure == "truncated" && calls == 1 {
					return 0, nil
				}
				return 409, wpRefused("seat.start", contract.CodeStateConflict)
			})
			client := NewClient(fixture.local, nil)
			cmd, _ := commandFor("seat.start")
			run, cfg, err := client.writeTarget(context.Background(), cmd, nil, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			run.attempt = attemptRecord{Version: 1, Ref: evidenceAttempt, Operation: cmd.operation, Key: "example-start-key-12345",
				Created: contract.FormatTime(time.Now()), Scope: attemptScope{Origin: cfg.Origin}}
			if _, err := client.local.stateFile("attempts", evidenceAttempt, ".json", true); err != nil {
				t.Fatal(err)
			}
			if err := run.recordIntent(map[string]json.RawMessage{"seat": jsonValue("seat")}); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(client.local.attemptFile(evidenceAttempt))
			if err != nil {
				t.Fatal(err)
			}
			goodDial := writeDial
			defer func() { writeDial = goodDial }()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if failure == "pre-cancelled" {
				cancel()
				writeDial = func(context.Context, target) (net.Conn, error) {
					t.Fatal("cancelled poll dialed")
					return nil, nil
				}
			}
			if failure == "zero bytes" {
				writeDial = func(context.Context, target) (net.Conn, error) { return nil, errors.New("test dial failure") }
			}
			reply, err := run.waitSeat(ctx, "", launcher.Child{}, seatLaunch{}, "seat", false)
			if err != nil || reply.Code != contract.CodeOutcomeUnknown || string(reply.Attempt) != `"proof1"` {
				t.Fatalf("failed poll = %s, %s, %v", reply.Code, reply.Attempt, err)
			}
			writeDial = goodDial
			reply, err = run.waitSeat(context.Background(), "", launcher.Child{}, seatLaunch{}, "seat", false)
			if err != nil || reply.Code != contract.CodeStateConflict {
				t.Fatalf("valid receipt = %s, %v", reply.Code, err)
			}
			after, err := os.ReadFile(client.local.attemptFile(evidenceAttempt))
			if err != nil || string(after) != string(before) {
				t.Fatal("receipt polling changed the local attempt")
			}
		})
	}
}

func TestSeatDispatchWritesProductionJournal(t *testing.T) {
	t.Run("completed", func(t *testing.T) { testSeatDispatchJournal(t, "completed") })
	t.Run("empty result", func(t *testing.T) { testSeatDispatchJournal(t, "") })
}

func testSeatDispatchJournal(t *testing.T, dispatch string) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Millisecond)
	launch := map[string]any{"launch_id": evidenceLaunch, "conversation_ref": "original-conversation",
		"join_deadline": contract.FormatTime(now.Add(time.Minute)), "dispatch": "outstanding", "mode": "new"}
	view := map[string]any{"id": "seat", "state": "vacant", "hold_epoch": 3, "workspace": "/workspace", "machine": "machine"}
	client := (*Client)(nil)
	var ref string
	assertJournal := func(complete bool) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(client.local.stateDir, "launches", evidenceLaunch+".journal"))
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		// A completed terminal journal also records the boot it ran in.
		want := 6
		if complete {
			want = 7
		}
		if json.Unmarshal(raw, &fields) != nil || len(fields) != want || complete != (fieldString(fields, "boot_id") != "") || string(fields["schema_version"]) != "1" ||
			fieldString(fields, "launch_id") != evidenceLaunch || string(fields["hold_epoch"]) != "3" {
			t.Fatalf("journal shape = %s", raw)
		}
		journal, err := readDispatchJournal(filepath.Join(client.local.stateDir, "launches", evidenceLaunch+".journal"), evidenceLaunch)
		if err != nil || journal.Target == nil || journal.Target.Endpoint != "pinned-socket" ||
			complete != (journal.End != nil) {
			t.Fatalf("journal = %+v, error %v", journal, err)
		}
		if !complete {
			ref = journal.Attempt
			if string(fields["dispatch_end"]) != "null" || journal.dispatchEvidence(seatLaunch{Dispatch: "outstanding"}) != "unknown" {
				t.Fatalf("dispatch intent = %s", raw)
			}
		} else if journal.Attempt != ref || journal.End.Outcome != "completed" || journal.End.ObservedAt < contract.FormatTime(now) {
			t.Fatalf("completed dispatch = %s", raw)
		}
	}
	starts := 0
	fixture := wpFake(t, func(req *http.Request) (int, []byte) {
		switch req.URL.Path {
		case "/v1/seat/status":
			return 200, wpOK("seat.status", map[string]any{"seat": view})
		case "/v1/seat/start":
			starts++
			if starts == 1 {
				view["state"], view["reservation"] = "starting", launch
				return 200, wpOK("seat.start", map[string]any{"seat": view, "launch": launch, "current": nil})
			}
			return 409, wpRefused("seat.start", contract.CodeStateConflict)
		case "/v1/seat/report":
			if dispatch == "" {
				t.Fatal("unresolved dispatch reported an outcome")
			}
			assertJournal(true)
			return 200, wpOK("seat.report", map[string]any{"seat": view})
		}
		t.Fatalf("unexpected path %s", req.URL.Path)
		return 0, nil
	})
	previousRead, previousInvoke := readDial, invokeSeatChild
	readDial = writeDial
	invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
		if mode == "--dispatch" {
			assertJournal(false)
			if input.Endpoint != "pinned-socket" {
				t.Fatal("dispatch endpoint missing")
			}
			return launcher.ChildResult{Dispatch: dispatch}
		}
		return launcher.ChildResult{Endpoint: "pinned-socket", Process: launcher.Alive}
	}
	t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
	client = NewClient(fixture.local, nil)
	start := writeCommand{Request: Request{Operation: "seat.start", RetryKey: "example-start-key-12345"}, Options: map[string]string{"seat": "seat", "new": "true"}}
	if reply, err := client.seatWrite(context.Background(), start); err != nil || reply.Code != contract.CodeStateConflict {
		t.Fatalf("start = %s, %v", reply.Code, err)
	}
	assertJournal(dispatch != "")
	if dispatch == "" {
		record, err := client.local.readAttempt(ref)
		if err != nil || record.State != "sent" || record.Dispatch == nil || record.Dispatch.State != "dispatching" {
			t.Fatalf("empty reply resolved dispatch: %s, %v, %v", record.State, record.Dispatch, err)
		}
	}
}

// Risk (consent rows): the launch child's consent outcome is not journaled, or
// the operator is still asked to answer a prompt the launcher already confirmed.
func TestSeatStartReplayUsesSavedSeatForConsent(t *testing.T) {
	for _, name := range []string{"valid proof", "corrupt proof", "consent confirmed"} {
		corrupt, consent := name == "corrupt proof", launcher.ConsentNotSeen
		if name == "consent confirmed" {
			consent = launcher.ConsentConfirmed
		}
		t.Run(name, func(t *testing.T) {
			const seat = "saved-seat"
			const endpoint = "pinned-socket"
			launch := map[string]any{"launch_id": evidenceLaunch, "conversation_ref": "original-conversation",
				"join_deadline": contract.FormatTime(time.Now().Add(-time.Second)), "dispatch": "outstanding", "mode": "new"}
			view := map[string]any{"id": seat, "state": "vacant", "hold_epoch": 3, "workspace": "/workspace", "machine": "machine"}
			starts, reads, dispatches := 0, 0, 0
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				switch req.URL.Path {
				case "/v1/seat/status":
					reads++
					if req.URL.Query().Get("seat") != seat {
						t.Fatalf("looked up seat %q instead of saved seat", req.URL.Query().Get("seat"))
					}
					return 200, wpOK("seat.status", map[string]any{"seat": view})
				case "/v1/seat/start":
					starts++
					if starts == 1 {
						view["state"], view["reservation"] = "starting", launch
						return 0, nil
					}
					refusal := contract.Refuse(contract.CodeBusy).WithData(map[string]any{"seat": seat, "launch": launch, "own_reservation": true})
					refusal.RetryAfter = 1
					return 409, contract.RefusalEnvelope("seat.start", refusal)
				case "/v1/seat/report":
					launch["dispatch"] = "completed"
					return 200, wpOK("seat.report", map[string]any{"seat": view})
				}
				t.Fatal("unexpected request")
				return 0, nil
			})
			previousRead, previousInvoke := readDial, invokeSeatChild
			readDial = writeDial
			invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
				if mode == "--dispatch" {
					dispatches++
					if input.Seat != seat || input.ID != evidenceLaunch || input.Endpoint != endpoint {
						t.Fatalf("dispatch of %s fence did not use intended seat and endpoint", input.ID)
					}
					return launcher.ChildResult{Dispatch: "completed", Consent: consent}
				}
				return launcher.ChildResult{Endpoint: endpoint, Process: launcher.Alive}
			}
			t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
			client := NewClient(fixture.local, nil)
			ctx := context.Background()
			start := writeCommand{Request: Request{Operation: "seat.start", RetryKey: "example-start-key-12345"}, Options: map[string]string{"seat": seat, "new": "true"}}
			lost, err := client.seatWrite(ctx, start)
			if err != nil || lost.Code != contract.CodeOutcomeUnknown {
				t.Fatalf("lost reply = %s, %v", lost.Code, err)
			}
			var ref string
			if json.Unmarshal(lost.Attempt, &ref) != nil || !attemptRef.Pattern.MatchString(ref) {
				t.Fatal("start did not return its retained attempt")
			}
			if corrupt {
				proof := filepath.Join(client.local.stateDir, "start-proofs", ref+".proof")
				if err := os.WriteFile(proof, jsonValue(startProof{Epoch: 3, Proof: "different-test-proof"}), 0600); err != nil {
					t.Fatal(err)
				}
			}
			start.Options = map[string]string{"attempt": ref}
			reads = 0
			waited, err := client.seatWrite(ctx, start)
			refusal, ok := errors.AsType[*contract.Refusal](err)
			if !corrupt {
				path, pathErr := client.local.stateFile("launches", evidenceLaunch, ".journal", false)
				if journal, readErr := readDispatchJournal(path, evidenceLaunch); pathErr != nil || readErr != nil || journal.Consent != consent {
					t.Fatalf("journal consent = %q, %v, want %q", journal.Consent, readErr, consent)
				}
			}
			if consent == launcher.ConsentConfirmed {
				if err != nil || waited.Code != contract.CodeBusy || dispatches != 1 {
					t.Fatalf("confirmed consent still asked the operator: %s, %v, dispatches = %d", waited.Code, err, dispatches)
				}
				return
			}
			if corrupt {
				if !ok || refusal.Code != contract.CodeRecordCorrupt || reads != 0 || dispatches != 0 {
					t.Fatalf("corrupt proof = %v, reads = %d, dispatches = %d", err, reads, dispatches)
				}
				path, err := client.local.stateFile(platform.AttemptLocksDir, ref, platform.AttemptLockSuffix, false)
				if err != nil {
					t.Fatal(err)
				}
				unlock, err := platform.LockWithin(path, false, time.Second)
				if err != nil {
					t.Fatalf("early error retained the attempt lock: %v", err)
				}
				if err := unlock(); err != nil {
					t.Fatal(err)
				}
				return
			}
			if !ok || refusal.Code != contract.CodeChoiceRequired || reads != 2 || dispatches != 1 {
				t.Fatalf("replayed consent = %v, reads = %d, dispatches = %d", err, reads, dispatches)
			}
			binary, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			choiceData := refusal.Data.(map[string]any)
			choices := choiceData["choices"].([]seatChoice)
			if choiceData["seat"] != seat || len(choices) != 2 || choices[0].Command == nil ||
				*choices[0].Command != launcher.ShellCommand(binary, "launch-child", "--attach", seat, evidenceLaunch, endpoint) {
				t.Fatalf("consent is not pinned to the saved seat and launch: %v", choiceData)
			}
		})
	}
}

// Risk guarded (round 5, F8): the journal schema closes its two target shapes,
// and process evidence is only as good as the target it is probed through. A
// journal mixing them, or naming a terminal without its account or switch
// program, must read as corrupt, never as evidence. Journals from before the
// upgrade stay readable: a completed one without identity members, and one
// with no target at all.
func TestDispatchJournalTargetShapes(t *testing.T) {
	path, unlock, err := NewClient(localFixture(t), nil).lockLaunch(evidenceLaunch)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	const completed = `{"outcome":"completed","observed_at":"2000-01-01T00:00:00.000Z"}`
	for name, tc := range map[string]struct {
		target, end string
		ok          bool
	}{
		"terminal":                  {`{"account":"","switch_program":"","endpoint":"socket"}`, "null", true},
		"attended":                  {`{"backend":"attended"}`, "null", true},
		"legacy terminal, no boot":  {`{"account":"","switch_program":"","endpoint":"socket"}`, completed, true},
		"legacy attended, no ids":   {`{"backend":"attended"}`, completed, true},
		"legacy, no target":         {"", completed, true},
		"attended with an endpoint": {`{"backend":"attended","endpoint":"socket"}`, "null", false},
		"attended with an account":  {`{"backend":"attended","account":"other"}`, "null", false},
		"terminal with a backend":   {`{"account":"","switch_program":"","endpoint":"socket","backend":""}`, "null", false},
		"terminal, no account":      {`{"switch_program":"","endpoint":"socket"}`, "null", false},
		"terminal, no switch":       {`{"account":"","endpoint":"socket"}`, "null", false},
		"terminal, no endpoint":     {`{"account":"","switch_program":""}`, "null", false},
		"another backend":           {`{"backend":"other"}`, "null", false},
	} {
		raw := `{"schema_version":1,"launch_id":"` + evidenceLaunch + `","attempt":"` + evidenceAttempt + `","hold_epoch":2,"dispatch_end":` + tc.end
		if tc.target != "" {
			raw += `,"target":` + tc.target
		}
		if err := platform.WriteAtomic(path, []byte(raw+"}"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readDispatchJournal(path, evidenceLaunch); (err == nil) != tc.ok {
			t.Errorf("%s: read returned %v, want accepted = %v", name, err, tc.ok)
		}
	}
	// Risk: a consent value outside the frozen pair reads as evidence. The rows
	// above have no consent member, so journals from before it stay readable.
	for consent, ok := range map[string]bool{"confirmed": true, "not_seen": true, "other": false} {
		raw := `{"schema_version":1,"launch_id":"` + evidenceLaunch + `","attempt":"` + evidenceAttempt + `","hold_epoch":2,"dispatch_end":null,"consent":"` + consent + `"}`
		if err := platform.WriteAtomic(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if journal, err := readDispatchJournal(path, evidenceLaunch); (err == nil) != ok || ok && string(journal.Consent) != consent {
			t.Errorf("consent %q: read returned %q, %v, want accepted = %v", consent, journal.Consent, err, ok)
		}
	}
}

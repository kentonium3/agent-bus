//go:build hostedintegration && (linux || darwin)

package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
)

const resumedSeat = "seat"

type resumeFixture struct {
	*hostedFixture
	mu                                             sync.Mutex
	prior                                          launchJournal
	launch                                         seatLaunch
	state, retained, handle, proof, step, armReply string
	nextDigest                                     string
	busy, settling                                 chan struct{}
	joinKeys                                       []string
	sequence                                       int
}

func newResumeFixture(t *testing.T, provider string) *resumeFixture {
	f := newHostedFixture(t, provider, "fresh")
	InstallHostedAttach()
	want := hostedCreated
	want.Turns = 1
	f.expect(false, contract.CodeOK, want)
	prior := f.saved(true)
	p, err := f.lookup(prior.Hosted.Thread)
	if err != nil || len(p.Runs) != 1 || !f.SetRunState(p.Runs[0].ID, "completed") {
		t.Fatal("could not close out the predecessor run")
	}
	r := &resumeFixture{hostedFixture: f, prior: prior, retained: "example-retained-session"}
	r.seedRetainedSession()
	expiry := core.Expiry{SessionLeaseSeconds: 60, HeartbeatSeconds: 5, RetirementSeconds: 120,
		ObservationIntervalSeconds: 10, HandoverLeaseSeconds: 30, JoinIntentSeconds: 60,
		LaunchJoinSeconds: 30, StallNotBegunSeconds: 60}
	if err := f.local.WritePolicy(wpConversation, expiry); err != nil {
		t.Fatal(err)
	}
	t.Setenv("T3CODE_THREAD_ID", prior.Hosted.Thread)
	f.resumeBus = r.bus
	return r
}

func (r *resumeFixture) seedRetainedSession() {
	r.Helper()
	wpSetBase(r.T, r.local, false)
	if err := r.local.mutateBearers(func(st *bearerStore) (bool, error) {
		st.Sessions = []sessionEntry{{wpConversation, wpSession, "project", "worker", r.retained, resumedSeat}}
		return true, nil
	}); err != nil {
		r.Fatal(err)
	}
}

func (r *resumeFixture) reserve(limit time.Duration) {
	r.sequence++
	r.launch = seatLaunch{ID: "l-" + fmt.Sprintf("%026d", r.sequence+100), Conversation: wpConversation,
		Deadline: time.Now().Add(limit).Truncate(time.Millisecond), Predecessor: r.prior.ID, Mode: "resume", Dispatch: "outstanding"}
	r.state, r.step, r.armReply = "vacant", "", ""
	r.handle = strings.Repeat("H", 41) + fmt.Sprintf("%02d", r.sequence)
	r.proof = strings.Repeat("P", 41) + fmt.Sprintf("%02d", r.sequence)
	r.joinKeys, r.busy, r.settling = nil, nil, nil
}

func (r *resumeFixture) bus(req *http.Request) (int, []byte) {
	var body map[string]json.RawMessage
	if req.Method != http.MethodGet {
		body = wpBody(r.T, req)
	}
	step := fieldString(body, "hosted_step")
	if step == "arm" && r.busy != nil {
		select {
		case <-r.busy:
		case <-r.Context().Done():
			return 0, nil
		case <-time.After(5 * time.Second):
			r.Error("arm did not observe the early agent's busy refusal")
			return 0, nil
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	reservation := map[string]any{"launch_id": r.launch.ID, "conversation_ref": wpConversation, "mode": "resume",
		"join_deadline": contract.FormatTime(r.launch.Deadline), "dispatch": "outstanding", "predecessor_launch_id": r.launch.Predecessor}
	view := map[string]any{"id": resumedSeat, "backend": "hosted", "provider": r.view["provider"], "state": r.state, "hold_epoch": 3}
	if r.state != "vacant" {
		view["reservation"] = reservation
	}
	auth := req.Header.Get("Authorization")
	switch req.URL.Path {
	case "/v1/seat/status":
		if r.state == "ready" {
			reservation["hosted_create_claim"] = sha256Hex([]byte(r.prior.Hosted.Command))
		}
		if r.step == "arm" && r.settling != nil {
			close(r.settling)
			r.settling = nil
		}
		return 200, wpOK("seat.status", map[string]any{"seat": view})
	case "/v1/seat/start":
		r.check(r.state == "vacant" && fieldString(body, "mode") == "resume" &&
			fieldString(body, "launch_proof_sha256") == hostedStartDigest, "resume start did not use the closed-admission reservation fixture")
		r.state, view["state"], view["reservation"] = "starting", "starting", reservation
		return 200, wpOK("seat.start", map[string]any{"seat": view, "launch": reservation, "current": nil})
	case "/v1/seat/report":
		r.check(auth == "Bearer example-operator" && fieldString(body, "seat") == resumedSeat &&
			fieldString(body, "launch_id") == r.launch.ID && string(body["hold_epoch"]) == "3", "resume report lost launcher or launch fence")
		data := map[string]any{"seat": view}
		switch step {
		case "claim":
			r.check(fieldString(body, "claim") == sha256Hex([]byte(r.prior.Hosted.Command)), "resume claim did not use copied create identity")
		case "":
			j, err := r.journalFor(r.launch.ID)
			r.check(err == nil && j.Hosted != nil && *j.Hosted == *r.prior.Hosted && j.HostedTurn == nil &&
				fieldString(body, "thread_id") == r.prior.Hosted.Thread, "mint preceded the copied journal")
			data["attach_handle"] = r.handle
		case "arm", "abandon":
			r.check(r.step == "", "resume sent more than one gate decision")
			r.step = step
			if step == "abandon" || r.armReply == "conflict" {
				r.state = "uncertain"
			}
			if r.armReply == "conflict" {
				return 409, wpRefused("seat.report", contract.CodeStateConflict)
			}
			if r.armReply == "lost" {
				return 0, nil
			}
		default:
			r.Fatal("unknown gate decision")
		}
		return 200, wpOK("seat.report", data)
	case "/v1/session/join":
		if fieldString(body, "launch_id") != r.launch.ID || r.state == "uncertain" {
			return 409, wpRefused("session.join", contract.CodeStateConflict)
		}
		session := wpSessionView(wpSession, "idle")
		session.Seat = optionalString(resumedSeat)
		data := wpJoinResult("joined", nil, &session, nil)
		if fieldString(body, "channel_confirmation") == "current" {
			r.check(fieldString(body, "launch_proof") == r.proof && strings.HasPrefix(auth, "Bearer ") &&
				sha256Hex([]byte(strings.TrimPrefix(auth, "Bearer "))) == r.nextDigest, "channel confirmation omitted the current proof or rotated bearer")
			data["readiness_challenge"] = strings.Repeat("C", 43)
		} else {
			r.check(auth == "Bearer "+r.retained && fieldString(body, "attach_handle") == r.handle &&
				fieldString(body, "thread_id") == r.prior.Hosted.Thread && body["workspace_ref"] == nil,
				"resume join did not use the retained session and current handle")
			r.joinKeys = append(r.joinKeys, req.Header.Get("Idempotency-Key"))
			if r.step != "arm" {
				if r.busy != nil && len(r.joinKeys) == 1 {
					close(r.busy)
				}
				return 409, wpRefused("session.join", contract.CodeBusy)
			}
			r.nextDigest = fieldString(body, "bearer_sha256")
			data["launch_proof"] = r.proof
		}
		return 200, wpOK("session.join", data)
	case "/v1/observation/report":
		r.check(r.step == "arm" && req.URL.Query().Get("launch_id") == r.launch.ID &&
			fieldString(body, "subject") == "wake_readiness" && string(body["interval_seconds"]) == "10",
			"resume did not confirm readiness for the armed launch")
		r.state = "ready"
		return 200, wpOK("observation.report", map[string]any{"observation": map[string]any{"id": "o-" + strings.Repeat("1", 26), "applied": true}, "readiness": nil})
	default:
		r.Fatalf("unexpected resume request %s", req.URL.Path)
		return 0, nil
	}
}

func (r *resumeFixture) journalFor(id string) (launchJournal, error) {
	path, err := r.local.stateFile("launches", id, ".journal", false)
	if err != nil {
		return launchJournal{}, err
	}
	return readDispatchJournal(path, id)
}

func (r *resumeFixture) resume() (Reply, error) {
	return r.seatWrite(r.Context(), writeCommand{Request: Request{Operation: "seat.start", RetryKey: "resume-fixture-key-" + strconv.Itoa(r.sequence)},
		Options: map[string]string{"seat": resumedSeat, "resume": "true"}})
}

func (r *resumeFixture) attach() (int, []byte) {
	var output bytes.Buffer
	exit := hostedAttachMain([]string{wpConversation, r.launch.ID, "--json"}, strings.NewReader(r.handle), &output)
	return exit, output.Bytes()
}

func resumeProjection(thread string, runs []t3.Run) string {
	return fmt.Sprintf(`{"_tag":"Success","value":{"thread":{"id":%q},"messages":[],"runs":%s}}`, thread, jsonValue(runs))
}

func TestHostedResumeFencesAndReadiness(t *testing.T) {
	for _, provider := range []string{"codex", "claude"} {
		t.Run(provider, func(t *testing.T) {
			r := newResumeFixture(t, provider)
			thread := r.prior.Hosted.Thread
			old := t3.Run{ID: "run-1", UserMessageID: r.prior.HostedTurn.Message, State: "completed"}
			for _, row := range []struct {
				risk   string
				runs   []t3.Run
				action t3double.Action
				prior  string
			}{
				{risk: "empty projection cannot prove closeout", runs: []t3.Run{}},
				{risk: "cut-off projection cannot prove closeout", action: t3double.Action{Body: resumeProjection(thread, []t3.Run{old}) + strings.Repeat(" ", 17<<20)}},
				{risk: "wrong predecessor run cannot prove closeout", runs: []t3.Run{{ID: old.ID, UserMessageID: "another-message", State: old.State}}},
				{risk: "duplicate identity cannot prove closeout", runs: []t3.Run{old, old}},
				{risk: "empty run identity cannot prove closeout", runs: []t3.Run{{UserMessageID: old.UserMessageID, State: old.State}}},
				{risk: "missing journal in this home cannot fall back to another launch", prior: "l-" + strings.Repeat("9", 26)},
				{risk: "another home with the right launch ID cannot resume without the journal"},
				{risk: "running work cannot be overlapped", runs: []t3.Run{old, {ID: "run-2", State: "running"}}},
				{risk: "unheld queued work could start ahead of resume", runs: []t3.Run{old, {ID: "run-2", State: "queued"}}},
				{risk: "blocked pre-dispatch lookup must respect the launch deadline", action: t3double.Action{Mode: "stall"}},
			} {
				t.Run(row.risk, func(t *testing.T) {
					r.reserve(3 * time.Second)
					if row.prior != "" {
						r.launch.Predecessor = row.prior
					}
					if strings.HasPrefix(row.risk, "another home") {
						displaced := r.journal + ".other-home"
						if err := os.Rename(r.journal, displaced); err != nil {
							t.Fatal(err)
						}
						t.Cleanup(func() {
							if err := os.Rename(displaced, r.journal); err != nil {
								t.Error(err)
							}
						})
					}
					action := row.action
					if row.runs != nil {
						action.Body = resumeProjection(thread, row.runs)
					}
					r.fault.Store(&hostedFault{"projection": func() t3double.Action { return action }})
					defer r.fault.Store(nil)
					before := r.Counts()
					started := time.Now()
					reply, err := r.resume()
					after := r.Counts()
					if err != nil || reply.Code != contract.CodeStateConflict || time.Since(started) > 5*time.Second ||
						after.Launch != before.Launch || after.Dispatch != before.Dispatch || after.ForceStop != before.ForceStop {
						t.Fatalf("fence did not refuse with zero T3 writes within the deadline: %s, %v", reply.Code, err)
					}
				})
			}
			for _, row := range []struct {
				risk, armReply                   string
				other, queued, finished, stalled bool
				interrupt                        int
			}{
				{risk: "a different active run cannot open delivery; only the resume run is interrupted", other: true, interrupt: 1},
				{risk: "interrupt must not start someone else's queued work", other: true, queued: true},
				{risk: "an already finished resume run cannot arm", finished: true},
				{risk: "a blocked own-run read cannot arm or wait until the join deadline", stalled: true},
				{risk: "arm after controller abandon must settle from the uncertain seat", armReply: "conflict"},
			} {
				t.Run(row.risk, func(t *testing.T) {
					r.reserve(8 * time.Second)
					r.armReply = row.armReply
					p, err := r.lookup(thread)
					if err != nil {
						t.Fatal("could not read runs before the resume")
					}
					ownID := "run-" + strconv.Itoa(len(p.Runs)+1)
					before := r.Counts()
					var otherID, queuedID string
					r.fault.Store(&hostedFault{
						"dispatch-after-commit": func() t3double.Action {
							if row.other {
								r.SetRunState(ownID, "queued")
								otherID = r.SeedQueuedRun(thread, "other-message", false)
								r.SetRunState(otherID, "running")
							}
							if row.queued {
								queuedID = r.SeedQueuedRun(thread, "queued-message", false)
							}
							if row.finished {
								r.SetRunState(ownID, "completed")
							}
							return t3double.Action{}
						},
						"projection": func() t3double.Action {
							if row.stalled && r.Counts().Projection > before.Projection+1 {
								return t3double.Action{Mode: "stall"}
							}
							return t3double.Action{}
						},
					})
					started := time.Now()
					reply, err := r.resume()
					r.fault.Store(nil)
					after := r.Counts()
					wantStep := "abandon"
					if row.armReply != "" {
						wantStep = "arm"
					}
					if err != nil || reply.Code != contract.CodeCouldNotCheck || r.state != "uncertain" || r.step != wantStep ||
						time.Since(started) > hostedOwnRunDeadline+2*time.Second || after.Launch != before.Launch || after.Turns != before.Turns+1 ||
						after.Dispatch != before.Dispatch+1+row.interrupt || after.Interrupt != before.Interrupt+row.interrupt {
						t.Fatalf("gate did not settle uncertain within the bound or made unintended writes: %s, %v, %+v → %+v", reply.Code, err, before, after)
					}
					if row.interrupt != 0 {
						var payload map[string]string
						raw := r.InterruptPayloads()[after.Interrupt-1]
						if json.Unmarshal([]byte(raw), &payload) != nil || payload["runId"] != ownID {
							t.Fatal("best-effort interrupt selected another run")
						}
					}
					if exit, _ := r.attach(); exit != contract.ExitCode(contract.CodeStateConflict) {
						t.Fatal("abandoned or stale attach opened delivery")
					}
					for _, id := range []string{ownID, otherID, queuedID} {
						if id != "" {
							r.SetRunState(id, "completed")
						}
					}
				})
			}
			t.Run("same thread twice with retained credentials and no premature success", func(t *testing.T) {
				for i := range 2 {
					r.reserve(8 * time.Second)
					before := r.Counts()
					if i == 0 {
						r.busy = make(chan struct{})
					} else {
						r.armReply = "lost"
						r.settling = make(chan struct{})
					}
					settling := r.settling
					projected := make(chan struct{})
					r.fault.Store(&hostedFault{"projection": func() t3double.Action {
						if r.Counts().Projection == before.Projection+2 {
							close(projected)
						}
						return t3double.Action{}
					}, "dispatch-after-commit": func() t3double.Action {
						j, err := r.journalFor(r.launch.ID)
						if err != nil || j.HostedTurn == nil || j.HostedTurn.Command == r.prior.HostedTurn.Command ||
							j.HostedTurn.Message == r.prior.HostedTurn.Message {
							t.Error("T3 received the resume before a fresh turn identity was published")
						}
						return t3double.Action{}
					}})
					type startResult struct {
						reply Reply
						err   error
					}
					done := make(chan startResult, 1)
					go func() { reply, err := r.resume(); done <- startResult{reply, err} }()
					select {
					case <-projected:
					case early := <-done:
						t.Fatalf("resume returned before its own-run check: %s, %v", early.reply.Code, early.err)
					case <-time.After(5 * time.Second):
						t.Fatal("resume never reached its own-run check")
					}
					if i == 1 {
						select {
						case <-settling:
						case <-done:
							t.Fatal("resume settled a lost arm reply before reading seat status")
						case <-time.After(5 * time.Second):
							t.Fatal("resume did not read seat status after losing the arm reply")
						}
					}
					exit, _ := r.attach()
					start := <-done
					r.fault.Store(nil)
					var result seatData
					if exit != 0 || start.err != nil || start.reply.Code != contract.CodeOK || r.step != "arm" ||
						json.Unmarshal(start.reply.Data, &result) != nil || result.Seat.State != "ready" {
						t.Fatalf("resume did not settle from a ready seat: attach %d, start %s, %v", exit, start.reply.Code, start.err)
					}
					if len(r.joinKeys) < 1 || i == 0 && len(r.joinKeys) != 2 ||
						len(r.joinKeys) == 2 && (r.joinKeys[0] == "" || r.joinKeys[0] == r.joinKeys[1]) {
						t.Fatal("unarmed busy retry did not use a fresh key")
					}
					j, err := r.journalFor(r.launch.ID)
					var envelope map[string]json.RawMessage
					attempt, attemptErr := r.local.readAttempt(j.Attempt)
					if json.Unmarshal(start.reply.Raw, &envelope) != nil || fieldString(envelope, "operation") != "seat.start" ||
						!validResult("seat.start", envelope["data"]) || result.Launch.ID != r.launch.ID ||
						string(envelope["next_step"]) != "null" || attemptErr != nil || attempt.State != "settled" {
						t.Fatal("a ready resume must not return a seat.status payload or leave a retryable attempt")
					}
					// D82 risk: the status-only claim can leak through either start reservation copy.
					var wire struct {
						Seat   struct{ Reservation map[string]json.RawMessage }
						Launch map[string]json.RawMessage
					}
					if json.Unmarshal(start.reply.Data, &wire) != nil || wire.Seat.Reservation == nil || wire.Launch == nil ||
						wire.Seat.Reservation["hosted_create_claim"] != nil || wire.Launch["hosted_create_claim"] != nil {
						t.Fatal("seat.start must omit hosted_create_claim from seat.reservation and launch")
					}
					after := r.Counts()
					turns := r.TurnTexts()
					instruction, handle, _ := strings.Cut(turns[len(turns)-1], "\n")
					if err != nil || j.Hosted == nil || *j.Hosted != *r.prior.Hosted || j.HostedTurn == nil ||
						*j.HostedTurn == *r.prior.HostedTurn || after.Launch != before.Launch || after.Dispatch != before.Dispatch+1 ||
						handle != r.handle || instruction != "Run agent-bus hosted attach "+wpConversation+" "+r.launch.ID+" with this handle on stdin:" {
						t.Fatal("resume did not dispatch a single context-free turn on the predecessor thread")
					}
					bearers, err := r.local.loadBearers()
					session, _ := bearers.sessionFor(wpConversation)
					if err != nil || session.Session != wpSession || session.Bearer == r.retained || session.Bearer == "" {
						t.Fatal("resume did not rotate the retained bearer for the same session")
					}
					r.retained = session.Bearer
					p, err := r.lookup(thread)
					own, ok := p.RunFor(j.HostedTurn.Message)
					if err != nil || !ok || !r.SetRunState(own.ID, "completed") {
						t.Fatal("could not release the resumed run for the next launch")
					}
					r.prior = j
				}
			})
		})
	}
}

func TestHostedResumeOwnRunDetection(t *testing.T) {
	// O4 risk: a valid slow run is abandoned at the old bound or its latency is lost.
	r := newResumeFixture(t, "codex")
	r.reserve(8 * time.Second)
	before := r.Counts()
	id := "run-" + strconv.Itoa(before.Turns+1)
	const delay = 2250 * time.Millisecond
	var firstPoll time.Time
	r.fault.Store(&hostedFault{
		"dispatch-after-commit": func() t3double.Action {
			if !r.SetRunState(id, "queued") {
				t.Error("could not delay the fixture own run")
			}
			return t3double.Action{}
		},
		"projection": func() t3double.Action {
			if r.Counts().Projection >= before.Projection+2 {
				if firstPoll.IsZero() {
					firstPoll = time.Now()
				}
				if time.Since(firstPoll) >= delay {
					r.SetRunState(id, "running")
				}
			}
			return t3double.Action{}
		},
	})
	armed := make(chan struct{}, 1)
	r.resumeBus = func(req *http.Request) (int, []byte) {
		status, raw := r.bus(req)
		if req.URL.Path == "/v1/seat/report" && r.step == "arm" {
			armed <- struct{}{}
		}
		return status, raw
	}
	var stderr bytes.Buffer
	done := make(chan Reply, 1)
	go func() {
		reply, err := r.seatWrite(t.Context(), writeCommand{Request: Request{Operation: "seat.start"},
			Options: map[string]string{"seat": resumedSeat, "resume": "true"}, Stderr: &stderr})
		if err != nil {
			t.Error("resume failed")
		}
		done <- reply
	}()
	select {
	case <-armed:
	case reply := <-done:
		t.Fatalf("resume abandoned before detecting its delayed own run: %s", reply.Code)
	case <-time.After(5 * time.Second):
		t.Fatal("resume did not detect its delayed own run")
	}
	if exit, _ := r.attach(); exit != 0 {
		t.Fatal("delayed own run did not allow attach")
	}
	reply := <-done
	var ms int64
	if _, err := fmt.Sscanf(stderr.String(), "hosted_resume_own_run_ms=%d", &ms); err != nil ||
		ms < delay.Milliseconds() || ms >= hostedOwnRunDeadline.Milliseconds() || reply.Code != contract.CodeOK ||
		strings.Contains(string(reply.Raw), "hosted_resume_own_run_ms") {
		t.Fatalf("expected only a local detection measurement between %d and 4000 ms, got %d (resume %s)", delay.Milliseconds(), ms, reply.Code)
	}
}

func TestHostedResumeBusyDeadline(t *testing.T) {
	for _, provider := range []string{"claude_code", "codex"} {
		t.Run(provider, func(t *testing.T) {
			const thread = "example-thread"
			r := &resumeFixture{hostedFixture: &hostedFixture{T: t, view: map[string]any{"provider": provider}},
				prior: launchJournal{Hosted: &hostedCreate{Thread: thread}}, retained: "example-retained-session"}
			bus := wpFake(t, r.bus)
			r.Client = NewClient(bus.local, nil)
			previous := readDial
			readDial = writeDial
			t.Cleanup(func() { readDial = previous })
			t.Setenv("T3CODE_THREAD_ID", thread)
			r.seedRetainedSession()
			// Risk: retry advice outlives the handle's remaining lifetime.
			const joinWindow = 700 * time.Millisecond
			r.reserve(joinWindow)
			r.state = "starting"
			started := time.Now()
			if exit, _ := r.attach(); exit != contract.ExitCode(contract.CodeBusy) || len(r.joinKeys) != 1 ||
				time.Since(started) > joinWindow+hostedOwnRunDeadline {
				t.Fatal("busy attach did not stop within the join deadline plus the allowed slack")
			}
		})
	}
}

func TestHostedResumeRetryAfterClearingPausedWork(t *testing.T) {
	// An operator cannot resume promptly after clearing paused work if the refused start retains its reservation.
	forHostedProviders(t, func(t *testing.T, provider string) {
		r := newResumeFixture(t, provider)
		r.reserve(30 * time.Second)
		thread := r.prior.Hosted.Thread
		paused := r.SeedQueuedRun(thread, "paused-message", true)
		retrying := false
		armed := make(chan struct{}, 1)
		r.resumeBus = func(req *http.Request) (int, []byte) {
			switch req.URL.Path {
			case "/v1/session/stop":
				body := wpBody(t, req)
				if r.state != "starting" || req.Header.Get("Authorization") != "Bearer example-operator" ||
					req.Header.Get("Idempotency-Key") == "" || fieldString(body, "launch_id") != r.launch.ID ||
					fieldString(body, "seat") != resumedSeat || string(body["hold_epoch"]) != "3" ||
					fieldString(body, "process") != "unknown" || fieldString(body, "dispatch") != "unknown" {
					t.Error("paused refusal did not use the pinned case-2 stop")
					return 409, wpRefused("session.stop", contract.CodeStateConflict)
				}
				r.state = "vacant"
				return 200, wpOK("session.stop", map[string]any{"seat": r.view})
			case "/v1/seat/start":
				if retrying {
					if r.state != "vacant" {
						return 409, wpRefused("seat.start", contract.CodeBusy)
					}
					// The fixture seeds a fresh reservation only after admission.
					r.reserve(8 * time.Second)
				}
			}
			status, raw := r.bus(req)
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.step == "arm" {
				select {
				case armed <- struct{}{}:
				default:
				}
			}
			return status, raw
		}
		before := r.Counts()
		reply, err := r.resume()
		var refusal struct {
			Data struct {
				Reason string
				Paused []string
			}
			NextStep struct{ Text, Command string } `json:"next_step"`
		}
		if err != nil || reply.Code != contract.CodeStateConflict || json.Unmarshal(reply.Raw, &refusal) != nil ||
			refusal.Data.Reason != "t3_paused_work" || len(refusal.Data.Paused) != 1 ||
			refusal.Data.Paused[0] != "paused-message" || !strings.Contains(refusal.NextStep.Text, "Release or cancel") ||
			refusal.NextStep.Command != "agent-bus start --seat seat --resume" {
			t.Fatal("resume did not report the paused work and recovery step")
		}
		canaries := []string{r.Code(), r.Bearer(), "example-operator", r.retained, r.handle, r.proof, r.prior.Hosted.Command}
		if !t3double.CleanText(string(reply.Raw), canaries...) {
			t.Fatal("paused refusal exposed a credential")
		}
		for _, value := range canaries {
			if t3double.CleanText(string(reply.Raw)+" "+value, canaries...) {
				t.Fatal("paused refusal scan missed a planted credential")
			}
		}
		r.expectLifecycleWrites(before, 0, 0)
		if !r.SetRunState(paused, "cancelled") {
			t.Fatal("operator could not cancel the paused work")
		}
		retrying = true

		done := make(chan Reply, 1)
		go func() {
			reply, err := r.seatWrite(t.Context(), writeCommand{Request: Request{Operation: "seat.start"},
				Options: map[string]string{"seat": resumedSeat, "resume": "true"}})
			if err != nil {
				t.Error(err)
			}
			done <- reply
		}()
		select {
		case <-armed:
		case <-done:
			t.Fatal("immediate retry refused before arming")
		case <-time.After(5 * time.Second):
			t.Fatal("immediate retry did not arm")
		}
		if exit, _ := r.attach(); exit != 0 {
			t.Fatalf("attach after clearing paused work exited %d", exit)
		}
		if retry := <-done; retry.Code != contract.CodeOK || r.state != "ready" || r.Counts().Turns != before.Turns+1 {
			t.Fatal("immediate retry did not reach ready with one new turn")
		}
	})
}

// A stalled claim or gate report must return by the launch deadline, and
// none of their bodies may carry reusable credentials or the raw claim input.
func TestHostedResumeReportDeadlineAndSecrecy(t *testing.T) {
	forHostedProviders(t, func(t *testing.T, provider string) {
		r := newResumeFixture(t, provider)
		for _, step := range []string{"claim", "arm", "abandon"} {
			t.Run(step, func(t *testing.T) {
				const bound = 2 * time.Second
				r.reserve(bound)
				before := r.Counts()
				if step == "abandon" {
					r.fault.Store(&hostedFault{"dispatch-after-commit": func() t3double.Action {
						if !r.SetRunState("run-"+strconv.Itoa(before.Turns+1), "completed") {
							t.Error("could not make the resume run terminal before its own-run check")
						}
						return t3double.Action{}
					}})
					defer r.fault.Store(nil)
				}
				type capture struct{ request, reply string }
				report := make(chan capture, 1)
				original := readDial
				readDial = func(ctx context.Context, dst target) (net.Conn, error) {
					client, server := net.Pipe()
					go func() {
						defer server.Close()
						req, err := http.ReadRequest(bufio.NewReader(server))
						if err != nil {
							return
						}
						defer req.Body.Close()
						if req.URL.Path == "/v1/seat/report" {
							raw, err := io.ReadAll(req.Body)
							if err != nil {
								t.Error("could not read the report capture")
								return
							}
							req.Body = io.NopCloser(bytes.NewReader(raw))
							var fields map[string]json.RawMessage
							if json.Unmarshal(raw, &fields) == nil && fieldString(fields, "hosted_step") == step {
								_, reply := r.bus(req)
								report <- capture{string(raw), string(reply)}
								// Wait for the caller's deadline to close the connection without a reply.
								var scratch [1]byte
								_, _ = server.Read(scratch[:])
								return
							}
						}
						status, body := r.bus(req)
						_, _ = fmt.Fprintf(server, "HTTP/1.1 %d Test\r\nContent-Length: %d\r\n\r\n%s", status, len(body), body)
					}()
					return client, nil
				}
				started := time.Now()
				reply, err := r.resume()
				readDial = original
				if err != nil || reply.Code == contract.CodeOK || time.Since(started) > bound+hostedOwnRunDeadline {
					t.Fatalf("blocked %s reply did not settle within its deadline: %s, %v", step, reply.Code, err)
				}
				select {
				case captured := <-report:
					for name, raw := range map[string]string{"request": captured.request, "reply": captured.reply} {
						canaries := []string{r.Code(), r.Bearer(), "example-operator", r.retained, r.handle, r.proof, r.prior.Hosted.Command}
						if !t3double.CleanText(raw, canaries...) {
							t.Errorf("%s %s exposed a credential or raw create identity", step, name)
						}
						for _, value := range canaries {
							if t3double.CleanText(raw+" "+value, canaries...) {
								t.Errorf("%s %s missed a planted canary", step, name)
							}
						}
					}
				default:
					t.Fatalf("fixture did not block the %s reply", step)
				}
				after := r.Counts()
				wantTurns := before.Turns
				if step != "claim" {
					wantTurns++
					projection, err := r.lookup(r.prior.Hosted.Thread)
					if err != nil || !r.SetRunState(projection.Runs[len(projection.Runs)-1].ID, "completed") {
						t.Fatal("could not reset the resume run")
					}
				}
				if after.Turns != wantTurns || after.Launch != before.Launch || after.Interrupt != before.Interrupt ||
					after.ForceStop != before.ForceStop {
					t.Fatal("blocked report caused an unintended T3 write")
				}
			})
		}
	})
}

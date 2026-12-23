package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestSeatDispatchFence(t *testing.T) {
	launch := seatLaunch{ID: "l-00000000000000000000000001"}
	view := seatView{State: "starting", Launch: &launch}
	if got := dispatchFence(view, launch.ID, 0); got != contract.CodeOK {
		t.Fatalf("original reservation = %s", got)
	}
	view.Hold, view.Epoch = true, 1
	if got := dispatchFence(view, launch.ID, 0); got != contract.CodeOperatorStopped {
		t.Fatalf("held reservation = %s", got)
	}
	view.Hold = false
	if got := dispatchFence(view, launch.ID, 0); got != contract.CodeStateConflict {
		t.Fatalf("released reservation at a different epoch = %s", got)
	}
	view.Launch = &seatLaunch{ID: "l-00000000000000000000000002"}
	if got := dispatchFence(view, launch.ID, 1); got != contract.CodeStateConflict {
		t.Fatalf("replacement = %s", got)
	}
}

func TestSeatStartReceiptCrashWindows(t *testing.T) {
	for _, scenario := range []struct {
		name, crash string
		lost        bool
		wantSpawn   int
	}{
		{name: "initial success", wantSpawn: 1},
		{name: "lost response", lost: true, wantSpawn: 1},
		{name: "after intent", crash: "dispatching"},
		{name: "after spawn", crash: "spawned", wantSpawn: 1},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			now := time.Now().UTC()
			id := "l-00000000000000000000000001"
			launch := map[string]any{"launch_id": id, "conversation_ref": "launch-conversation", "mode": "new",
				"join_deadline": contract.FormatTime(now.Add(time.Minute)), "dispatch": "outstanding"}
			view := map[string]any{"id": "seat", "state": "vacant", "hold_epoch": 0, "workspace": "/workspace",
				"project": "project", "role": "worker", "machine": "machine", "hold": false, "reservation": nil}
			var historical map[string]any
			var confirmed map[string]any
			reservations, spawns := 0, 0
			recovered, pendingReturned := false, false
			var key, firstBody string
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				switch req.URL.Path {
				case "/v1/seat/status":
					return 200, wpOK("seat.status", map[string]any{"seat": view})
				case "/v1/seat/report":
					return 200, wpOK("seat.report", map[string]any{"seat": view})
				case "/v1/seat/start":
					body, err := io.ReadAll(req.Body)
					if err != nil {
						t.Fatal(err)
					}
					if reservations == 0 {
						key, firstBody = req.Header.Get("Idempotency-Key"), string(body)
						reservations++
						view["state"], view["reservation"] = "starting", launch
						historical = maps.Clone(view)
						if scenario.lost {
							return 0, nil
						}
						return 200, wpOK("seat.start", map[string]any{"seat": view, "launch": launch, "current": nil})
					}
					if req.Header.Get("Idempotency-Key") != key || string(body) != firstBody {
						t.Fatal("original intent or key changed")
					}
					if !recovered {
						if pendingReturned {
							return 0, nil
						}
						pendingReturned = true
						return seatStartPending(launch)
					}
					confirmed = maps.Clone(launch)
					confirmed["dispatch"], confirmed["process"] = "completed", "alive"
					view["state"], view["reservation"] = "ready", confirmed
					return 200, contract.Envelope("seat.start", contract.Result{Code: contract.CodeOK, Replayed: true,
						Warnings: []contract.Warning{{Code: contract.WarnSeatStateChanged}},
						Data:     map[string]any{"seat": historical, "launch": launch, "current": view}})
				default:
					t.Fatalf("unexpected path %s", req.URL.Path)
					return 0, nil
				}
			})
			previousRead, previousInvoke := readDial, invokeSeatChild
			readDial = writeDial
			invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
				if mode == "--dispatch" {
					spawns++
					recovered = scenario.crash == ""
					if input.ID != id || input.Title != "project worker @machine · seat" ||
						input.Conversation != "launch-conversation" || !retryKey.Pattern.MatchString(input.Proof) {
						t.Fatal("dispatch crossed reservation boundary")
					}
					return launcher.ChildResult{Dispatch: "completed", Endpoint: "fake-terminal"}
				}
				return launcher.ChildResult{Process: launcher.Alive, Endpoint: "fake-terminal"}
			}
			t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
			client := NewClient(fixture.local, nil)
			start := writeCommand{Request: Request{Operation: "seat.start", RetryKey: "example-start-key-12345"}, Options: map[string]string{"seat": "seat", "new": "true"}}
			ctx := context.Background()
			checkRendered := func(reply Reply, replayed bool) {
				t.Helper()
				var got bytes.Buffer
				if exit := render(&got, "seat.start", reply, nil, true); exit != 0 {
					t.Fatalf("settled receipt exit = %d", exit)
				}
				wantResult := contract.Result{Code: contract.CodeOK, Replayed: replayed,
					Data: map[string]any{"seat": view, "launch": confirmed, "current": nil}}
				if replayed {
					wantResult.Data = map[string]any{"seat": historical, "launch": launch, "current": view}
					wantResult.Warnings = []contract.Warning{{Code: contract.WarnSeatStateChanged}}
				}
				want := contract.Envelope("seat.start", wantResult)
				var envelope, expected map[string]json.RawMessage
				if json.Unmarshal(got.Bytes(), &envelope) != nil || json.Unmarshal(want, &expected) != nil ||
					!bytes.Equal(jsonValue(envelope), jsonValue(expected)) {
					t.Fatalf("rendered receipt = %s, want %s", got.Bytes(), want)
				}
			}
			if scenario.crash != "" {
				crashWP12At(t, scenario.crash, func() { _, _ = client.seatWrite(ctx, start) })
			} else {
				reply, err := client.seatWrite(ctx, start)
				if scenario.lost {
					if err != nil || reply.Code != contract.CodeOutcomeUnknown {
						t.Fatalf("lost reply = %s, %v", reply.Code, err)
					}
				} else {
					if err != nil {
						t.Fatal(err)
					}
					checkRendered(reply, false)
				}
			}
			ref := sha256Hex([]byte("seat.start\x00" + configFixture().Origin + "\x00seat\x00" + key))[:16]
			if scenario.name == "initial success" {
				record, err := client.local.readAttempt(ref)
				if err != nil || record.State != "settled" || record.Dispatch == nil || record.Dispatch.State != "dispatched" {
					t.Fatalf("waited start attempt = %s, dispatch %v, error %v", record.State, record.Dispatch, err)
				}
			}
			retry := writeCommand{Request: Request{Operation: "seat.start"}, Options: map[string]string{"attempt": ref}}
			if scenario.crash != "" {
				// Leave the original receipt pending through the first retry
				// so that it exercises the existing dispatch marker.
				if reply, err := client.seatWrite(ctx, retry); err != nil || reply.Code != contract.CodeOutcomeUnknown {
					t.Fatalf("pending crash recovery = %s, %v", reply.Code, err)
				}
				recovered = true
			}
			reply, err := client.seatWrite(ctx, retry)
			if err != nil || reply.Code != contract.CodeOK || !reply.Replayed {
				t.Fatalf("recovered receipt = %s, %v", reply.Code, err)
			}
			checkRendered(reply, true)
			if scenario.lost {
				// The first explicit retry waited for settlement. The next finds the
				// same receipt already settled and must render the identical envelope.
				reply, err := client.seatWrite(ctx, retry)
				if err != nil {
					t.Fatal(err)
				}
				checkRendered(reply, true)
			}
			if spawns != scenario.wantSpawn || reservations != 1 {
				t.Fatalf("spawn count %d, want %d; reservations %d, want 1", spawns, scenario.wantSpawn, reservations)
			}
			t.Logf("reservations=%d dispatches=%d", reservations, spawns)
		})
	}
}

func seatStartPending(launch any) (int, []byte) {
	refusal := contract.Refuse(contract.CodeBusy).WithData(map[string]any{"seat": "seat", "launch": launch, "own_reservation": true})
	refusal.RetryAfter = 1
	return 409, contract.RefusalEnvelope("seat.start", refusal)
}

func TestSeatStartChoiceRefusalClearsAttempt(t *testing.T) {
	view := map[string]any{"id": "seat", "state": "vacant", "hold_epoch": 0, "workspace": "/workspace", "reservation": nil}
	fixture := wpFake(t, func(req *http.Request) (int, []byte) {
		switch req.URL.Path {
		case "/v1/seat/status":
			return 200, wpOK("seat.status", map[string]any{"seat": view})
		case "/v1/seat/start":
			refusal := startChoices("seat", seatChoice{1, "Wait", nil, "agent"})
			return http.StatusConflict, contract.RefusalEnvelope("seat.start", refusal)
		default:
			t.Fatalf("unexpected request %s", req.URL.Path)
			return 0, nil
		}
	})
	previousRead, previousInvoke := readDial, invokeSeatChild
	readDial = writeDial
	invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, _ launcher.ChildInput) launcher.ChildResult {
		if mode != "--check" {
			t.Fatalf("choice refusal invoked child with %s", mode)
		}
		return launcher.ChildResult{Endpoint: "fake-terminal"}
	}
	t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
	client := NewClient(fixture.local, nil)
	const key = "example-start-key-12345"
	start := writeCommand{Request: Request{Operation: "seat.start", RetryKey: key}, Options: map[string]string{"seat": "seat", "new": "true"}}
	reply, err := client.seatWrite(t.Context(), start)
	if err != nil || reply.Code != contract.CodeChoiceRequired {
		t.Fatalf("start at capacity = %s, %v", reply.Code, err)
	}
	for _, name := range []string{"attempts", "start-proofs"} {
		entries, err := os.ReadDir(filepath.Join(client.local.stateDir, name))
		if err != nil || len(entries) != 0 {
			t.Fatalf("choice refusal left %d files in %s, err = %v", len(entries), name, err)
		}
	}
	ref := sha256Hex([]byte("seat.start\x00" + configFixture().Origin + "\x00seat\x00" + key))[:16]
	lock := filepath.Join(client.local.stateDir, platform.AttemptLocksDir, ref+platform.AttemptLockSuffix)
	if _, err := os.Stat(lock); err != nil {
		t.Fatalf("same-key starts lost their lock file: %v", err)
	}
}

func TestSeatStartAfterUnsetWorkspaceForbidsReservation(t *testing.T) {
	var reads, posts int
	var firstBody []byte
	var firstKey string
	wpFake(t, func(req *http.Request) (int, []byte) {
		switch req.URL.Path {
		case "/v1/seat/status":
			reads++
			return 200, wpOK("seat.status", map[string]any{"seat": map[string]any{
				"id": "seat", "state": "vacant", "hold_epoch": 0, "workspace": nil, "reservation": nil}})
		case "/v1/seat/start":
			posts++
			// The workspace was approved after the GET. The POST must forbid
			// reservation because the launch account never checked that path.
			if req.Header.Get("Agent-Bus-Seat-Start-Check-Only") != "true" {
				t.Fatal("start allowed reservation after skipping workspace preflight")
			}
			body, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatal(err)
			}
			key := req.Header.Get("Idempotency-Key")
			if posts == 1 {
				firstBody, firstKey = body, key
				return 0, nil
			}
			if !bytes.Equal(body, firstBody) || key != firstKey {
				t.Fatal("guarded recovery changed the saved request body or key")
			}
			refusal := startChoices("seat", choice("Retry the start to check launch prerequisites", "agent-bus start --seat seat --new"))
			return 409, contract.RefusalEnvelope("seat.start", refusal)
		default:
			t.Fatalf("unexpected request %s", req.URL.Path)
			return 0, nil
		}
	})
	previousRead, previousInvoke := readDial, invokeSeatChild
	readDial = writeDial
	invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, _ launcher.ChildInput) launcher.ChildResult {
		t.Fatalf("start with unset workspace invoked child with %s", mode)
		return launcher.ChildResult{}
	}
	t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
	var out bytes.Buffer
	exit := Main([]string{"start", "--seat", "seat", "--new", "--json"}, nil, &out, io.Discard)
	var attempt struct{ Attempt string }
	if exit != 3 || json.Unmarshal(out.Bytes(), &attempt) != nil || attempt.Attempt == "" {
		t.Fatalf("lost start = exit %d, %s", exit, &out)
	}
	out.Reset()
	exit = Main([]string{"start", "--attempt", attempt.Attempt, "--json"}, nil, &out, io.Discard)
	if exit != 2 || reads != 1 || posts != 2 || !strings.Contains(out.String(), `"code":"choice_required"`) {
		t.Fatalf("unchecked start replay = exit %d, %d GETs, %d POSTs, %s", exit, reads, posts, &out)
	}
}

func TestSeatStartLostCompetingReplyKeepsAttempt(t *testing.T) {
	t.Run("terminal", func(t *testing.T) { testSeatStartLostCompetingReply(t, false) })
	t.Run("hosted", func(t *testing.T) { testSeatStartLostCompetingReply(t, true) })
}

func testSeatStartLostCompetingReply(t *testing.T, hosted bool) {
	t.Helper()
	now := time.Now()
	launch := map[string]any{"launch_id": "l-00000000000000000000000001", "conversation_ref": "launch-conversation",
		"join_deadline": contract.FormatTime(now.Add(time.Minute)), "mode": "new", "dispatch": "outstanding"}
	view := map[string]any{"id": "seat", "state": "starting", "hold_epoch": 0, "workspace": "/workspace", "reservation": launch}
	if hosted {
		view["backend"], view["provider"] = "hosted", "codex"
	}
	var posts int
	var originalBody, originalKey string
	fixture := wpFake(t, func(req *http.Request) (int, []byte) {
		switch req.URL.Path {
		case "/v1/seat/status":
			return 200, wpOK("seat.status", map[string]any{"seat": view})
		case "/v1/seat/start":
			var body map[string]json.RawMessage
			raw, err := io.ReadAll(req.Body)
			if err != nil || json.Unmarshal(raw, &body) != nil || body["probe"] != nil {
				t.Fatal("a competing start must not probe the dispatch in progress")
			}
			posts++
			if posts == 1 {
				originalBody, originalKey = string(raw), req.Header.Get("Idempotency-Key")
				return 0, nil
			}
			if string(raw) != originalBody || req.Header.Get("Idempotency-Key") != originalKey {
				t.Fatal("retry changed the competing intent or key")
			}
			refusal := contract.Refuse(contract.CodeBusy).WithData(map[string]any{"seat": "seat", "launch": launch, "own_reservation": false})
			refusal.RetryAfter = 1
			return 409, contract.RefusalEnvelope("seat.start", refusal)
		default:
			t.Fatal("unexpected request")
			return 0, nil
		}
	})
	previousRead, previousInvoke := readDial, invokeSeatChild
	readDial = writeDial
	invokeSeatChild = func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
		t.Fatal("competing attempt invoked the launch child")
		return launcher.ChildResult{}
	}
	t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
	client := NewClient(fixture.local, nil)
	start := writeCommand{Request: Request{Operation: "seat.start"}, Options: map[string]string{"seat": "seat", "new": "true"}}
	lost, err := client.seatWrite(t.Context(), start)
	var ref string
	if err != nil || lost.Code != contract.CodeOutcomeUnknown || json.Unmarshal(lost.Attempt, &ref) != nil || ref == "" {
		t.Fatalf("lost competing reply = %s, %v", lost.Code, err)
	}
	start.Options = map[string]string{"attempt": ref}
	busy, err := client.seatWrite(t.Context(), start)
	if err != nil || busy.Code != contract.CodeBusy || busy.Command != "agent-bus start --attempt "+ref || posts != 2 {
		t.Fatalf("recovered competing reply = %s, command %q, %d requests, %v", busy.Code, busy.Command, posts, err)
	}
	wantState := "pending_reconciliation"
	if hosted {
		wantState = "sent"
		again, err := client.ReplayAttempt(t.Context(), ref)
		if err != nil || again.Code != contract.CodeBusy || again.Command != busy.Command || posts != 3 {
			t.Fatalf("second hosted replay = %s, %d requests, %v", again.Code, posts, err)
		}
	}
	record, err := client.local.readAttempt(ref)
	if err != nil || record.State != wantState || record.Dispatch != nil {
		t.Fatalf("competing attempt state = %q, %v", record.State, err)
	}
}

func TestSeatStartWaiterRendersConfirmedLaunch(t *testing.T) {
	const launchID = "l-00000000000000000000000001"
	for _, tc := range []struct {
		name                     string
		showCurrent, replacement bool
		historical               string
		replay                   bool
	}{
		{name: "fresh waiter", showCurrent: true, historical: "starting", replay: true},
		{name: "recovery or settled replay", historical: "starting", replay: true},
		{name: "replacement", showCurrent: true, replacement: true, historical: "starting", replay: true},
		{name: "non-reservation history", historical: "ready", replay: true},
		{name: "unreplayed reservation", historical: "starting"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := map[string]any{"launch_id": launchID, "dispatch": "outstanding", "process": "unknown"}
			seat := map[string]any{"id": "seat", "state": tc.historical, "reservation": original}
			confirmed := map[string]any{"launch_id": launchID, "dispatch": "completed", "process": "alive"}
			if tc.replacement {
				confirmed["launch_id"] = "l-00000000000000000000000002"
			}
			current := map[string]any{"id": "seat", "state": "ready", "reservation": confirmed, "readiness": map[string]bool{"fresh": true}}
			reply := Reply{Code: contract.CodeOK, Replayed: tc.replay, Warnings: []Warning{{Code: contract.WarnSeatStateChanged}},
				Data: jsonValue(map[string]any{"seat": seat, "launch": original, "current": current})}
			got := settledStartReply(reply, tc.showCurrent)
			if tc.historical != "starting" || !tc.replay {
				if got.Code != contract.CodeResponseInvalid {
					t.Fatalf("invalid reservation receipt returned %s", got.Code)
				}
				return
			}
			if got.Code != contract.CodeOK {
				t.Fatalf("settled start returned %s", got.Code)
			}
			if tc.showCurrent && !tc.replacement {
				want := jsonValue(map[string]any{"seat": current, "launch": confirmed, "current": nil})
				if !bytes.Equal(got.Data, want) || got.Replayed || len(got.Warnings) != 0 {
					t.Fatalf("waiter didn't render the confirmed launch: %s", got.Data)
				}
			} else if !bytes.Equal(got.Data, reply.Data) || !got.Replayed || !slices.ContainsFunc(got.Warnings, func(w Warning) bool { return w.Code == contract.WarnSeatStateChanged }) {
				t.Fatalf("historical receipt changed: %s", got.Data)
			}
		})
	}
}

func TestSeatStartWaiterTracksReleasedOriginal(t *testing.T) {
	for _, release := range []string{"seat.report", "session.stop"} {
		t.Run(release, func(t *testing.T) {
			const originalKey = "example-start-key-12345"
			const replacementKey = "example-start-key-67890"
			now := time.Now()
			joinBy := now.Add(time.Minute)
			first := map[string]any{"launch_id": "l-00000000000000000000000001", "conversation_ref": "first-conversation",
				"join_deadline": contract.FormatTime(joinBy), "mode": "new", "dispatch": "outstanding"}
			second := map[string]any{"launch_id": "l-00000000000000000000000002", "conversation_ref": "second-conversation",
				"join_deadline": contract.FormatTime(joinBy), "mode": "new", "dispatch": "outstanding"}
			view := map[string]any{"id": "seat", "state": "vacant", "hold_epoch": 0, "workspace": "/workspace",
				"project": "project", "role": "worker", "machine": "machine", "hold": false, "reservation": nil}
			var mu sync.Mutex
			var originalBody string
			var replacementHistory map[string]any
			var conversations []string
			spawns := map[string]int{}
			polling := make(chan struct{}, 2)
			released := make(chan struct{})
			ctx, cancel := context.WithDeadline(t.Context(), joinBy)
			defer cancel()
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				mu.Lock()
				defer mu.Unlock()
				switch req.URL.Path {
				case "/v1/seat/status":
					return 200, wpOK("seat.status", map[string]any{"seat": view})
				case "/v1/seat/report", "/v1/session/stop":
					op := strings.ReplaceAll(strings.TrimPrefix(req.URL.Path, "/v1/"), "/", ".")
					if op == release && req.Header.Get("Idempotency-Key") == "release-original-12345" {
						var evidence map[string]json.RawMessage
						dispatch := "abandoned"
						if release == "session.stop" {
							dispatch = "completed"
						}
						if json.NewDecoder(req.Body).Decode(&evidence) != nil || fieldString(evidence, "launch_id") != first["launch_id"] ||
							fieldString(evidence, "dispatch") != dispatch || fieldString(evidence, "process") != "absent" {
							t.Error("release did not use the original launch's evidence")
							return 0, nil
						}
						view["state"], view["reservation"] = "vacant", nil
						if release == "session.stop" {
							view["hold"], view["hold_epoch"] = true, 1
						}
					} else if view["reservation"] != nil && view["state"] == "starting" {
						current := view["reservation"].(map[string]any)
						current["dispatch"] = "completed"
						if current["launch_id"] == second["launch_id"] {
							// The replacement provider joins after its dispatch report.
							view["state"] = "ready"
						}
					}
					return 200, wpOK(op, map[string]any{"seat": view, "launch": first, "current": nil})
				case "/v1/seat/pause":
					view["hold"] = false
					return 200, wpOK("seat.pause", map[string]any{"seat": view})
				case "/v1/seat/start":
					key := req.Header.Get("Idempotency-Key")
					body, _ := io.ReadAll(req.Body)
					switch {
					case key == originalKey && originalBody != "":
						if string(body) != originalBody {
							t.Error("original start intent changed")
						}
						if view["reservation"] != nil && view["reservation"].(map[string]any)["launch_id"] == first["launch_id"] {
							polling <- struct{}{}
							mu.Unlock()
							select {
							case <-released:
							case <-ctx.Done():
							}
							mu.Lock()
							return seatStartPending(first)
						}
						return 409, contract.Envelope("seat.start", contract.Result{Code: contract.CodeStateConflict, Replayed: true,
							Warnings: []contract.Warning{{Code: contract.WarnSeatStateChanged}},
							Data:     map[string]any{"seat": "seat", "launch": first, "current": view}})
					case key == originalKey:
						originalBody = string(body)
						view["reservation"] = first
					case key == replacementKey:
						if view["state"] == "ready" && view["reservation"].(map[string]any)["launch_id"] == second["launch_id"] {
							return 200, contract.Envelope("seat.start", contract.Result{Code: contract.CodeOK, Replayed: true,
								Data: map[string]any{"seat": replacementHistory, "launch": replacementHistory["reservation"], "current": view}})
						}
						if view["state"] != "vacant" || view["hold"] == true {
							t.Error("replacement reserved before release")
							return 0, nil
						}
						view["reservation"] = second
					default:
						t.Error("unexpected start key")
						return 0, nil
					}
					view["state"] = "starting"
					reserved := view["reservation"].(map[string]any)
					if key == replacementKey {
						replacementHistory = maps.Clone(view)
						replacementHistory["reservation"] = maps.Clone(reserved)
					}
					conversations = append(conversations, reserved["conversation_ref"].(string))
					return 200, wpOK("seat.start", map[string]any{"seat": view, "launch": reserved, "current": nil})
				default:
					t.Errorf("unexpected path %s", req.URL.Path)
					return 0, nil
				}
			})
			previousRead, previousInvoke := readDial, invokeSeatChild
			readDial = writeDial
			invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
				mu.Lock()
				defer mu.Unlock()
				if mode == "--dispatch" {
					spawns[input.ID]++
					return launcher.ChildResult{Dispatch: "completed", Endpoint: "fake-terminal"}
				}
				return launcher.ChildResult{Process: launcher.Alive, Endpoint: "fake-terminal"}
			}
			t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
			client := NewClient(fixture.local, nil)
			type outcome struct {
				reply Reply
				err   error
			}
			startWait := func(command writeCommand) <-chan outcome {
				out := make(chan outcome, 1)
				go func() {
					defer close(out)
					reply, err := client.seatWrite(ctx, command)
					out <- outcome{reply, err}
				}()
				t.Cleanup(func() {
					cancel()
					for range out {
					}
				})
				return out
			}
			awaitPoll := func(poll int, waiter <-chan outcome) {
				t.Helper()
				select {
				case <-polling:
				case got := <-waiter:
					t.Fatalf("waiter exited before poll %d after %s (code=%s, error=%v)", poll, time.Since(now), got.reply.Code, got.err)
				case <-ctx.Done():
					t.Fatalf("poll %d did not reach the original reservation after %s: %v", poll, time.Since(now), ctx.Err())
				}
			}
			initial := writeCommand{Request: Request{Operation: "seat.start", RetryKey: originalKey}, Options: map[string]string{"seat": "seat", "new": "true"}}
			ref := sha256Hex([]byte("seat.start\x00" + configFixture().Origin + "\x00seat\x00" + originalKey))[:16]
			retry := writeCommand{Request: Request{Operation: "seat.start"}, Options: map[string]string{"attempt": ref}}
			firstWait := startWait(initial)
			awaitPoll(1, firstWait)
			secondWait := startWait(retry)
			awaitPoll(2, secondWait) // The same attempt can proceed while the original waiter polls.
			post := func(operation, key string, body map[string]any) {
				t.Helper()
				req := Request{Operation: operation, RetryKey: key, Body: jsonValue(body)}
				if reply, err := client.Call(ctx, req); err != nil || reply.Code != contract.CodeOK {
					t.Fatalf("%s = %s, %v", operation, reply.Code, err)
				}
			}
			post(release, "release-original-12345", map[string]any{"schema_version": 1, "seat": "seat", "launch_id": first["launch_id"],
				"hold_epoch": 0, "dispatch": map[string]string{"seat.report": "abandoned", "session.stop": "completed"}[release], "process": "absent"})
			if release == "session.stop" {
				post("seat.pause", "release-held-seat-12345", map[string]any{"schema_version": 1, "seat": "seat", "release": true})
			}
			replacement := writeCommand{Request: Request{Operation: "seat.start", RetryKey: replacementKey},
				Options: map[string]string{"seat": "seat", "new": "true"}}
			reply, err := client.seatWrite(ctx, replacement)
			var replacementData seatData
			if err != nil || reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &replacementData) != nil ||
				replacementData.Seat.State != "ready" || replacementData.Launch.ID != second["launch_id"] {
				t.Fatalf("replacement start = %s, %v", reply.Raw, err)
			}
			close(released)
			assertHistorical := func(got outcome) {
				t.Helper()
				var data struct {
					Launch  seatLaunch
					Current seatView
				}
				if got.err != nil || got.reply.Code != contract.CodeStateConflict || !got.reply.Replayed ||
					render(io.Discard, "seat.start", got.reply, got.err, true) != 2 ||
					!slices.ContainsFunc(got.reply.Warnings, func(w Warning) bool { return w.Code == contract.WarnSeatStateChanged }) ||
					json.Unmarshal(got.reply.Data, &data) != nil || data.Launch.ID != first["launch_id"] ||
					data.Current.State != "ready" || data.Current.Launch == nil || data.Current.Launch.ID != second["launch_id"] {
					t.Fatalf("historical receipt = %s, %v", got.reply.Raw, got.err)
				}
			}
			assertHistorical(<-firstWait)
			assertHistorical(<-secondWait)
			record, err := client.local.readAttempt(ref)
			if err != nil || record.State != "settled" || record.Dispatch == nil || record.Dispatch.State != "dispatched" {
				t.Fatalf("released start attempt = %s, dispatch %v, error %v", record.State, record.Dispatch, err)
			}
			reply, err = client.seatWrite(ctx, retry)
			assertHistorical(outcome{reply, err})
			if len(conversations) != 2 || conversations[0] == conversations[1] || spawns[first["launch_id"].(string)] != 1 || spawns[second["launch_id"].(string)] != 1 {
				t.Fatalf("unexpected reservations or dispatches: %v, %v", conversations, spawns)
			}
		})
	}
}

func TestSeatStopRetryPinsOriginalLaunch(t *testing.T) {
	now := time.Now().UTC()
	origin, replacement := "l-00000000000000000000000001", "l-00000000000000000000000002"
	launch := map[string]any{"launch_id": origin, "conversation_ref": "old-conversation",
		"join_deadline": contract.FormatTime(now.Add(time.Minute)), "dispatch": "completed"}
	view := map[string]any{"id": "seat", "state": "ready", "hold_epoch": 3, "reservation": launch, "machine": "machine"}
	posts, stops := 0, 0
	var body string
	fixture := wpFake(t, func(req *http.Request) (int, []byte) {
		switch req.URL.Path {
		case "/v1/seat/status":
			return 200, wpOK("seat.status", map[string]any{"seat": view})
		case "/v1/session/stop":
			posts++
			var pin struct {
				ID                string `json:"launch_id"`
				Epoch             int    `json:"hold_epoch"`
				Dispatch, Process string
			}
			data, _ := io.ReadAll(req.Body)
			if json.Unmarshal(data, &pin) != nil || pin.ID != origin || pin.Epoch != 3 ||
				pin.Dispatch != "completed" || pin.Process != "absent" {
				t.Fatal("stop did not report the original launch and scoped observation")
			}
			if posts == 1 {
				body = string(data)
				view["reservation"], view["hold_epoch"] = map[string]any{"launch_id": replacement}, 4
				return 0, nil
			}
			if string(data) != body {
				t.Fatal("stop retry changed its request")
			}
			return 200, contract.Envelope("session.stop", contract.Result{Code: contract.CodeOK, Replayed: true,
				Data: map[string]any{"seat": view, "launch": launch, "current": view}})
		}
		t.Fatal("unexpected request")
		return 0, nil
	})
	previousRead, previousInvoke := readDial, invokeSeatChild
	readDial = writeDial
	invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
		stops++
		if mode != "--stop" || input.ID != origin || input.Machine != "machine" || input.Endpoint != "fake-terminal" {
			t.Fatal("stop targeted a replacement or the wrong machine")
		}
		return launcher.ChildResult{Process: launcher.Absent, Endpoint: "fake-terminal"}
	}
	t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
	client := NewClient(fixture.local, nil)
	seedLaunchJournal(t, client, launchJournal{Version: 1, ID: origin, Attempt: evidenceAttempt, Epoch: 3,
		Target: &launchTarget{Endpoint: "fake-terminal"}})
	ctx := context.Background()
	stop := writeCommand{Request: Request{Operation: "session.stop", RetryKey: "example-stop-key-12345"}, Options: map[string]string{"seat": "seat"}}
	if reply, err := client.seatWrite(ctx, stop); err != nil || reply.Code != contract.CodeOutcomeUnknown {
		t.Fatalf("lost stop response = %s, %v", reply.Code, err)
	}
	if reply, err := client.seatWrite(ctx, stop); err != nil || reply.Code != contract.CodeOK || !reply.Replayed {
		t.Fatalf("stop replay = %s, %v", reply.Code, err)
	}
	if stops != 1 || posts != 2 {
		t.Fatalf("stop invocations=%d reports=%d", stops, posts)
	}
}

func TestSeatStartPreflightStopsBeforeReservation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure launcher.ChildResult
		code    contract.Code
	}{
		{"terminal missing", launcher.ChildResult{Failure: "prerequisite", Program: "terminal"}, contract.CodePrerequisiteMissing},
		{"terminal old", launcher.ChildResult{Failure: "prerequisite", Program: "terminal", Minimum: launcher.TmuxVersionFloor}, contract.CodePrerequisiteMissing},
		{"terminal probe denied", launcher.ChildResult{Failure: "prerequisite", Program: "terminal"}, contract.CodePrerequisiteMissing},
		{"switch", launcher.ChildResult{Failure: "prerequisite", Program: "account_switch"}, contract.CodePrerequisiteMissing},
		{"workspace", launcher.ChildResult{Failure: "workspace"}, contract.CodeUnsafeLocation},
		{"provider", launcher.ChildResult{Failure: "signin"}, contract.CodeChoiceRequired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				if req.Method != "GET" || req.URL.Path != "/v1/seat/status" {
					t.Fatal("preflight failure attempted a write")
				}
				return 200, wpOK("seat.status", map[string]any{"seat": map[string]any{
					"id": "seat", "state": "vacant", "hold_epoch": 0, "workspace": "/workspace", "machine": "machine",
				}})
			})
			previousRead, previousInvoke := readDial, invokeSeatChild
			readDial = writeDial
			invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
				if mode != "--check" || input.Workspace != "/workspace" || input.Machine != "machine" {
					t.Fatal("preflight did not check the selected launch workspace and machine")
				}
				return tc.failure
			}
			t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
			client := NewClient(fixture.local, nil)
			start := writeCommand{Request: Request{Operation: "seat.start"}, Options: map[string]string{"seat": "seat", "new": "true"}}
			reply, err := client.seatWrite(context.Background(), start)
			refusal, ok := errors.AsType[*contract.Refusal](err)
			if reply.Code != "" || !ok || refusal.Code != tc.code {
				t.Fatalf("preflight = %s, %v", reply.Code, err)
			}
			if tc.code == contract.CodePrerequisiteMissing {
				var stdout bytes.Buffer
				exit := render(&stdout, "seat.start", reply, err, true)
				var envelope struct {
					Data map[string]json.RawMessage
				}
				var minimum any
				if tc.failure.Minimum != "" {
					minimum = tc.failure.Minimum
				}
				if exit != 2 || json.Unmarshal(stdout.Bytes(), &envelope) != nil ||
					fieldString(envelope.Data, "program") != tc.failure.Program ||
					!bytes.Equal(envelope.Data["minimum"], jsonValue(minimum)) {
					t.Fatalf("prerequisite exit %d = %s", exit, stdout.Bytes())
				}
			}
		})
	}
}

func TestSeatMenuKeepsSameRoleChoicesDistinct(t *testing.T) {
	fixture := wpFake(t, func(req *http.Request) (int, []byte) {
		if req.Method != "GET" || req.URL.Query().Get("menu") != "true" {
			t.Fatal("selection attempted a write or used the wrong lookup")
		}
		return 200, wpOK("seat.status", map[string]any{"fallback": true, "choices": []map[string]any{
			{"number": 1, "seat": map[string]any{"id": "seat-a", "state": "vacant", "hold_epoch": 0, "project": "project", "role": "worker"}},
			{"number": 2, "seat": map[string]any{"id": "seat-b", "state": "vacant", "hold_epoch": 0, "project": "project", "role": "worker"}},
		}})
	})
	previousRead := readDial
	readDial = writeDial
	t.Cleanup(func() { readDial = previousRead })
	client := NewClient(fixture.local, nil)
	w := writeCommand{Options: map[string]string{"project": "invalid", "role": "worker"}}
	w.Stdin = strings.NewReader("2junk\n")
	if seat, _, err := client.chooseSeat(context.Background(), w, "new"); seat != "" || err == nil {
		t.Fatalf("invalid menu input selected %q, error %v", seat, err)
	}
	w.Stdin = strings.NewReader("2\n")
	if seat, _, err := client.chooseSeat(context.Background(), w, "new"); seat != "seat-b" || err != nil {
		t.Fatalf("menu choice selected %q, error %v", seat, err)
	}
}

func TestSeatCommandGrammarUsesSeatIDsAndExplicitPauseDirection(t *testing.T) {
	for _, line := range []string{
		"start --seat example-seat --new",
		"seat configure --seat example-seat --project project --role worker --machine machine --backend terminal --provider claude_code",
		"seat pause --seat example-seat",
		"seat report --seat example-seat --launch-id l-00000000000000000000000001 --hold-epoch 0 --process unknown",
		"seat status --seat example-seat",
		"session stop --seat example-seat",
	} {
		inv, refusal := parseArgs(strings.Fields(line))
		if refusal != nil {
			t.Fatalf("%q: %v", line, refusal)
		}
		req, err := inv.request(nil)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if inv.operation == "seat.pause" && !strings.Contains(string(req.Body), `"release":false`) {
			t.Fatal("pause omitted explicit false direction")
		}
	}
}

func TestHostedStartUsesAdmissionAndKeepsReceipts(t *testing.T) {
	const enable = "agent-bus controller configure --root ROOT --hosted-backend on"
	const inspect = "agent-bus controller status --root ROOT"
	for _, provider := range []string{"claude_code", "codex"} {
		for _, mode := range []string{"new", "resume"} {
			t.Run(provider+"/"+mode, func(t *testing.T) {
				now := time.Now().Add(time.Minute)
				launch := map[string]any{"launch_id": evidenceLaunch, "conversation_ref": wpConversation,
					"join_deadline": contract.FormatTime(now), "dispatch": "outstanding", "mode": mode}
				view := map[string]any{"id": "seat", "state": "vacant", "hold_epoch": 3, "backend": "hosted",
					"provider": provider, "workspace": "/workspace", "machine": "machine"}
				firstBody := []byte(nil)
				historical := maps.Clone(view)
				historical["state"], historical["reservation"] = "starting", launch
				replyIndex := 0
				fixture := wpFake(t, func(req *http.Request) (int, []byte) {
					switch req.URL.Path {
					case "/v1/seat/status":
						return 200, wpOK("seat.status", map[string]any{"seat": view})
					case "/v1/seat/start":
						body, err := io.ReadAll(req.Body)
						var intent startIntent
						if err != nil || json.Unmarshal(body, &intent) != nil || intent.Mode != mode ||
							intent.Digest != hostedStartDigest || req.Header.Get(contract.SeatStartCheckOnlyHeader) != "" {
							t.Fatal("hosted CLI start did not reach checked admission")
						}
						if replyIndex == 0 {
							firstBody = body
						} else if !bytes.Equal(firstBody, body) {
							t.Fatal("retry changed the recorded start request")
						}
						replyIndex++
						switch replyIndex {
						case 1:
							return 409, contract.RefusalEnvelope("seat.start", contract.Refuse(contract.CodeDisabled).
								WithCommand(enable))
						case 2:
							return 503, contract.RefusalEnvelope("seat.start", contract.Refuse(contract.CodeCouldNotCheck).
								WithData(map[string]string{"seat": "seat"}).WithCommand(inspect))
						case 3:
							view["state"], view["reservation"] = "starting", launch
							return seatStartPending(launch)
						case 4:
							return 200, contract.Envelope("seat.start", contract.Result{Code: contract.CodeOK, Replayed: true,
								Data: map[string]any{"seat": historical, "launch": launch, "current": view}})
						}
					}
					t.Fatal("hosted CLI attempted an unexpected path")
					return 500, nil
				})
				cfg := fixture.config
				root := filepath.Dir(cfg.TrustRootFile)
				if err := platform.WriteAtomic(filepath.Join(root, "endpoint.json"), jsonValue(contract.EndpointFile{
					SchemaVersion: 1, Hat: cfg.Hat, Origin: cfg.Origin, Listen: "localhost:8443",
					TrustRoot: platform.ToContractPath(cfg.TrustRootFile), Certificate: platform.ToContractPath(filepath.Join(root, "server.crt")),
					PrivateKey: platform.ToContractPath(filepath.Join(root, "server.key")),
				}), 0600); err != nil {
					t.Fatal(err)
				}
				oldRead, oldChild := readDial, invokeSeatChild
				readDial = writeDial
				invokeSeatChild = func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
					t.Fatal("hosted CLI ran the terminal child")
					return launcher.ChildResult{}
				}
				t.Cleanup(func() { readDial, invokeSeatChild = oldRead, oldChild })
				client := NewClient(fixture.local, nil)
				w := writeCommand{Request: Request{Operation: "seat.start", Root: root, RetryKey: "example-start-key-12345"},
					Options: map[string]string{"seat": "seat", mode: "true"}}
				for i, want := range []contract.Code{contract.CodeDisabled, contract.CodeCouldNotCheck, contract.CodeBusy, contract.CodeOK} {
					reply, err := client.seatWrite(t.Context(), w)
					if err != nil || reply.Code != want || reply.Replayed != (i == 3) {
						t.Fatalf("hosted start step %d returned %s, %v", i, reply.Code, err)
					}
					if i < 2 {
						command := [2]string{enable, inspect}[i]
						var human bytes.Buffer
						render(&human, w.Request.Operation, reply, nil, false)
						if reply.Command != command || !bytes.Contains(reply.Raw, jsonValue(command)) ||
							!strings.Contains(human.String(), command+"\n") {
							t.Fatalf("hosted start step %d lost the literal ROOT in its guidance", i)
						}
					}
					if i == 2 {
						var ref string
						if json.Unmarshal(reply.Attempt, &ref) != nil || !attemptRef.Pattern.MatchString(ref) {
							t.Fatal("pending receipt lost its attempt reference")
						}
						w.Options, w.Request.RetryKey = map[string]string{"attempt": ref}, ""
					}
				}
				if _, err := os.Stat(filepath.Join(fixture.local.stateDir, "start-proofs")); !os.IsNotExist(err) {
					t.Fatal("hosted start created terminal proof state")
				}
			})
		}
	}
}

func TestHostedVisibilityDeferralBoundary(t *testing.T) {
	if os.Geteuid() < 0 {
		t.Skip("hosted launch is a POSIX vector")
	}
	for _, provider := range []string{"claude_code", "codex"} {
		t.Run(provider, func(t *testing.T) {
			launch := seatLaunch{ID: evidenceLaunch, Conversation: wpConversation, Mode: "new",
				Dispatch: "outstanding", Deadline: time.Now().Add(time.Minute)}
			reservation := map[string]any{"launch_id": launch.ID, "conversation_ref": launch.Conversation,
				"join_deadline": contract.FormatTime(launch.Deadline), "mode": launch.Mode, "dispatch": launch.Dispatch}
			view := map[string]any{"id": "seat", "state": "starting", "hold_epoch": 3, "backend": "hosted",
				"provider": provider, "workspace": "/workspace", "machine": "machine", "reservation": reservation}
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				if req.Method != http.MethodGet || req.URL.Path != "/v1/seat/status" || req.URL.Query().Get("seat") != "seat" {
					t.Error("hosted seat attempted a non-status operation")
					return 500, nil
				}
				return 200, wpOK("seat.status", map[string]any{"seat": view})
			})
			oldRead, oldChild := readDial, invokeSeatChild
			readDial = writeDial
			invokeSeatChild = func(launcher.Child, context.Context, string, launcher.ChildInput) launcher.ChildResult {
				t.Error("hosted seat invoked the terminal child")
				return launcher.ChildResult{}
			}
			t.Cleanup(func() { readDial, invokeSeatChild = oldRead, oldChild })

			client := NewClient(fixture.local, nil)
			cmd, _ := commandFor("seat.start")
			run, _, err := client.writeTarget(t.Context(), cmd, nil, "", nil)
			if err != nil {
				t.Fatal(err)
			}
			run.attempt = attemptRecord{Ref: evidenceAttempt, Operation: cmd.operation}
			child := launcher.Child{Account: "launch", SwitchProgram: "/example/switch"}
			proof := startProof{Epoch: 3, Target: launchTarget{Account: child.Account, SwitchProgram: child.SwitchProgram, Endpoint: "/example/terminal"}}
			if reply, err := run.dispatchSeat(t.Context(), "", child, launch, "seat", proof); err != nil || reply.Code != "" {
				t.Fatal("hosted routing did not preserve the hosted reservation")
			}
			status, err := client.reconcileSeat(t.Context(), Request{Operation: "seat.status", Query: map[string]string{"seat": "seat"}})
			if err != nil || status.Code != contract.CodeOK {
				t.Fatal("hosted routing did not preserve hosted status reads")
			}
			reservation["dispatch"] = "completed"
			// A live hosted process must never offer a terminal attach command.
			oldEvidence := hostedEvidenceHook
			hostedEvidenceHook = func(context.Context, string, ProvisioningTuple, launchJournal, bool, bool) (string, launcher.Observation) {
				return "completed", launcher.Alive
			}
			command := run.consentCommand(t.Context(), "", child, launch.ID, "seat")
			hostedEvidenceHook = oldEvidence
			if command != "" {
				t.Fatal("hosted consent attempted to use a terminal")
			}
			stop := writeCommand{Request: Request{Operation: "session.stop"}, Options: map[string]string{"seat": "seat"}}
			_, err = client.seatWrite(t.Context(), stop)
			if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeStateConflict {
				t.Fatal("hosted stop without an evidence hook did not preserve the reservation")
			}
			path, err := fixture.local.stateFile("launches", launch.ID, ".journal", false)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("hosted routing reached the hosted dispatch write boundary")
			}
		})
	}
}

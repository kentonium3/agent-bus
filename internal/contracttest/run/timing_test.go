package run

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestSeatStartDeadlineClockSelection(t *testing.T) {
	for _, tc := range []struct {
		vector, command             string
		logical, secondary, elapsed bool
	}{
		{vector: "start-consent-pending", command: "start", logical: true, elapsed: true},
		{vector: "accept-waiter-exit-deadline", command: "start", logical: true, elapsed: true},
		{vector: "start-happy", command: "start", logical: true},
		{vector: "start-consent-pending", command: "seat", logical: true},
		{vector: "start-consent-pending", command: "start"},
		{vector: "start-consent-pending", command: "start", logical: true, secondary: true},
	} {
		x := workspaceExecutor(t, t.TempDir())
		x.vectorID = tc.vector
		x.cli = filepath.Join(x.tmp, "candidate")
		if tc.logical {
			if err := x.clock.start(filepath.Join(x.tmp, "clock")); err != nil {
				t.Fatal(err)
			}
		}
		binary := x.cli
		if tc.secondary {
			binary = filepath.Join(x.tmp, "secondary")
		}
		child, err := x.commandWithBinary(t.Context(), binary, "operator", []string{tc.command}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Contains(child.Env, clockwire.ElapsedEnv+"=1"); got != tc.elapsed {
			t.Errorf("%s %s (logical=%t, secondary=%t): elapsed clock = %t, want %t",
				tc.vector, tc.command, tc.logical, tc.secondary, got, tc.elapsed)
		}
	}
}

func TestHeldPollKeepsStartWhenResponsePrecedesTimerObservation(t *testing.T) {
	pkg, findings := load.Load("../../../docs/design/slice-1-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	vector := integrationVector(t, pkg, "msg-held-read")
	// The read under test is the one a scheduled action interrupts.
	i := slices.IndexFunc(vector.Steps, func(step model.Step) bool {
		return step.Harness != nil && step.Harness.Action == "schedule"
	}) + 1
	if i < 1 || i >= len(vector.Steps) {
		t.Fatal("missing scheduled action before the held read")
	}
	poll := vector.Steps[i]
	if poll.HTTP == nil || poll.HTTP.Path != "/v1/message/read" || poll.Expect == nil || poll.Expect.ElapsedMinSeconds == nil {
		t.Fatal("missing read with a minimum elapsed time after the scheduled action")
	}
	synctest.Test(t, func(t *testing.T) {
		x := &executor{vectorID: vector.ID, schemas: newSchemaCheck(pkg)}
		if err := x.clock.start(filepath.Join(t.TempDir(), "clock")); err != nil {
			t.Fatal(err)
		}
		x.vars.seed(map[string]match.Value{
			"worker.session_bearer": {V: "synthetic-session", Secret: true},
			"worker.session":        {V: "s-example0000000000000000023"}, // the placeholder the echoed body carries
		})
		x.scheduledPoll = &scheduledPollAction{delay: 8 * time.Second, run: func(context.Context) error { return nil }}
		x.httpClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			id := r.Header.Get(clockwire.PollHeader)
			wire := x.clock.wire
			start := wire.Now()
			if err := wire.Mark(id+"-held", start); err != nil {
				return nil, err
			}
			if _, err := wire.Wait(r.Context(), id+"-release", time.Time{}); err != nil {
				return nil, err
			}
			wait, err := strconv.Atoi(r.URL.Query().Get("wait_seconds"))
			if err != nil {
				return nil, err
			}
			// Let the runner block on the missing timer marker. Publish both
			// markers and return the expected reply before its next observation tick.
			synctest.Wait()
			if err := wire.Mark(id+"-waiting", start.Add(time.Duration(wait)*time.Second)); err != nil {
				return nil, err
			}
			if err := wire.Mark(id+"-finished", wire.Now()); err != nil {
				return nil, err
			}
			response := jsonResponse(string(poll.Expect.Body))
			// The vector's held read ended 401 before D109 and ends 200 (away) after it.
			response.StatusCode = *poll.Expect.Status
			if response.StatusCode == http.StatusUnauthorized {
				response.Header.Set("WWW-Authenticate", "Bearer")
			}
			return response, nil
		})}
		if err := x.runSteps(t.Context(), []model.Step{poll}, nil, vector.Pointer); err != nil {
			t.Fatal(err)
		}
	})
}

func TestHeldPollRejectsImmediateResponseAfterRelease(t *testing.T) {
	pkg, findings := load.Load("../../../docs/design/slice-1-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	cases := map[string]string{"msg-wait-empty": "worker", "lx-lead-reads-renew": "lead"}
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			actor, ok := cases[vector.ID]
			if !ok {
				continue
			}
			delete(cases, vector.ID)
			t.Run(vector.ID, func(t *testing.T) {
				var poll model.Step
				for _, step := range vector.Steps {
					if step.HTTP != nil && step.HTTP.Path == "/v1/message/read" && step.Expect != nil && step.Expect.ElapsedMinSeconds != nil {
						poll = step
						break
					}
				}
				if poll.HTTP == nil {
					t.Fatal("missing read with a minimum elapsed time")
				}
				for _, tc := range []struct {
					name          string
					arm, complete bool
				}{
					{name: "immediate-after-release"},
					{name: "armed-without-completion", arm: true},
					{name: "completed-poll", arm: true, complete: true},
				} {
					t.Run(tc.name, func(t *testing.T) {
						checkHeldPollTiming(t, pkg, vector, poll, actor, tc.arm, tc.complete)
					})
				}
			})
		}
	}
	if len(cases) != 0 {
		t.Fatalf("missing vectors: %v", cases)
	}
}

func checkHeldPollTiming(t *testing.T, pkg *model.Package, vector model.Vector, poll model.Step, actor string, arm, complete bool) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		x := &executor{vectorID: vector.ID, schemas: newSchemaCheck(pkg)}
		if err := x.clock.start(filepath.Join(t.TempDir(), "clock")); err != nil {
			t.Fatal(err)
		}
		var body struct{ Scope struct{ Session string } }
		if err := json.Unmarshal(poll.Expect.Body, &body); err != nil {
			t.Fatal(err)
		}
		x.vars.seed(map[string]match.Value{
			actor + ".session":        {V: body.Scope.Session},
			actor + ".session_bearer": {V: "synthetic-session", Secret: true},
		})
		x.httpClient = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			id := r.Header.Get(clockwire.PollHeader)
			wire := x.clock.wire
			start := wire.Now()
			if err := wire.Mark(id+"-held", start); err != nil {
				return nil, err
			}
			if _, err := wire.Wait(r.Context(), id+"-release", time.Time{}); err != nil {
				return nil, err
			}
			if arm {
				wait, err := strconv.Atoi(r.URL.Query().Get("wait_seconds"))
				if err != nil {
					return nil, err
				}
				deadline := start.Add(time.Duration(wait) * time.Second)
				if err := wire.Mark(id+"-waiting", deadline); err != nil {
					return nil, err
				}
				// Let the runner advance before the response reaches it,
				// even when the stub never completes a product-side wait.
				at, err := wire.Wait(r.Context(), clockwire.Time, deadline)
				if err != nil {
					return nil, err
				}
				if complete {
					if err := wire.Mark(id+"-finished", at); err != nil {
						return nil, err
					}
				}
			}
			return jsonResponse(string(poll.Expect.Body)), nil
		})}
		err := x.runSteps(ctx, []model.Step{poll}, nil, vector.Pointer)
		if complete {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "elapsed time below minimum") {
			t.Fatalf("expected elapsed assertion to reject an unwitnessed wait, got %v", err)
		}
	})
}

package run

import (
	"context"
	"flag"
	"net/http"
	"runtime"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

var (
	stressCLI       = flag.String("slice1-stress-bin", "", "current managed agent-bus binary")
	stressSecondary = flag.String("slice1-stress-format2-bin", "", "pinned format-2 agent-bus binary")
	stressFactor    = flag.Int("slice1-stress-factor", 3, "inter-step slowdown multiplier (2 or 3)")
)

// TestSlice1ManagedLeaseStress runs the managed Slice 1 vectors with added
// inter-step delays. From the repository root, supply absolute paths to the
// candidate (built with -tags contractclock) and pinned format-2 binaries:
//
//	go test -count=1 -v -timeout=1h -run '^TestSlice1ManagedLeaseStress$' ./internal/contracttest/run \
//	  -args -slice1-stress-bin /absolute/path/to/agent-bus \
//	  -slice1-stress-format2-bin /absolute/path/to/agent-bus-format2 -slice1-stress-factor 3
//
// The 3x run takes about 26 minutes locally.
func TestSlice1ManagedLeaseStress(t *testing.T) {
	if *stressCLI == "" && *stressSecondary == "" {
		t.Skip("explicit managed stress binaries required")
	}
	if *stressCLI == "" || *stressSecondary == "" || (*stressFactor != 2 && *stressFactor != 3) {
		t.Fatal("supply both stress binaries and a factor of 2 or 3")
	}
	requireLoopback(t)
	pkg, findings := load.Load("../../../docs/design/slice-1-contracts")
	if len(findings) != 0 {
		t.Fatalf("load Slice 1: %+v", findings)
	}
	// Apply vectorgate's all-ci selection, including its zero-gap rule and
	// OS-only exclusions. The real managed executor handles every selected ID.
	var ids []string
	var excluded int
	selected := make(map[string]bool)
	for _, suite := range pkg.Suites {
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			if v.CI != nil && !*v.CI {
				continue
			}
			if _, exists := selected[v.ID]; exists {
				t.Fatalf("duplicate all-ci vector %s", v.ID)
			}
			selected[v.ID] = false
			setup := suite.Setup
			if v.Setup != nil {
				setup = *v.Setup
			}
			chain, ok := fixtureChain(pkg, setup)
			if !ok {
				t.Fatalf("%s: unresolved fixture chain", v.ID)
			}
			osExcluded := false
			for reason := range PendingReasons(chain, v, Managed, runtime.GOOS) {
				if reason != "os:"+runtime.GOOS {
					t.Errorf("%s: harness gap: %s", v.ID, reason)
				}
				osExcluded = true
			}
			if osExcluded {
				excluded++
				continue
			}
			ids = append(ids, v.ID)
			selected[v.ID] = true
		}
	}
	if t.Failed() || len(ids) == 0 {
		t.FailNow()
	}
	delay := func(previous model.Step, work time.Duration, next model.Step) time.Duration {
		// Preserve the declared wait windows and make no artificial gap between
		// acknowledgement and its fixture heartbeat. Double or triple the work
		// interval by adding its measured duration, bounded at 2 s per step so
		// an explicit long poll or CLI timeout cannot dominate the stress run.
		if next.Harness != nil && next.Harness.Action == "heartbeat" {
			return 0
		}
		if previous.Harness != nil && previous.Harness.Action == "wait" {
			return 0
		}
		if previous.Expect != nil && previous.Expect.ElapsedMinSeconds != nil {
			declared, err := seconds(*previous.Expect.ElapsedMinSeconds)
			if err == nil {
				work = max(0, work-declared)
			}
		}
		return min(work*time.Duration(*stressFactor-1), 2*time.Second)
	}
	ctx := context.WithValue(t.Context(), stepDelayKey{}, delay)
	report := Run(ctx, pkg, Options{CLI: *stressCLI, SecondaryCLI: *stressSecondary, Only: ids, LogicalTime: true})
	if report.SetupError != "" {
		t.Fatal(report.SetupError)
	}
	for _, result := range report.Results {
		if !selected[result.ID] {
			t.Errorf("unexpected or duplicate managed result %s", result.ID)
		}
		delete(selected, result.ID)
		if result.Outcome != "passed" {
			t.Errorf("%s (%s): %s: %s", result.ID, result.File, result.Outcome, result.Reason)
		}
	}
	if report.Total != len(ids) || report.Passed != len(ids) {
		t.Errorf("passed %d of %d selected vectors, ran %d", report.Passed, len(ids), report.Total)
	}
	t.Logf("%dx stress: %d passed, %d OS exclusions", *stressFactor, report.Passed, excluded)
}

// A fixture heartbeat is already in flight when the simulated transport stalls.
// The contract's governance read still needs to see the expired exception.
func TestActiveRefreshAcrossWallDeadline(t *testing.T) {
	for _, tc := range []struct {
		name  string
		delay time.Duration
	}{
		{"on-time", 0},
		{"delayed", 4500 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				x := &executor{ctx: t.Context(), cli: "managed", heartbeats: make(map[string]heartbeat)}
				x.clock.logical, x.clock.at = true, time.Now().UTC()
				x.vars.seed(map[string]match.Value{"worker.session_bearer": {V: "synthetic-session", Secret: true}})
				now := func() time.Time {
					at, err := time.Parse(time.RFC3339Nano, x.clock.stamp(0))
					if err != nil {
						t.Fatal(err)
					}
					return at
				}
				leaseDeadline := now().Add(6 * time.Second)
				exceptionDeadline := leaseDeadline
				first := true
				var mu sync.Mutex
				firstRefresh := make(chan int, 1)
				x.httpClient = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
					mu.Lock()
					defer mu.Unlock()
					refresh := req.URL.Path == "/v1/session/refresh"
					initial := refresh && first
					if initial {
						first = false
						time.Sleep(tc.delay)
					}
					at := now()
					response := jsonResponse(`{"code":"ok","data":{"digest":"original"}}`)
					switch {
					case !at.Before(leaseDeadline):
						response = jsonResponse(`{"code":"session_expired"}`)
						response.StatusCode = http.StatusUnauthorized
					case refresh:
						leaseDeadline = at.Add(6 * time.Second)
					case !at.Before(exceptionDeadline):
						response = jsonResponse(`{"code":"ok","data":{"digest":"republished"}}`)
					}
					if initial {
						firstRefresh <- response.StatusCode
					}
					return response, nil
				})}
				defer x.stopHeartbeats()
				time.Sleep(2500 * time.Millisecond)
				if err := x.startHeartbeat([]byte(`{"actor":"worker","refresh":true,"every_seconds":1}`)); err != nil {
					t.Fatal(err)
				}
				if status := <-firstRefresh; status != http.StatusOK {
					t.Fatalf("active refresh returned HTTP %d (session_expired), want 200", status)
				}
				steps := testSteps(t, `[
					{"harness":{"action":"wait","args":{"seconds":7}}},
					{"http":{"method":"GET","path":"/v1/governance/inspect","auth":{"bearer":"worker.session_bearer"}},
					 "expect":{"status":200,"body":{"code":"ok","data":{"digest":"republished"}}}}
				]`)
				if err := x.runSteps(t.Context(), steps, nil, "/vectors/0"); err != nil {
					t.Fatal(err)
				}
			})
		})
	}
}

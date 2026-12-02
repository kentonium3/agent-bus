package run

import (
	"context"
	"flag"
	"runtime"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

var (
	stressCLI       = flag.String("slice1-stress-bin", "", "current managed agent-bus binary")
	stressSecondary = flag.String("slice1-stress-format2-bin", "", "pinned format-2 agent-bus binary")
	stressFactor    = flag.Int("slice1-stress-factor", 3, "inter-step slowdown multiplier (2 or 3)")
)

// TestSlice1ManagedLeaseStress runs the managed Slice 1 vectors with added
// inter-step delays. From the repository root, supply absolute paths to the
// candidate and pinned format-2 binaries:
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
	report := Run(ctx, pkg, Options{CLI: *stressCLI, SecondaryCLI: *stressSecondary, Only: ids})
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

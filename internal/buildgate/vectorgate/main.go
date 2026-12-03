// Command vectorgate classifies managed vector results using the runner's preflight.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/fakeprovider"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

const defaultVectorTimeout = 6 * time.Minute

func main() {
	// The in-process runner installs this executable as the fake provider.
	if strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") == fakeprovider.ProgramName {
		os.Exit(fakeprovider.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(gate(os.Args[1:], os.Stdout, os.Stderr))
}

func gate(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("vectorgate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	bin := flags.String("bin", "", "agent-bus executable")
	secondary := flags.String("secondary-bin", "", "format-2 agent-bus executable for vectors that select it")
	selection := flags.String("select", "all-ci", "http-only, all-ci, or all-ci-local")
	zeroGaps := flags.Bool("require-zero-gaps", false, "fail if any harness gaps remain")
	zeroExclusions := flags.Bool("require-zero-exclusions", false, "fail if any vectors are excluded by OS")
	logical := flags.Bool("logical-time", false, "drive a candidate built with -tags contractclock")
	timeout := flags.Duration("vector-timeout", defaultVectorTimeout, "deadline for each managed vector")
	trace := flags.Bool("trace-steps", false, "report each attempted vector or fixture step without payloads")
	requireOptIn := flags.Bool("require-opt-in", false, "fail when service CI opt-in is missing")
	allowCapability := flags.String("allow-capability", "", "allow service-manager capability absence on macOS without a GUI domain")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *timeout <= 0 {
		fmt.Fprintln(stderr, "--vector-timeout must be positive")
		return 2
	}
	if *bin == "" || flags.NArg() != 1 || (*selection != "http-only" && *selection != "all-ci" && *selection != "all-ci-local") ||
		(*allowCapability != "" && *allowCapability != "service-manager") {
		fmt.Fprintln(stderr, "usage: vectorgate [flags] --bin PATH PACKAGE")
		flags.PrintDefaults()
		return 2
	}

	dir := flags.Arg(0)
	pkg, findings := load.Load(dir)
	if len(findings) > 0 {
		for _, f := range findings {
			fmt.Fprintln(stderr, f)
		}
		return 1
	}
	expected, err := selectVectors(pkg, *selection, runtime.GOOS)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	ids := selectedIDs(expected, runtime.GOOS)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var report run.Report
	if len(ids) > 0 {
		var mu sync.Mutex
		opts := run.Options{
			CLI: *bin, SecondaryCLI: *secondary, Only: ids, VectorTimeout: *timeout, LogicalTime: *logical,
			StepOutcome: func(id, pointer, outcome, reason string) {
				if !*trace && outcome != "failed" {
					return
				}
				mu.Lock()
				defer mu.Unlock()
				if reason != "" {
					reason = " — " + reason
				}
				fmt.Fprintf(stdout, "step %s %s %s%s\n", id, pointer, outcome, reason)
			},
		}
		report = run.Run(ctx, pkg, opts)
	}
	out, err := classify(report, expected, runtime.GOOS, capabilityPolicy{*requireOptIn, *allowCapability == "service-manager"})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	out.print(stdout)

	if ctx.Err() != nil {
		fmt.Fprintln(stderr, "runner interrupted")
		return 1
	}
	if *zeroExclusions && len(out.excluded) > 0 {
		return 1
	}
	return out.exitCode(*zeroGaps)
}

func (out classification) exitCode(zeroGaps bool) int {
	if len(out.failures) > 0 || (zeroGaps && len(out.gaps) > 0) {
		return 1
	}
	return 0
}

type expectation struct {
	runnerReason string
	gapReason    string
	service      bool
	excludeLocal bool
}

func selectedIDs(expected map[string]expectation, goos string) []string {
	ids := make([]string, 0, len(expected))
	for id, want := range expected {
		if !want.excluded(goos) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

func (want expectation) excluded(goos string) bool {
	return want.excludeLocal || want.declaredOSExclusion(goos)
}

func (want expectation) declaredOSExclusion(goos string) bool {
	return want.runnerReason == "os:"+goos && want.gapReason == ""
}

func selectVectors(pkg *model.Package, selection, goos string) (map[string]expectation, error) {
	expected := map[string]expectation{}
	for _, suite := range pkg.Suites {
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			if v.CI != nil && !*v.CI {
				continue
			}
			if selection == "http-only" && slices.ContainsFunc(v.Steps, func(s model.Step) bool { return s.Kind == "cli" }) {
				continue
			}
			setup := suite.Setup
			if v.Setup != nil {
				setup = *v.Setup
			}
			chain, err := fixtures(pkg, setup)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", v.ID, err)
			}
			if _, duplicate := expected[v.ID]; duplicate {
				return nil, fmt.Errorf("duplicate selected id %s", v.ID)
			}
			want := expectation{service: run.RequiresService(chain, v)}
			want.excludeLocal = selection == "all-ci-local" && want.service
			for reason := range run.PendingReasons(chain, v, run.Managed, goos) {
				if want.runnerReason == "" {
					want.runnerReason = reason
				}
				if reason != "os:"+goos {
					want.gapReason = reason
					break
				}
			}
			expected[v.ID] = want
		}
	}
	if len(expected) == 0 {
		return nil, errors.New("selection contains no CI vectors")
	}
	return expected, nil
}

func fixtures(pkg *model.Package, name string) ([]*model.Fixture, error) {
	var chain []*model.Fixture
	seen := map[string]bool{}
	for name != "" {
		f := pkg.Fixtures[name]
		if f == nil || seen[name] {
			return nil, fmt.Errorf("invalid fixture chain at %q", name)
		}
		seen[name] = true
		chain = append(chain, f)
		if f.Extends == nil {
			break
		}
		name = *f.Extends
		if name == "" {
			return nil, errors.New("empty parent fixture")
		}
	}
	slices.Reverse(chain)
	return chain, nil
}

type classification struct {
	passes, gaps, failures, excluded, accepted, localExcluded []run.VectorResult
}

type capabilityPolicy struct {
	requireOptIn, allowService bool
}

var schedulerDiagnostic = regexp.MustCompile(
	`^scheduler_unavailable: powershell\.exe exit -?[0-9]{1,10} \((access_denied|module_load_failed|cim_failed|command_failed|interrupted|launch_failed|manager_missing)\)$`)

func classify(report run.Report, expected map[string]expectation, goos string, policy capabilityPolicy) (classification, error) {
	var out classification
	if report.SetupError != "" {
		return out, fmt.Errorf("runner setup error: %s", report.SetupError)
	}
	seen := map[string]bool{}
	passed, failed, pending := 0, 0, 0
	for _, v := range report.Results {
		want, ok := expected[v.ID]
		if !ok || seen[v.ID] || want.excluded(goos) {
			return out, fmt.Errorf("unexpected or duplicate result id %q", v.ID)
		}
		seen[v.ID] = true
		switch v.Outcome {
		case "passed":
			passed++
			out.passes = append(out.passes, v)
		case "failed":
			failed++
			out.failures = append(out.failures, v)
		case "pending":
			pending++
			if want.gapReason != "" && want.runnerReason == v.Reason {
				v.Reason = want.gapReason
				out.gaps = append(out.gaps, v)
			} else {
				out.failures = append(out.failures, v)
			}
		case run.CapabilityAbsent:
			pending++
			reason := v.Reason
			if schedulerDiagnostic.MatchString(reason) {
				reason = "scheduler_unavailable"
			}
			switch reason {
			case "opt-in", "gui_domain", "no_user_manager", "scheduler_unavailable":
				v.Reason = run.CapabilityAbsent + ": " + v.Reason
			default:
				return out, fmt.Errorf("%s: invalid service capability reason", v.ID)
			}
			switch {
			case !want.service || (reason == "opt-in" && policy.requireOptIn):
				out.failures = append(out.failures, v)
			case policy.allowService && goos == "darwin" && reason == "gui_domain":
				out.accepted = append(out.accepted, v)
			case policy.allowService:
				out.failures = append(out.failures, v)
			default:
				out.gaps = append(out.gaps, v)
			}
		default:
			return out, fmt.Errorf("%s: invalid outcome %q", v.ID, v.Outcome)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(expected)) {
		want := expected[id]
		switch {
		case want.excludeLocal:
			out.localExcluded = append(out.localExcluded, run.VectorResult{ID: id, Reason: "excluded (" + run.ServiceCIOnly + ")"})
		case want.declaredOSExclusion(goos):
			out.excluded = append(out.excluded, run.VectorResult{ID: id, Reason: want.runnerReason})
		case !seen[id]:
			return out, fmt.Errorf("missing result id %q", id)
		}
	}
	if report.Total != len(seen) || report.Passed != passed || report.Failed != failed || report.Pending != pending {
		return out, errors.New("runner summary does not match its results")
	}
	return out, nil
}

func (out classification) print(w io.Writer) {
	type group struct {
		name    string
		results []run.VectorResult
	}
	groups := []group{
		{"passed", out.passes}, {"harness gaps", out.gaps}, {"product failures", out.failures},
		{"declared OS exclusions", out.excluded},
	}
	if len(out.localExcluded) > 0 {
		groups = append(groups, group{"service exclusions", out.localExcluded})
	}
	if len(out.accepted) > 0 {
		groups = append(groups, group{"allowed capability absences", out.accepted})
	}
	for _, group := range groups {
		fmt.Fprintf(w, "%s (%d)\n", group.name, len(group.results))
		for _, result := range group.results {
			fmt.Fprintf(w, "  %s", result.ID)
			if result.File != "" {
				fmt.Fprintf(w, " (%s)", result.File)
			}
			if result.Reason != "" {
				fmt.Fprintf(w, " — %s", result.Reason)
			}
			fmt.Fprintln(w)
		}
	}
}

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

func TestFakeProviderEntrypoint(t *testing.T) {
	program := filepath.Join(t.TempDir(), "provider")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", program, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build vectorgate: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(program), "provider-state.json"), []byte(`{"version":"0.9.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), program, "--version").CombinedOutput()
	if err != nil || string(out) != "0.9.0\n" {
		t.Fatalf("fake provider --version: got %q (%v), want 0.9.0", out, err)
	}
}

func TestClassifySetupError(t *testing.T) {
	report := run.Report{SetupError: "current_format probe: cannot start CLI"}
	out, err := classify(report, map[string]expectation{"vector": {}}, "linux")
	if err == nil || err.Error() != "runner setup error: "+report.SetupError {
		t.Fatalf("expected setup error, got %v", err)
	}
	if len(out.gaps) != 0 || len(out.failures) != 0 {
		t.Fatalf("setup error classified as a gap or product failure: %+v", out)
	}
}

func TestClassify(t *testing.T) {
	report := run.Report{Passed: 1, Failed: 1, Pending: 2, Total: 4, Results: []run.VectorResult{
		{ID: "pass", Outcome: "passed"},
		{ID: "gap", Outcome: "pending", Reason: "store"},
		{ID: "unexpected-store", Outcome: "pending", Reason: "store"},
		{ID: "failure", Outcome: "failed"},
	}}
	expected := map[string]expectation{"pass": {}, "gap": {"store", "store"}, "unexpected-store": {}, "failure": {}}
	out, err := classify(report, expected, "linux")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.passes) != 1 || len(out.gaps) != 1 || len(out.failures) != 2 ||
		out.gaps[0].ID != "gap" || out.failures[0].ID != "unexpected-store" {
		t.Fatalf("unexpected classification: %+v", out)
	}
	expected["missing"] = expectation{}
	if _, err := classify(report, expected, "linux"); err == nil || !strings.Contains(err.Error(), "missing result id") {
		t.Fatalf("missing ID: %v", err)
	}
	report.Results = append(report.Results, report.Results[0])
	if _, err := classify(report, expected, "linux"); err == nil || !strings.Contains(err.Error(), "duplicate result id") {
		t.Fatalf("duplicate ID: %v", err)
	}
}

func TestDeclaredOSExclusions(t *testing.T) {
	pkg := &model.Package{Suites: []*model.Suite{{Vectors: []model.Vector{
		{ID: "posix", Steps: []model.Step{{Kind: "harness", Harness: &model.HarnessStep{Action: "loosen_config_dir"}}}},
	}}}}
	for _, goos := range []string{"windows", "linux"} {
		t.Run(goos, func(t *testing.T) {
			expected, err := selectVectors(pkg, "all-ci", goos)
			if err != nil {
				t.Fatal(err)
			}
			ids := selectedIDs(expected, goos)
			if goos == "linux" {
				if !slices.Equal(ids, []string{"posix"}) || expected["posix"] != (expectation{}) {
					t.Errorf("Linux selection = %v, reasons = %v", ids, expected)
				}
				return
			}
			if len(ids) != 0 {
				t.Errorf("Windows runner IDs = %v, want none", ids)
			}
			out, err := classify(run.Report{}, expected, goos)
			if err != nil {
				t.Fatal(err)
			}
			var stdout bytes.Buffer
			out.print(&stdout)
			if got := stdout.String(); !strings.Contains(got, "declared OS exclusions (1)\n  posix — os:windows\n") {
				t.Errorf("missing exclusion in output: %q", got)
			}
			if out.exitCode(true) != 0 {
				t.Error("OS exclusion failed the zero-gap gate")
			}
		})
	}
}

func TestZeroGapGateRetainsOtherPendingReasons(t *testing.T) {
	for _, reason := range []string{"managed-only", "os:darwin", "os:windows-extra"} {
		t.Run(reason, func(t *testing.T) {
			expected := map[string]expectation{"gap": {reason, reason}}
			report := run.Report{Total: 1, Pending: 1, Results: []run.VectorResult{
				{ID: "gap", Outcome: "pending", Reason: reason},
			}}
			out, err := classify(report, expected, "windows")
			if err != nil {
				t.Fatal(err)
			}
			if len(out.gaps) != 1 || out.exitCode(true) != 1 || out.exitCode(false) != 0 {
				t.Fatalf("pending reason lost its gap behavior: %+v", out)
			}
		})
	}
}

func TestMixedPendingReasonsAreNotOSExclusions(t *testing.T) {
	posix := model.Step{Kind: "harness", Harness: &model.HarnessStep{Action: "loosen_config_dir"}}
	pending := model.Step{Kind: "harness", Harness: &model.HarnessStep{Action: "fault_injector"}}
	parent, mixedFixture := "posix", "mixed-fixture"
	pkg := &model.Package{
		Fixtures: map[string]*model.Fixture{
			parent:       {Steps: []model.Step{posix}},
			"child":      {Extends: &parent, Steps: []model.Step{posix}},
			mixedFixture: {Extends: &parent, Steps: []model.Step{pending}},
		},
		Suites: []*model.Suite{{Setup: "child", Vectors: []model.Vector{
			{ID: "all-os", Steps: []model.Step{posix}},
			{ID: "mixed", Steps: []model.Step{pending}},
			{ID: "fixture-gap", Setup: &mixedFixture, Steps: []model.Step{posix}},
			{ID: "nested", Steps: []model.Step{{Kind: "harness", Harness: &model.HarnessStep{
				Action: "background", Args: []byte(`{"steps":[{"kind":"harness","harness":{"action":"loosen_config_dir"}},{"kind":"harness","harness":{"action":"fault_injector"}}]}`),
			}}}},
		}}},
	}
	expected, err := selectVectors(pkg, "all-ci", "windows")
	if err != nil {
		t.Fatal(err)
	}
	if ids := selectedIDs(expected, "windows"); !slices.Equal(ids, []string{"fixture-gap", "mixed", "nested"}) {
		t.Fatalf("selected IDs = %v, want the mixed vectors", ids)
	}
	report := run.Report{Total: 3, Pending: 3, Results: []run.VectorResult{
		{ID: "fixture-gap", Outcome: "pending", Reason: "os:windows"},
		{ID: "mixed", Outcome: "pending", Reason: "os:windows"},
		{ID: "nested", Outcome: "pending", Reason: "os:windows"},
	}}
	out, err := classify(report, expected, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.excluded) != 1 || out.excluded[0].ID != "all-os" || len(out.gaps) != 3 || out.exitCode(true) != 1 {
		t.Fatalf("unexpected classification: %+v", out)
	}
	for _, gap := range out.gaps {
		if gap.Reason != "harness:fault_injector" {
			t.Errorf("%s reported %q as the reason for the gap", gap.ID, gap.Reason)
		}
	}
}

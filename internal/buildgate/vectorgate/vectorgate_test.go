package main

import (
	"bytes"
	"encoding/json"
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
	out, err := classify(report, map[string]expectation{"vector": {}}, "linux", capabilityPolicy{})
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
	expected := map[string]expectation{"pass": {}, "gap": {runnerReason: "store", gapReason: "store"}, "unexpected-store": {}, "failure": {}}
	out, err := classify(report, expected, "linux", capabilityPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.passes) != 1 || len(out.gaps) != 1 || len(out.failures) != 2 ||
		out.gaps[0].ID != "gap" || out.failures[0].ID != "unexpected-store" {
		t.Fatalf("unexpected classification: %+v", out)
	}
	expected["missing"] = expectation{}
	if _, err := classify(report, expected, "linux", capabilityPolicy{}); err == nil || !strings.Contains(err.Error(), "missing result id") {
		t.Fatalf("missing ID: %v", err)
	}
	report.Results = append(report.Results, report.Results[0])
	if _, err := classify(report, expected, "linux", capabilityPolicy{}); err == nil || !strings.Contains(err.Error(), "duplicate result id") {
		t.Fatalf("duplicate ID: %v", err)
	}
}

func TestFixtureAncestrySelection(t *testing.T) {
	root, missing, empty := "root", "missing", ""
	self, left, right := "self", "left", "right"
	posix := model.Step{Kind: "harness", Harness: &model.HarnessStep{Action: "loosen_config_dir"}}
	pending := model.Step{Kind: "harness", Harness: &model.HarnessStep{Action: "fault_injector"}}
	fixtures := map[string]*model.Fixture{
		root:           {Steps: []model.Step{posix}},
		"leaf":         {Extends: &root, Steps: []model.Step{pending}},
		"posix-only":   {Extends: &root},
		"orphan":       {Extends: &missing},
		"empty-parent": {Extends: &empty},
		self:           {Extends: &self},
		left:           {Extends: &right},
		right:          {Extends: &left},
	}
	for _, tc := range []struct {
		name, setup, diagnostic string
		want                    expectation
		excluded                bool
	}{
		{name: "parent first", setup: "leaf", want: expectation{runnerReason: "os:windows", gapReason: "harness:fault_injector"}},
		{name: "inherited exclusion", setup: "posix-only", want: expectation{runnerReason: "os:windows"}, excluded: true},
		{name: "no setup"},
		{name: "missing starting fixture", setup: missing, diagnostic: `vector: invalid fixture chain at "missing"`},
		{name: "missing ancestor", setup: "orphan", diagnostic: `vector: invalid fixture chain at "missing"`},
		{name: "explicit empty parent", setup: "empty-parent", diagnostic: "vector: empty parent fixture"},
		{name: "self cycle", setup: self, diagnostic: `vector: invalid fixture chain at "self"`},
		{name: "multi-node cycle", setup: left, diagnostic: `vector: invalid fixture chain at "left"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg := &model.Package{
				Fixtures: fixtures,
				Suites:   []*model.Suite{{Setup: tc.setup, Vectors: []model.Vector{{ID: "vector"}}}},
			}
			expected, err := selectVectors(pkg, "all-ci", "windows")
			if tc.diagnostic != "" {
				if expected != nil || err == nil || err.Error() != tc.diagnostic {
					t.Fatalf("selection = %v, %v, want %q", expected, err, tc.diagnostic)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := expected["vector"]; !ok || got != tc.want {
				t.Fatalf("expectation = %+v, present = %t, want %+v", got, ok, tc.want)
			}
			var wantIDs []string
			if !tc.excluded {
				wantIDs = []string{"vector"}
			}
			if got := selectedIDs(expected, "windows"); !slices.Equal(got, wantIDs) {
				t.Fatalf("selected IDs = %v, want %v", got, wantIDs)
			}
		})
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
			out, err := classify(run.Report{}, expected, goos, capabilityPolicy{})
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
			expected := map[string]expectation{"gap": {runnerReason: reason, gapReason: reason}}
			report := run.Report{Total: 1, Pending: 1, Results: []run.VectorResult{
				{ID: "gap", Outcome: "pending", Reason: reason},
			}}
			out, err := classify(report, expected, "windows", capabilityPolicy{})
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
	out, err := classify(report, expected, "windows", capabilityPolicy{})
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

func TestServiceSelection(t *testing.T) {
	var serviceStep model.Step
	if err := json.Unmarshal([]byte(`{"cli":{"actor":"operator","argv":["agent-bus"]},"supported":"service:ci-only"}`), &serviceStep); err != nil {
		t.Fatal(err)
	}
	pkg := &model.Package{Suites: []*model.Suite{{Vectors: []model.Vector{
		{ID: "local", Steps: []model.Step{{Kind: "http"}}},
		{ID: "service", Steps: []model.Step{serviceStep}},
	}}}}
	for _, tc := range []struct {
		selection string
		ids       []string
		excluded  bool
	}{
		{"all-ci", []string{"local", "service"}, false},
		{"all-ci-local", []string{"local"}, true},
		{"http-only", []string{"local"}, false},
	} {
		t.Run(tc.selection, func(t *testing.T) {
			expected, err := selectVectors(pkg, tc.selection, "linux")
			if err != nil {
				t.Fatal(err)
			}
			if ids := selectedIDs(expected, "linux"); !slices.Equal(ids, tc.ids) {
				t.Fatalf("selected %v, want %v", ids, tc.ids)
			}
			if expected["service"].excludeLocal != tc.excluded {
				t.Fatal("unexpected service exclusion")
			}
			if tc.excluded {
				report := run.Report{Total: 1, Passed: 1, Results: []run.VectorResult{{ID: "local", Outcome: "passed"}}}
				out, err := classify(report, expected, "linux", capabilityPolicy{})
				var output bytes.Buffer
				out.print(&output)
				if err != nil || out.exitCode(true) != 0 || !strings.Contains(output.String(), "excluded (service:ci-only)") {
					t.Fatal("local exclusion did not pass the zero-gap gate")
				}
			}
		})
	}
}

func TestServiceCapabilityPolicy(t *testing.T) {
	for _, tc := range []struct {
		goos, reason         string
		requireOptIn, allow  bool
		zeroGaps, shouldPass bool
	}{
		{"linux", "opt-in", false, false, false, true},
		{"linux", "opt-in", false, false, true, false},
		{"linux", "opt-in", true, false, false, false},
		{"darwin", "opt-in", true, true, false, false},
		{"darwin", "opt-in", false, true, false, false},
		{"darwin", "gui_domain", true, true, true, true},
		{"darwin", "gui_domain", true, false, true, false},
		{"darwin", "no_user_manager", true, true, false, false},
		{"linux", "no_user_manager", true, true, false, false},
		{"linux", "gui_domain", true, true, false, false},
		{"windows", "gui_domain", true, true, false, false},
		{"windows", "scheduler_unavailable", true, true, false, false},
		{"windows", "scheduler_unavailable: powershell.exe exit 1 (module_load_failed)", true, true, false, false},
	} {
		report := run.Report{Total: 1, Pending: 1, Results: []run.VectorResult{
			{ID: "service", Outcome: run.CapabilityAbsent, Reason: tc.reason},
		}}
		expected := map[string]expectation{"service": {service: true}}
		out, err := classify(report, expected, tc.goos, capabilityPolicy{tc.requireOptIn, tc.allow})
		if err != nil || (out.exitCode(tc.zeroGaps) == 0) != tc.shouldPass {
			t.Errorf("%+v: unexpected capability classification: %v", tc, err)
		}
		var output bytes.Buffer
		out.print(&output)
		if !strings.Contains(output.String(), "capability_absent: "+tc.reason) {
			t.Errorf("%+v: missing typed capability outcome", tc)
		}
	}
}

func TestServiceCapabilityOutputRejectsRawReason(t *testing.T) {
	report := run.Report{Total: 1, Pending: 1, Results: []run.VectorResult{
		{ID: "service", Outcome: run.CapabilityAbsent, Reason: "scheduler_unavailable: powershell.exe exit 1 (AB_SECRET_MARKER_6b)"},
	}}
	out, err := classify(report, map[string]expectation{"service": {service: true}}, "darwin", capabilityPolicy{true, true})
	var output bytes.Buffer
	out.print(&output)
	if err == nil || strings.Contains(err.Error()+output.String(), "AB_SECRET_MARKER_6b") {
		t.Fatal("gate published an unrecognized manager reason")
	}
}

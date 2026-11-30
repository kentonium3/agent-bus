package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

func TestClassify(t *testing.T) {
	report := run.Report{Passed: 1, Failed: 1, Pending: 2, Total: 4, Results: []run.VectorResult{
		{ID: "pass", Outcome: "passed"},
		{ID: "gap", Outcome: "pending", Reason: "store"},
		{ID: "unexpected-store", Outcome: "pending", Reason: "store"},
		{ID: "failure", Outcome: "failed"},
	}}
	expected := map[string]string{"pass": "", "gap": "store", "unexpected-store": "", "failure": ""}
	out, err := classify(report, expected, "linux")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.passes) != 1 || len(out.gaps) != 1 || len(out.failures) != 2 ||
		out.gaps[0].ID != "gap" || out.failures[0].ID != "unexpected-store" {
		t.Fatalf("unexpected classification: %+v", out)
	}
	expected["missing"] = ""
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
				if !slices.Equal(ids, []string{"posix"}) || expected["posix"] != "" {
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
			expected := map[string]string{"gap": reason}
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

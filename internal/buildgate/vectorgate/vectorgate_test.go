package main

import (
	"strings"
	"testing"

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
	out, err := classify(report, expected)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.passes) != 1 || len(out.gaps) != 1 || len(out.failures) != 2 ||
		out.gaps[0].ID != "gap" || out.failures[0].ID != "unexpected-store" {
		t.Fatalf("unexpected classification: %+v", out)
	}
	expected["missing"] = ""
	if _, err := classify(report, expected); err == nil || !strings.Contains(err.Error(), "missing result id") {
		t.Fatalf("missing ID: %v", err)
	}
	report.Results = append(report.Results, report.Results[0])
	if _, err := classify(report, expected); err == nil || !strings.Contains(err.Error(), "duplicate result id") {
		t.Fatalf("duplicate ID: %v", err)
	}
}

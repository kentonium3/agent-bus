package main

import (
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

func TestSlice1ZeroGapExitStatus(t *testing.T) {
	const id = "vector"
	tests := []struct {
		name                     string
		result                   run.VectorResult
		passed, failed, pending  int
		expected                 expectation
		want                     classification
		strictCode, ordinaryCode int
	}{
		{
			name:   "clean",
			result: run.VectorResult{ID: id, Outcome: "passed"},
			passed: 1,
			want:   classification{passes: []run.VectorResult{{ID: id, Outcome: "passed"}}},
		},
		{
			name:         "product failure",
			result:       run.VectorResult{ID: id, Outcome: "failed", Reason: "exit status mismatch"},
			failed:       1,
			want:         classification{failures: []run.VectorResult{{ID: id, Outcome: "failed", Reason: "exit status mismatch"}}},
			strictCode:   1,
			ordinaryCode: 1,
		},
		{
			name:       "non-OS harness gap",
			result:     run.VectorResult{ID: id, Outcome: "pending", Reason: "harness:fault_injector"},
			pending:    1,
			expected:   expectation{runnerReason: "harness:fault_injector", gapReason: "harness:fault_injector"},
			want:       classification{gaps: []run.VectorResult{{ID: id, Outcome: "pending", Reason: "harness:fault_injector"}}},
			strictCode: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report := run.Report{
				Total: 1, Passed: test.passed, Failed: test.failed, Pending: test.pending,
				Results: []run.VectorResult{test.result},
			}
			out, err := classify(report, map[string]expectation{id: test.expected}, "linux", capabilityPolicy{})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(out, test.want) {
				t.Errorf("classification = %+v, want %+v", out, test.want)
			}
			if code := out.exitCode(true); code != test.strictCode {
				t.Errorf("exit code with --require-zero-gaps = %d, want %d", code, test.strictCode)
			}
			if code := out.exitCode(false); code != test.ordinaryCode {
				t.Errorf("exit code without --require-zero-gaps = %d, want %d", code, test.ordinaryCode)
			}
		})
	}
}

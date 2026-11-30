package validate

import (
	"encoding/json"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestSlice5SnapshotBindingOrder(t *testing.T) {
	inspect := model.Step{
		Pointer: "/inspect",
		Harness: &model.HarnessStep{
			Action: "snapshot_inspect",
			Args:   json.RawMessage(`{"snapshot":"candidate","expect_manifest":{},"into":"x"}`),
		},
	}
	rename := model.Step{
		Pointer: "/rename",
		Subst:   map[string]string{"/harness/args/to": "template:snapshots/store-f1-g2-{x.sha256_12}.db"},
	}
	for _, tc := range []struct {
		name  string
		steps []model.Step
		want  int
	}{
		{"after inspection", []model.Step{inspect, rename}, 0},
		{"before inspection", []model.Step{rename, inspect}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			group := vectorSteps{file: "vectors/restore.json", steps: tc.steps}
			findings := new(validation).checkStepVariables(group, make(map[string]bool))
			if len(findings) != tc.want {
				t.Fatalf("got %v, want %d findings", findings, tc.want)
			}
			if tc.want != 0 && findings[0].Check != "8" {
				t.Fatalf("got check %q, want check 8", findings[0].Check)
			}
		})
	}
}

func TestSlice5AgoSubstitution(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  int
	}{
		{"ago:300", 0},
		{"ago:1.5", 0},
		{"ago:x", 1},
		{"ago:-3", 1},
	} {
		t.Run(tc.value, func(t *testing.T) {
			step := model.Step{Pointer: "/s", Subst: map[string]string{"/store/records/0/at": tc.value}}
			group := vectorSteps{file: "vectors/status.json", steps: []model.Step{step}}
			findings := new(validation).checkStepVariables(group, make(map[string]bool))
			if len(findings) != tc.want {
				t.Fatalf("got %v, want %d findings", findings, tc.want)
			}
		})
	}
}

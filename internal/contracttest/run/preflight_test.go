package run

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func testSteps(t *testing.T, raw string) []model.Step {
	t.Helper()
	var steps []model.Step
	if err := json.Unmarshal([]byte(raw), &steps); err != nil {
		t.Fatal(err)
	}
	return steps
}

func TestPreflight(t *testing.T) {
	for _, tc := range []struct {
		name, fixture, vector, goos, reason string
		mode                                Mode
	}{
		{"no target first", `[{"harness":{"action":"server_start"}}]`, `[{"harness":{"action":"reboot_client"}}]`, "linux", "no-target", NoTarget},
		{"nested", `[]`, `[{"harness":{"action":"background","args":{"steps":[{"harness":{"action":"schedule","args":{"steps":[{"harness":{"action":"rule_sweep_hold"}},{"harness":{"action":"fault_injector"}}]}}}]}}}]`, "linux", "harness:rule_sweep_hold", Managed},
		{"signal windows", `[]`, `[{"cli":{"signal":{"name":"SIGINT","after_seconds":0}}}]`, "windows", "os:windows", Managed},
		{"signal linux", `[]`, `[{"cli":{"signal":{"name":"SIGINT","after_seconds":0}}}]`, "linux", "", Managed},
		{"file mode", `[]`, `[{"harness":{"action":"write_file","args":{"mode":"0600"}}}]`, "windows", "os:windows", Managed},
		{"managed only", `[{"harness":{"action":"server_start"}}]`, `[]`, "linux", "managed-only", External},
		{"first ordered", `[{"harness":{"action":"rule_sweep_hold"}},{"harness":{"action":"fault_injector"}}]`, `[{"harness":{"action":"reboot_client"}}]`, "linux", "harness:rule_sweep_hold", Managed},
		{"launch", `[]`, `[{"harness":{"action":"on_launch","args":{"steps":[{"harness":{"action":"reboot_client"}}]}}}]`, "linux", "harness:on_launch", Managed},
		{"unknown is pending", `[]`, `[{"harness":{"action":"unknown"}}]`, "linux", "harness:unknown", Managed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chain := []*model.Fixture{{Steps: testSteps(t, tc.fixture)}}
			v := &model.Vector{Steps: testSteps(t, tc.vector)}
			reason, pending := Preflight(chain, v, tc.mode, tc.goos)
			if reason != tc.reason || pending != (tc.reason != "") {
				t.Fatalf("preflight = %q, %t, want %q", reason, pending, tc.reason)
			}
		})
	}
}

func TestUnresolvedFixture(t *testing.T) {
	pkg := &model.Package{Suites: []*model.Suite{{Setup: "missing", Vectors: []model.Vector{{ID: "vector"}}}}}
	withTarget := Run(context.Background(), pkg, Options{CLI: "unused"})
	if withTarget.Failed != 1 || withTarget.Results[0].Reason != "fixture chain unresolved" {
		t.Fatalf("unexpected fixture result: %+v", withTarget)
	}
	withoutTarget := Run(context.Background(), pkg, Options{})
	if withoutTarget.Pending != 1 || withoutTarget.Results[0].Reason != "no-target" {
		t.Fatalf("unexpected no-target result: %+v", withoutTarget)
	}
}

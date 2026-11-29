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
		{"no target first", `[{"harness":{"action":"server_start"}}]`, `[{"store":{}}]`, "linux", "no-target", NoTarget},
		{"nested", `[]`, `[{"harness":{"action":"background","args":{"steps":[{"harness":{"action":"schedule","args":{"steps":[{"harness":{"action":"relay"}}]}}}]}}}]`, "linux", "harness:relay", Managed},
		{"store write", `[]`, `[{"store_write":{}}]`, "linux", "store", Managed},
		{"signal windows", `[]`, `[{"cli":{"signal":{"name":"SIGINT","after_seconds":0}}}]`, "windows", "os:windows", Managed},
		{"signal linux", `[]`, `[{"cli":{"signal":{"name":"SIGINT","after_seconds":0}}}]`, "linux", "", Managed},
		{"relay signal", `[]`, `[{"cli":{"signal":{"name":"SIGINT","on":"relay_reply"}}}]`, "windows", "harness:relay", Managed},
		{"file mode", `[]`, `[{"harness":{"action":"write_file","args":{"mode":"0600"}}}]`, "windows", "os:windows", Managed},
		{"managed only", `[{"harness":{"action":"server_start"}}]`, `[]`, "linux", "managed-only", External},
		{"first ordered", `[{"harness":{"action":"proxy_start"}},{"store":{}}]`, `[{"store_write":{}}]`, "linux", "harness:proxy_start", Managed},
		{"programs", `[]`, `[{"harness":{"action":"write_cli_state","args":{"programs":"fake"}}}]`, "linux", "harness:fake_provider", Managed},
		{"launch", `[]`, `[{"harness":{"action":"on_launch","args":{"steps":[{"store":{}}]}}}]`, "linux", "harness:on_launch", Managed},
		{"unknown fails at execution", `[]`, `[{"harness":{"action":"unknown"}}]`, "linux", "", Managed},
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

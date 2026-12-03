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
		{"private file", `[]`, `[{"harness":{"action":"write_file","args":{"mode":"0600"}}}]`, "windows", "", Managed},
		{"private directory", `[]`, `[{"harness":{"action":"make_dir","args":{"mode":"0700"}}}]`, "windows", "", Managed},
		{"loose root", `[]`, `[{"harness":{"action":"make_dir","args":{"mode":"0775"}}}]`, "windows", "", Managed},
		{"loose config", `[]`, `[{"harness":{"action":"loosen_config_dir","args":{"mode":"0775"}}}]`, "windows", "", Managed},
		{"unmapped file mode", `[]`, `[{"harness":{"action":"write_file","args":{"mode":"0644"}}}]`, "windows", "os:windows", Managed},
		{"unmapped directory mode", `[]`, `[{"harness":{"action":"make_dir","args":{"mode":"0750"}}}]`, "windows", "os:windows", Managed},
		{"unmapped config mode", `[]`, `[{"harness":{"action":"loosen_config_dir","args":{"mode":"0777"}}}]`, "windows", "os:windows", Managed},
		{"nonce assertion", `[]`, `[{"harness":{"action":"channel_candidate_assert","args":{"nonce":"worker.nonce"}}}]`, "windows", "", Managed},
		{"independent gap", `[]`, `[{"harness":{"action":"make_dir","args":{"mode":"0700"}}},{"harness":{"action":"fault_injector"}}]`, "windows", "harness:fault_injector", Managed},
		{"managed only", `[{"harness":{"action":"server_start"}}]`, `[]`, "linux", "managed-only", External},
		{"first ordered", `[{"harness":{"action":"rule_sweep_hold"}},{"harness":{"action":"fault_injector"}}]`, `[{"harness":{"action":"reboot_client"}}]`, "linux", "harness:rule_sweep_hold", Managed},
		{"launch", `[]`, `[{"harness":{"action":"on_launch","args":{"actor":"worker","into":"launch","steps":[{"harness":{"action":"launch_nonce_confirm"}}]}}}]`, "linux", "", Managed},
		{"launch nested unsupported", `[]`, `[{"harness":{"action":"on_launch","args":{"actor":"worker","into":"launch","steps":[{"harness":{"action":"reboot_client"}}]}}}]`, "linux", "harness:reboot_client", Managed},
		{"launch windows", `[]`, `[{"harness":{"action":"on_launch","args":{"actor":"worker","into":"launch"}}}]`, "windows", "os:windows", Managed},
		{"launch external", `[]`, `[{"harness":{"action":"on_launch","args":{"actor":"worker","into":"launch"}}}]`, "linux", "managed-only", External},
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

func TestWindowsLooseKeyFixtureScope(t *testing.T) {
	steps := testSteps(t, `[
		{"harness":{"action":"write_file","args":{"mode":"0640"}}},
		{"harness":{"action":"fault_injector"}}
	]`)
	for _, tc := range []struct{ id, want string }{
		{"cli-retry-key-file", "harness:fault_injector"},
		{"wake-prefs-cli-unsafe", "os:windows"},
	} {
		reason, pending := Preflight(nil, &model.Vector{ID: tc.id, Steps: steps}, Managed, "windows")
		if reason != tc.want || !pending {
			t.Errorf("%s: preflight = %q, %t, want %q", tc.id, reason, pending, tc.want)
		}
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

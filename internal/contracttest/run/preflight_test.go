package run

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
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

// Risk: the reused terminal-seat fixture runs on Windows, where a terminal
// seat cannot be configured, and the vector fails in setup instead of being
// counted as a declared OS exclusion (kentonium3/agent-bus#335).
func TestSeatedWorkspaceWindowsExclusion(t *testing.T) {
	pkg, findings := load.Load(filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatalf("load frozen package: %+v", findings)
	}
	var vector *model.Vector
	for _, suite := range pkg.Suites {
		for i := range suite.Vectors {
			if suite.Vectors[i].ID == "cl-launch-seat-workspace" {
				vector = &suite.Vectors[i]
			}
		}
	}
	if vector == nil {
		t.Fatal("missing cl-launch-seat-workspace")
	}
	for _, tc := range []struct {
		goos string
		mode Mode
		want []string
	}{
		{"windows", Managed, []string{"os:windows"}},
		{"linux", Managed, nil},
		{"darwin", Managed, nil},
		{"linux", External, []string{"managed-only"}},
	} {
		if got := slices.Collect(PendingReasons(nil, vector, tc.mode, tc.goos)); !slices.Equal(got, tc.want) {
			t.Errorf("%s mode %d: pending reasons %v, want %v", tc.goos, tc.mode, got, tc.want)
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

func TestFixtureAncestryPreflight(t *testing.T) {
	root, middle := "root", "middle"
	missing, empty := "missing", ""
	self, left, right := "self", "left", "right"
	pkg := &model.Package{Fixtures: map[string]*model.Fixture{
		root:           {},
		middle:         {Extends: &root},
		"leaf":         {Extends: &middle},
		"orphan":       {Extends: &missing},
		"empty-parent": {Extends: &empty},
		self:           {Extends: &self},
		left:           {Extends: &right},
		right:          {Extends: &left},
	}}
	for _, tc := range []struct {
		name, setup string
		want        []string
		failed      bool
	}{
		{name: "parent first", setup: "leaf", want: []string{root, middle, "leaf"}},
		{name: "no setup"},
		{name: "missing starting fixture", setup: missing, failed: true},
		{name: "missing ancestor", setup: "orphan", failed: true},
		{name: "explicit empty parent", setup: "empty-parent", failed: true},
		{name: "self cycle", setup: self, failed: true},
		{name: "multi-node cycle", setup: left, failed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			suite := &model.Suite{Setup: tc.setup}
			vector := &model.Vector{Steps: testSteps(t, `[{"cli":{"argv":["version"]}}]`)}
			chain, outcome, reason := preflightVector(pkg, suite, vector, 0, Managed, defaultRegistry())
			if tc.failed {
				if chain != nil || outcome != "failed" || reason != "fixture chain unresolved" {
					t.Fatalf("preflight = %v, %q, %q, want unresolved fixture", chain, outcome, reason)
				}
				return
			}
			var want []*model.Fixture
			for _, name := range tc.want {
				want = append(want, pkg.Fixtures[name])
			}
			if !slices.Equal(chain, want) || outcome != "" || reason != "" {
				t.Fatalf("preflight = %v, %q, %q, want fixtures %v and no diagnostic", chain, outcome, reason, tc.want)
			}
		})
	}
}

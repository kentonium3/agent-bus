package validate

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestSlice6HarnessBindings(t *testing.T) {
	for _, tc := range []struct {
		action string
		names  []string
	}{
		{"release_fixture", []string{"out.dir", "out.manifest_sha256", "out.release_id"}},
		{"install_inspect", []string{"out"}},
		{"store_stamp", []string{"out.format", "out.generation"}},
		{"run_until_marker", []string{"out.pid", "out.marker"}},
	} {
		t.Run(tc.action, func(t *testing.T) {
			bind := model.Step{Harness: &model.HarnessStep{
				Action: tc.action,
				Args:   json.RawMessage(`{"into":"out"}`),
			}}
			use := model.Step{Pointer: "/steps/1", Subst: make(map[string]string)}
			for i, name := range tc.names {
				use.Subst[fmt.Sprintf("/cli/argv/%d", i)] = name
			}
			group := vectorSteps{file: "vectors/install.json", steps: []model.Step{bind, use}}
			v := new(validation)
			if got := v.checkStepVariables(group, make(map[string]bool)); len(got) != 0 {
				t.Fatalf("got %v, want all bindings to resolve", got)
			}
			use.Subst["/cli/argv/0"] = "out.undefined"
			requireSingleFinding(t, v.checkStepVariables(group, make(map[string]bool)), group.file, "8",
				"/steps/1/subst/~1cli~1argv~10", "variable used before it is defined")
		})
	}
	t.Run("install_inspect without into", func(t *testing.T) {
		h := &model.HarnessStep{Action: "install_inspect", Args: json.RawMessage(`{}`)}
		checkHarnessVariables(h, func(_, _ string) {}, func(_, name string) {
			t.Fatalf("unexpected binding %q", name)
		})
	})
}

func TestSlice6ServiceStepSchema(t *testing.T) {
	pkg, findings := load.Load(filepath.Join("..", "..", "..", "docs", "design", "slice-6-contracts"))
	if len(findings) != 0 {
		t.Fatalf("load slice 6: %v", findings)
	}
	schema, err := load.NewCompiler(pkg).Compile(vectorSchema + "#/$defs/harness_step")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, reason, extra string
		valid               bool
	}{
		{"service inspection", "service:ci-only", "", true},
		{"OS reason", "os:linux", "", true},
		{"unknown field", "service:ci-only", `,"file":"/example/unit"`, false},
		{"unknown reason", "service:always", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := fmt.Sprintf(`{"supported":%q,"harness":{"action":"unit_inspect","args":{"root":"/example/bus","install_root":"/example/install","expect":{"state":"active"}%s}}}`, tc.reason, tc.extra)
			doc, err := match.Decode([]byte(raw))
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(doc); (err == nil) != tc.valid {
				t.Fatalf("valid=%v, got %v", tc.valid, err)
			}
		})
	}
}

func TestSlice6ServiceVariables(t *testing.T) {
	step := model.Step{
		Pointer: "/steps/0",
		CLI:     &model.CLIStep{Env: map[string]string{"XDG_RUNTIME_DIR": "service.runtime_dir"}},
		Subst:   map[string]string{"/cli/env/AGENT_BUS_TEST_UNIT_PREFIX": "unit.prefix"},
		Expect:  &model.Expect{Vars: map[string]string{"/data/unit/name": "unit.prefix"}},
	}
	group := vectorSteps{file: "vectors/service.json", steps: []model.Step{step}}
	v := new(validation)
	requireSingleFinding(t, v.checkStepVariables(group, make(map[string]bool)), group.file, "8",
		"/steps/0/expect/vars/~1data~1unit~1name", "service variable may only be used in env or subst")
	step.Expect.Vars = nil
	step.Subst["/cli/env/AGENT_BUS_TEST_UNIT_PREFIX"] = "unit.unknown"
	requireSingleFinding(t, v.checkStepVariables(group, make(map[string]bool)), group.file, "8",
		"/steps/0/subst/~1cli~1env~1AGENT_BUS_TEST_UNIT_PREFIX", "variable used before it is defined")
}

func TestSlice6NamedSuiteInputs(t *testing.T) {
	bind := model.Step{
		Harness: &model.HarnessStep{Action: "install_inspect", Args: json.RawMessage(`{"into":"runs.before"}`)},
	}
	use := model.Step{
		Pointer: "/steps/1",
		Subst: map[string]string{
			"/harness/args/roots/a":                  "template:{workspace.dir}/suite-a",
			"/harness/args/roots/b":                  "template:{workspace.dir}/suite-b",
			"/harness/args/expect/runs/a/fresh_from": "runs.before",
			"/harness/args/expect/runs/b/fresh_from": "runs.before",
		},
	}
	v := new(validation)
	group := vectorSteps{file: "vectors/install-machine.json", steps: []model.Step{bind, use}}
	if got := v.checkStepVariables(group, map[string]bool{"workspace.dir": true}); len(got) != 0 {
		t.Fatalf("named suite inputs did not resolve: %v", got)
	}
	use.Subst["/harness/args/roots/b"] = "template:{unknown.root}/suite-b"
	requireSingleFinding(t, v.checkStepVariables(group, map[string]bool{"workspace.dir": true}), group.file, "8",
		"/steps/1/subst/~1harness~1args~1roots~1b", "variable used before it is defined")
}

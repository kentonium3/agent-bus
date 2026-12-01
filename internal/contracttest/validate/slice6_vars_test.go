package validate

import (
	"encoding/json"
	"fmt"
	"testing"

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

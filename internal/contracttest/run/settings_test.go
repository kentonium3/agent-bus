package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Risk: the runner writes a settings file the controller would refuse, so
// every vector fails at its first start.
func TestComposeAdminSettingsBaseIsValid(t *testing.T) {
	data, err := composeAdminSettings("example-hat")
	if err != nil {
		t.Fatal(err)
	}
	settings, failures := adminsettings.Parse(data, "example-hat")
	if len(failures) != 0 {
		t.Fatalf("base fixture value is refused: %+v", failures)
	}
	effective := settings.Effective("example-project", nil).Expiry
	if effective.SessionLeaseSeconds != 6 || effective.HeartbeatSeconds != 2 || effective.ObservationIntervalSeconds != 2 ||
		effective.HandoverLeaseSeconds != 4 || effective.JoinIntentSeconds != 120 || effective.LaunchJoinSeconds != 4 ||
		effective.RetirementSeconds != 12 || effective.StallNotBegunSeconds != 8 {
		t.Errorf("base timer set = %+v", effective)
	}
	if limit, capacity := settings.RoleLimit("example-project", "worker").Value, settings.RoleCapacity("example-project", "worker").Value; limit != 3 || capacity != 2 {
		t.Errorf("base worker limit %d capacity %d, want 3 and 2", limit, capacity)
	}
	if limit := settings.RoleLimit("example-project", "lead").Value; limit != 1 {
		t.Errorf("base lead limit %d, want the built-in 1", limit)
	}
}

// Risk: a fixture or vector value replaces the base instead of changing only
// the members it names, so unrelated timers silently change.
func TestComposeAdminSettingsLayers(t *testing.T) {
	fixture := json.RawMessage(`{"defaults":{"session_lease_seconds":84},"projects":{"example-other":{"role_limits":{"worker":3}}}}`)
	vector := json.RawMessage(`{"defaults":{"stall_inactive_seconds":10},"projects":{"example-project":{"role_limits":{"worker":1},"lead_absent_seconds":4}},"program_floors":{"example-program":{"lead_absent_seconds":10}}}`)
	data, err := composeAdminSettings("example-hat", nil, fixture, vector)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"schema_version": 1.0, "hat": "example-hat",
		"defaults": map[string]any{
			"session_lease_seconds": 84.0, "heartbeat_seconds": 2.0, "observation_interval_seconds": 2.0, "handover_lease_seconds": 4.0,
			"join_intent_seconds": 120.0, "launch_join_seconds": 4.0, "retirement_seconds": 12.0, "stall_not_begun_seconds": 8.0,
			"stall_inactive_seconds": 10.0,
		},
		"projects": map[string]any{
			"example-project": map[string]any{"role_limits": map[string]any{"worker": 1.0}, "role_capacity": map[string]any{"worker": 2.0}, "lead_absent_seconds": 4.0},
			"example-other":   map[string]any{"role_limits": map[string]any{"worker": 3.0}},
		},
		"program_floors": map[string]any{"example-program": map[string]any{"lead_absent_seconds": 10.0}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("composed value = %s", data)
	}
	if _, failures := adminsettings.Parse(data, "example-hat"); len(failures) != 0 {
		t.Errorf("layered value is refused: %+v", failures)
	}
	if _, err := composeAdminSettings("example-hat", json.RawMessage(`[]`)); err == nil {
		t.Error("a value that is not an object was accepted")
	}
}

func settingsExecutor(t *testing.T, layers ...json.RawMessage) (*executor, string) {
	t.Helper()
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	x := workspaceExecutor(t, dir)
	x.adminSettings = layers
	x.vars.seed(map[string]match.Value{"root": {V: root}})
	return x, root
}

func writeEndpoint(t *testing.T, root string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "endpoint.json"), []byte(`{"schema_version":1,"hat":"example-hat"}`), 0600); err != nil {
		t.Fatal(err)
	}
}

// Risk: a restart rewrites the file, so an edit or a restore under test is
// lost; or the file is written into a root that is not configured yet.
func TestAdminSettingsWrittenOncePerRoot(t *testing.T) {
	x, root := settingsExecutor(t)
	path := filepath.Join(root, adminSettingsFile)
	if err := x.writeAdminSettings(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("the file was written before the root was configured")
	}
	writeEndpoint(t, root)
	if err := os.WriteFile(path, []byte(`{"schema_version":1,"hat":"example-hat","defaults":{"session_lease_seconds":90},"projects":{},"program_floors":{},"padding":"a default file longer than the fixture value is replaced whole................................................................................................................................................................................................................................................................................"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := x.writeAdminSettings(); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, failures := adminsettings.Parse(first, "example-hat"); len(failures) != 0 {
		t.Fatalf("first start left a refused file: %+v", failures)
	}
	if err := platform.CheckOwnerOnly(path); err != nil {
		t.Errorf("settings file is not owner-only: %v", err)
	}
	edited := []byte(`{"schema_version":1,"hat":"example-hat","defaults":{"session_lease_seconds":30}}`)
	if err := os.WriteFile(path, edited, 0600); err != nil {
		t.Fatal(err)
	}
	if err := x.writeAdminSettings(); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(path); string(after) != string(edited) {
		t.Error("a restart rewrote the edited settings file")
	}
}

// Risk: an old binary's root gets a settings file, which the migration then
// finds and moves aside.
func TestAdminSettingsNeverForHistoricalRoot(t *testing.T) {
	x, root := settingsExecutor(t)
	writeEndpoint(t, root)
	path := filepath.Join(root, adminSettingsFile)
	if err := x.writeAdminSettings(); err != nil {
		t.Fatal(err)
	}
	if err := x.historicalRoot(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("the runner's file stayed in a root handed to an old format")
	}
	if err := x.writeAdminSettings(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("the runner wrote a settings file into a historical root")
	}

	y, other := settingsExecutor(t)
	writeEndpoint(t, other)
	derived := []byte(`{"schema_version":1,"hat":"example-hat"}`)
	if err := y.historicalRoot(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, adminSettingsFile), derived, 0600); err != nil {
		t.Fatal(err)
	}
	if err := y.historicalRoot(); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(other, adminSettingsFile)); string(got) != string(derived) {
		t.Error("a file the runner did not write was removed from a historical root")
	}
}

// Risk: a vector cannot show a root with no settings file, because configure
// writes one; or the removal reaches outside the vector workspace.
func TestWriteFileAbsentRemovesOnlyWorkspaceFiles(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	x := workspaceExecutor(t, dir)
	inside, kept := filepath.Join(dir, "admin-settings.json"), filepath.Join(outside, "kept.json")
	for _, path := range []string{inside, kept} {
		if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	absent := func(path string) error {
		return handleChangeFile(t.Context(), x, model.Step{Harness: &model.HarnessStep{Action: "write_file"}}, harnessArgs{Path: path, Absent: true}, "")
	}
	for range 2 { // Removing a file that is already absent is not a failure.
		if err := absent(inside); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(inside); !os.IsNotExist(err) {
		t.Error("the file is still present")
	}
	if err := absent(kept); err == nil {
		t.Error("a path outside the workspace was accepted")
	}
	if _, err := os.Stat(kept); err != nil {
		t.Error("a file outside the workspace was removed")
	}
}

func settingsValue(t *testing.T, root string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, adminSettingsFile))
	if err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

// Risk: a vector's own value is applied by a restart after setup. A correct
// controller then gives every live session the restart floor of its lease,
// so a vector that waits for a lease to lapse never sees it lapse.
func TestVectorSettingsInForceFromFirstStart(t *testing.T) {
	vector := json.RawMessage(`{"projects":{"example-project":{"stall_not_begun_seconds":600,"role_limits":{"worker":1}}}}`)
	x, root := settingsExecutor(t, json.RawMessage(`{"defaults":{"session_lease_seconds":84}}`), vector)
	writeEndpoint(t, root)
	if err := x.writeAdminSettings(); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(filepath.Join(root, adminSettingsFile))
	if err != nil {
		t.Fatal(err)
	}
	project := settingsValue(t, root)["projects"].(map[string]any)["example-project"].(map[string]any)
	if project["stall_not_begun_seconds"] != 600.0 || project["role_limits"].(map[string]any)["worker"] != 1.0 {
		t.Fatalf("the vector's value is not in the file at the first start: %v", project)
	}
	// Nothing rewrites the file later, so nothing needs a restart.
	if err := x.writeAdminSettings(); err != nil {
		t.Fatal(err)
	}
	if again, _ := os.ReadFile(filepath.Join(root, adminSettingsFile)); string(again) != string(first) {
		t.Error("the file changed after the first start")
	}
}

// Risk: with the vector's value in force from the first start, the shared
// setup still asserts the fixture's values, so a controller that serves the
// file correctly fails in setup; or the rewrite touches a request body or a
// value the vector does not change, and weakens setup.
func TestSetupExpectsEffectiveValues(t *testing.T) {
	const step = `{"http":{"actor":"worker","method":"POST","path":"/v1/session/join",
		"body":{"project":"example-project","role":{"role":"worker","limit":3},"expiry":{"stall_not_begun_seconds":8}}},
		"expect":{"status":200,"body":{"data":{"policy":{"project":"example-project",
			"role":{"role":"worker","limit":3,"capacity":2},
			"expiry":{"session_lease_seconds":6,"stall_not_begun_seconds":8,"lead_absent_seconds":600}},
			"other":{"project":"example-other","role":{"role":"worker","limit":3,"capacity":2},"expiry":{"stall_not_begun_seconds":8}}}}}}`
	const nested = `{"harness":{"action":"schedule","args":{"steps":[` + step + `]}}}`
	var steps []model.Step
	if err := json.Unmarshal([]byte(`[`+step+`,`+nested+`]`), &steps); err != nil {
		t.Fatal(err)
	}
	fixtures := []json.RawMessage{json.RawMessage(`{"projects":{"example-other":{"role_limits":{"worker":3},"role_capacity":{"worker":2}}}}`)}
	vector := json.RawMessage(`{"projects":{"example-project":{"stall_not_begun_seconds":600,"lead_absent_seconds":4,"role_limits":{"worker":1}}},
		"program_floors":{"example-absent":{"lead_absent_seconds":10}}}`)
	got, err := setupForEffectiveSettings(steps, fixtures, vector)
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, body map[string]any) {
		t.Helper()
		data := body["data"].(map[string]any)
		own, other := data["policy"].(map[string]any), data["other"].(map[string]any)
		role, expiry := own["role"].(map[string]any), own["expiry"].(map[string]any)
		if role["limit"] != 1.0 || role["capacity"] != 2.0 || expiry["stall_not_begun_seconds"] != 600.0 ||
			expiry["lead_absent_seconds"] != 4.0 || expiry["session_lease_seconds"] != 6.0 {
			t.Errorf("%s: setup does not expect the effective values: %v", name, own)
		}
		if other["role"].(map[string]any)["limit"] != 3.0 || other["expiry"].(map[string]any)["stall_not_begun_seconds"] != 8.0 {
			t.Errorf("%s: a project the vector does not name was changed: %v", name, other)
		}
	}
	var direct map[string]any
	if err := json.Unmarshal(got[0].Expect.Body, &direct); err != nil {
		t.Fatal(err)
	}
	check("step", direct)
	var request map[string]any
	if err := json.Unmarshal(got[0].HTTP.Body, &request); err != nil {
		t.Fatal(err)
	}
	if request["role"].(map[string]any)["limit"] != 3.0 || request["expiry"].(map[string]any)["stall_not_begun_seconds"] != 8.0 {
		t.Errorf("a request body was changed: %v", request)
	}
	var args struct{ Steps []model.Step }
	if err := json.Unmarshal(got[1].Harness.Args, &args); err != nil {
		t.Fatal(err)
	}
	var inner map[string]any
	if err := json.Unmarshal(args.Steps[0].Expect.Body, &inner); err != nil {
		t.Fatal(err)
	}
	check("nested step", inner)

	// A vector with no value of its own leaves setup exactly as written.
	same, err := setupForEffectiveSettings(steps, fixtures, nil)
	if err != nil || string(same[0].Raw) != string(steps[0].Raw) {
		t.Errorf("setup changed without a vector value: %v", err)
	}
}

// Risk: the hosted reopen vectors start a genuine old binary through the
// ordinary start path, so the runner writes the file the migration must
// derive, or writes it again after the migration.
func TestHostedBaseRootIsHistorical(t *testing.T) {
	x, root := settingsExecutor(t, json.RawMessage(`{"defaults":{"session_lease_seconds":84}}`))
	writeEndpoint(t, root)
	x.cli, x.vectorID = "candidate", "hc-status-reopen"
	base := "format-3-base"
	x.hostedState().base.Store(&base)
	path := filepath.Join(root, adminSettingsFile)
	if err := x.prepareSettings(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("the runner wrote a settings file for the old binary's first start")
	}
	// The reopen step clears the base, migrates, and starts the candidate.
	x.hostedState().base.Store(nil)
	derived := []byte(`{"schema_version":1,"hat":"example-hat"}`)
	if err := os.WriteFile(path, derived, 0600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := x.prepareSettings(); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := os.ReadFile(path); string(got) != string(derived) {
		t.Error("the runner replaced the file the migration derived")
	}
}

// Risk: a vector sets a timer the shared fixture does not present, such as
// lead_absent_seconds in lead-absent. A controller that serves the file
// presents it, and setup fails with an extra member before the test starts.
func TestLeadAbsentSetupExpectsVectorTimers(t *testing.T) {
	pkg, findings := load.Load("../../../docs/design/slice-1-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	var vector *model.Vector
	for _, suite := range pkg.Suites {
		for i := range suite.Vectors {
			if suite.Vectors[i].ID == "lead-absent" {
				vector = &suite.Vectors[i]
			}
		}
	}
	chain, err := FixtureChain(pkg, "team")
	if vector == nil || err != nil {
		t.Fatal("cannot load lead-absent and its setup", err)
	}
	var layers []json.RawMessage
	for _, fixture := range chain {
		layers = append(layers, fixture.AdminSettings)
	}
	presented := 0
	for _, fixture := range chain {
		steps, err := setupForEffectiveSettings(fixture.Steps, layers, vector.AdminSettings)
		if err != nil {
			t.Fatal(err)
		}
		var find func(value any)
		find = func(value any) {
			switch node := value.(type) {
			case []any:
				for _, item := range node {
					find(item)
				}
			case map[string]any:
				expiry, ok := node["expiry"].(map[string]any)
				if _, isRole := node["role"].(map[string]any); ok && isRole && node["project"] == "example-project" {
					presented++
					if expiry["lead_absent_seconds"] != 4.0 || expiry["retirement_seconds"] != 120.0 || expiry["stall_not_begun_seconds"] != 600.0 || expiry["session_lease_seconds"] != 6.0 {
						t.Errorf("setup expects %v, want lead_absent_seconds 4, retirement_seconds 120, stall_not_begun_seconds 600", expiry)
					}
				}
				for _, member := range node {
					find(member)
				}
			}
		}
		for _, step := range steps {
			var raw map[string]any
			if err := json.Unmarshal(step.Raw, &raw); err != nil {
				t.Fatal(err)
			}
			find(raw["expect"])
			find(raw["harness"])
		}
	}
	if presented == 0 {
		t.Fatal("setup presents no example-project policy")
	}
}

package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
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
	if info, err := os.Stat(path); err != nil || info.Mode().Perm()&0077 != 0 {
		t.Errorf("settings file is not owner-only: %v %v", info.Mode(), err)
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

// Risk: a vector's own value is in force while the shared setup runs, so the
// setup's join assertions, which present the fixture's values, fail on a
// controller that reads the file correctly.
func TestVectorSettingsApplyAfterSetup(t *testing.T) {
	x, root := settingsExecutor(t, json.RawMessage(`{"defaults":{"session_lease_seconds":84}}`))
	writeEndpoint(t, root)
	if err := x.writeAdminSettings(); err != nil {
		t.Fatal(err)
	}
	during := settingsValue(t, root)
	if during["defaults"].(map[string]any)["stall_not_begun_seconds"] != 8.0 || during["defaults"].(map[string]any)["session_lease_seconds"] != 84.0 {
		t.Fatalf("setup does not run on the fixture's values: %v", during)
	}
	vector := json.RawMessage(`{"projects":{"example-project":{"stall_not_begun_seconds":600,"role_limits":{"worker":1}}}}`)
	if err := x.applyVectorSettings(t.Context(), vector); err != nil {
		t.Fatal(err)
	}
	project := settingsValue(t, root)["projects"].(map[string]any)["example-project"].(map[string]any)
	if project["stall_not_begun_seconds"] != 600.0 || project["role_limits"].(map[string]any)["worker"] != 1.0 {
		t.Errorf("the vector's value was not applied after setup: %v", project)
	}

	// A root that setup never started gets every layer at its first start.
	y, other := settingsExecutor(t)
	writeEndpoint(t, other)
	if err := y.applyVectorSettings(t.Context(), vector); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(other, adminSettingsFile)); !os.IsNotExist(err) {
		t.Fatal("the file was written before the first start")
	}
	if err := y.writeAdminSettings(); err != nil {
		t.Fatal(err)
	}
	if settingsValue(t, other)["projects"].(map[string]any)["example-project"].(map[string]any)["stall_not_begun_seconds"] != 600.0 {
		t.Error("the first start left out the vector's value")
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
	if err := x.applyVectorSettings(t.Context(), json.RawMessage(`{"defaults":{"heartbeat_seconds":3}}`)); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != string(derived) {
		t.Error("the runner replaced the file the migration derived")
	}
}

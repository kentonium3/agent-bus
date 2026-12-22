package run

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const adminSettingsFile = "admin-settings.json"

// baseAdminSettings is the settings fixture value a vector gets when neither
// it nor its fixtures name one: the base timer set, and the base project's
// worker limit and capacity. Every other role has the built-in limit 1 and
// capacity 0.
const baseAdminSettings = `{
	"defaults": {
		"session_lease_seconds": 6, "heartbeat_seconds": 2, "observation_interval_seconds": 2, "handover_lease_seconds": 4,
		"join_intent_seconds": 120, "launch_join_seconds": 4, "retirement_seconds": 12, "stall_not_begun_seconds": 8
	},
	"projects": {"example-project": {"role_limits": {"worker": 3}, "role_capacity": {"worker": 2}}}
}`

// composeAdminSettings lays each admin_settings value over the base, from the
// root fixture to the vector. A layer changes only the members it names.
func composeAdminSettings(hat string, layers ...json.RawMessage) ([]byte, error) {
	var file map[string]any
	if err := json.Unmarshal([]byte(baseAdminSettings), &file); err != nil {
		return nil, err
	}
	for _, layer := range layers {
		if len(layer) == 0 {
			continue
		}
		var value map[string]any
		if err := json.Unmarshal(layer, &value); err != nil || value == nil {
			return nil, errors.New("admin_settings is not an object")
		}
		mergeSettings(file, value)
	}
	file["schema_version"], file["hat"] = 1, hat
	return json.MarshalIndent(file, "", "  ")
}

func mergeSettings(into, from map[string]any) {
	for name, value := range from {
		group, isGroup := value.(map[string]any)
		existing, exists := into[name].(map[string]any)
		if isGroup && exists {
			mergeSettings(existing, group)
			continue
		}
		into[name] = value
	}
}

// prepareSettings runs before every start through the ordinary path. The
// hosted reopen vectors start a genuine old binary there, so their root is
// historical from its first start and stays so through the migration.
func (x *executor) prepareSettings() error {
	if x.hostedBinary(x.cli) != x.cli {
		return x.historicalRoot()
	}
	return x.writeAdminSettings()
}

// writeAdminSettings writes the settings file into the bus root before its
// first start by the candidate binary, from every fixture's value and the
// vector's own. A restart never rewrites it, so an edit or a restore under
// test survives, and no session is interrupted to apply a value. The caller holds serverMu.
func (x *executor) writeAdminSettings() error {
	root := x.vars.storedString("root")
	if root == "" || x.settingsRoots[root] != "" {
		return nil
	}
	return x.putAdminSettings(root)
}

func (x *executor) putAdminSettings(root string) error {
	endpoint, err := x.workspaceRead(filepath.Join(root, "endpoint.json"))
	var configured struct{ Hat string }
	if err != nil || json.Unmarshal(endpoint, &configured) != nil || configured.Hat == "" {
		return nil // The root is not configured; the start reports that itself.
	}
	data, err := composeAdminSettings(configured.Hat, x.adminSettings...)
	if err != nil {
		return err
	}
	path := filepath.Join(root, adminSettingsFile)
	relative, err := x.workspacePath(path)
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		err = x.writePrivateWorkspaceFile(relative, data)
	} else {
		err = x.workspaceWrite(path, data, 0600, true)
	}
	if err != nil {
		return errors.New("cannot write the admin settings fixture")
	}
	x.settingsState(root, "written")
	return nil
}

// candidateServesSettingsFile says whether the candidate presents timers,
// limits and capacities from the settings file. Until it does, it presents
// what the fixture exports state, and setup's assertions hold as written.
// The package that makes the controller read the file sets this to true.
const candidateServesSettingsFile = false

// setupForEffectiveSettings returns the shared setup steps with each presented
// policy expecting the values in force. A vector's own value is in the file
// from the first start, so no restart interrupts a session; setup therefore
// presents that value wherever the vector changes what the fixtures state.
// Only expected bodies change, and only the members the vector's value moves
// or adds.
func setupForEffectiveSettings(steps []model.Step, fixtures []json.RawMessage, vector json.RawMessage) ([]model.Step, error) {
	if len(vector) == 0 {
		return steps, nil
	}
	var before, after map[string]any
	for target, layers := range map[*map[string]any][]json.RawMessage{&before: fixtures, &after: append(slices.Clone(fixtures), vector)} {
		data, err := composeAdminSettings("example-hat", layers...)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, target); err != nil {
			return nil, err
		}
	}
	changed := false
	// set replaces members[name] when the vector moves that value.
	set := func(members map[string]any, name string, was, now any) {
		if _, present := members[name]; present && now != was {
			members[name], changed = now, true
		}
	}
	lookup := func(file map[string]any, fallback any, path ...string) any {
		var value any = file
		for _, name := range path {
			group, _ := value.(map[string]any)
			value = group[name]
		}
		if value == nil {
			return fallback
		}
		return value
	}
	var walk func(value any, expected bool)
	walk = func(value any, expected bool) {
		switch node := value.(type) {
		case []any:
			for _, item := range node {
				walk(item, expected)
			}
		case map[string]any:
			project, _ := node["project"].(string)
			if role, ok := node["role"].(map[string]any); ok && expected && project != "" {
				name, _ := role["role"].(string)
				set(role, "limit", lookup(before, 1.0, "projects", project, "role_limits", name), lookup(after, 1.0, "projects", project, "role_limits", name))
				set(role, "capacity", lookup(before, 0.0, "projects", project, "role_capacity", name), lookup(after, 0.0, "projects", project, "role_capacity", name))
			}
			if expiry, ok := node["expiry"].(map[string]any); ok && expected && project != "" {
				effective := func(file map[string]any, name string) any {
					return lookup(file, lookup(file, nil, "defaults", name), "projects", project, name)
				}
				for name := range expiry {
					set(expiry, name, effective(before, name), effective(after, name))
				}
				// A timer the vector sets and the fixture does not present is
				// presented once the file is served, so setup expects it too.
				for _, group := range []any{lookup(after, nil, "defaults"), lookup(after, nil, "projects", project)} {
					timers, _ := group.(map[string]any)
					for name, value := range timers {
						if _, isNumber := value.(float64); !isNumber {
							continue
						}
						if _, present := expiry[name]; !present && effective(after, name) != effective(before, name) {
							expiry[name], changed = effective(after, name), true
						}
					}
				}
			}
			for name, member := range node {
				walk(member, expected || name == "expect")
			}
		}
	}
	out := make([]model.Step, len(steps))
	for i, step := range steps {
		out[i] = step
		if len(step.Raw) == 0 {
			continue
		}
		var raw any
		if err := json.Unmarshal(step.Raw, &raw); err != nil {
			return nil, err
		}
		changed = false
		if walk(raw, false); !changed {
			continue
		}
		data, err := json.Marshal(raw)
		if err != nil {
			return nil, err
		}
		var rewritten model.Step
		if err := json.Unmarshal(data, &rewritten); err != nil {
			return nil, err
		}
		rewritten.Pointer = step.Pointer
		out[i] = rewritten
	}
	return out, nil
}

// historicalRoot records that the bus root now belongs to an old store format
// or binary. Such a root has no settings file until the migration derives
// one, so a file the runner wrote goes and none is written again.
func (x *executor) historicalRoot() error {
	root := x.vars.storedString("root")
	if root == "" {
		return nil
	}
	if x.settingsRoots[root] == "written" {
		relative, err := x.workspacePath(filepath.Join(root, adminSettingsFile))
		if err == nil {
			err = x.workspace.Remove(relative)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return errors.New("cannot remove the admin settings fixture")
		}
	}
	x.settingsState(root, "historical")
	return nil
}

func (x *executor) settingsState(root, state string) {
	if x.settingsRoots == nil {
		x.settingsRoots = make(map[string]string)
	}
	x.settingsRoots[root] = state
}

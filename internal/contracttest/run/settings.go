package run

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"runtime"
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
// first start by the candidate binary. A restart never rewrites it, so an
// edit or a restore under test survives. The caller holds serverMu.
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

// applyVectorSettings puts the vector's own value in force after the shared
// setup, which presents the fixtures' values. Where setup started the
// candidate, the file is rewritten between a stop and a start. A root not
// started yet gets every layer at its first start, and a historical root
// keeps what the migration derives.
func (x *executor) applyVectorSettings(ctx context.Context, layer json.RawMessage) error {
	if len(layer) == 0 {
		return nil
	}
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	x.adminSettings = append(x.adminSettings, layer)
	root := x.vars.storedString("root")
	if x.settingsRoots[root] != "written" {
		return nil
	}
	running := x.serverRunningLocked()
	if running {
		if err := x.stopServerLocked(); err != nil {
			return err
		}
	}
	if err := x.putAdminSettings(root); err != nil || !running {
		return err
	}
	return x.startServerLocked(ctx)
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

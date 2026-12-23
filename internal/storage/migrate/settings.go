package migrate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// SettingsFormat is the first store format whose timers, limits, capacities
// and floors are in the admin settings file and not in the store (D112).
const SettingsFormat = 7

const supersededPrefix = "admin-settings.superseded-"

// AdminSettings reports the settings file of a store at format 7 or later.
// Superseded lists every file any run moved aside; none is ever deleted.
type AdminSettings struct {
	Path       string   `json:"path"`
	SHA256     string   `json:"sha256"`
	Superseded []string `json:"superseded"`
}

// ExtractSettings returns the settings file that keeps every value in force of
// a format-6 store. It only reads, and the same store always gives the same
// bytes. Every row is validated first, so a store that the step would refuse
// is refused before the caller publishes anything.
func ExtractSettings(store *storage.MigrationStore) (data []byte, err error) {
	if err := store.Validate(SettingsFormat - 1); err != nil {
		return nil, err
	}
	err = store.View(func(tx *storage.Tx) error {
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		if err := checkAcknowledgements(tx); err != nil {
			return err
		}
		bucket, err := tx.MigrationBucket("governance")
		if err != nil {
			return err
		}
		projects, floors := map[string]adminsettings.Project{}, map[string]adminsettings.Values{}
		if err := bucket.Scan("projects", nil, func(key []any, _ []byte) error {
			projects[key[0].(string)] = adminsettings.Project{}
			return nil
		}); err != nil {
			return corruptRow("governance", "projects")
		}
		for id := range projects {
			if projects[id], err = projectSettings(bucket, id); err != nil {
				return err
			}
		}
		if err := bucket.Scan("programs", nil, func(_ []any, raw []byte) error {
			var row struct {
				ID     string
				Floors adminsettings.Values
			}
			if err := decodeRow(raw, format6, "governance/programs", &row); err != nil {
				return err
			}
			if len(row.Floors) != 0 {
				floors[row.ID] = row.Floors
			}
			return nil
		}); err != nil {
			return corruptRow("governance", "programs")
		}
		data = adminsettings.Encode(deriveSettings(meta.Hat, projects, floors))
		if _, failures := adminsettings.Parse(data, meta.Hat); len(failures) != 0 {
			return fmt.Errorf("the settings derived from the store are not valid: %v", failures)
		}
		return nil
	})
	return data, err
}

// projectSettings returns every value in force for a project before program
// floors apply. A project that has never published runs on the built-ins.
func projectSettings(bucket *storage.Bucket, id string) (adminsettings.Project, error) {
	out := adminsettings.Project{Timers: adminsettings.Default("").Defaults, RoleLimits: map[string]int{}, RoleCapacity: map[string]int{}}
	raw, published, err := bucket.Get("policy_current", []any{id})
	if err != nil || !published {
		return out, err
	}
	var current struct{ Target uint64 }
	if err := decodeRow(raw, format6, "governance/policy_current", &current); err != nil {
		return out, err
	}
	raw, exists, err := bucket.Get("policies", []any{id, current.Target})
	if err != nil {
		return out, err
	}
	var row struct {
		Policy struct {
			Expiry adminsettings.Values
			Roles  []struct {
				Role            string
				Limit, Capacity int
			}
		}
	}
	if !exists {
		return out, corruptRow("governance", "policies")
	}
	if err := decodeRow(raw, format6, "governance/policies", &row); err != nil {
		return out, err
	}
	// The policy left an optional timer out to run on its built-in value.
	for name, value := range row.Policy.Expiry {
		out.Timers[name] = value
	}
	for _, role := range row.Policy.Roles {
		out.RoleLimits[role.Role], out.RoleCapacity[role.Role] = role.Limit, role.Capacity
	}
	return out, nil
}

// deriveSettings puts a value in the defaults when every project runs on it,
// else the built-in one, and lists each project's differences. Lease, heartbeat
// and observation move together, so no project inherits a combination none had.
func deriveSettings(hat string, projects map[string]adminsettings.Project, floors map[string]adminsettings.Values) adminsettings.File {
	file := adminsettings.Default(hat)
	file.Projects, file.ProgramFloors = map[string]adminsettings.Project{}, floors
	groups := [][]string{{"session_lease_seconds", "heartbeat_seconds", "observation_interval_seconds"}}
	for name := range file.Defaults {
		if name != groups[0][0] && name != groups[0][1] && name != groups[0][2] {
			groups = append(groups, []string{name})
		}
	}
	for id, project := range projects {
		file.Projects[id] = adminsettings.Project{Timers: adminsettings.Values{}, RoleLimits: project.RoleLimits, RoleCapacity: project.RoleCapacity}
	}
	for _, group := range groups {
		same := func(a, b adminsettings.Values) bool {
			for _, name := range group {
				if a[name] != b[name] {
					return false
				}
			}
			return true
		}
		copyGroup := func(to, from adminsettings.Values) {
			for _, name := range group {
				to[name] = from[name]
			}
		}
		agreed, all := adminsettings.Values(nil), true
		for _, project := range projects {
			if agreed == nil {
				agreed = project.Timers
			}
			all = all && same(agreed, project.Timers)
		}
		// A join that names no project uses the default deadline, which was
		// always the built-in one. It stays, whatever the projects agree on.
		if agreed != nil && all && group[0] != "join_intent_seconds" {
			copyGroup(file.Defaults, agreed)
		}
		for id, project := range projects {
			if !same(file.Defaults, project.Timers) {
				copyGroup(file.Projects[id].Timers, project.Timers)
			}
		}
	}
	return file
}

func corruptRow(bucket, family string) error {
	return contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"bucket": bucket, "family": family})
}

// decodeRow checks a stored row against its frozen shape and reads it into out.
func decodeRow(raw []byte, families []storage.Family, name string, out any) error {
	_, refusal := contract.Decode(raw, familyShape(families, name))
	if refusal != nil || json.Unmarshal(raw, out) != nil {
		bucket, family, _ := strings.Cut(name, "/")
		return corruptRow(bucket, family)
	}
	return nil
}

// PublishSettings makes data the settings file of root. Nothing reads the file
// before the cutover, so data wins over a file it finds (AD-3): an identical
// owner-only file is adopted and any other one is moved aside. The caller holds
// the root lock. Every interrupted state is safe to run again.
func PublishSettings(root string, data []byte) (*AdminSettings, error) {
	return publishSettings(root, data, nil)
}

func publishSettings(root string, data []byte, reached func(string) error) (*AdminSettings, error) {
	if reached == nil {
		reached = func(string) error { return nil }
	}
	found, err := platform.ReadOwnerFile(adminsettings.Path(root))
	if err == nil && bytes.Equal(found, data) {
		return reportSettings(root, data)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		if err := moveSettingsAside(root); err != nil {
			return nil, err
		}
		if err := reached("moved"); err != nil {
			return nil, err
		}
	}
	if err := adminsettings.Create(root, data); err != nil {
		return nil, err
	}
	if err := reached("published"); err != nil {
		return nil, err
	}
	return reportSettings(root, data)
}

// moveSettingsAside renames the settings file to a free name that states its
// digest. The rename never replaces a file, and no copy is ever deleted: the
// admin can edit an equal earlier one at any time.
func moveSettingsAside(root string) error {
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	if info, err := dir.Lstat(adminsettings.FileName); err != nil {
		return err
	} else if !info.Mode().IsRegular() {
		_, err := adminsettings.Require(root, "", root)
		return err
	}
	found, err := dir.ReadFile(adminsettings.FileName)
	if err != nil {
		return err
	}
	for n := 1; ; n++ {
		name := supersededPrefix + digestHex(found)[:12] + ".json"
		if n > 1 {
			name = strings.TrimSuffix(name, ".json") + fmt.Sprintf("-%d.json", n)
		}
		if err := dir.MoveNew(adminsettings.FileName, name); !errors.Is(err, fs.ErrExist) {
			return err
		}
	}
}

// settingsInPlace is the last check before the store leaves format 6: the
// settings file is still owner-only and holds data. An editor takes no lock, so
// a change in the instant after this check goes undetected. The refusal names
// the file and the command to run again, which publishes the file anew.
func settingsInPlace(root string, data []byte, path string, step Step) error {
	if found, err := platform.ReadOwnerFile(adminsettings.Path(root)); err == nil && bytes.Equal(found, data) {
		return nil
	}
	return adminsettings.WithCommand(contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{
		"from_version": step.From, "to_version": step.To, "step": step.Name, "path": path,
	}), adminsettings.CommandLine("agent-bus", "controller", "migrate", "--root", adminsettings.Absolute(root)))
}

func digestHex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func reportSettings(root string, data []byte) (*AdminSettings, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	superseded, err := SupersededSettings(root)
	return &AdminSettings{platform.ToContractPath(adminsettings.Path(root)), digestHex(data), superseded}, err
}

// SupersededSettings lists every settings file any run moved aside in root.
func SupersededSettings(root string) ([]string, error) {
	superseded := []string{}
	dir, err := platform.OpenOwnerRoot(root)
	if err != nil {
		return superseded, err
	}
	defer dir.Close()
	entries, err := fs.ReadDir(dir.FS(), ".")
	for _, entry := range entries {
		if name := entry.Name(); strings.HasPrefix(name, supersededPrefix) && strings.HasSuffix(name, ".json") {
			superseded = append(superseded, platform.ToContractPath(filepath.Join(root, name)))
		}
	}
	return superseded, err
}

// servedSettings reports the file a cut-over store already runs on. The
// migration does not write it again, so a missing or broken one is refused with
// the repair a start would name.
func servedSettings(store *storage.MigrationStore, root string) (*AdminSettings, error) {
	var hat string
	if err := store.View(func(tx *storage.Tx) error {
		meta, err := tx.Meta()
		hat = meta.Hat
		return err
	}); err != nil {
		return nil, err
	}
	settings, err := adminsettings.Require(root, hat, root)
	if err != nil {
		return nil, err
	}
	return reportSettings(root, settings.Bytes())
}

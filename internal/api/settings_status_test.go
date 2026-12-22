package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Risk: status reads the file on disk, or compares the loaded file with
// something other than the live store (FR-008). On a wired controller the
// members come from the value given to wire and the records in the store: an
// entry that names nothing, a raised limit held by an active commitment, and
// a role of a project the file does not mention, on the built-in limit.
func TestStatusComparesTheLoadedSettingsWithTheStore(t *testing.T) {
	root := filepath.Join(physicalTempDir(t), "controller")
	attachMust(t, platform.CreateOwnerOnlyDir(root))
	settings := settingsWith(t, func(file *adminsettings.File) {
		file.Defaults["heartbeat_seconds"] = 60
		file.Projects["gone-project"] = adminsettings.Project{}
		file.ProgramFloors = map[string]adminsettings.Values{"p-gone": {"lead_absent_seconds": 900}}
	})
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	commitment := "cm-" + strings.Repeat("0", 26)
	at := "2026-01-01T00:00:00.000Z"
	// The commitment is seeded before the controller claims the manager's records.
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), nil)
	attachMust(t, err)
	attachMust(t, store.Update(func(tx *storage.Tx) error {
		tx.SetNow(now)
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		return store.Owner("manager").In(tx).PutRecord("commitments", []any{wiringProject, commitment}, map[string]any{
			"id": commitment, "project": wiringProject, "owner": map[string]any{"role": "worker"}, "statement": "Example commitment.",
			"tracks": []string{}, "created_by": "operator", "state": "active", "pause": nil, "last_progress_at": nil, "end": nil,
			"ladder": map[string]any{"stage": "none", "episode": 0, "clock_start": at, "due_at": nil, "entered_at": nil,
				"owner_prompt": nil, "owner_unreachable": false, "lead_alert": nil, "step": nil},
		})
	}))
	attachMust(t, store.Close())
	store, err = storage.Open(root, Families(), storage.Options{})
	attachMust(t, err)
	t.Cleanup(func() { _ = store.Close() })
	f := newWiringFixtureWithConfig(t, store, Config{Root: root, Clock: fixedClock(now), settings: settings})
	f.ok(f.post("project/configure", wiringOperator, "create-other", map[string]any{"action": "create", "project": "other-project"}), 200, nil)

	// The file on disk is another one; status must not read it.
	if err := adminsettings.Replace(root, adminsettings.Encode(adminsettings.Default("example"))); err != nil {
		t.Fatal(err)
	}
	// The contract shows the members from store format 7. Until this binary
	// runs that format, the wired read is checked through the status encoder.
	shown := storage.CurrentFormat >= 7
	w := respond(f.h, request("GET", "/v1/controller/status", "", wiringOperator))
	if w.Code != 200 {
		t.Fatalf("status = %d: %s", w.Code, w.Body)
	}
	checkControllerSchema(t, "op.controller.status.response:1", w.Body.Bytes())
	var reply struct{ Data map[string]any }
	attachMust(t, json.Unmarshal(w.Body.Bytes(), &reply))
	if _, present := reply.Data["admin_settings"]; present != shown {
		t.Fatalf("status shows the settings members: %t, want %t at format %d", present, shown, storage.CurrentFormat)
	}
	if !shown {
		var read status.Settings
		attachMust(t, store.View(func(tx *storage.Tx) (err error) {
			read, err = settingsStatus(root, settings, f.h.app.Governance, f.h.app.Manager)(tx)
			return err
		}))
		raw, err := json.Marshal(status.StatusData{Settings: &read})
		attachMust(t, err)
		reply.Data = nil
		attachMust(t, json.Unmarshal(raw, &reply.Data))
	}
	digest := sha256.Sum256(settings.Bytes())
	pair := func(a, b, x, y string) map[string]any { return map[string]any{a: x, b: y} }
	capacity := "/projects/" + wiringProject + "/role_capacity/"
	want := map[string]any{
		"admin_settings": map[string]any{"path": platform.ToContractPath(adminsettings.Path(root)), "sha256": hex.EncodeToString(digest[:]), "schema_version": 1.0},
		"admin_settings_unmatched": []any{
			pair("pointer", "kind", capacity+"lead", "role"), pair("pointer", "kind", capacity+"reviewer", "role"),
			pair("pointer", "kind", capacity+"unused", "role"), pair("pointer", "kind", "/projects/gone-project", "project"),
			pair("pointer", "kind", "/program_floors/p-gone", "program"),
		},
		"admin_settings_constrained": []any{map[string]any{"project": wiringProject, "role": "worker", "commitments": []any{commitment}}},
		"default_limit_roles":        []any{},
	}
	for name, value := range want {
		if !reflect.DeepEqual(reply.Data[name], value) {
			t.Errorf("%s = %#v\nwant %#v", name, reply.Data[name], value)
		}
	}
	// Every known project is evaluated, also one with no entry in the file.
	var warned []string
	for _, list := range []string{"combination_warnings", "short_lease"} {
		for _, item := range reply.Data[list].([]any) {
			entry := item.(map[string]any)
			project, _ := entry["project"].(string)
			warned = append(warned, list+" "+project+" "+entry["reason"].(string))
		}
	}
	wantWarned := []string{
		"combination_warnings  heartbeat_not_below_lease", "combination_warnings " + wiringProject + " heartbeat_not_below_lease",
		"combination_warnings gone-project heartbeat_not_below_lease", "combination_warnings other-project heartbeat_not_below_lease",
		"short_lease  ordinary_clients", "short_lease " + wiringProject + " ordinary_clients",
		"short_lease gone-project ordinary_clients", "short_lease other-project ordinary_clients",
	}
	if !reflect.DeepEqual(warned, wantWarned) {
		t.Errorf("warnings = %q\nwant %q", warned, wantWarned)
	}

	// The offline check reads the same facts, and none while a controller
	// holds the store.
	if facts, err := SettingsFacts(root); facts != nil || err != nil {
		t.Fatalf("facts beside a running controller = %+v, %v", facts, err)
	}
	attachMust(t, store.Close())
	facts, err := SettingsFacts(root)
	attachMust(t, err)
	wantFacts := &adminsettings.Facts{
		Roles:    map[string][]string{wiringProject: {"worker"}, "other-project": {}},
		Programs: map[string][]string{},
		Owned:    map[string]map[string][]string{wiringProject: {"worker": {commitment}}, "other-project": {}},
	}
	if !reflect.DeepEqual(facts, wantFacts) {
		t.Errorf("facts = %+v\nwant %+v", facts, wantFacts)
	}
}

var _ install.SettingsFacts = SettingsFacts

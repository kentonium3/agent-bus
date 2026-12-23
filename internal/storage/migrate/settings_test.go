package migrate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func values(change map[string]int) adminsettings.Values {
	out := adminsettings.Default("").Defaults
	for name, value := range change {
		out[name] = value
	}
	return out
}

// Risk: the extraction invents a combination no project had, or changes the
// deadline of a join that names no project.
func TestDeriveSettings(t *testing.T) {
	const lease, heartbeat, observation = "session_lease_seconds", "heartbeat_seconds", "observation_interval_seconds"
	project := func(change map[string]int) adminsettings.Project {
		return adminsettings.Project{Timers: values(change)}
	}
	for _, tc := range []struct {
		name         string
		projects     map[string]adminsettings.Project
		wantDefaults map[string]int
		want         map[string]adminsettings.Values
	}{
		{name: "no project"},
		{name: "all agree", projects: map[string]adminsettings.Project{
			"one": project(map[string]int{lease: 600, "handover_lease_seconds": 40}), "two": project(map[string]int{lease: 600, "handover_lease_seconds": 40})},
			wantDefaults: map[string]int{lease: 600, "handover_lease_seconds": 40}, want: map[string]adminsettings.Values{"one": {}, "two": {}}},
		{name: "one coupled leaf differs", projects: map[string]adminsettings.Project{
			"one": project(map[string]int{lease: 600, heartbeat: 100, observation: 50}), "two": project(map[string]int{lease: 600, heartbeat: 100, observation: 60})},
			want: map[string]adminsettings.Values{"one": {lease: 600, heartbeat: 100, observation: 50}, "two": {lease: 600, heartbeat: 100, observation: 60}}},
		{name: "one leaf differs", projects: map[string]adminsettings.Project{
			"one": project(map[string]int{"retirement_seconds": 5}), "two": project(nil)},
			want: map[string]adminsettings.Values{"one": {"retirement_seconds": 5}, "two": {}}},
		{name: "join deadline all agree", projects: map[string]adminsettings.Project{"one": project(map[string]int{"join_intent_seconds": 60})},
			want: map[string]adminsettings.Values{"one": {"join_intent_seconds": 60}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := deriveSettings("example", tc.projects, nil)
			if want := values(tc.wantDefaults); fmt.Sprint(got.Defaults) != fmt.Sprint(want) {
				t.Errorf("defaults = %v, want %v", got.Defaults, want)
			}
			for id, want := range tc.want {
				if fmt.Sprint(got.Projects[id].Timers) != fmt.Sprint(want) {
					t.Errorf("%s = %v, want %v", id, got.Projects[id].Timers, want)
				}
			}
		})
	}
}

func extracted(t *testing.T, root string) (data []byte) {
	t.Helper()
	must(t, offline(root, false, func(store *storage.MigrationStore, _ int) (err error) {
		data, err = ExtractSettings(store)
		return err
	}))
	return data
}

// Risk: two extractions of one store differ, so a rerun after a crash moves the
// migration's own file aside; or a role, a floor or a project is left out.
func TestExtractSettingsIsCompleteAndRepeatable(t *testing.T) {
	root, _ := format6Store(t)
	first := extracted(t, root)
	if again := extracted(t, root); !bytes.Equal(first, again) {
		t.Fatalf("two extractions differ:\n%s\n%s", first, again)
	}
	settings, failures := adminsettings.Parse(first, "example")
	if len(failures) != 0 {
		t.Fatalf("the extracted file is not valid: %+v", failures)
	}
	file := settings.File()
	if file.Defaults["launch_join_seconds"] != 240 || file.Defaults["join_intent_seconds"] != 1800 {
		t.Errorf("defaults = %v", file.Defaults)
	}
	alpha := file.Projects["alpha"]
	if fmt.Sprint(alpha.RoleLimits) != "map[lead:1 reviewer:2 worker:3]" || fmt.Sprint(alpha.RoleCapacity) != "map[lead:0 reviewer:0 worker:5]" {
		t.Errorf("alpha roles = %v, %v", alpha.RoleLimits, alpha.RoleCapacity)
	}
	// Alpha set 4 windows and the program's floor is 6: the floor stays a floor.
	if alpha.Timers["commitment_unresponsive_windows"] != 4 || fmt.Sprint(file.ProgramFloors) != "map[example-floors:map[commitment_unresponsive_windows:6 lead_absent_seconds:900]]" {
		t.Errorf("alpha = %v, floors = %v", alpha.Timers, file.ProgramFloors)
	}
	// A project that has never published runs on the built-in values, so it
	// keeps the other projects' common launch deadline out of the defaults.
	unpublished, _ := format6Store(t)
	delta := bytes.ReplaceAll(stoppedRow(t, unpublished, "governance", "projects", []any{"alpha"}), []byte(`"alpha"`), []byte(`"delta"`))
	db, err := stoppedstore.Open(unpublished, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("governance", "projects", []any{"delta"}, delta))
	must(t, db.Close())
	settings, _ = adminsettings.Parse(extracted(t, unpublished), "example")
	if got := settings.Effective("delta", nil).Expiry.LaunchJoinSeconds; got != 120 {
		t.Errorf("a project that never published gets launch deadline %d, had 120", got)
	}
}

func storeGeneration(t *testing.T, store *storage.MigrationStore) (generation uint64) {
	t.Helper()
	must(t, store.View(func(tx *storage.Tx) error { generation = tx.Generation(); return nil }))
	return generation
}

const supersededName = "admin-settings.superseded-%.12s.json"

func sum(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// Risk: a crash or a rerun loses the admin's own file, starts the store on
// another file than the derived one, or hides what was moved aside (NFR-003).
func TestSettingsPublishStates(t *testing.T) {
	own := []byte("{\"schema_version\": 1, \"hat\": \"example\"}\n")
	stop := errors.New("example interruption")
	for _, tc := range []struct {
		name  string
		found []byte
		stop  *checkpoints // The first run stops here, and a second one follows.
		saved bool
	}{
		{name: "no file"},
		{name: "a differing file", found: own, saved: true},
		{name: "interrupted after the file is moved aside", found: own, saved: true,
			stop: &checkpoints{settings: func(point string) error { return map[string]error{"moved": stop}[point] }}},
		{name: "interrupted after publishing", found: own, saved: true,
			stop: &checkpoints{settings: func(point string) error { return map[string]error{"published": stop}[point] }}},
		{name: "interrupted before the commit", found: own, saved: true, stop: &checkpoints{beforeCommit: func() error { return stop }}},
		{name: "interrupted after the commit", found: own, saved: true, stop: &checkpoints{afterCommit: func() error { return stop }}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _ := format6Store(t)
			derived := extracted(t, root)
			records := storeRows(t, root)
			path := adminsettings.Path(root)
			if tc.found != nil {
				must(t, platform.WriteAtomic(path, tc.found, 0600))
			}
			if tc.stop != nil {
				if _, err := migrate(t.Context(), root, 7, filepath.Join(root, "snapshots"), storage.CurrentFormat, registered(), *tc.stop); err == nil {
					t.Fatal("the run was not interrupted")
				}
				if got := len(storeRows(t, root)); got != len(records) {
					t.Errorf("the store has %d rows after the interruption, had %d", got, len(records))
				}
			}
			result := migrateToCurrent(t, root)
			wantSuperseded := []string{}
			if tc.saved {
				aside := filepath.Join(root, fmt.Sprintf(supersededName, sum(tc.found)))
				wantSuperseded = append(wantSuperseded, platform.ToContractPath(aside))
				if got := read(t, aside); !bytes.Equal(got, tc.found) {
					t.Errorf("the file moved aside holds %q", got)
				}
			}
			for run := range 2 {
				got := result.AdminSettings
				if got == nil || got.Path != platform.ToContractPath(path) || got.SHA256 != sum(derived) || !slices.Equal(got.Superseded, wantSuperseded) {
					t.Fatalf("run %d reports %+v, want superseded %v", run, got, wantSuperseded)
				}
				result = migrateToCurrent(t, root)
			}
			if got := read(t, path); !bytes.Equal(got, derived) {
				t.Errorf("published %s, want %s", got, derived)
			}
			var row storage.JournalRow
			must(t, json.Unmarshal(stoppedRow(t, root, "storage", "migrations", []any{uint64(6)}), &row))
			if row.AdminSettingsSHA256 != sum(derived) {
				t.Errorf("the journal records settings %q, want %q", row.AdminSettingsSHA256, sum(derived))
			}
		})
	}
}

// Risk: a file already saved is overwritten by another one with the same name,
// or the newest copy is dropped because an earlier one, which the admin can
// still edit, held the same bytes.
func TestSupersededFilesAreNeverReplacedOrDeleted(t *testing.T) {
	root := ownerOnlyRoot(t)
	own, other, edited, derived := []byte("one"), []byte("two"), []byte("one, edited"), []byte("derived")
	path := adminsettings.Path(root)
	name := filepath.Join(root, fmt.Sprintf(supersededName, sum(own)))
	copyOf := func(n int) string { return fmt.Sprintf("%s-%d.json", strings.TrimSuffix(name, ".json"), n) }
	want := map[string][]byte{name: other} // Holds the name with other bytes.
	must(t, platform.WriteAtomic(name, other, 0600))
	for run, before := range []func(){
		func() {},
		func() {}, // The bytes are saved already: a second equal copy is kept.
		func() { // Each earlier copy is edited between the runs.
			for _, n := range []int{2, 3} {
				must(t, platform.WriteAtomic(copyOf(n), edited, 0600))
				want[copyOf(n)] = edited
			}
		},
	} {
		before()
		must(t, platform.WriteAtomic(path, own, 0600))
		got, err := PublishSettings(root, derived)
		must(t, err)
		want[copyOf(run+2)], want[path] = own, derived
		reported := []string{}
		for file, data := range want {
			if saved, err := os.ReadFile(file); err != nil || !bytes.Equal(saved, data) {
				t.Errorf("run %d: %s holds %q (%v), want %q", run, filepath.Base(file), saved, err, data)
			}
			if file != path {
				reported = append(reported, platform.ToContractPath(file))
			}
		}
		if slices.Sort(reported); !slices.Equal(slices.Sorted(slices.Values(got.Superseded)), reported) {
			t.Errorf("run %d: superseded = %v, want %v", run, got.Superseded, reported)
		}
	}
}

// Risk: the admin's editor replaces the settings file while the migration runs,
// and the store moves to format 7 on values that nobody checked against it; or
// the refusal does not say which file changed and how to go on.
func TestMigrationRefusesSettingsChangedBeforeTheCommit(t *testing.T) {
	edit := func(path string) error { return os.WriteFile(path, []byte("{}"), 0600) }
	for _, tc := range []struct {
		name, bus string
		change    func(path string) error
	}{
		{"edited", "bus", edit},
		{"removed", "an example's bus", os.Remove},
		{"unsafe", "bus", func(path string) error { return os.Chmod(path, 0644) }},
		{"replaced", "bus", func(path string) error { return errors.Join(os.Remove(path), os.Mkdir(path, 0700)) }},
		{"long command", filepath.Join(strings.Repeat("a", 200), strings.Repeat("b", 200)), edit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "unsafe" && os.PathSeparator != '/' {
				t.Skip("no file mode")
			}
			fixed, _ := format6Store(t)
			root := filepath.Join(physicalTempDir(t), tc.bus)
			must(t, os.MkdirAll(filepath.Dir(root), 0700))
			must(t, os.Rename(fixed, root))
			derived, before, path := extracted(t, root), storeRows(t, root), adminsettings.Path(root)
			var stdout, stderr bytes.Buffer
			exit := cli.MainWithHandlers([]string{"controller", "migrate", "--root", root, "--json"}, nil, &stdout, &stderr,
				cli.Handlers{"controller.migrate": func(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
					_, err := migrate(ctx, options["root"], 7, filepath.Join(root, "snapshots"), storage.CurrentFormat, registered(),
						checkpoints{beforeCommit: func() error { return tc.change(path) }})
					return contract.Result{}, err
				}})

			quoted := root
			if tc.name == "removed" { // The one root that a shell would split.
				escape := `'\''`
				if os.PathSeparator != '/' {
					escape = "''"
				}
				quoted = "'" + strings.ReplaceAll(root, "'", escape) + "'"
			}
			command := "agent-bus controller migrate --root " + quoted
			data := map[string]any{"from_version": 6, "to_version": 7, "step": "format-7", "path": platform.ToContractPath(path)}
			next := map[string]any{"text": "Read the current state, decide, and send a new request.", "command": command}
			if tc.name == "long command" {
				data["command"], next["command"] = command, nil
			}
			want, err := json.Marshal(map[string]any{
				"schema_version": 1, "operation": "controller.migrate", "status": "refused", "code": "state_conflict",
				"message": "The object's current state does not allow this change.",
				"data":    data, "next_step": next, "warnings": []any{}, "exclusions": []any{},
			})
			must(t, err)
			assertMigrateReply(t, exit, stdout.Bytes(), want)

			assertFormat(t, root, 6)
			if after := storeRows(t, root); !maps.EqualFunc(after, before, bytes.Equal) {
				t.Error("the refused migration changed the store")
			}
			if tc.name == "replaced" {
				// The named command refuses until the admin moves the directory.
				_, err := Migrate(root, 7, filepath.Join(root, "snapshots"))
				refusal(t, err, contract.CodeAdminSettingsInvalid)
				must(t, os.Rename(path, path+".aside"))
			}
			if got := migrateToCurrent(t, root); got.ToVersion != 7 || !bytes.Equal(read(t, path), derived) {
				t.Errorf("the rerun ends with %+v", got)
			}
		})
	}
}

// assertMigrateReply compares a refusal of controller migrate, as the CLI
// prints it, and checks it against both published response schemas.
func assertMigrateReply(t *testing.T, exit int, reply, want []byte) {
	t.Helper()
	got, err := jsonschema.UnmarshalJSON(bytes.NewReader(reply))
	must(t, err)
	expected, err := jsonschema.UnmarshalJSON(bytes.NewReader(want))
	must(t, err)
	if exit != 2 || !reflect.DeepEqual(got, expected) {
		t.Errorf("exit %d with\n%s\nwant exit 2 with\n%s", exit, reply, want)
	}
	for _, published := range []struct{ slice, id string }{{"slice-1", "1"}, {"slice-5", "2"}} {
		compiler := jsonschema.NewCompiler()
		for _, name := range []string{"slice-1-contracts/schemas/common", "slice-1-contracts/schemas/envelope", published.slice + "-contracts/schemas/cli/controller.migrate.response"} {
			document, err := jsonschema.UnmarshalJSON(bytes.NewReader(read(t, "../../../docs/design/"+name+".schema.json")))
			must(t, err)
			must(t, compiler.AddResource(document.(map[string]any)["$id"].(string), document))
		}
		schema, err := compiler.Compile("urn:agent-bus:contract:cli.controller.migrate.response:" + published.id)
		must(t, err)
		// The exact reply too: it must be one the schema accepts.
		for _, document := range []any{got, expected} {
			if err := schema.Validate(document); err != nil {
				t.Errorf("%s: %v", published.slice, err)
			}
		}
	}
}

// Risk: the migration keeps a file others can write, or follows a link out of
// the root.
func TestFoundSettingsFileIsCheckedBeforeAdoption(t *testing.T) {
	root := ownerOnlyRoot(t)
	path, derived := adminsettings.Path(root), []byte("derived")
	elsewhere := filepath.Join(physicalTempDir(t), "elsewhere")
	must(t, platform.WriteAtomic(elsewhere, derived, 0600))
	if err := os.Symlink(elsewhere, path); err != nil {
		t.Skip("no symbolic links")
	}
	_, err := PublishSettings(root, derived)
	refusal(t, err, contract.CodeAdminSettingsInvalid)
	must(t, os.Remove(path))
	if os.PathSeparator != '/' {
		return
	}
	must(t, platform.WriteAtomic(path, derived, 0600))
	must(t, os.Chmod(path, 0644))
	got, err := PublishSettings(root, derived)
	must(t, err)
	must(t, platform.CheckOwnerOnly(path))
	if len(got.Superseded) != 1 {
		t.Errorf("an unsafe file was adopted: %+v", got)
	}
}

// Risk: a rerun on a cut-over store hides that its settings file is gone.
func TestRerunRefusesAMissingSettingsFile(t *testing.T) {
	root, _ := format6Store(t)
	migrateToCurrent(t, root)
	must(t, os.Remove(adminsettings.Path(root)))
	_, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	refusal(t, err, contract.CodeAdminSettingsMissing)
}

// physicalTempDir is a test directory with its links resolved: the store and
// settings code refuses a root reached through a symbolic link or a short
// name, which is how macOS and Windows hand out temporary directories.
func physicalTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	return dir
}

// ownerOnlyRoot is an empty bus root that only the test's account can use.
func ownerOnlyRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join(physicalTempDir(t), "bus")
	must(t, platform.CreateOwnerOnlyDir(root))
	return root
}

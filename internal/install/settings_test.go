package install

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

const settingsHat = "example-hat"

// settingsReply runs a settings command and checks its envelope, answer or
// refusal, against the command's response schema.
func settingsReply(t *testing.T, operation string, facts SettingsFacts, root string) (contract.Result, *contract.Refusal) {
	t.Helper()
	handler := settingsInit
	if operation == "controller.settings.check" {
		handler = SettingsCheck(facts)
	}
	result, err := handler(t.Context(), map[string]string{"root": root}, nil)
	var refusal *contract.Refusal
	var raw []byte
	if err == nil {
		raw = contract.Envelope(operation, result)
	} else if errors.As(err, &refusal) {
		raw = contract.RefusalEnvelope(operation, refusal)
	} else {
		t.Fatalf("%s failed without a refusal: %v", operation, err)
	}
	pkg, findings := load.Load("../../docs/design/slice-5-contracts")
	if len(findings) != 0 {
		t.Fatal("could not load the settings response schemas")
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli." + operation + ".response:1")
	maintenanceOK(t, err)
	doc, err := match.Decode(raw)
	maintenanceOK(t, err)
	if err := schema.Validate(doc); err != nil {
		t.Fatalf("%s envelope does not match its schema: %v\n%s", operation, err, raw)
	}
	return result, refusal
}

func noFacts(string) (*adminsettings.Facts, error) { return nil, nil }

func someFacts(string) (*adminsettings.Facts, error) {
	return &adminsettings.Facts{Roles: map[string][]string{"alpha": {"worker"}}}, nil
}

// Risk: the admin cannot create, check and trust the file (FR-004, SC-005).
// Quickstart steps 1 and 2 on a scratch root: a new root checks valid with the
// complete defaults the product wrote, and one out-of-bounds value plus one
// misspelled member are both reported, with pointers, in one answer.
func TestSettingsQuickstartConfigureThenCheck(t *testing.T) {
	root := maintenanceRoot(t, identity.Families(), settingsHat, testOrigin)
	path := adminsettings.Path(root)
	written := snapshot(t, path)

	result, refusal := settingsReply(t, "controller.settings.check", someFacts, root)
	if refusal != nil {
		t.Fatalf("check of the product's own defaults refused: %v", refusal)
	}
	check := result.Data.(adminsettings.Check)
	if !check.Valid || len(check.Failures) != 0 || check.StoreChecks != "checked" || len(check.Warnings) != 0 ||
		len(check.Projects) != 1 || check.Projects[0].Project != "alpha" || len(check.Projects[0].Values) != 16 {
		t.Fatalf("check = %+v", check)
	}
	for _, v := range check.Projects[0].Values {
		want := adminsettings.SourceDefaults
		if v.Role != "" {
			want = adminsettings.SourceBuiltIn
		}
		if v.Source != want {
			t.Errorf("%s %q source = %s, want %s", v.Name, v.Role, v.Source, want)
		}
	}
	requireUnchanged(t, path, written)

	broken := strings.NewReplacer(`"session_lease_seconds": 90`, `"session_lease_seconds": 0`,
		`"heartbeat_seconds"`, `"hartbeat_seconds"`).Replace(string(written.data))
	if broken == string(written.data) {
		t.Fatal("the fixture edit changed nothing")
	}
	maintenanceOK(t, adminsettings.Replace(root, []byte(broken)))
	_, refusal = settingsReply(t, "controller.settings.check", someFacts, root)
	if refusal == nil || refusal.Code != contract.CodeAdminSettingsInvalid || contract.ExitCode(refusal.Code) != 2 ||
		refusal.Command != "agent-bus controller settings check --root "+root {
		t.Fatalf("check of a broken file = %+v", refusal)
	}
	var got []string
	for _, failure := range refusal.Data.(map[string]any)["failures"].([]adminsettings.Failure) {
		got = append(got, failure.Pointer+" "+failure.Reason)
	}
	want := []string{"/defaults/hartbeat_seconds unknown_member", "/defaults/session_lease_seconds out_of_bounds"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("failures = %v, want %v", got, want)
	}
}

// Risk: a check run beside a live controller claims store findings it could
// not read, or a check answers "valid" about a file that is not there.
func TestSettingsCheckWithoutTheStoreAndWithoutTheFile(t *testing.T) {
	root := maintenanceRoot(t, identity.Families(), settingsHat, testOrigin)
	settingstest.Write(t, root, adminsettings.File{Hat: settingsHat, Projects: map[string]adminsettings.Project{"alpha": {}}})
	result, refusal := settingsReply(t, "controller.settings.check", noFacts, root)
	if check, _ := result.Data.(adminsettings.Check); refusal != nil || check.StoreChecks != "unchecked" || len(check.Projects) != 1 {
		t.Fatalf("check without the store = %+v, %v", result.Data, refusal)
	}

	maintenanceOK(t, os.Remove(adminsettings.Path(root)))
	_, refusal = settingsReply(t, "controller.settings.check", noFacts, root)
	want := map[string]any{"failures": []adminsettings.Failure{{Reason: adminsettings.ReasonUnreadable, Data: map[string]any{"path": platform.ToContractPath(adminsettings.Path(root))}}}}
	if refusal == nil || refusal.Code != contract.CodeAdminSettingsInvalid || !reflect.DeepEqual(refusal.Data, want) ||
		refusal.Command != "agent-bus controller settings init --root "+root {
		t.Fatalf("check without a file = %+v", refusal)
	}

	_, refusal = settingsReply(t, "controller.settings.check", noFacts, filepath.Join(root, "absent"))
	if refusal == nil || refusal.Code != contract.CodeRootNotFound {
		t.Fatalf("check of no root = %+v", refusal)
	}
}

// Risk: init replaces an admin's file, or writes defaults beside a store whose
// values still live in its records (FR-006). It creates the file only when it
// is absent and the store is at the format this binary runs; an existing file
// is its own conflict, with no pending restore named.
func TestSettingsInitCreatesOnlyAnAbsentFile(t *testing.T) {
	root := maintenanceRoot(t, identity.Families(), settingsHat, testOrigin)
	path := adminsettings.Path(root)
	shown := platform.ToContractPath(path) // An envelope states a path in the contract's spelling.
	before := snapshot(t, path)
	_, refusal := settingsReply(t, "controller.settings.init", nil, root)
	if refusal == nil || refusal.Code != contract.CodeStateConflict || !reflect.DeepEqual(refusal.Data, map[string]string{"path": shown}) {
		t.Fatalf("init over a file = %+v", refusal)
	}
	requireUnchanged(t, path, before)

	maintenanceOK(t, os.Remove(path))
	editApplyStoreMeta(t, root, func(meta *storage.Meta) { meta.FormatVersion = migrate.SettingsFormat - 1 })
	_, refusal = settingsReply(t, "controller.settings.init", nil, root)
	if refusal == nil || refusal.Code != contract.CodeMigrationRequired || refusal.Command != "agent-bus controller migrate --root "+root ||
		!reflect.DeepEqual(refusal.Data, map[string]any{"from_version": migrate.SettingsFormat - 1}) {
		t.Fatalf("init beside an old store = %+v", refusal)
	}
	requireMissing(t, path)

	// No migration helps a store newer than this binary: no command is offered.
	editApplyStoreMeta(t, root, func(meta *storage.Meta) { meta.FormatVersion = storage.CurrentFormat + 1 })
	_, refusal = settingsReply(t, "controller.settings.init", nil, root)
	if refusal == nil || refusal.Code != contract.CodeMigrationRequired || refusal.Command != "" {
		t.Fatalf("init beside a newer store = %+v", refusal)
	}
	requireMissing(t, path)

	editApplyStoreMeta(t, root, func(meta *storage.Meta) { meta.FormatVersion = storage.CurrentFormat })
	result, refusal := settingsReply(t, "controller.settings.init", nil, root)
	if refusal != nil {
		t.Fatalf("init = %v", refusal)
	}
	created := snapshot(t, path)
	want := adminsettings.Encode(adminsettings.Default(settingsHat))
	if !bytes.Equal(created.data, want) || !reflect.DeepEqual(result.Data, map[string]string{"path": shown, "sha256": releaseDigest(want)}) {
		t.Fatalf("init wrote %s and answered %v", created.data, result.Data)
	}
	requireOwners(t, path)
}

// Risk: the repair of a lost settings file goes in a circle. A store at the
// settings format or later, but below this binary's, already runs on the
// file: controller migrate names settings init, so init must write the file
// there and not send the admin back to the migration.
func TestSettingsInitRepairsAStoreTheMigrationWillNotWriteFor(t *testing.T) {
	if migrate.SettingsFormat == storage.CurrentFormat {
		t.Skip("no format between the settings format and the current one")
	}
	root := maintenanceRoot(t, migrate.Families(), settingsHat, testOrigin)
	path := adminsettings.Path(root)
	maintenanceOK(t, os.Remove(path))
	editApplyStoreMeta(t, root, func(meta *storage.Meta) { meta.FormatVersion = migrate.SettingsFormat })

	_, err := migrate.Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	refusal := assertReleaseRefusal(t, err, contract.CodeAdminSettingsMissing)
	if refusal.Command != "agent-bus controller settings init --root "+root {
		t.Fatalf("migrate without the file names %q", refusal.Command)
	}
	if _, refusal := settingsReply(t, "controller.settings.init", nil, root); refusal != nil {
		t.Fatalf("init beside a store at the settings format = %+v", refusal)
	}
	requireOwners(t, path)
	result, err := migrate.Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	if err != nil || result.ToVersion != storage.CurrentFormat || len(result.Steps) == 0 {
		t.Fatalf("migrate after init = %+v, %v", result, err)
	}
}

// Risk: init writes defaults beside a store whose format nobody established,
// because a running controller holds it (FR-006). The format is asked of the
// running controller: an older one is refused with the migrate command, no
// answer is busy, and a current one lets an admin whose running controller
// lost its file recreate it without a stop.
func TestSettingsInitBesideARunningController(t *testing.T) {
	root := shortMaintenanceRoot(t, identity.Families(), settingsHat, testOrigin)
	path := adminsettings.Path(root)
	maintenanceOK(t, os.Remove(path))
	unlock, err := storage.LockRoot(root)
	maintenanceOK(t, err)
	t.Cleanup(func() { _ = unlock() })
	live := func(format int) { useRootStatus(t, root, format) }

	live(migrate.SettingsFormat - 1)
	_, refusal := settingsReply(t, "controller.settings.init", nil, root)
	if refusal == nil || refusal.Code != contract.CodeMigrationRequired || refusal.Command != "agent-bus controller migrate --root "+root {
		t.Fatalf("init beside an old running store = %+v", refusal)
	}
	requireMissing(t, path)

	live(0)
	_, refusal = settingsReply(t, "controller.settings.init", nil, root)
	if want := adminsettings.Sequence("agent-bus controller stop --root "+root, "agent-bus controller settings init --root "+root); refusal == nil ||
		refusal.Code != contract.CodeBusy || refusal.Command != want {
		t.Fatalf("init with no answer about the format = %+v, want %q", refusal, want)
	}
	requireMissing(t, path)

	live(storage.CurrentFormat)
	if _, refusal = settingsReply(t, "controller.settings.init", nil, root); refusal != nil {
		t.Fatalf("init beside a current running store = %+v", refusal)
	}
	requireOwners(t, path)
}

// Risk: with a long root the repair command leaves next_step.command, and
// the envelope then loses it or fails its schema. Each local command that
// can print one is rendered with a root that pushes the command past 300
// characters: the command is whole in data.command and the envelope matches
// the command's schema. The envelope schema fixes the next-step text per
// code, so the text is the catalogue's.
func TestLongRepairCommandsPointAtDataCommand(t *testing.T) {
	root := maintenanceRoot(t, identity.Families(), settingsHat, testOrigin)
	long := filepath.Join(filepath.Dir(root), strings.Repeat("a", 300))
	refusalOf := func(err error) *contract.Refusal {
		t.Helper()
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) {
			t.Fatalf("no refusal: %v", err)
		}
		return refusal
	}
	migration := func() *contract.Refusal {
		return refusalOf(adminsettings.StoreFormat(storage.CurrentFormat-1, storage.CurrentFormat, long))
	}
	required := func() *contract.Refusal {
		_, err := adminsettings.Require(root, settingsHat, long)
		return refusalOf(err)
	}
	maintenanceOK(t, os.Remove(adminsettings.Path(root)))
	missing := required
	type rendered struct {
		pkg, operation string
		refusal        *contract.Refusal
	}
	cases := []rendered{
		// A run leaves a long migrate command out: its schema has no member for it.
		{"slice-1", "controller.run", missing()},
		{"slice-6", "controller.start", migration()}, {"slice-6", "controller.start", missing()},
		{"slice-5", "controller.settings.init", migration()},
	}
	maintenanceOK(t, adminsettings.Create(root, []byte(`{"schema_version":1,"hat":"example-hat","defaults":{"session_lease_seconds":0}}`)))
	cases = append(cases, rendered{"slice-1", "controller.run", required()}, rendered{"slice-6", "controller.start", required()},
		rendered{"slice-5", "controller.settings.check", required()})
	for _, tc := range cases {
		raw := contract.RefusalEnvelope(tc.operation, tc.refusal)
		var envelope struct {
			NextStep struct{ Command *string } `json:"next_step"`
			Data     struct{ Command string }
		}
		maintenanceOK(t, json.Unmarshal(raw, &envelope))
		name := tc.operation + " " + string(tc.refusal.Code)
		if envelope.NextStep.Command != nil || utf8.RuneCountInString(envelope.Data.Command) <= 300 || !strings.HasSuffix(envelope.Data.Command, long) {
			t.Errorf("%s: command %v, data.command %q", name, envelope.NextStep.Command, envelope.Data.Command)
		}
		pkg, findings := load.Load("../../docs/design/" + tc.pkg + "-contracts")
		if len(findings) != 0 {
			t.Fatalf("could not load the %s schemas", tc.pkg)
		}
		schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli." + tc.operation + ".response:1")
		maintenanceOK(t, err)
		doc, err := match.Decode(raw)
		maintenanceOK(t, err)
		if err := schema.Validate(doc); err != nil {
			t.Errorf("%s does not match its schema: %v", name, err)
		}
	}
}

// Risk: the migrate command a refusal prints is itself refused. The migrator
// takes no path that passes through a symlink, in any component, while start
// and settings init do. Given a root under a symlinked parent, on an older
// store, both name the resolved root.
func TestMigrateCommandNamesARootTheMigratorAccepts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink fixture")
	}
	want := func(root string) string { return "agent-bus controller migrate --root " + root }
	aliased := func(root string) string {
		t.Helper()
		alias := filepath.Join(t.TempDir(), "alias")
		maintenanceOK(t, os.Symlink(filepath.Dir(root), alias))
		given := filepath.Join(alias, filepath.Base(root))
		if _, err := platform.VerifiedPath(given); err == nil {
			t.Fatal("the migrator accepts the aliased spelling: the test premise is gone")
		}
		return given
	}

	root := maintenanceRoot(t, identity.Families(), settingsHat, testOrigin)
	maintenanceOK(t, os.Remove(adminsettings.Path(root)))
	editApplyStoreMeta(t, root, func(meta *storage.Meta) { meta.FormatVersion = migrate.SettingsFormat - 1 })
	_, refusal := settingsReply(t, "controller.settings.init", nil, aliased(root))
	if refusal == nil || refusal.Code != contract.CodeMigrationRequired || refusal.Command != want(root) {
		t.Errorf("settings init = %+v, want %q", refusal, want(root))
	}
	// The spelling the migrator accepts is kept as given.
	_, refusal = settingsReply(t, "controller.settings.init", nil, root)
	if refusal == nil || refusal.Command != want(root) {
		t.Errorf("settings init at the plain root = %+v", refusal)
	}

	f := newControllerFixture(t, true)
	editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) { meta.FormatVersion = storage.CurrentFormat - 1 })
	f.opts["root"] = aliased(f.bus)
	_, err := controllerStart(t.Context(), f.opts, nil)
	refusal = assertReleaseRefusal(t, err, contract.CodeMigrationRequired)
	if refusal.Command != want(f.bus) || len(f.mutations) != 0 {
		t.Errorf("controller start = %q, want %q; changed %v", refusal.Command, want(f.bus), f.mutations)
	}
}

// Risk: the root is given as "." and the stop-then-retry line, pasted in
// another folder, stops and starts some other bus root. The line names the
// root by its absolute path, without resolving a symlink.
func TestCommandRootIsAbsolute(t *testing.T) {
	// The temp folder is resolved, so the root has no symlink and no short
	// name and is a verified path. No folder is added below it: the line
	// holds the root twice and must stay within 300 characters.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	t.Chdir(dir)
	root, err := os.Getwd()
	maintenanceOK(t, err)
	if got := commandRoot(".", "/resolved"); got != root {
		t.Fatalf("commandRoot = %q, want %q", got, root)
	}
	if typed := root + string(filepath.Separator); commandRoot(typed, "/resolved") != typed {
		t.Fatalf("commandRoot(%q) = %q, want it as typed", typed, commandRoot(typed, "/resolved"))
	}
	want := adminsettings.Sequence(adminsettings.CommandLine("agent-bus", "controller", "stop", "--root", root),
		adminsettings.CommandLine("agent-bus", "controller", "settings", "init", "--root", root))
	if got := formatUnknown(commandRoot(".", "/resolved"), "", "controller", "settings", "init").Command; got != want {
		t.Fatalf("command = %q, want %q", got, want)
	}
}

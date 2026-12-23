package adminsettings

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func requireRefusal(t *testing.T, err error, code contract.Code) (*contract.Refusal, map[string]any) {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code {
		t.Fatalf("error = %v, want %s", err, code)
	}
	data, _ := refusal.Data.(map[string]any)
	return refusal, data
}

// Risk: a start runs on values the admin did not choose, or a refusal names a
// repair that does not work (FR-005, SC-005). A missing file names the command
// that creates it, an invalid one the command that checks it again.
func TestRequireRefusesAMissingOrInvalidFile(t *testing.T) {
	root := t.TempDir()
	bus, err := filepath.Abs("bus")
	if err != nil {
		t.Fatal(err)
	}
	_, err = Require(root, "example", "bus")
	refusal, data := requireRefusal(t, err, contract.CodeAdminSettingsMissing)
	if refusal.Command != "agent-bus controller settings init --root "+bus || data["path"] != platform.ToContractPath(Path(root)) {
		t.Errorf("missing file: command %q, data %v", refusal.Command, data)
	}

	if err := Replace(root, []byte(`{"schema_version":1,"hat":"example","defaults":{"session_lease_seconds":0,"heartbeat_seconds":0}}`)); err != nil {
		t.Fatal(err)
	}
	_, err = Require(root, "example", "bus")
	refusal, data = requireRefusal(t, err, contract.CodeAdminSettingsInvalid)
	if failures, _ := data["failures"].([]Failure); len(failures) != 2 || refusal.Command != "agent-bus controller settings check --root "+bus {
		t.Errorf("invalid file: command %q, data %v", refusal.Command, data)
	}

	if err := Replace(root, Encode(Default("example"))); err != nil {
		t.Fatal(err)
	}
	if settings, err := Require(root, "example", "bus"); err != nil || settings == nil {
		t.Fatalf("valid file: %v", err)
	}
}

// Risk: an editor replaces the file with a wider mode and the refusal sends
// the admin to edit members that are fine. The command narrows the mode, and
// the failure names the owner check, which no mode change repairs.
func TestRequireNamesTheModeRepair(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file mode")
	}
	root := t.TempDir()
	if err := Replace(root, Encode(Default("example"))); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(Path(root), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Require(root, "example", root)
	refusal, data := requireRefusal(t, err, contract.CodeAdminSettingsInvalid)
	failures, _ := data["failures"].([]Failure)
	if len(failures) != 1 || failures[0].Reason != ReasonUnsafeMode || !strings.Contains(failures[0].Data["expected"].(string), "owned by") {
		t.Fatalf("failures = %+v", failures)
	}
	if want := "chmod 600 " + Path(root); refusal.Command != want {
		t.Errorf("command = %q, want %q", refusal.Command, want)
	}
}

// Risk: a restored file belongs to another account and the refusal names
// chmod alone. The admin runs it, the owner stays wrong and the start stays
// refused. The command gives the file to the account that runs the check,
// then narrows its mode.
func TestRequireNamesTheOwnerRepair(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file owner")
	}
	root := t.TempDir()
	if err := Replace(root, Encode(Default("example"))); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(Path(root), 0644); err != nil { // Stands for the owner check failing.
		t.Fatal(err)
	}
	prior := ownedByCaller
	ownedByCaller = func(string) bool { return false }
	t.Cleanup(func() { ownedByCaller = prior })
	_, err := Require(root, "example", root)
	refusal, _ := requireRefusal(t, err, contract.CodeAdminSettingsInvalid)
	if want := "sudo chown " + strconv.Itoa(os.Getuid()) + " " + Path(root) + " && chmod 600 " + Path(root); refusal.Command != want {
		t.Errorf("command = %q, want %q", refusal.Command, want)
	}
}

// Risk: the root is given as "." and the printed command, pasted in another
// folder, acts on another bus root or on none. Each of the four controller
// commands names the root by its absolute path, and the access repair names
// the file by its.
func TestCommandsNameAnAbsoluteRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file mode")
	}
	t.Chdir(t.TempDir())
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	command := func(name string, err error, code contract.Code, want string) {
		t.Helper()
		if refusal, _ := requireRefusal(t, err, code); refusal.Command != want {
			t.Errorf("%s: command = %q, want %q", name, refusal.Command, want)
		}
	}
	_, err = Require(".", "example", ".")
	command("settings init", err, contract.CodeAdminSettingsMissing, "agent-bus controller settings init --root "+root)
	if err := Replace(".", []byte(`{"schema_version":1,"hat":"other"}`)); err != nil {
		t.Fatal(err)
	}
	_, err = Require(".", "example", ".")
	command("settings check", err, contract.CodeAdminSettingsInvalid, "agent-bus controller settings check --root "+root)
	command("migrate", StoreFormat(6, 7, "."), contract.CodeMigrationRequired, "agent-bus controller migrate --root "+root)
	command("restore", RestorePending(restoreRecord, "."), contract.CodeStateConflict,
		"agent-bus controller restore --root "+root+" --snapshot "+restoreName)
	// A root that already works from any folder stays exactly as typed.
	typed := root + "/./"
	command("typed root", StoreFormat(6, 7, typed), contract.CodeMigrationRequired, "agent-bus controller migrate --root "+typed)
	if err := os.Chmod(Path("."), 0644); err != nil {
		t.Fatal(err)
	}
	_, err = Require(".", "example", ".")
	command("access repair", err, contract.CodeAdminSettingsInvalid, "chmod 600 "+Path(root))
}

// Risk: a pasted repair command runs something else, or is cut off at the
// envelope's 300 characters. Arguments are quoted only where a shell needs
// it, and a long command moves whole into data.command.
func TestWithCommandQuotesAndCarriesLongCommands(t *testing.T) {
	for _, tc := range []struct {
		arg, posix, windows string
	}{
		{"/srv/bus-1/root", "/srv/bus-1/root", "/srv/bus-1/root"},
		{`C:\Users\example\bus`, `'C:\Users\example\bus'`, `C:\Users\example\bus`},
		{"/srv/my bus", "'/srv/my bus'", "'/srv/my bus'"},
		{"/srv/it's; rm -rf ~", `'/srv/it'\''s; rm -rf ~'`, "'/srv/it''s; rm -rf ~'"},
		{"$(id)", "'$(id)'", "'$(id)'"},
		{"", "''", "''"},
	} {
		if got := commandLine(false, "agent-bus", tc.arg); got != "agent-bus "+tc.posix {
			t.Errorf("posix %q = %q", tc.arg, got)
		}
		if got := commandLine(true, "agent-bus", tc.arg); got != "agent-bus "+tc.windows {
			t.Errorf("windows %q = %q", tc.arg, got)
		}
	}
	long := filepath.Join("/srv", strings.Repeat("a", 300))
	refusal := WithCommand(contract.Refuse(contract.CodeMigrationRequired).WithData(map[string]any{"from_version": 2}),
		CommandLine("agent-bus", "controller", "migrate", "--root", long))
	data := refusal.Data.(map[string]any)
	if refusal.Command != "" || data["command"] != "agent-bus controller migrate --root "+long || data["from_version"] != 2 {
		t.Errorf("long command: next step %q, data %v", refusal.Command, data)
	}
}

// Risk: a start names a migrate command that cannot run. The command is
// given only for a format the migrate command accepts.
func TestStoreFormatNamesTheMigrateCommandOnlyWhereItRuns(t *testing.T) {
	if err := StoreFormat(7, 7, "/srv/bus"); err != nil {
		t.Fatalf("the current format is refused: %v", err)
	}
	for _, tc := range []struct {
		format  any
		command string
	}{
		{1, "agent-bus controller migrate --root /srv/bus"},
		{6, "agent-bus controller migrate --root /srv/bus"},
		{0, ""}, {8, ""}, {"7", ""}, {nil, ""},
	} {
		var refusal *contract.Refusal
		if !errors.As(StoreFormat(tc.format, 7, "/srv/bus"), &refusal) || refusal.Code != contract.CodeMigrationRequired ||
			refusal.Command != tc.command || !reflect.DeepEqual(refusal.Data, map[string]any{"from_version": tc.format}) {
			t.Errorf("format %v = %+v, want command %q", tc.format, refusal, tc.command)
		}
	}
}

// Risk: the Windows repair leaves another account's explicit grant on the
// file, so the printed command does not clear the refusal. The file's rules
// are reset first, which drops every explicit grant; then inheritance is cut
// and the account that runs the command is granted alone. The text is pinned
// here; it has not been run on Windows.
func TestModeRepairText(t *testing.T) {
	for _, tc := range []struct {
		windows    bool
		path, want string
	}{
		{false, "/srv/bus/admin-settings.json", "chmod 600 /srv/bus/admin-settings.json"},
		{false, "/srv/my bus/admin-settings.json", "chmod 600 '/srv/my bus/admin-settings.json'"},
		{true, `C:\bus\admin-settings.json`, `icacls C:\bus\admin-settings.json /reset; ` +
			`icacls C:\bus\admin-settings.json /inheritance:r /grant:r "${env:USERNAME}:(F)"`},
		{true, `C:\my bus\admin-settings.json`, `icacls 'C:\my bus\admin-settings.json' /reset; ` +
			`icacls 'C:\my bus\admin-settings.json' /inheritance:r /grant:r "${env:USERNAME}:(F)"`},
	} {
		if got := modeRepair(tc.windows, tc.path); got != tc.want {
			t.Errorf("modeRepair(%v, %q) = %q, want %q", tc.windows, tc.path, got, tc.want)
		}
	}
}

// Risk: a two-step way out is printed as a line the admin's shell cannot
// run, or one that runs the second step after the first failed.
func TestSequenceJoinsCommandsForTheShell(t *testing.T) {
	if got := sequence(false, "a --root /srv/bus", "b --root /srv/bus"); got != "a --root /srv/bus && b --root /srv/bus" {
		t.Errorf("POSIX = %q", got)
	}
	if got := sequence(true, `a --root C:\bus`, `b --root C:\bus`); got != `a --root C:\bus; if ($?) { b --root C:\bus }` {
		t.Errorf("PowerShell = %q", got)
	}
}

// Risk: an admin whose restore was interrupted is told only that something
// conflicts, or is given a command that restores another snapshot or does not
// survive the shell (AD-7). The refusal of every blocked command names the one
// restore to run again: its root and its snapshot, quoted for the shell, in the
// next step or whole in data.command when the envelope cannot hold it.
func TestRestorePendingNamesTheExactRestoreCommand(t *testing.T) {
	const name = restoreName
	record := restoreRecord

	refusal, data := requireRefusal(t, RestorePending(record, "/srv/bus"), contract.CodeStateConflict)
	if want := "agent-bus controller restore --root /srv/bus --snapshot " + name; refusal.Command != want ||
		!reflect.DeepEqual(data, map[string]any{"pending": "restore"}) {
		t.Fatalf("command = %q, data = %v, want %q and only pending", refusal.Command, data, want)
	}
	refusal, _ = requireRefusal(t, RestorePending(record, "/srv/my bus"), contract.CodeStateConflict)
	if want := "agent-bus controller restore --root '/srv/my bus' --snapshot " + name; runtime.GOOS != "windows" && refusal.Command != want {
		t.Fatalf("command = %q, want %q", refusal.Command, want)
	}
	long := "/srv/" + strings.Repeat("r", 300)
	refusal, data = requireRefusal(t, RestorePending(record, long), contract.CodeStateConflict)
	if want := "agent-bus controller restore --root " + long + " --snapshot " + name; refusal.Command != "" || data["command"] != want || data["pending"] != "restore" {
		t.Fatalf("a long command must be whole in data.command, got %q and %v", refusal.Command, data)
	}
	// A record that is not exactly the closed shape names no command: nothing
	// is guessed from it, and the command stays blocked.
	for _, damaged := range [][]byte{nil, []byte("{"), []byte(strings.Replace(string(record), `"schema_version":1,`, `"schema_version":1,"extra":true,`, 1)),
		[]byte(strings.Replace(string(record), name, "../"+name, 1))} {
		requireRefusal(t, RestorePending(damaged, "/srv/bus"), contract.CodeInternalError)
	}
}

const restoreName = "store-f7-g12-0123456789ab.db"

// restoreRecord is a restore record of exactly the closed shape.
var restoreRecord = func() []byte {
	digest := strings.Repeat("ab", 32)
	return []byte(`{"schema_version":1,"snapshot":{"name":"` + restoreName + `","sha256":"` + digest + `","settings_sha256":null},` +
		`"original":{"store":null,"settings":null},` +
		`"stage":{"directory":"restore.stage-ABCDEFGHIJKLMNOPQRSTUVWXYZ","store_sha256":"` + digest + `","settings_sha256":"` + digest + `","bearer_sha256":"` + digest + `"},` +
		`"result":{"credentials_revoked":1,"registration_keys_revoked":0,"sessions_retired":2,"work_stalled":0,"alerts":0,"identity_epoch_fallback":false}}`)
}()

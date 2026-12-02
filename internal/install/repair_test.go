package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

func repairRoot(t *testing.T) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	root := filepath.Join(parent, "install")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(root))
	return root
}

func TestRepairSkipsRegisteredBus(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission preservation fixture uses POSIX mode bits")
	}
	root := repairRoot(t)
	bus := filepath.Join(root, "suite")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(bus))
	prefix := "agent-bus-test-repair-"
	t.Setenv("AGENT_BUS_TEST_UNIT_PREFIX", prefix)
	writeTestFile(t, filepath.Join(root, ".agent-bus-test-allocation"), prefix, 0600)
	unit, err := service.ResolveUnitName(root, bus)
	maintenanceOK(t, err)
	maintenanceOK(t, service.WriteRecord(root, service.Record{
		SchemaVersion: 1, Unit: unit, Manager: service.NoManager,
		BusRoot: platform.ToContractPath(bus), InstallRoot: platform.ToContractPath(root),
		Exec: filepath.Join(root, currentPointer, installedBinaryName()), RegisteredAt: contract.FormatTime(time.Now()),
	}))
	protected := cli.NewLocal(bus, filepath.Dir(root)).ProtectedPaths()
	for _, path := range []string{"store.db", "bearers.json", "endpoint.json"} {
		full := filepath.Join(bus, path)
		writeTestFile(t, full, "fixture", 0600)
		maintenanceOK(t, os.Chmod(full, 0644))
	}
	maintenanceOK(t, os.Chmod(bus, 0755))
	installFile := filepath.Join(root, "metadata")
	writeTestFile(t, installFile, "fixture", 0600)
	maintenanceOK(t, os.Chmod(installFile, 0644))
	var notes bytes.Buffer
	got, err := repair(root, protected, &notes)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK || !strings.Contains(notes.String(), bus) {
		t.Fatalf("repair code = %s, notes = %q", got.Code, &notes)
	}
	requireOwners(t, installFile)
	for name, want := range map[string]os.FileMode{
		bus: 0755, filepath.Join(bus, "store.db"): 0644,
		protected[3]: 0644, filepath.Join(bus, "endpoint.json"): 0644,
	} {
		info, err := os.Lstat(name)
		maintenanceOK(t, err)
		if info.Mode().Perm() != want {
			t.Fatalf("bus path %s has mode %o, want %o", name, info.Mode().Perm(), want)
		}
	}
}

func TestRepairSkipsUntrustedRegistration(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("writable registration fixture uses POSIX mode bits")
	}
	for _, name := range []string{"record", "units directory"} {
		t.Run(name, func(t *testing.T) {
			root := repairRoot(t)
			bus := filepath.Join(root, "suite")
			maintenanceOK(t, os.Mkdir(bus, 0755))
			unit, err := service.UnitName(service.DefaultPrefix, platform.ToContractPath(bus))
			maintenanceOK(t, err)
			raw, err := json.Marshal(service.Record{
				SchemaVersion: 1, Unit: unit, Manager: service.NoManager,
				BusRoot: platform.ToContractPath(bus), InstallRoot: platform.ToContractPath(root),
				Exec: filepath.Join(root, currentPointer, installedBinaryName()), RegisteredAt: contract.FormatTime(time.Now()),
			})
			maintenanceOK(t, err)
			units := filepath.Join(root, "units")
			maintenanceOK(t, platform.CreateOwnerOnlyDir(units))
			record := filepath.Join(units, unit+".json")
			writeTestFile(t, record, string(raw), 0600)
			untrusted := record
			if name == "record" {
				maintenanceOK(t, os.Chmod(record, 0666))
			} else {
				untrusted = units
				maintenanceOK(t, os.Chmod(units, 0770))
			}
			protected := cli.NewLocal(bus, filepath.Dir(root)).ProtectedPaths()
			var notes bytes.Buffer
			_, err = repair(root, protected, &notes)
			maintenanceOK(t, err)
			for _, path := range []string{bus, units, record} {
				requireOwners(t, path)
			}
			if !strings.Contains(notes.String(), "Skipped untrusted registration \""+untrusted+"\"") {
				t.Fatalf("missing untrusted registration note in %q", &notes)
			}
		})
	}
}

func TestRepairRegistrationCannotExcludeInstallTree(t *testing.T) {
	for _, name := range []string{"mismatched hash", "install root", "ancestor"} {
		t.Run(name, func(t *testing.T) {
			root := repairRoot(t)
			bus, namedBus := root, root
			switch name {
			case "mismatched hash":
				namedBus = filepath.Join(root, "suite")
			case "ancestor":
				bus, namedBus = filepath.Dir(root), filepath.Dir(root)
			}
			unit, err := service.UnitName(service.DefaultPrefix, platform.ToContractPath(namedBus))
			maintenanceOK(t, err)
			raw, err := json.Marshal(service.Record{
				SchemaVersion: 1, Unit: unit, Manager: service.NoManager,
				BusRoot: platform.ToContractPath(bus), InstallRoot: platform.ToContractPath(root),
				Exec: filepath.Join(root, currentPointer, installedBinaryName()), RegisteredAt: contract.FormatTime(time.Now()),
			})
			maintenanceOK(t, err)
			units := filepath.Join(root, "units")
			maintenanceOK(t, platform.CreateOwnerOnlyDir(units))
			record := filepath.Join(units, unit+".json")
			writeTestFile(t, record, string(raw), 0600)
			candidate := pruneFixtureInstaller(t, root, "eeeeeeeeeeee")
			protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
			var notes bytes.Buffer
			got, err := repair(root, protected, &notes)
			maintenanceOK(t, err)
			pruned := got.Data.(map[string]any)["pruned"].([]prunedEntry)
			if len(pruned) != 1 || pruned[0].Path != platform.ToContractPath(candidate) {
				t.Fatalf("repair pruned %+v, want %s", pruned, candidate)
			}
			if name == "mismatched hash" && !strings.Contains(notes.String(), filepath.Base(record)) {
				t.Fatalf("missing untrusted registration note in %q", &notes)
			}
		})
	}
}

func TestRepairReportsUnreadableRegistrationPath(t *testing.T) {
	root := repairRoot(t)
	unit, err := service.UnitName(service.DefaultPrefix, platform.ToContractPath(root))
	maintenanceOK(t, err)
	units := filepath.Join(root, "units")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(units))
	path := filepath.Join(units, unit+".json")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(path))
	protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
	_, err = repair(root, protected, io.Discard)
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeProtectedPathUnsafe ||
		refusal.Data.(map[string]any)["path"] != platform.ToContractPath(path) {
		t.Fatalf("repair returned %v, want unsafe path %s", err, path)
	}
}

func TestRepairUnsafeReportsCompletedChangeAndRetries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission correction fixture uses POSIX mode bits")
	}
	root := repairRoot(t)
	maintenanceOK(t, os.Chmod(root, 0755))
	candidate := pruneFixtureInstaller(t, root, "eeeeeeeeeeee")
	unsafe := filepath.Join(root, "unsafe")
	target := filepath.Join(filepath.Dir(root), "external")
	writeTestFile(t, target, "fixture", 0600)
	maintenanceOK(t, os.Symlink(target, unsafe))
	protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
	_, err := repair(root, protected, io.Discard)
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeProtectedPathUnsafe {
		t.Fatalf("unsafe repair returned %v", err)
	}
	data := refusal.Data.(map[string]any)
	changes := data["permissions"].([]repairEntry)
	if data["path"] != platform.ToContractPath(unsafe) || data["role"] != "install_root" ||
		len(changes) != 1 || changes[0] != (repairEntry{platform.ToContractPath(root), "install_root"}) {
		t.Fatalf("unexpected refusal data %+v", data)
	}
	requireOwners(t, root)
	requireOwners(t, candidate)
	maintenanceOK(t, os.Remove(unsafe))
	got, err := repair(root, protected, io.Discard)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK || len(got.Data.(map[string]any)["pruned"].([]prunedEntry)) != 1 {
		t.Fatalf("repair after removing the unsafe object = %+v", got)
	}
	got, err = repair(root, protected, io.Discard)
	maintenanceOK(t, err)
	if got.Code != contract.CodeUnchanged {
		t.Fatalf("repeated repair returned %s", got.Code)
	}
}

func TestRepairPointerDisagreementReportsPermissionAndSkipsPruning(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission correction fixture uses POSIX mode bits")
	}
	root := repairRoot(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	observed := pruneFixtureDir(t, root, "releases", "1.0.0-000000000000")
	declared := pruneFixtureDir(t, root, "releases", "1.1.0-aaaaaaaaaaaa")
	candidate := pruneFixtureInstaller(t, root, "eeeeeeeeeeee")
	maintenanceOK(t, platform.SwapPointer(root, currentPointer, filepath.Join("releases", filepath.Base(observed))))
	maintenanceOK(t, writePointerRecord(root, pointerRecord{
		SchemaVersion: 1, OperationID: stageTestOperation(t), UpdatedAt: time.Now().UTC(),
		Current: recordedRelease{
			releaseRef: releaseRef{filepath.Base(declared), strings.Repeat("a", 64)},
			Version:    "1.1.0", StoreFormat: 3,
		},
	}))
	maintenanceOK(t, os.Chmod(root, 0755))
	var out bytes.Buffer
	exit := cli.MainWithHandlers([]string{"install", "repair", "--install-root", root, "--json"}, nil, &out, io.Discard, Handlers())
	var reply struct {
		Code   contract.Code
		Status string
		Data   struct {
			Permissions []repairEntry
			Pruned      []prunedEntry
			Reason      string `json:"prune_skipped_reason"`
		}
	}
	maintenanceOK(t, json.Unmarshal(out.Bytes(), &reply))
	if exit != 0 || reply.Code != contract.CodeOK || reply.Status != "ok" ||
		len(reply.Data.Permissions) != 1 || reply.Data.Permissions[0] != (repairEntry{platform.ToContractPath(root), "install_root"}) ||
		reply.Data.Pruned == nil || len(reply.Data.Pruned) != 0 || !strings.Contains(reply.Data.Reason, "Run agent-bus install status for the same install root.") {
		t.Fatalf("repair exit = %d, output = %s", exit, &out)
	}
	for _, path := range []string{root, observed, declared, candidate} {
		requireOwners(t, path)
	}
	assertApplyPointer(t, root, filepath.Base(observed))
}

func TestRepairHealthyInstallDispatch(t *testing.T) {
	root := repairRoot(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	releases := filepath.Join(root, "releases")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(releases))
	id := "1.0.0-000000000000"
	maintenanceOK(t, platform.CreateOwnerOnlyDir(filepath.Join(releases, id)))
	maintenanceOK(t, platform.SwapPointer(root, currentPointer, filepath.Join("releases", id)))
	got, err := Handlers()["install.repair"](context.Background(), map[string]string{"install-root": root}, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeUnchanged {
		t.Fatalf("healthy install repair returned %s", got.Code)
	}
	var out bytes.Buffer
	exit := cli.MainWithHandlers([]string{"install", "repair", "--install-root", root, "--json"}, nil, &out, io.Discard, Handlers())
	if exit != 0 || !bytes.Contains(out.Bytes(), []byte(`"code":"unchanged"`)) {
		t.Fatalf("install repair exit = %d, output = %s", exit, &out)
	}
}

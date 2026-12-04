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
	maintenanceOK(t, writeJournal(root, closedJournalFixture(t, root)))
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
	got, err := repair(root, protected, io.Discard)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK {
		t.Fatalf("repair code = %s", got.Code)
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

func TestRepairRefusesWritableRegistrationAndFixesUnitsDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("writable registration fixture uses POSIX mode bits")
	}
	for _, name := range []string{"record", "units directory"} {
		t.Run(name, func(t *testing.T) {
			root := repairRoot(t)
			maintenanceOK(t, writeJournal(root, closedJournalFixture(t, root)))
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
			maintenanceOK(t, os.Chmod(units, 0770))
			if name == "record" {
				maintenanceOK(t, os.Chmod(record, 0666))
			}
			protected := cli.NewLocal(bus, filepath.Dir(root)).ProtectedPaths()
			var notes bytes.Buffer
			got, err := repair(root, protected, &notes)
			if name == "record" {
				assertRepairRefusedFile(t, err, record, raw, 0666)
				if !strings.Contains(notes.String(), "Skipped untrusted registration \""+record+"\"") {
					t.Fatalf("missing untrusted registration note in %q", &notes)
				}
			} else {
				maintenanceOK(t, err)
				if got.Code != contract.CodeOK {
					t.Fatalf("repair code = %s", got.Code)
				}
				assertStageFile(t, record, raw)
			}
			requireOwners(t, units)
		})
	}
}

func TestRepairRegistrationCannotExcludeInstallTree(t *testing.T) {
	for _, name := range []string{"mismatched hash", "install root", "ancestor"} {
		t.Run(name, func(t *testing.T) {
			root := repairRoot(t)
			maintenanceOK(t, writeJournal(root, closedJournalFixture(t, root)))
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
	maintenanceOK(t, writeJournal(root, closedJournalFixture(t, root)))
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
	maintenanceOK(t, writeJournal(root, closedJournalFixture(t, root)))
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

func TestRepairRefusesWritableJournalAndReportsOtherChanges(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("writable journal fixture uses POSIX mode bits")
	}
	root := repairRoot(t)
	entry := journalFixture(t, root)
	maintenanceOK(t, writeJournal(root, entry))
	path := filepath.Join(root, journalDir, entry.OperationID+".json")
	entry.Resume.Command = "modified recovery command"
	raw, err := json.Marshal(entry)
	maintenanceOK(t, err)
	maintenanceOK(t, os.Chmod(path, 0666))
	maintenanceOK(t, os.WriteFile(path, raw, 0666))
	metadata := filepath.Join(root, "metadata")
	writeTestFile(t, metadata, "fixture", 0600)
	maintenanceOK(t, os.Chmod(metadata, 0644))
	protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
	_, err = repair(root, protected, io.Discard)
	refusal := assertReleaseRefusal(t, err, contract.CodeProtectedPathUnsafe)
	data := refusal.Data.(map[string]any)
	changes := data["permissions"].([]repairEntry)
	if data["path"] != platform.ToContractPath(path) || len(changes) != 1 ||
		changes[0] != (repairEntry{platform.ToContractPath(metadata), "install_root"}) {
		t.Fatalf("unexpected refusal data %+v", data)
	}
	requireOwners(t, metadata)
	info, err := os.Lstat(path)
	maintenanceOK(t, err)
	if info.Mode().Perm() != 0666 {
		t.Fatalf("journal mode = %o, want 666", info.Mode().Perm())
	}
	assertStageFile(t, path, raw)
	priorLinger := readStatusLinger
	t.Cleanup(func() { readStatusLinger = priorLinger })
	readStatusLinger = func() (*service.LingerInfo, error) { return nil, nil }
	var out bytes.Buffer
	exit := cli.MainWithHandlers([]string{"install", "status", "--install-root", root, "--json"}, nil, &out, io.Discard, Handlers())
	if exit == 0 || !bytes.Contains(out.Bytes(), []byte(`"code":"internal_error"`)) || bytes.Contains(out.Bytes(), []byte(entry.Resume.Command)) {
		t.Fatalf("status trusted the writable journal: exit %d, output %s", exit, &out)
	}
}

func TestRepairRefusesWritableResumeInstaller(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("writable installer fixture uses POSIX mode bits")
	}
	opts, _ := approvedApply(t, "")
	root := opts["install-root"]
	pause := errors.New("interrupted after approval")
	useApplyCheckpoint(t, func(point string) error {
		if point == "after approved" {
			return pause
		}
		return nil
	})
	_, err := applyRelease(t.Context(), opts, nil)
	if !errors.Is(err, pause) {
		t.Fatalf("apply did not leave an open journal: %v", err)
	}
	entry, err := findOpenJournal(root)
	maintenanceOK(t, err)
	if entry == nil {
		t.Fatal("missing open journal")
	}
	path, err := platform.FromContractPath(entry.Resume.Executable)
	maintenanceOK(t, err)
	raw := []byte("modified installer")
	maintenanceOK(t, os.Chmod(path, 0660))
	maintenanceOK(t, os.WriteFile(path, raw, 0660))
	protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
	_, err = repair(root, protected, io.Discard)
	assertRepairRefusedFile(t, err, path, raw, 0660)
}

func TestRepairRefusesWritablePointerWithoutPruningRollback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("writable pointer fixture uses POSIX mode bits")
	}
	root := repairRoot(t)
	useApplyChild(t, applyFixtureChild)
	old, oldPlan := rollbackApplyOptions(t, root, "", "1.0.0", 3)
	applyFixture(t, old, contract.CodeOK)
	next, _ := rollbackApplyOptions(t, root, "", "1.1.0", 3)
	applyFixture(t, next, contract.CodeOK)
	pointer, err := readPointerRecord(root)
	maintenanceOK(t, err)
	rollbackJournal := filepath.Join(root, journalDir, pointer.OperationID+".json")
	before, err := os.ReadFile(rollbackJournal)
	maintenanceOK(t, err)
	for i := range 20 {
		entry := closedJournalFixture(t, root)
		entry.Steps[0].At = pointer.UpdatedAt.Add(time.Duration(i+1) * time.Hour)
		maintenanceOK(t, writeJournal(root, entry))
	}
	path := filepath.Join(root, pointerRecordFile)
	pointer.Previous = nil
	raw, err := json.Marshal(pointer)
	maintenanceOK(t, err)
	maintenanceOK(t, os.Chmod(path, 0666))
	maintenanceOK(t, os.WriteFile(path, raw, 0666))
	protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
	_, err = repair(root, protected, io.Discard)
	assertRepairRefusedFile(t, err, path, raw, 0666)
	requireOwners(t, filepath.Join(root, "releases", oldPlan.Release.ID))
	assertStageFile(t, rollbackJournal, before)
}

func assertRepairRefusedFile(t *testing.T, err error, path string, raw []byte, mode os.FileMode) {
	t.Helper()
	refusal := assertReleaseRefusal(t, err, contract.CodeProtectedPathUnsafe)
	if refusal.Data.(map[string]any)["path"] != platform.ToContractPath(path) {
		t.Fatalf("wrong unsafe path: %v", refusal.Data)
	}
	info, err := os.Lstat(path)
	maintenanceOK(t, err)
	if info.Mode().Perm() != mode {
		t.Fatalf("refused path mode = %o, want %o", info.Mode().Perm(), mode)
	}
	assertStageFile(t, path, raw)
}

func TestRepairRequiresInstallEvidence(t *testing.T) {
	for _, evidence := range []string{"invalid journal", "empty pointer record", "unrelated current pointer", "dangling current pointer"} {
		t.Run(evidence, func(t *testing.T) {
			root := repairRoot(t)
			var candidate string
			switch evidence {
			case "invalid journal":
				dir := filepath.Join(root, journalDir)
				maintenanceOK(t, platform.CreateOwnerOnlyDir(dir))
				candidate = filepath.Join(dir, stageTestOperation(t)+".json")
				writeTestFile(t, candidate, "unrelated data", 0600)
			case "empty pointer record":
				candidate = filepath.Join(root, pointerRecordFile)
				writeTestFile(t, candidate, "", 0600)
			case "unrelated current pointer":
				target := pruneFixtureDir(t, root, "releases", "dev")
				maintenanceOK(t, platform.SwapPointer(root, currentPointer, filepath.Join("releases", filepath.Base(target))))
				candidate = filepath.Join(root, currentPointer)
			case "dangling current pointer":
				if runtime.GOOS == "windows" {
					t.Skip("fixture requires a symlink with an uncleaned target")
				}
				_, _, release, _ := stageTestRelease(t)
				_, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
				maintenanceOK(t, err)
				candidate = filepath.Join(root, currentPointer)
				maintenanceOK(t, os.Symlink("releases/missing/../"+release.ID(), candidate))
			}
			path := filepath.Join(root, "build.sh")
			writeTestFile(t, path, "project script", 0700)
			if runtime.GOOS != "windows" {
				maintenanceOK(t, os.Chmod(root, 0755))
				maintenanceOK(t, os.Chmod(path, 0755))
			}
			before := map[string]os.FileInfo{}
			for _, name := range []string{root, path, candidate} {
				info, err := platform.CaptureIdentity(name)
				maintenanceOK(t, err)
				before[name] = info
			}
			protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
			_, err := repair(root, protected, io.Discard)
			assertReleaseRefusal(t, err, contract.CodeRootNotFound)
			for name, info := range before {
				after, err := platform.CaptureIdentity(name)
				maintenanceOK(t, err)
				if after.Mode() != info.Mode() || !os.SameFile(info, after) {
					t.Fatalf("repair changed %s", name)
				}
			}
			assertStageFile(t, path, []byte("project script"))
			assertRemoveAbsent(t, filepath.Join(root, "install.lock"))
		})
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
	_, _, release, _ := stageTestRelease(t)
	_, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
	maintenanceOK(t, err)
	maintenanceOK(t, platform.SwapPointer(root, currentPointer, filepath.Join("releases", release.ID())))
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

func TestRepairPhysicalReleaseAsSoleEvidence(t *testing.T) {
	for _, tc := range []string{"valid", "release ID mismatch", "altered bytes"} {
		t.Run(tc, func(t *testing.T) {
			root := repairRoot(t)
			_, _, release, binary := stageTestRelease(t)
			staged, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
			maintenanceOK(t, err)
			id := release.ID()
			switch tc {
			case "release ID mismatch":
				id = "9.9.9-" + release.ManifestSHA256[:12]
				alternate := filepath.Join(filepath.Dir(staged), id)
				maintenanceOK(t, os.Rename(staged, alternate))
				staged = alternate
			case "altered bytes":
				binary[0] ^= 1
				maintenanceOK(t, os.WriteFile(filepath.Join(staged, installedBinaryName()), binary, 0700))
			}
			maintenanceOK(t, platform.SwapPointer(root, currentPointer, filepath.Join("releases", id)))
			assertApplyPointer(t, root, id)
			target, err := platform.ReadPointer(filepath.Join(root, currentPointer))
			maintenanceOK(t, err)
			if !filepath.IsAbs(target) {
				target = filepath.Join(root, target)
			}
			physical, err := filepath.EvalSymlinks(target)
			maintenanceOK(t, err)
			if !service.SameRecordPath(physical, staged) {
				t.Fatalf("pointer resolved to %q, want %q", physical, staged)
			}
			assertRemoveAbsent(t, filepath.Join(root, pointerRecordFile))
			assertRemoveAbsent(t, filepath.Join(root, journalDir))
			protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
			_, err = repair(root, protected, io.Discard)
			if tc == "valid" {
				maintenanceOK(t, err)
			} else {
				assertReleaseRefusal(t, err, contract.CodeRootNotFound)
			}
		})
	}
}

func TestRepairSkipsDecodedInvalidJournals(t *testing.T) {
	for _, defect := range []string{"wrong filename", "invalid body"} {
		t.Run(defect, func(t *testing.T) {
			root := repairRoot(t)
			writeDecodedInvalidJournal(t, root, defect)
			if hasInstallEvidence(root) {
				t.Fatal("decoded invalid entry counted as evidence")
			}
			later := closedJournalFixture(t, root)
			later.OperationID = "o-ffffffffffffffffffffffffff"
			// Write the fixture directly because the writer rejects invalid history.
			raw, err := json.Marshal(later)
			maintenanceOK(t, err)
			maintenanceOK(t, platform.WriteAtomicStrict(filepath.Join(root, journalDir, later.OperationID+".json"), raw, 0600))
			if !hasInstallEvidence(root) {
				t.Fatal("repair did not continue to later valid evidence")
			}
		})
	}
}

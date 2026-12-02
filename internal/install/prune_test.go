package install

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func pruneFixtureDir(t *testing.T, root, parent, name string) string {
	t.Helper()
	inventory, err := platform.OpenPublicationDir(filepath.Join(root, parent))
	maintenanceOK(t, err)
	defer inventory.Close()
	path := filepath.Join(inventory.Name(), name)
	maintenanceOK(t, platform.CreateOwnerOnlyDir(path))
	return path
}

func pruneFixtureInstaller(t *testing.T, root, name string) string {
	t.Helper()
	path := pruneFixtureDir(t, root, "installer", name)
	writeTestFile(t, filepath.Join(path, installedBinaryName()), "installer fixture", 0700)
	return path
}

func openRemovalFixture(t *testing.T, root, bus, executable string, keep ...string) updateJournal {
	t.Helper()
	entry := journalFixture(t, root)
	entry.Operation = removeOperation
	scope, suites := installScope{Kind: "install"}, []journalSuite{}
	entry.Resume = resumeCommand{}
	if bus != "" {
		path := platform.ToContractPath(bus)
		scope = installScope{Kind: "suite", BusRoot: &path}
		suites = append(suites, journalSuite{BusRoot: path, State: "stopped"})
		entry.Resume = newResumeCommand(executable, []string{"install", "remove", "--install-root", root, "--root", bus})
	}
	kept := []removalTarget{}
	for _, path := range keep {
		kept = append(kept, removalTarget{Kind: "release", Path: platform.ToContractPath(path)})
	}
	raw, err := json.Marshal(map[string]any{
		"operation": removeOperation, "install_root": platform.ToContractPath(root), "scope": scope,
		"suites": suites, "remove": []removalTarget{}, "keep": kept,
	})
	maintenanceOK(t, err)
	entry.Plan = raw
	maintenanceOK(t, writeJournal(root, entry))
	return entry
}

func TestRepairPrunesHistoryAndRetainsRequestedRollback(t *testing.T) {
	root, bus := tempInstallRoot(t), applyStore(t, 3)
	journal := filepath.Join(root, journalDir)
	useApplyChild(t, applyFixtureChild)
	oldOptions, oldPlan := rollbackApplyOptions(t, root, "", "1.0.0", 3)
	applyFixture(t, oldOptions, contract.CodeOK)
	newOptions, newPlan := rollbackApplyOptions(t, root, "", "1.1.0", 3)
	applyFixture(t, newOptions, contract.CodeOK)
	previous, current := oldPlan.Release.ID, newPlan.Release.ID
	_, pointer, err := readInstallPointer(root)
	maintenanceOK(t, err)
	pointerPath := filepath.Join(root, pointerRecordFile)
	pointerBefore, err := readOwnerFile(pointerPath)
	maintenanceOK(t, err)
	var applied []*updateJournal
	maintenanceOK(t, walkJournalHistory(root, func(history journalHistory) error {
		applied = append(applied, history.Journal)
		return nil
	}))
	var firstApply, oldInstaller string
	for _, entry := range applied {
		for i := range entry.Steps {
			entry.Steps[i].At = time.Date(2020, 1, 1, 0, 0, i, 0, time.UTC)
		}
		maintenanceOK(t, writeJournal(root, *entry))
		if entry.OperationID == pointer.OperationID {
			oldInstaller, err = platform.FromContractPath(entry.Resume.Executable)
			maintenanceOK(t, err)
		} else {
			firstApply = filepath.Join(journal, entry.OperationID+".json")
		}
	}

	recent := make([]string, 0, 20)
	var old string
	for i := range 21 {
		entry := closedJournalFixture(t, root)
		entry.OperationID = fmt.Sprintf("o-%026d", 21-i)
		closedAt := time.Date(2021, 1, 1, 0, 0, i, 0, time.UTC)
		entry.Steps[0].At = closedAt.Add(-time.Second)
		entry.Steps = append(entry.Steps, journalStep{Name: "checked", At: closedAt, Outcome: "ok"})
		maintenanceOK(t, writeJournal(root, entry))
		path := filepath.Join(journal, entry.OperationID+".json")
		if i == 0 {
			old = path
		} else {
			recent = append(recent, path)
		}
	}
	resume := pruneFixtureInstaller(t, root, "111111111111")
	stale := pruneFixtureInstaller(t, root, "eeeeeeeeeeee")
	copyStage := pruneFixtureInstaller(t, root, ".copy-"+strings.Repeat("A", 26))
	unknown := pruneFixtureInstaller(t, root, "unknown")
	unrecognizedContents := pruneFixtureInstaller(t, root, "222222222222")
	writeTestFile(t, filepath.Join(unrecognizedContents, "keep.txt"), "data", 0600)
	openRelease := pruneFixtureDir(t, root, "releases", "2.0.0-111111111111")
	staleRelease := pruneFixtureDir(t, root, "releases", "2.1.0-111111111111")
	open := openRemovalFixture(t, root, bus, filepath.Join(resume, installedBinaryName()), openRelease)
	stage := pruneFixtureDir(t, root, "releases", ".staging-"+open.OperationID)
	failed := pruneFixtureDir(t, root, "releases", ".failed-"+open.OperationID)

	config := filepath.Join(filepath.Dir(root), "config")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(config))
	protected := cli.NewLocal(config, filepath.Dir(root)).ProtectedPaths()
	writeTestFile(t, protected[3], "credential fixture", 0600)
	outside := filepath.Join(newOptions["source"], releaseManifestName)
	sourceBefore, err := os.ReadFile(outside)
	maintenanceOK(t, err)
	storeBefore, err := readOwnerFile(filepath.Join(bus, maintenanceDB))
	maintenanceOK(t, err)
	wantPermissions := []repairEntry{}
	if runtime.GOOS != "windows" {
		maintenanceOK(t, os.Chmod(root, 0755))
		maintenanceOK(t, os.Chmod(protected[3], 0644))
		wantPermissions = append(wantPermissions, repairEntry{platform.ToContractPath(root), "install_root"},
			repairEntry{platform.ToContractPath(protected[3]), "credential_store"})
	}
	got, err := repair(root, protected, io.Discard)
	maintenanceOK(t, err)
	data := got.Data.(map[string]any)
	wantPruned := map[string]string{
		platform.ToContractPath(staleRelease): "release", platform.ToContractPath(stale): "installer",
		platform.ToContractPath(filepath.Dir(oldInstaller)): "installer", platform.ToContractPath(old): "journal",
		platform.ToContractPath(firstApply): "journal",
	}
	removed := data["pruned"].([]prunedEntry)
	if got.Code != contract.CodeOK || !reflect.DeepEqual(data["permissions"], wantPermissions) || len(removed) != len(wantPruned) {
		t.Fatalf("repair = %+v", got)
	}
	for _, entry := range removed {
		if wantPruned[entry.Path] != entry.Kind {
			t.Fatalf("unexpected deletion %+v", entry)
		}
		delete(wantPruned, entry.Path)
		path, err := platform.FromContractPath(entry.Path)
		maintenanceOK(t, err)
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("reported deletion of %s: %v", path, err)
		}
	}
	for _, path := range append(recent, filepath.Join(journal, pointer.OperationID+".json"),
		filepath.Join(journal, open.OperationID+".json"), filepath.Join(root, "releases", previous),
		filepath.Join(root, "releases", current), openRelease, stage, failed, resume, copyStage, unknown, unrecognizedContents) {
		_, err := os.Lstat(path)
		maintenanceOK(t, err)
	}
	requireOwners(t, root)
	requireOwners(t, protected[3])
	after, err := readOwnerFile(pointerPath)
	maintenanceOK(t, err)
	source, err := os.ReadFile(outside)
	maintenanceOK(t, err)
	store, err := readOwnerFile(filepath.Join(bus, maintenanceDB))
	maintenanceOK(t, err)
	if !bytes.Equal(pointerBefore, after) || !bytes.Equal(sourceBefore, source) || !bytes.Equal(storeBefore, store) {
		t.Fatal("repair changed pointer metadata, the outside source, or the store")
	}
	assertApplyPointer(t, root, current)
	got, err = repair(root, protected, io.Discard)
	maintenanceOK(t, err)
	data = got.Data.(map[string]any)
	if got.Code != contract.CodeUnchanged || len(data["permissions"].([]repairEntry)) != 0 ||
		len(data["pruned"].([]prunedEntry)) != 0 {
		t.Fatalf("repeated repair = %+v", got)
	}

	// WP08 exercises actual scoped removal replay before this rollback.
	ok := contract.CodeOK
	open.State, open.Result = "closed", &ok
	maintenanceOK(t, writeJournal(root, open))
	options, plan := approveRequestedRollback(t, root)
	if plan.From.ReleaseID != current || plan.To.ReleaseID != previous {
		t.Fatalf("wrong rollback plan %+v", plan)
	}
	got, err = rollbackRelease(t.Context(), options, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK {
		t.Fatalf("rollback after repair = %+v", got)
	}
	assertApplyPointer(t, root, previous)
}

func TestPruneRunningInstallerAndAbandonedCopy(t *testing.T) {
	root := repairRoot(t)
	running := pruneFixtureInstaller(t, root, "123456789abc")
	abandoned := pruneFixtureInstaller(t, root, ".copy-"+strings.Repeat("B", 26))
	got, err := pruneInstall(root, filepath.Join(running, installedBinaryName()), "", nil, nil, []string{
		filepath.Join("installer", filepath.Base(running)), filepath.Join("installer", filepath.Base(abandoned)),
	})
	maintenanceOK(t, err)
	if want := []prunedEntry{{platform.ToContractPath(abandoned), "installer"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("pruned = %+v, want %+v", got, want)
	}
	requireOwners(t, running)
	_, err = os.Lstat(filepath.Join(running, installedBinaryName()))
	maintenanceOK(t, err)
}

func TestRepairPreservesDoublePrefixedRelease(t *testing.T) {
	root := repairRoot(t)
	id := stageTestOperation(t)
	path := pruneFixtureDir(t, root, "releases", ".staging-.failed-"+id)
	file := filepath.Join(path, installedBinaryName())
	writeTestFile(t, file, "preserve me", 0700)
	candidate := pruneFixtureDir(t, root, "releases", ".staging-"+id)
	protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
	got, err := repair(root, protected, io.Discard)
	maintenanceOK(t, err)
	pruned := got.Data.(map[string]any)["pruned"]
	if want := []prunedEntry{{platform.ToContractPath(candidate), "release"}}; !reflect.DeepEqual(pruned, want) {
		t.Fatalf("pruned = %+v, want %+v", pruned, want)
	}
	content, err := os.ReadFile(file)
	maintenanceOK(t, err)
	if string(content) != "preserve me" {
		t.Fatalf("preserved file has contents %q", content)
	}
}

func TestRepairPruningDefersToWholeRemovalOrUnclassifiedHistory(t *testing.T) {
	for _, whole := range []bool{true, false} {
		t.Run(fmt.Sprintf("whole removal=%t", whole), func(t *testing.T) {
			root := repairRoot(t)
			candidate := pruneFixtureInstaller(t, root, "123456789abc")
			protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
			if whole {
				openRemovalFixture(t, root, "", "")
			} else {
				entry := closedJournalFixture(t, root)
				maintenanceOK(t, writeJournal(root, entry))
				writeTestFile(t, filepath.Join(root, journalDir, entry.OperationID+".json"), "unclassified", 0600)
			}
			got, err := repair(root, protected, io.Discard)
			if whole && (err != nil || got.Code != contract.CodeUnchanged) || !whole && err == nil {
				t.Fatalf("repair = %+v, %v", got, err)
			}
			requireOwners(t, candidate)
			_, err = os.Lstat(filepath.Join(candidate, installedBinaryName()))
			maintenanceOK(t, err)
		})
	}
}

func TestRepairRetainsOpenUpdateInputs(t *testing.T) {
	for _, operation := range []string{applyOperation, rollbackOperation} {
		t.Run(operation, func(t *testing.T) {
			root := repairRoot(t)
			from := pruneFixtureDir(t, root, "releases", "1.0.0-aaaaaaaaaaaa")
			to := pruneFixtureDir(t, root, "releases", "1.1.0-bbbbbbbbbbbb")
			source := pruneFixtureDir(t, root, "releases", "2.0.0-cccccccccccc")
			stale := pruneFixtureDir(t, root, "releases", "3.0.0-dddddddddddd")
			entry := journalFixture(t, root)
			entry.Operation = operation
			plan := map[string]any{
				"operation": operation, "from": releaseRef{ReleaseID: filepath.Base(from)},
			}
			if operation == applyOperation {
				plan["install_root"] = platform.ToContractPath(root)
				plan["release"] = planRelease{ID: filepath.Base(to), Source: source}
			} else {
				plan["to"] = releaseRef{ReleaseID: filepath.Base(to)}
				plan["snapshot"] = platform.ToContractPath(filepath.Join(source, "snapshot.db"))
			}
			raw, err := json.Marshal(plan)
			maintenanceOK(t, err)
			entry.Plan = raw
			maintenanceOK(t, writeJournal(root, entry))
			protected := cli.NewLocal(filepath.Join(filepath.Dir(root), "absent"), filepath.Dir(root)).ProtectedPaths()
			result, err := repair(root, protected, io.Discard)
			maintenanceOK(t, err)
			if got := result.Data.(map[string]any)["pruned"]; !reflect.DeepEqual(got, []prunedEntry{{platform.ToContractPath(stale), "release"}}) {
				t.Fatalf("pruned = %+v", got)
			}
			for _, path := range []string{from, to, source} {
				requireOwners(t, path)
			}
		})
	}
}

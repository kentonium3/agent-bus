package install

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func scopedRollbackFixture(t *testing.T) (*controllerFixture, string, string) {
	t.Helper()
	f := &controllerFixture{root: tempInstallRoot(t), bus: applyStore(t, 3)}
	f.endpoint(t)
	useApplyChild(t, applyFixtureChild)
	old, oldPlan := rollbackApplyOptions(t, f.root, f.bus, "1.0.0", 3)
	applyFixture(t, old, contract.CodeRestartRequired)
	current, currentPlan := rollbackApplyOptions(t, f.root, f.bus, "1.1.0", 3)
	applyFixture(t, current, contract.CodeRestartRequired)
	return f, oldPlan.Release.ID, currentPlan.Release.ID
}

func approveRequestedRollback(t *testing.T, root string) (map[string]string, rollbackPlan) {
	t.Helper()
	options := map[string]string{"install-root": root}
	_, err := rollbackRelease(t.Context(), options, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeApprovalRequired)
	raw, err := json.Marshal(refusal.Data)
	maintenanceOK(t, err)
	var data struct {
		Plan    rollbackPlan
		Choices []rollbackChoice
	}
	maintenanceOK(t, json.Unmarshal(raw, &data))
	options["approve"], options["yes"] = data.Choices[0].Digest, "true"
	return options, data.Plan
}

func TestRequestedRollbackServiceReplay(t *testing.T) {
	for _, tc := range []struct {
		point  string
		code   contract.Code
		reason string
	}{
		{"after controller stopped", contract.CodeOK, ""},
		{"after finalizing", contract.CodeRollbackUnverified, "store_written"},
		{"after controller_starting", contract.CodeOK, ""},
	} {
		t.Run(tc.point, func(t *testing.T) {
			f, oldID, currentID := scopedRollbackFixture(t)
			m := fakeUpdateManager(t, "systemd")
			f.name = recordUpdateUnit(t, m, f.root, f.bus, service.Active)
			f.holdStore(t)
			m.stop = func() error { f.releaseStore(); return nil }
			m.start = func() error { return f.startRun(t, serviceNextRun)(t.Context()) }
			maintenanceOK(t, writeServiceRun(f.bus, servicePriorRun))
			options, plan := approveRequestedRollback(t, f.root)
			if plan.Controller == nil || plan.Controller.Unit != f.name || plan.Controller.Manager != m.Name() {
				t.Fatal("approval did not bind the owned unit")
			}
			crash := errors.New("rollback checkpoint")
			useApplyCheckpoint(t, func(point string) error {
				if point == "after controller stopped" && tc.reason == "store_written" {
					editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) { meta.Hat = "other" })
				}
				if point == tc.point {
					return crash
				}
				return nil
			})
			_, err := rollbackRelease(t.Context(), options, nil)
			if !errors.Is(err, crash) {
				t.Fatalf("did not reach checkpoint: %v", err)
			}
			entry, err := findOpenJournal(f.root)
			maintenanceOK(t, err)
			if entry == nil || !slices.Equal(m.mutations, []string{"disable", "stop"}) {
				t.Fatal("checkpoint did not leave an open rollback with the unit stopped")
			}
			_, err = installStatus(t.Context(), options, nil)
			refusal := assertReleaseRefusal(t, err, contract.CodeUpdateIncomplete)
			status, err := json.Marshal(refusal.Data)
			maintenanceOK(t, err)
			var pending struct {
				Effects []string
				Resume  resumeCommand
			}
			maintenanceOK(t, json.Unmarshal(status, &pending))
			if !slices.Contains(pending.Effects, "controller") || !reflect.DeepEqual(pending.Resume, entry.Resume) ||
				!slices.Equal(pending.Resume.Argv, rollbackArgs(f.root, options["approve"])) {
				t.Fatal("status did not return the controller effect and the recorded resume command")
			}

			useApplyCheckpoint(t, func(string) error { return nil })
			storePath, recordPath := filepath.Join(f.bus, maintenanceDB), filepath.Join(f.root, pointerRecordFile)
			storeBefore, recordBefore := snapshot(t, storePath), snapshot(t, recordPath)
			result, err := rollbackRelease(t.Context(), options, nil)
			data := result.Data
			wantID := oldID
			if tc.code == contract.CodeOK {
				maintenanceOK(t, err)
				if result.Code != tc.code {
					t.Fatalf("rollback result = %s", result.Code)
				}
			} else {
				refusal := assertReleaseRefusal(t, err, tc.code)
				data = refusal.Data
				wantID = currentID
				if data.(map[string]any)["reason"] != tc.reason {
					t.Fatal("resume lost the terminal reason")
				}
				requireUnchanged(t, storePath, storeBefore)
				requireUnchanged(t, recordPath, recordBefore)
			}
			assertApplyPointer(t, f.root, wantID)
			raw, err := os.ReadFile(filepath.Join(f.root, journalDir, entry.OperationID+".json"))
			maintenanceOK(t, err)
			validateApplyDocument(t, "urn:agent-bus:contract:local.update-journal:1", raw)
			closed, err := readJournal(f.root, entry.OperationID)
			maintenanceOK(t, err)
			u := applySession{root: f.root, busRoot: f.bus, journal: closed}
			decision, starting := u.step("finalizing"), u.step("controller_starting")
			if closed.State != "closed" || closed.Result == nil || *closed.Result != tc.code ||
				decision == nil || decision.Code == nil || *decision.Code != tc.code || decision.Outcome != tc.reason ||
				starting == nil || starting.Outcome != "prior_run:"+servicePriorRun ||
				slices.Contains(closed.Effects, "controller") ||
				!slices.Equal(m.mutations, []string{"disable", "stop", "enable", "start"}) {
				t.Fatal("rollback did not close with the decision and one confirmed restart using the recorded baseline")
			}
			wantController := map[string]any{"code": contract.CodeOK, "command": u.controllerCommand()}
			if !reflect.DeepEqual(data.(map[string]any)["controller"], wantController) {
				t.Fatal("rollback did not report the confirmed restart")
			}
		})
	}
}

func TestRequestedRollbackStoreWrittenBeforeJournal(t *testing.T) {
	f, _, current := scopedRollbackFixture(t)
	options, _ := approveRequestedRollback(t, f.root)
	record, err := readPointerRecord(f.root)
	maintenanceOK(t, err)
	dir := filepath.Join(f.root, journalDir)
	maintenanceOK(t, os.Remove(filepath.Join(dir, record.OperationID+".json")))
	files := map[string]string{"root": f.bus, "install-root": f.root}
	before := rollbackLiveFiles(t, files)
	journals := directoryBytes(t, dir)
	_, err = Handlers()[rollbackOperation](t.Context(), options, nil)
	requireRefusal(t, err, contract.CodeRollbackUnverified, map[string]string{"reason": "store_written"})
	assertApplyPointer(t, f.root, current)
	if !reflect.DeepEqual(before, rollbackLiveFiles(t, files)) || !reflect.DeepEqual(journals, directoryBytes(t, dir)) {
		t.Fatal("early refusal changed the live files or journals")
	}
}

func TestRequestedRollbackReplaysPostStopStaleApproval(t *testing.T) {
	f, _, currentID := scopedRollbackFixture(t)
	m := fakeUpdateManager(t, "systemd")
	f.name = recordUpdateUnit(t, m, f.root, f.bus, service.Active)
	f.holdStore(t)
	m.stop = func() error { f.releaseStore(); return nil }
	m.start = func() error { return f.startRun(t, serviceNextRun)(t.Context()) }
	maintenanceOK(t, writeServiceRun(f.bus, servicePriorRun))
	options, plan := approveRequestedRollback(t, f.root)

	crash := errors.New("rollback checkpoint")
	useApplyCheckpoint(t, func(point string) error {
		if point == "after controller stopped" || point == "after finalizing" {
			return crash
		}
		return nil
	})
	if _, err := rollbackRelease(t.Context(), options, nil); !errors.Is(err, crash) {
		t.Fatalf("did not reach the stop checkpoint: %v", err)
	}
	entry, err := findOpenJournal(f.root)
	maintenanceOK(t, err)
	if entry == nil {
		t.Fatal("missing open rollback journal")
	}
	u := applySession{root: f.root, busRoot: f.bus, journal: entry}
	u.plan.Controller = plan.Controller
	if _, err := u.finish(t.Context(), terminalDecision{code: contract.CodeApprovalStale}); !errors.Is(err, crash) {
		t.Fatalf("did not reach the finalizing checkpoint: %v", err)
	}

	useApplyCheckpoint(t, func(string) error { return nil })
	_, err = rollbackRelease(t.Context(), options, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeApprovalStale)
	validateApplyDocument(t, "urn:agent-bus:contract:cli.install.rollback.response:1", contract.RefusalEnvelope(rollbackOperation, refusal))
	data := refusal.Data.(map[string]any)
	gotPlan := data["plan"].(rollbackPlan)
	choices := data["choices"].([]rollbackChoice)
	if !reflect.DeepEqual(gotPlan, plan) || len(choices) != 1 || choices[0].Digest != options["approve"] ||
		!reflect.DeepEqual(data["controller"], map[string]any{"code": contract.CodeOK, "command": u.controllerCommand()}) {
		t.Fatal("resume did not return the rollback approval choice and confirmed restart")
	}
	assertApplyPointer(t, f.root, currentID)
	closed, err := readJournal(f.root, entry.OperationID)
	maintenanceOK(t, err)
	if closed.State != "closed" || closed.Result == nil || *closed.Result != contract.CodeApprovalStale ||
		slices.Contains(closed.Effects, "controller") || !slices.Equal(m.mutations, []string{"disable", "stop", "enable", "start"}) {
		t.Fatal("rollback did not close with the stale decision and exactly one restart")
	}
}

func TestRequestedRollbackRetainsItsWriter(t *testing.T) {
	f, _, _ := scopedRollbackFixture(t)
	record, err := readPointerRecord(f.root)
	maintenanceOK(t, err)
	source, err := readJournal(f.root, record.OperationID)
	maintenanceOK(t, err)
	older := filepath.Join(t.TempDir(), installedBinaryName())
	maintenanceOK(t, os.WriteFile(older, []byte("older installer"), 0700))
	retainedOld, err := materializeInstaller(f.root, older)
	maintenanceOK(t, err)
	source.Resume = newResumeCommand(retainedOld, source.Resume.Argv)
	maintenanceOK(t, writeJournal(f.root, *source))
	options, _ := approveRequestedRollback(t, f.root)

	_, err = rollbackRelease(t.Context(), options, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeRestartRequired)
	record, err = readPointerRecord(f.root)
	maintenanceOK(t, err)
	entry, err := readJournal(f.root, record.OperationID)
	maintenanceOK(t, err)
	writer, err := retainInstaller(f.root)
	maintenanceOK(t, err)
	command := controllerStartCommand(writer, f.root, f.bus, runtime.GOOS == "windows")
	if entry.Resume.Executable == source.Resume.Executable ||
		!reflect.DeepEqual(entry.Resume, newResumeCommand(writer, rollbackArgs(f.root, options["approve"]))) ||
		refusal.Data.(map[string]any)["restart"].(map[string]string)["command"] != command ||
		refusal.Command != nextStepCommand(command) {
		t.Fatal("rollback recovery did not name its own retained installer")
	}
}

func TestRequestedRollbackControllerPreflight(t *testing.T) {
	for _, state := range []service.State{service.Absent, service.Unknown, service.Activating} {
		t.Run(string(state), func(t *testing.T) {
			f, oldID, currentID := scopedRollbackFixture(t)
			options, offline := approveRequestedRollback(t, f.root)
			m := fakeUpdateManager(t, "systemd")
			before, err := os.ReadDir(filepath.Join(f.root, journalDir))
			maintenanceOK(t, err)
			if state == service.Absent {
				f.holdStore(t)
				controllerManager = func(string, service.Runner) (service.Manager, error) {
					t.Error("manager called without a unit record")
					return m, nil
				}
			} else {
				f.name = recordUpdateUnit(t, m, f.root, f.bus, state)
			}
			_, err = rollbackRelease(t.Context(), options, nil)
			switch state {
			case service.Absent:
				refusal := assertReleaseRefusal(t, err, contract.CodeBusy)
				if refusal.Data.(map[string]string)["reason"] != "controller_running" {
					t.Fatal("held store without a unit record was not reported")
				}
			case service.Unknown:
				refusal := assertReleaseRefusal(t, err, contract.CodeServiceUnverified)
				if refusal.Data.(map[string]any)["action"] != "stop" {
					t.Fatal("unknown manager state did not report a stop refusal")
				}
			case service.Activating:
				assertReleaseRefusal(t, err, contract.CodeApprovalStale)
			}
			after, err := os.ReadDir(filepath.Join(f.root, journalDir))
			maintenanceOK(t, err)
			if len(after) != len(before) || len(m.mutations) != 0 || offline.Controller != nil {
				t.Fatal("controller preflight refusal changed the journal or manager")
			}
			assertApplyPointer(t, f.root, currentID)
			if state != service.Activating {
				return
			}
			options, _ = approveRequestedRollback(t, f.root)
			m.start = func() error { return f.startRun(t, serviceNextRun)(t.Context()) }
			useApplyCheckpoint(t, func(point string) error {
				if point == "before rolling_back" && (!slices.Equal(m.mutations, []string{"disable", "stop"}) ||
					m.states[f.name] != service.Inactive) {
					t.Fatal("activation was not quiesced before rollback intent")
				}
				return nil
			})
			result, err := rollbackRelease(t.Context(), options, nil)
			maintenanceOK(t, err)
			if result.Code != contract.CodeOK {
				t.Fatalf("rollback result = %s", result.Code)
			}
			assertApplyPointer(t, f.root, oldID)
		})
	}
}

func TestRequestedRollbackDefersToOpenApplyWithUnsyncedMigration(t *testing.T) {
	options, _, _ := rollbackFixture(t, 2, 3)
	root := options["install-root"]
	stop := errors.New("interrupted before the pointer record receives migration evidence")
	useApplyCheckpoint(t, func(point string) error {
		if point == "after migrated" {
			return stop
		}
		return nil
	})
	if _, err := applyRelease(t.Context(), options, nil); !errors.Is(err, stop) {
		t.Fatalf("apply did not stop after migration: %v", err)
	}
	entry, err := findOpenJournal(root)
	maintenanceOK(t, err)
	record, err := readPointerRecord(root)
	maintenanceOK(t, err)
	if entry == nil || entry.Migration == nil || record == nil || record.Current.Migration != nil {
		t.Fatal("fixture did not leave migration evidence only in the apply journal")
	}
	before := rollbackLiveFiles(t, options)
	_, err = Handlers()[rollbackOperation](t.Context(), map[string]string{"install-root": root}, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeUpdateIncomplete)
	want := incompleteUpdate(entry.OperationID, []string{"pointer", "store"}, entry.Resume)
	if !reflect.DeepEqual(refusal.Data, want.Data) || refusal.Command != want.Command {
		t.Fatalf("rollback did not return the open apply's recovery data: %+v", refusal.Data)
	}
	if !reflect.DeepEqual(before, rollbackLiveFiles(t, options)) {
		t.Fatal("rollback changed files while the apply owned recovery")
	}
}

func TestRequestedRollbackRestoresJournalSnapshot(t *testing.T) {
	for _, scenario := range []struct {
		name               string
		written, sameScope bool
	}{
		{name: "binary_previous"},
		{name: "post_migration_write", written: true},
		{name: "same_store", sameScope: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			root, bus := tempInstallRoot(t), applyStore(t, 2)
			var oldRoot string
			oldCode := contract.CodeOK
			if scenario.sameScope {
				oldRoot = bus
				oldCode = contract.CodeRestartRequired
			}
			old, oldPlan := rollbackApplyOptions(t, root, oldRoot, "1.0.0", 2)
			useApplyChild(t, func(ctx context.Context, executable string, args ...string) ([]byte, error) {
				if len(args) > 2 && args[2] == "--plan" {
					active, err := readCurrentRelease(root)
					if err != nil {
						return nil, err
					}
					if active == oldPlan.Release.ID {
						return []byte(`{"code":"unchanged","data":{"from_version":2,"to_version":2}}`), nil
					}
				}
				return applyFixtureChild(ctx, executable, args...)
			})
			applyFixture(t, old, oldCode)
			options, _ := rollbackApplyOptions(t, root, bus, "1.1.0", 3)
			applyFixture(t, options, contract.CodeRestartRequired)

			record, err := readPointerRecord(root)
			maintenanceOK(t, err)
			source, err := readJournal(root, record.OperationID)
			maintenanceOK(t, err)
			if source.Migration == nil || !source.Migration.canRestore() {
				t.Fatal("update journal has no verified snapshot digest")
			}
			handler := Handlers()[rollbackOperation]
			approval := map[string]string{"install-root": root}
			_, err = handler(t.Context(), approval, nil)
			refusal := assertReleaseRefusal(t, err, contract.CodeApprovalRequired)
			raw, err := json.Marshal(refusal.Data)
			maintenanceOK(t, err)
			var proposal struct {
				Plan    rollbackPlan
				Choices []rollbackChoice
			}
			maintenanceOK(t, json.Unmarshal(raw, &proposal))
			if proposal.Plan.Case != "b" || len(proposal.Choices) != 1 {
				t.Fatalf("wrong rollback proposal: %s", raw)
			}
			approval["approve"], approval["yes"] = proposal.Choices[0].Digest, "true"

			if scenario.written {
				editApplyStoreMeta(t, bus, func(meta *storage.Meta) { meta.Generation++ })
				writeRollbackCarry(t, bus, rollbackTestCarry)
				before := rollbackLiveFiles(t, options)
				dir := filepath.Join(root, journalDir)
				for range 2 {
					journals := directoryBytes(t, dir)
					_, err = handler(t.Context(), approval, nil)
					got := assertReleaseRefusal(t, err, contract.CodeRollbackUnverified)
					if !reflect.DeepEqual(got.Data, map[string]string{"reason": "store_written"}) {
						t.Fatalf("wrong refusal data: %+v", got.Data)
					}
					if !reflect.DeepEqual(before, rollbackLiveFiles(t, options)) {
						t.Fatal("refusal changed files outside the journal")
					}
					after := directoryBytes(t, dir)
					if len(after) != len(journals)+1 {
						t.Fatal("terminal refusal did not create exactly one journal")
					}
					for name, raw := range after {
						if prior, exists := journals[name]; exists {
							if !slices.Equal(prior, raw) {
								t.Fatal("terminal refusal modified a prior journal")
							}
							continue
						}
						entry, err := readJournal(root, strings.TrimSuffix(name, ".json"))
						maintenanceOK(t, err)
						if entry.Operation != rollbackOperation || entry.State != "closed" ||
							entry.Result == nil || *entry.Result != contract.CodeRollbackUnverified || len(entry.Effects) != 0 {
							t.Fatal("terminal refusal did not close the rollback journal without effects")
						}
					}
				}
				return
			}

			result, err := handler(t.Context(), approval, nil)
			assertReleaseRefusal(t, err, contract.CodeRestartRequired)
			if result.Code != contract.CodeRestartRequired {
				t.Fatalf("rollback result = %s", result.Code)
			}
			assertApplyPointer(t, root, oldPlan.Release.ID)
			restored, err := rollbackFileHash(bus, maintenanceDB)
			maintenanceOK(t, err)
			if restored != *source.Migration.SnapshotSHA256 {
				t.Fatalf("restored store digest = %s, snapshot digest = %s", restored, *source.Migration.SnapshotSHA256)
			}
		})
	}
}

func TestRequestedRollbackRejectsStoreOutsideUpdateScope(t *testing.T) {
	for _, scoped := range []bool{false, true} {
		t.Run(fmt.Sprintf("update_scoped=%t", scoped), func(t *testing.T) {
			root, originalStore := tempInstallRoot(t), applyStore(t, 2)
			old, _ := rollbackApplyOptions(t, root, originalStore, "1.0.0", 2)
			useApplyChild(t, func(ctx context.Context, executable string, args ...string) ([]byte, error) {
				if len(args) > 4 && args[2] == "--plan" && args[4] == originalStore {
					stamp, err := migrate.ReadStamp(originalStore)
					return fmt.Appendf(nil, `{"code":"unchanged","data":{"from_version":%d,"to_version":%d}}`, stamp.Format, stamp.Format), err
				}
				return applyFixtureChild(ctx, executable, args...)
			})
			applyFixture(t, old, contract.CodeRestartRequired)

			var updateStore string
			code := contract.CodeOK
			if scoped {
				updateStore = applyStore(t, 2)
				code = contract.CodeRestartRequired
			}
			update, plan := rollbackApplyOptions(t, root, updateStore, "1.1.0", 3)
			applyFixture(t, update, code)
			if !scoped {
				_, err := migrate.MigrateContext(t.Context(), originalStore, 3, filepath.Join(originalStore, "snapshots"))
				maintenanceOK(t, err)
			}
			approval := map[string]string{"install-root": root}
			_, err := rollbackRelease(t.Context(), approval, nil)
			refusal := assertReleaseRefusal(t, err, contract.CodeApprovalRequired)
			raw, err := json.Marshal(refusal.Data)
			maintenanceOK(t, err)
			var proposal struct{ Choices []rollbackChoice }
			maintenanceOK(t, json.Unmarshal(raw, &proposal))
			approval["approve"], approval["yes"] = proposal.Choices[0].Digest, "true"

			before, err := migrate.ReadStamp(originalStore)
			maintenanceOK(t, err)
			_, err = rollbackRelease(t.Context(), approval, nil)
			assertReleaseRefusal(t, err, contract.CodeRollbackUnverified)
			assertApplyPointer(t, root, plan.Release.ID)
			after, err := migrate.ReadStamp(originalStore)
			maintenanceOK(t, err)
			if after != before {
				t.Fatal("rollback changed the previous release's store")
			}
			if scoped {
				stamp, err := migrate.ReadStamp(updateStore)
				maintenanceOK(t, err)
				if stamp.Format != 3 {
					t.Fatal("rollback restored a snapshot for the wrong store")
				}
			}
			entry, err := findOpenJournal(root)
			maintenanceOK(t, err)
			if entry != nil {
				t.Fatal("refusal left an open journal")
			}
		})
	}
}

func TestRequestedRollbackBaselineApprovalDigests(t *testing.T) {
	plan := rollbackPlan{
		Operation: rollbackOperation, Case: "binary",
		From: releaseRef{"1.1.0-aaaaaaaaaaaa", strings.Repeat("a", 64)},
		To:   releaseRef{"1.0.0-bbbbbbbbbbbb", strings.Repeat("b", 64)},
	}
	for _, tc := range []struct {
		name       string
		controller *planController
		want       string
	}{
		{"without controller", nil, "4ee6bac8cb080f51bf0999eda0650a0f6bb618c622cc9f65c41153d8e3328c26"},
		{"with controller", &planController{Unit: "example.service", Manager: "systemd"}, "0786b1be77d611c8067827e9ffb958a37002f1becce870ebf84f5fe0b1fa405c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan.Controller = tc.controller
			got, err := plan.digest("/baseline/install")
			maintenanceOK(t, err)
			if got != tc.want {
				t.Fatalf("rollback digest = %s, want %s", got, tc.want)
			}
		})
	}
}

// Risk: a rollback that the store's generation already rules out stops a
// running controller first. With a settings edit on disk that controller
// cannot start again, though the refusal promises to change nothing.
func TestRequestedRollbackRefusesWrittenStoreBeforeStop(t *testing.T) {
	f := &controllerFixture{root: tempInstallRoot(t), bus: applyStore(t, 2)}
	f.endpoint(t)
	useApplyChild(t, applyFixtureChild)
	old, _ := rollbackApplyOptions(t, f.root, "", "1.0.0", 2)
	applyFixture(t, old, contract.CodeOK)
	options, plan := rollbackApplyOptions(t, f.root, f.bus, "1.1.0", 3)
	applyFixture(t, options, contract.CodeRestartRequired)
	record, err := readPointerRecord(f.root)
	maintenanceOK(t, err)
	after := *record.Current.Migration.GenerationAfter

	m := fakeUpdateManager(t, "systemd")
	f.name = recordUpdateUnit(t, m, f.root, f.bus, service.Active)
	f.holdStore(t)
	prior := probeRootStamp
	probeRootStamp = func(context.Context, string) (int, uint64, string, string, error) {
		return 3, after + 1, "example", "", nil // One message was sent since the migration.
	}
	t.Cleanup(func() { probeRootStamp = prior })

	approval, proposal := approveRequestedRollback(t, f.root)
	if proposal.Controller == nil {
		t.Fatal("approval did not bind the running controller")
	}
	// The store is held, and Windows cannot read a held lock file, so the
	// store and the pointer record are compared, not every file of the root.
	storePath, recordPath := filepath.Join(f.bus, maintenanceDB), filepath.Join(f.root, pointerRecordFile)
	storeBefore, recordBefore := snapshot(t, storePath), snapshot(t, recordPath)
	journals := directoryBytes(t, filepath.Join(f.root, journalDir))
	for range 2 {
		_, err = rollbackRelease(t.Context(), approval, nil)
		requireRefusal(t, err, contract.CodeRollbackUnverified, map[string]string{"reason": "store_written"})
		requireUnchanged(t, storePath, storeBefore)
		requireUnchanged(t, recordPath, recordBefore)
		if len(m.mutations) != 0 || !reflect.DeepEqual(journals, directoryBytes(t, filepath.Join(f.root, journalDir))) {
			t.Fatalf("refusal stopped the controller or left a journal: %v", m.mutations)
		}
	}
	assertApplyPointer(t, f.root, plan.Release.ID)
}

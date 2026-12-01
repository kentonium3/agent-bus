package install

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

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
				for range 2 {
					_, err = handler(t.Context(), approval, nil)
					got := assertReleaseRefusal(t, err, contract.CodeRollbackUnverified)
					if !reflect.DeepEqual(got.Data, map[string]string{"reason": "store_written"}) {
						t.Fatalf("wrong refusal data: %+v", got.Data)
					}
					if !reflect.DeepEqual(before, rollbackLiveFiles(t, options)) {
						t.Fatal("refusal changed files outside the journal")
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

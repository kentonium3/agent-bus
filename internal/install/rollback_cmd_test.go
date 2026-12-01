package install

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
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
	for _, written := range []bool{false, true} {
		t.Run(fmt.Sprintf("post_migration_write=%t", written), func(t *testing.T) {
			root, bus := tempInstallRoot(t), applyStore(t, 2)
			old, oldPlan := rollbackApplyOptions(t, root, "", "1.0.0", 2)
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
			applyFixture(t, old, contract.CodeOK)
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

			if written {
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

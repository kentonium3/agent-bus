package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func rollbackLiveFiles(t *testing.T, opts map[string]string) map[string]string {
	t.Helper()
	files := make(map[string]string)
	for _, root := range []string{opts["root"], opts["install-root"]} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if path == filepath.Join(root, journalDir) {
				return filepath.SkipDir
			}
			if path == filepath.Join(root, currentPointer) {
				target, err := platform.ReadPointer(path)
				files[path] = target
				return err
			}
			if !entry.IsDir() {
				raw, err := os.ReadFile(path)
				files[path] = releaseDigest(raw)
				return err
			}
			return nil
		})
		maintenanceOK(t, err)
	}
	return files
}

func TestRollbackStoreRefusesWithoutChangingLiveFiles(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		code         contract.Code
	}{
		{"post-migration write", "store_written", contract.CodeRollbackUnverified},
		{"wrong store at equal generation", "store_written", contract.CodeRollbackUnverified},
		{"previous release damaged", "", contract.CodePreviousReleaseIncomplete},
		{"same-prefix snapshot digest", "snapshot_unusable", contract.CodeRollbackUnverified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, plan, old := rollbackFixture(t, 2, 4)
			bus, root := opts["root"], opts["install-root"]
			stop := errors.New("interrupted after publishing migration evidence")
			useApplyCheckpoint(t, func(point string) error {
				if point == "after migrated" {
					return stop
				}
				return nil
			})
			_, err := applyRelease(t.Context(), opts, nil)
			if !errors.Is(err, stop) {
				t.Fatalf("apply did not reach checkpoint: %v", err)
			}
			useApplyCheckpoint(t, func(string) error { return nil })
			writeRollbackCarry(t, bus, rollbackTestCarry)
			record, err := readPointerRecord(root)
			maintenanceOK(t, err)

			switch tc.name {
			case "post-migration write":
				editApplyStoreMeta(t, bus, func(meta *storage.Meta) { meta.Generation++ })
			case "wrong store at equal generation":
				editApplyStoreMeta(t, bus, func(meta *storage.Meta) { meta.BusOrigin = "https://other.example.test" })
			case "previous release damaged":
				writeReleaseFixtureFile(t, filepath.Join(root, "releases", old, installedBinaryName()), []byte("damaged"))
			case "same-prefix snapshot digest":
				entry, err := readJournal(root, record.OperationID)
				maintenanceOK(t, err)
				proof := entry.Migration
				path, err := platform.FromContractPath(*proof.Snapshot)
				maintenanceOK(t, err)
				dir, name := filepath.Dir(path), filepath.Base(path)
				manifest, err := migrate.ReadManifest(dir, name)
				maintenanceOK(t, err)
				prefix := manifest.SHA256[:12]
				manifest.SHA256 = prefix + strings.Repeat("0", 52)
				if manifest.SHA256 == *proof.SnapshotSHA256 {
					manifest.SHA256 = prefix + strings.Repeat("1", 52)
				}
				raw, err := json.Marshal(manifest)
				maintenanceOK(t, err)
				maintenanceOK(t, platform.WriteAtomicStrict(path+".manifest.json", raw, 0600))
				_, err = migrate.ReadManifest(dir, name)
				maintenanceOK(t, err) // The substituted manifest still matches the filename.
			}
			before := rollbackLiveFiles(t, opts)
			for range 2 {
				entry, err := readJournal(root, record.OperationID)
				maintenanceOK(t, err)
				u := applySession{root: root, busRoot: bus, plan: plan, journal: entry}
				_, err = rollbackFailedApply(t.Context(), &u)
				got := assertReleaseRefusal(t, err, tc.code)
				if tc.reason != "" && got.Data.(map[string]any)["reason"] != tc.reason {
					t.Fatalf("rollback reason = %v, want %q", got.Data, tc.reason)
				}
				if !reflect.DeepEqual(before, rollbackLiveFiles(t, opts)) {
					t.Fatal("rollback refusal changed live files")
				}
			}
		})
	}
}

func TestRollbackRefusesSeparateMigrationAfterLostReply(t *testing.T) {
	opts, plan, _ := rollbackFixture(t, 1, 4)
	bus, root := opts["root"], opts["install-root"]
	child := runInstallChild
	useApplyChild(t, func(ctx context.Context, exe string, args ...string) ([]byte, error) {
		if args[2] == "--root" {
			return nil, killApplyMigrateChild(t, ctx, bus, 2)
		}
		return child(ctx, exe, args...)
	})
	stop := errors.New("migration reply lost")
	useApplyCheckpoint(t, func(point string) error {
		if point == "after migrate child" {
			return stop
		}
		return nil
	})
	_, err := applyRelease(t.Context(), opts, nil)
	if !errors.Is(err, stop) {
		t.Fatalf("apply did not reach lost-reply checkpoint: %v", err)
	}
	_, err = migrate.Migrate(bus, 3, filepath.Join(bus, "snapshots"))
	maintenanceOK(t, err)
	useApplyCheckpoint(t, func(string) error { return nil })
	writeRollbackCarry(t, bus, rollbackTestCarry)
	before := rollbackLiveFiles(t, opts)
	refusal := applyRollbackAttempt(t, opts, contract.CodeRollbackUnverified)
	if refusal.Data.(map[string]any)["reason"] != "store_written" || refusal.Command != "" {
		t.Fatalf("incorrect refusal: %+v", refusal)
	}
	assertApplyPointer(t, root, plan.Release.ID)
	if !reflect.DeepEqual(before, rollbackLiveFiles(t, opts)) {
		t.Fatal("ambiguous migration evidence changed live files")
	}
	record, err := readPointerRecord(root)
	maintenanceOK(t, err)
	entry, err := readJournal(root, record.OperationID)
	maintenanceOK(t, err)
	if entry.State != "closed" || entry.Migration.Evidence != evidenceAmbiguous {
		t.Fatal("ambiguous operation did not close with evidence")
	}
	effects := []string{"pointer", "store"}
	if entry.Result == nil || *entry.Result != contract.CodeRollbackUnverified || !slices.Equal(entry.Effects, effects) ||
		!reflect.DeepEqual(refusal.Data, map[string]any{
			"reason": "store_written", "operation_id": entry.OperationID, "effects": effects,
		}) {
		t.Fatal("automatic refusal did not report and persist the terminal outcome and remaining effects")
	}
}

func TestRollbackKeepsRootLockedThroughPutBackAndPointerRecord(t *testing.T) {
	opts, plan, old := rollbackFixture(t, 2, 4)
	bus, root := opts["root"], opts["install-root"]
	migrateHandler := ControllerMigrate(api.Migrate)
	restoreHandler := ControllerRestore(api.Families(), api.Reset)
	handlers := cli.Handlers{
		"controller.migrate": migrateHandler,
		"controller.restore": restoreHandler,
	}
	points := 0
	useApplyCheckpoint(t, func(point string) error {
		if point != "after put-back" && point != "after rollback pointer record" {
			return nil
		}
		points++
		target := plan.Release.ID
		if point == "after rollback pointer record" {
			target = old
		}
		assertApplyPointer(t, root, target)
		for _, args := range [][]string{
			{"controller", "migrate", "--root", bus, "--json"},
			{"controller", "restore", "--root", bus, "--snapshot", "example.db", "--confirm", strings.Repeat("0", 64), "--json"},
		} {
			var out bytes.Buffer
			exit := cli.MainWithHandlers(args, nil, &out, io.Discard, handlers)
			var envelope struct{ Code contract.Code }
			maintenanceOK(t, json.Unmarshal(out.Bytes(), &envelope))
			if exit != 2 || envelope.Code != contract.CodeBusy {
				t.Fatalf("controller %s at %q = %d/%s, want busy", args[1], point, exit, envelope.Code)
			}
		}
		return nil
	})
	applyRollbackAttempt(t, opts, contract.CodePostSwitchCheckFailed)
	if points != 2 {
		t.Fatalf("verified lock at %d rollback checkpoints, want two", points)
	}
}

func TestRollbackBusyIsResumable(t *testing.T) {
	opts, _, old := rollbackFixture(t, 2, 4)
	bus := opts["root"]
	var unlock func() error
	useApplyCheckpoint(t, func(point string) error {
		if point == "after rolling_back" {
			var err error
			unlock, err = storage.LockRoot(bus)
			return err
		}
		return nil
	})
	refusal := applyRollbackAttempt(t, opts, contract.CodeRollbackUnverified)
	data := refusal.Data.(map[string]any)
	if data["reason"] != "store_busy" || data["resume"].(resumeCommand).Command == "" {
		t.Fatalf("incorrect refusal: %v", data)
	}
	maintenanceOK(t, unlock())
	applyRollbackAttempt(t, opts, contract.CodePostSwitchCheckFailed)
	assertApplyPointer(t, opts["install-root"], old)
}

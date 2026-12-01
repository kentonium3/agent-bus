package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func tempInstallRoot(t *testing.T) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "install root")
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestInstallPointerRecordAndMigrationEvidence(t *testing.T) {
	root := tempInstallRoot(t)
	if record, err := readPointerRecord(root); record != nil || err != nil {
		t.Fatalf("initial record = %v, %v", record, err)
	}
	stamp := storeStamp{Format: 2, Generation: 5, Hat: "example", BusOrigin: "https://bus.example.test"}
	sha := strings.Repeat("a", 64)
	busRoot := platform.ToContractPath(filepath.Join(root, "bus"))
	migration := recordedMigration{
		PreStamp: stamp, TargetFormat: 3, IntentGeneration: 5, Evidence: evidenceAmbiguous,
	}
	record := pointerRecord{
		SchemaVersion: 1, OperationID: stageTestOperation(t), UpdatedAt: time.Now().UTC(),
		Current: recordedRelease{
			releaseRef: releaseRef{"1.1.0-aaaaaaaaaaaa", sha},
			Version:    "1.1.0", StoreFormat: 3, Root: &busRoot, Migration: &migration,
		},
	}

	check := func(wantRestore bool) {
		t.Helper()
		if err := writePointerRecord(root, record); err != nil {
			t.Fatal(err)
		}
		got, err := readPointerRecord(root)
		if err != nil {
			t.Fatal(err)
		}
		if got.Current.Migration.Evidence != migration.Evidence || got.Current.Migration.canRestore() != wantRestore {
			t.Fatalf("unexpected migration evidence: %+v", got.Current.Migration)
		}
	}
	check(false)
	snapshot, generation := "snapshot.db", uint64(6)
	migration.Evidence = evidenceChain
	migration.Snapshot, migration.SnapshotSHA256, migration.GenerationAfter = &snapshot, &sha, &generation
	check(true)

	migration.GenerationAfter = nil
	if err := writePointerRecord(root, record); err != os.ErrInvalid {
		t.Fatalf("incomplete chain write = %v", err)
	}
}

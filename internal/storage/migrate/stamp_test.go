package migrate

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestReadStampAndLockedEvidenceAcrossMigrationSteps(t *testing.T) {
	check := func(root string, want Stamp, snapshots []string) {
		t.Helper()
		stamp, err := ReadStamp(root)
		must(t, err)
		if stamp != want {
			t.Fatalf("stamp = %+v, want %+v", stamp, want)
		}
		locked, err := storage.LockRootForEvidence(root)
		must(t, err)
		defer func() { must(t, locked.Unlock()) }()
		if _, err := ReadStamp(root); !errors.Is(err, ErrServerRunning) {
			t.Fatalf("shared stamp under an exclusive lock returned %v, want busy", err)
		}
		evidence, err := locked.Evidence()
		must(t, err)
		got := Stamp{Format: evidence.Format, Generation: evidence.Generation, Hat: evidence.Hat, BusOrigin: evidence.BusOrigin}
		if got != want || len(evidence.Rows) != len(snapshots) {
			t.Fatalf("locked stamp = %+v with %d rows, want %+v with %d rows", got, len(evidence.Rows), want, len(snapshots))
		}
		for i, row := range evidence.Rows {
			if row.FromVersion != i+1 || row.ToVersion != i+2 || row.Snapshot != snapshots[i] ||
				row.GenerationBefore != uint64(i+1) || row.GenerationAfter != uint64(i+2) {
				t.Fatalf("unexpected migration evidence at row %d", i)
			}
		}
	}

	want := Stamp{Format: 2, Generation: 1, Hat: "example", BusOrigin: "https://bus.example.test"}
	check(format2Fixture(t, nil), want, nil)
	root := format1Fixture(t, nil)
	first, err := Migrate(root, 2, filepath.Join(root, "snapshots"))
	must(t, err)
	want.Generation = 2
	check(root, want, []string{*first.Snapshot})
	second, err := Migrate(root, 3, filepath.Join(root, "snapshots"))
	must(t, err)
	want.Format, want.Generation = 3, 3
	check(root, want, []string{*first.Snapshot, *second.Snapshot})
}

package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

func applyStore(t *testing.T, format int) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	root := filepath.Join(parent, "store")
	createApplyStore(t, root, format)
	return root
}

func createApplyStore(t *testing.T, root string, format int) {
	t.Helper()
	maintenanceOK(t, platform.CreateOwnerOnlyDir(root))
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, migrate.Families(), nil)
	maintenanceOK(t, err)
	maintenanceOK(t, store.Close())
	if format != storage.CurrentFormat {
		editApplyStoreMeta(t, root, func(meta *storage.Meta) {
			meta.FormatVersion, meta.IdentityEpoch = format, 0
		})
	}
}

func editApplyStoreMeta(t *testing.T, root string, edit func(*storage.Meta)) {
	t.Helper()
	store, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, store.Close()) }()
	rows, err := store.Scan("storage", "meta")
	maintenanceOK(t, err)
	if len(rows) != 1 {
		t.Fatalf("metadata rows = %d, want one", len(rows))
	}
	var meta storage.Meta
	maintenanceOK(t, json.Unmarshal(rows[0].Raw, &meta))
	edit(&meta)
	raw, err := json.Marshal(meta)
	maintenanceOK(t, err)
	maintenanceOK(t, store.Put("storage", "meta", rows[0].Key, raw))
}

func readApplyEvidence(t *testing.T, root string) storage.Evidence {
	t.Helper()
	lock, err := storage.LockRootForEvidence(root)
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, lock.Unlock()) }()
	seen, err := lock.Evidence()
	maintenanceOK(t, err)
	return seen
}

func assertApplyChain(t *testing.T, proof *recordedMigration, seen storage.Evidence, root string, firstGeneration uint64) {
	t.Helper()
	first := seen.Rows[0]
	for _, row := range seen.Rows[1:] {
		if row.GenerationBefore < first.GenerationBefore {
			first = row
		}
	}
	manifest, err := migrate.ReadManifest(filepath.Join(root, "snapshots"), filepath.Base(first.Snapshot))
	maintenanceOK(t, err)
	if first.GenerationBefore != firstGeneration || proof.Evidence != evidenceChain ||
		dereference(proof.Snapshot) != platform.ToContractPath(first.Snapshot) ||
		dereference(proof.SnapshotSHA256) != manifest.SHA256 ||
		proof.GenerationAfter == nil || *proof.GenerationAfter != firstGeneration+uint64(len(seen.Rows)) {
		t.Fatalf("migration proof = %+v, first generation = %d, want %d", proof, first.GenerationBefore, firstGeneration)
	}
}

func TestApplyCaptureSingleChainInGenerationOrder(t *testing.T) {
	root := applyStore(t, 1)
	pre := stampOf(readApplyEvidence(t, root))
	_, err := migrate.Migrate(root, 3, filepath.Join(root, "snapshots"))
	maintenanceOK(t, err)
	seen := readApplyEvidence(t, root)
	if len(seen.Rows) != 2 {
		t.Fatalf("migration rows = %d, want two", len(seen.Rows))
	}
	if seen.Rows[0].GenerationBefore < seen.Rows[1].GenerationBefore {
		slices.Reverse(seen.Rows)
	}
	// A later ordinary store write does not raise the rollback ceiling.
	seen.Generation++
	proof := captureMigration(pre, 3, seen, root)
	assertApplyChain(t, &proof, seen, root, pre.Generation)
	for _, tc := range []struct {
		name string
		edit func(*storage.Evidence)
	}{
		{"broken link", func(seen *storage.Evidence) { seen.Rows[0].GenerationBefore++ }},
		{"different snapshots", func(seen *storage.Evidence) { seen.Rows[0].Snapshot += ".other" }},
		{"extra row", func(seen *storage.Evidence) { seen.Rows = append(seen.Rows, seen.Rows[0]) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			broken := seen
			broken.Rows = slices.Clone(seen.Rows)
			if tc.edit(&broken); captureMigration(pre, 3, broken, root) != ambiguousMigration(pre, 3) {
				t.Fatal("invalid chain did not return ambiguous evidence")
			}
		})
	}
	path := seen.Rows[0].Snapshot + ".manifest.json"
	raw, err := os.ReadFile(path)
	maintenanceOK(t, err)
	digest := *proof.SnapshotSHA256
	replacement := []byte("0")
	if digest[0] == '0' {
		replacement = []byte("1")
	}
	raw = bytes.Replace(raw, []byte(digest), append(replacement, digest[1:]...), 1)
	writeReleaseFixtureFile(t, path, raw)
	if captureMigration(pre, 3, seen, root) != ambiguousMigration(pre, 3) {
		t.Fatal("manifest digest disagrees with the snapshot name but was accepted")
	}
}

func TestApplyCheckInstalledBinary(t *testing.T) {
	const executable = "example-agent-bus"
	root := applyStore(t, 3)
	childErr := errors.New("child failed")
	for _, tc := range []struct {
		name, root        string
		format            int
		reports           []string
		reply             string
		childErr, wantErr error
	}{
		{"binary help", "", 3, []string{"--help"}, "", nil, nil},
		{"binary help failure", "", 3, []string{"--help"}, "", childErr, childErr},
		{"strict open then plan", root, 3, []string{"--journal", "--plan"}, `{"code":"unchanged","data":{"from_version":3,"to_version":3}}`, nil, nil},
		{"wrong store format", root, 2, nil, "", nil, os.ErrInvalid},
		{"journal busy", root, 3, []string{"--journal"}, `{"code":"busy"}`, childErr, storage.ErrServerRunning},
		{"journal failure", root, 3, []string{"--journal"}, "", childErr, childErr},
		{"wrong plan format", root, 3, []string{"--journal", "--plan"}, `{"code":"unchanged","data":{"from_version":2,"to_version":3}}`, nil, os.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reports []string
			useApplyChild(t, func(ctx context.Context, exe string, args ...string) ([]byte, error) {
				deadline, ok := ctx.Deadline()
				if exe != executable || !ok || time.Until(deadline) <= 0 || time.Until(deadline) > 60*time.Second {
					t.Fatalf("incorrect health child executable or deadline: %q, %v", exe, deadline)
				}
				report := "--help"
				wantArgs := []string{report}
				if tc.root != "" {
					report = args[2]
					wantArgs = []string{"controller", "migrate", report, "--root", tc.root, "--json"}
				}
				if !slices.Equal(args, wantArgs) {
					t.Fatalf("health child arguments = %v, want %v", args, wantArgs)
				}
				reports = append(reports, report)
				if report == "--journal" && len(tc.reports) == 2 {
					return []byte(`{"code":"ok"}`), nil
				}
				return []byte(tc.reply), tc.childErr
			})
			err := checkInstalledBinary(t.Context(), executable, tc.root, tc.format)
			if !errors.Is(err, tc.wantErr) || !slices.Equal(reports, tc.reports) {
				t.Fatalf("health error = %v, calls = %v, want %v, %v", err, reports, tc.wantErr, tc.reports)
			}
		})
	}
}

func TestApplyWaitsForBusyStoreAfterChild(t *testing.T) {
	root := applyStore(t, 2)
	options, _ := approvedApply(t, root)
	if storeEvidenceTimeout != 30*time.Second {
		t.Fatalf("default evidence timeout = %s, want 30s", storeEvidenceTimeout)
	}
	prior := storeEvidenceTimeout
	storeEvidenceTimeout = 125 * time.Millisecond
	t.Cleanup(func() { storeEvidenceTimeout = prior })
	var unlock func() error
	t.Cleanup(func() {
		if unlock != nil {
			maintenanceOK(t, unlock())
		}
	})
	var started time.Time
	useApplyChild(t, func(_ context.Context, _ string, args ...string) ([]byte, error) {
		if args[2] != "--root" {
			t.Fatalf("unexpected health child before migration: %v", args)
		}
		var err error
		unlock, err = storage.LockRoot(root)
		maintenanceOK(t, err)
		started = time.Now()
		return []byte(`{"code":"busy"}`), errors.New("child refused")
	})
	_, err := applyRelease(t.Context(), options, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeRollbackUnverified)
	if started.IsZero() || time.Since(started) < storeEvidenceTimeout || refusal.Data.(map[string]any)["reason"] != "store_busy" {
		t.Fatalf("expected store_busy after waiting for the store, got %v", refusal.Data)
	}
	entry, err := findOpenJournal(options["install-root"])
	maintenanceOK(t, err)
	if entry == nil || !slices.ContainsFunc(entry.Steps, func(step journalStep) bool { return step.Name == "migrating" }) {
		t.Fatal("busy migration did not leave a resumable intent")
	}
	maintenanceOK(t, unlock())
	unlock = nil
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, options, contract.CodeRestartRequired)
}

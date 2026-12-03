package install

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestRepairSwapEntry(t *testing.T) {
	repairSwapArms(t, func(t *testing.T, swap bool) {
		root := repairRoot(t)
		writeRepairSwapEvidence(t, root)
		path, twin := filepath.Join(root, "metadata"), filepath.Join(filepath.Dir(root), "twin")
		for _, name := range []string{path, twin} {
			writeTestFile(t, name, "repair fixture", 0600)
			widenRepairSwapDACL(t, name)
		}
		assertRepairSwapDACL(t, root, path, twin, repairEntryCaptured, swap)
	})
}

func TestRepairSwapEvidence(t *testing.T) {
	repairSwapArms(t, func(t *testing.T, swap bool) {
		root, twinRoot := repairSwapRoots(t)
		path, twin := filepath.Join(root, pointerRecordFile), filepath.Join(twinRoot, pointerRecordFile)
		original, replacement := repairSwapTwins(t, path, twin)
		_, err := decodePointerRecord(original.contents)
		maintenanceOK(t, err)
		useRepairSwapHook(t, repairEvidenceCaptured, path, twin, original, replacement, swap)

		raw, err := readRepairEvidence(path)
		if swap {
			if !errors.Is(err, os.ErrPermission) || raw != nil {
				t.Fatalf("replacement evidence read returned %d bytes, err = %v, want no bytes and permission refusal", len(raw), err)
			}
		} else if err != nil || !bytes.Equal(raw, original.contents) {
			t.Fatalf("original evidence read returned %d bytes, err = %v, want %d original bytes", len(raw), err, len(original.contents))
		}
	})
}

func TestRepairSwapAcceptedRoot(t *testing.T) {
	repairSwapArms(t, func(t *testing.T, swap bool) {
		root, twin := repairSwapRoots(t)
		repairSwapTwins(t, filepath.Join(root, pointerRecordFile), filepath.Join(twin, pointerRecordFile))
		for _, dir := range []string{root, twin} {
			entries, err := os.ReadDir(dir)
			maintenanceOK(t, err)
			if len(entries) != 1 || entries[0].Name() != pointerRecordFile {
				t.Fatal("root fixture must contain only the matching pointer record")
			}
			if !hasInstallEvidence(dir) {
				t.Fatal("root fixture needs independently valid evidence")
			}
			widenRepairSwapDACL(t, dir)
		}
		assertRepairSwapDACL(t, root, root, twin, repairRootAccepted, swap)
	})
}

func repairSwapArms(t *testing.T, run func(*testing.T, bool)) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("requires Windows file identities and DACLs")
	}
	t.Run("control", func(t *testing.T) { run(t, false) })
	t.Run("swap", func(t *testing.T) { run(t, true) })
}

func repairSwapRoots(t *testing.T) (root, twin string) {
	t.Helper()
	root = repairRoot(t)
	twin = root + "-twin"
	maintenanceOK(t, platform.CreateOwnerOnlyDir(twin))
	writeRepairSwapEvidence(t, root, twin)
	return root, twin
}

func writeRepairSwapEvidence(t *testing.T, roots ...string) {
	t.Helper()
	version, sha := "1.1.0", strings.Repeat("a", 64)
	record := pointerRecord{
		SchemaVersion: 1, OperationID: stageTestOperation(t), UpdatedAt: time.Now().UTC(),
		Current: recordedRelease{
			releaseRef: releaseRef{releaseID(version, sha), sha},
			Version:    version, StoreFormat: 3,
		},
	}
	for _, root := range roots {
		maintenanceOK(t, writePointerRecord(root, record))
	}
}

func assertRepairSwapDACL(t *testing.T, root, path, twin string, boundary repairBoundary, swap bool) {
	t.Helper()
	original, replacement := repairSwapTwins(t, path, twin)
	for _, name := range []string{path, twin} {
		if err := platform.CheckOwnerOnly(name); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("fixture %s must have a repairable DACL, got %v", name, err)
		}
	}
	useRepairSwapHook(t, boundary, path, twin, original, replacement, swap)

	// Keep the protected paths inside the temporary fixture.
	absent := filepath.Join(filepath.Dir(root), "absent")
	protected := []string{absent, absent, absent, filepath.Join(absent, "bearers"), filepath.Join(absent, "lock")}
	got, err := repair(root, protected, io.Discard)
	after := snapshotRepairSwap(t, path)
	if swap {
		if !os.SameFile(after.info, replacement.info) {
			t.Error("replacement no longer occupies the repaired path")
		}
		if !bytes.Equal(after.dacl, replacement.dacl) {
			t.Error("repair changed the replacement DACL bytes")
		}
		refusal := assertReleaseRefusal(t, err, contract.CodeProtectedPathUnsafe)
		data := refusal.Data.(map[string]any)
		if data["path"] != platform.ToContractPath(path) || data["role"] != "install_root" {
			t.Fatalf("unsafe refusal identifies the wrong entry: %v", data)
		}
		if boundary == repairRootAccepted {
			assertRemoveAbsent(t, filepath.Join(root, "install.lock"))
		}
		return
	}
	maintenanceOK(t, err)
	if !os.SameFile(after.info, original.info) || bytes.Equal(after.dacl, original.dacl) {
		t.Fatal("repair must change the original DACL in place")
	}
	requireOwners(t, path)
	want := []repairEntry{{Path: platform.ToContractPath(path), Role: "install_root"}}
	if got.Code != contract.CodeOK || !slices.Equal(got.Data.(map[string]any)["permissions"].([]repairEntry), want) {
		t.Fatalf("repair result = %+v, want a single permission correction at %s", got, path)
	}
}

type repairSwapSnapshot struct {
	info     os.FileInfo
	owner    string
	dacl     []byte
	contents []byte
}

func repairSwapTwins(t *testing.T, path, twin string) (original, replacement repairSwapSnapshot) {
	t.Helper()
	original, replacement = snapshotRepairSwap(t, path), snapshotRepairSwap(t, twin)
	if os.SameFile(original.info, replacement.info) {
		t.Fatal("fixture twins must have distinct file identities")
	}
	if original.info.Mode().Type() != replacement.info.Mode().Type() ||
		original.owner != replacement.owner || !bytes.Equal(original.dacl, replacement.dacl) ||
		!bytes.Equal(original.contents, replacement.contents) {
		t.Fatal("fixture twins must match in type, owner, DACL and contents")
	}
	return original, replacement
}

func useRepairSwapHook(t *testing.T, boundary repairBoundary, path, twin string, original, replacement repairSwapSnapshot, swap bool) {
	t.Helper()
	previous := repairSwapHook
	calls := 0
	t.Cleanup(func() {
		repairSwapHook = previous
		if calls != 1 {
			t.Errorf("repair hook at %s ran %d times, want 1", boundary, calls)
		}
	})
	repairSwapHook = func(at repairBoundary, name string) {
		if at != boundary || name != path {
			return
		}
		calls++
		if !swap {
			return
		}
		if original.info.IsDir() {
			aside := path + "-original"
			maintenanceOK(t, os.Rename(path, aside))
			maintenanceOK(t, os.Rename(twin, path))
			if !os.SameFile(snapshotRepairSwap(t, aside).info, original.info) {
				t.Fatal("original root must remain at its renamed path")
			}
		} else {
			replaceRepairSwapFile(t, twin, path)
		}
		after := snapshotRepairSwap(t, path)
		if !os.SameFile(after.info, replacement.info) || after.owner != replacement.owner ||
			!bytes.Equal(after.dacl, replacement.dacl) || !bytes.Equal(after.contents, replacement.contents) {
			t.Fatal("rename must install the unchanged replacement before repair resumes")
		}
	}
}

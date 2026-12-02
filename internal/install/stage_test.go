package install

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func stageTestOperation(t *testing.T) string {
	t.Helper()
	id, err := contract.NewID('o')
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func stageTestRelease(t *testing.T) (root, dir string, release trustedRelease, binary []byte) {
	t.Helper()
	binary = []byte("release binary bytes")
	dir, raw := directoryReleaseFixture(t, binary)
	release, err := loadRelease(t.Context(), dir, releaseDigest(raw), nil)
	if err != nil {
		t.Fatal(err)
	}
	return t.TempDir(), dir, release, binary
}

func assertStageFile(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("read staged file = %q, %v, want %q", got, err, want)
	}
}

func TestStagePublishAndReuse(t *testing.T) {
	root, source, release, binary := stageTestRelease(t)
	operation := stageTestOperation(t)
	path, err := stageRelease(t.Context(), root, operation, release)
	physical, resolveErr := filepath.EvalSymlinks(root)
	if resolveErr != nil {
		t.Fatal(resolveErr)
	}
	want := filepath.Join(physical, "releases", release.Manifest.Version+"-"+release.ManifestSHA256[:12])
	if err != nil || path != want || !filepath.IsAbs(path) {
		t.Fatalf("stage path = %q, %v, want %q", path, err, want)
	}
	assertStageFile(t, filepath.Join(path, installedBinaryName()), binary)
	assertStageFile(t, filepath.Join(path, releaseManifestName), release.raw)
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(path, installedBinaryName()))
		if err != nil || info.Mode().Perm() != 0700 {
			t.Fatalf("staged binary mode: %v, %v", info, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "releases", ".staging-"+operation)); !os.IsNotExist(err) {
		t.Fatalf("staging directory after publish: %v", err)
	}

	writeReleaseFixtureFile(t, filepath.Join(source, release.Artefact.File), []byte("changed source"))
	path, err = stageRelease(t.Context(), root, stageTestOperation(t), release)
	if err != nil || path != want {
		t.Fatalf("reuse = %q, %v", path, err)
	}
}

func TestStageReplacesShortIDCollisionOrDamagedBinary(t *testing.T) {
	for _, name := range []string{releaseManifestName, installedBinaryName()} {
		t.Run(name, func(t *testing.T) {
			root, _, release, _ := stageTestRelease(t)
			path, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
			if err != nil {
				t.Fatal(err)
			}
			// Keep the file length and short ID, but substitute the bytes.
			data, err := os.ReadFile(filepath.Join(path, name))
			if err != nil {
				t.Fatal(err)
			}
			data[len(data)-1] ^= 1
			writeReleaseFixtureFile(t, filepath.Join(path, name), data)
			_, err = stageRelease(t.Context(), root, stageTestOperation(t), release)
			if err != nil {
				t.Fatal(err)
			}
			data[len(data)-1] ^= 1
			assertStageFile(t, filepath.Join(path, name), data)
		})
	}
}

func TestStageVerificationQuarantinesBoundedBytes(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func([]byte) []byte
	}{
		{"short", func(b []byte) []byte { return b[:len(b)-1] }},
		{"digest mismatch", func(b []byte) []byte { b[0] ^= 1; return b }},
		{"extra data", func(b []byte) []byte { return append(b, bytes.Repeat([]byte("x"), 128)...) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, dir, release, binary := stageTestRelease(t)
			binary = tc.edit(binary)
			writeReleaseFixtureFile(t, filepath.Join(dir, release.Artefact.File), binary)
			operation := stageTestOperation(t)
			_, err := stageRelease(t.Context(), root, operation, release)
			assertReleaseRefusal(t, err, contract.CodeStagingFailed)
			releases := filepath.Join(root, "releases")
			failed := filepath.Join(releases, ".failed-"+operation)
			assertStageFile(t, filepath.Join(failed, installedBinaryName()), binary[:min(int64(len(binary)), release.Artefact.Size+1)])
			assertStageFile(t, filepath.Join(failed, releaseManifestName), release.raw)
			for _, name := range []string{release.ID(), ".staging-" + operation} {
				if _, err := os.Lstat(filepath.Join(releases, name)); !os.IsNotExist(err) {
					t.Fatalf("unexpected release entry %q: %v", name, err)
				}
			}
		})
	}
}

func TestStageIORefusal(t *testing.T) {
	root, _, release, _ := stageTestRelease(t)
	releases := filepath.Join(root, "releases")
	writeReleaseFixtureFile(t, releases, []byte("blocked"))
	_, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
	refusal := assertReleaseRefusal(t, err, contract.CodeStagingIOFailed)
	if data, ok := refusal.Data.(map[string]string); !ok || data["reason"] != "cannot write staging" {
		t.Fatalf("staging I/O data = %v", refusal.Data)
	}
	assertStageFile(t, releases, []byte("blocked"))
}

func TestStageRefusesReleaseWithExtraEntries(t *testing.T) {
	for _, subdirectory := range []bool{false, true} {
		root, _, release, binary := stageTestRelease(t)
		path, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
		if err != nil {
			t.Fatal(err)
		}
		extra := filepath.Join(path, "extra.dll")
		if subdirectory {
			if err := os.Mkdir(extra, 0700); err != nil {
				t.Fatal(err)
			}
		} else {
			writeReleaseFixtureFile(t, extra, []byte("unexpected sidecar"))
		}
		_, err = stageRelease(t.Context(), root, stageTestOperation(t), release)
		assertReleaseRefusal(t, err, contract.CodeStagingIOFailed)
		_, err = os.Lstat(extra)
		maintenanceOK(t, err)
		assertStageFile(t, filepath.Join(path, installedBinaryName()), binary)
		assertStageFile(t, filepath.Join(path, releaseManifestName), release.raw)
	}
}

func TestStageCannotDiscardRelease(t *testing.T) {
	root, _, release, _ := stageTestRelease(t)
	path, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(path, installedBinaryName())
	damaged := []byte("damaged binary")
	maintenanceOK(t, os.WriteFile(binary, damaged, 0700))

	saved := discardRelease
	t.Cleanup(func() { discardRelease = saved })
	called := false
	discardRelease = func(_ *os.Root, name string) error {
		called = true
		if name != release.ID() {
			t.Fatalf("discard target = %q", name)
		}
		return os.ErrPermission
	}

	_, err = stageRelease(t.Context(), root, stageTestOperation(t), release)
	refusal := assertReleaseRefusal(t, err, contract.CodeStagingIOFailed)
	if !called {
		t.Fatal("discard was not attempted for a recognized release layout")
	}
	if data, ok := refusal.Data.(map[string]string); !ok || data["reason"] != "cannot discard release directory" {
		t.Fatalf("discard refusal data = %v", refusal.Data)
	}
	assertStageFile(t, binary, damaged)
}

func TestReapplyKeepsNestedBusBeforeAndAfterScopedRemoval(t *testing.T) {
	root := tempInstallRoot(t)
	useApplyChild(t, applyFixtureChild)
	fakeUpdateManager(t, "systemd")
	old, oldPlan := rollbackApplyOptions(t, root, "", "1.0.0", storage.CurrentFormat)
	applyFixture(t, old, contract.CodeOK)
	next, nextPlan := rollbackApplyOptions(t, root, "", "1.1.0", storage.CurrentFormat)
	applyFixture(t, next, contract.CodeOK)
	rollback, _ := approveRequestedRollback(t, root)
	_, err := rollbackRelease(t.Context(), rollback, nil)
	maintenanceOK(t, err)
	assertApplyPointer(t, root, oldPlan.Release.ID)

	bus := filepath.Join(root, "releases", nextPlan.Release.ID, "suite")
	createApplyStore(t, bus, storage.CurrentFormat)
	record := registerRemovalFixture(t, root, bus)
	writeTestFile(t, filepath.Join(bus, operatorBearer), "test credential", 0600)
	writeTestFile(t, filepath.Join(bus, "endpoint.json"), "test endpoint", 0600)
	data, _, err := buildInstallPlan(t.Context(), next)
	maintenanceOK(t, err)
	next["approve"] = data.Plan.Digest
	store := filepath.Join(bus, maintenanceDB)
	before, err := os.ReadFile(store)
	maintenanceOK(t, err)
	refusal := applyRollbackAttempt(t, next, contract.CodeStagingIOFailed)
	if refusal.Data.(map[string]any)["reason"] != "cleanup overlaps a registered bus root" {
		t.Fatalf("unexpected staging refusal: %v", refusal.Data)
	}
	remove := map[string]string{"install-root": root, "root": bus, "yes": "true"}
	remove["approve"] = approveRemove(t, remove, nil)
	removed, err := removeApproved(t.Context(), remove, nil)
	maintenanceOK(t, err)
	if removed.Code != contract.CodeOK {
		t.Fatalf("scoped removal = %+v", removed)
	}
	assertRemoveAbsent(t, filepath.Join(root, "units", record.Unit+".json"))

	data, _, err = buildInstallPlan(t.Context(), next)
	maintenanceOK(t, err)
	next["approve"] = data.Plan.Digest
	refusal = applyRollbackAttempt(t, next, contract.CodeStagingIOFailed)
	if refusal.Data.(map[string]any)["reason"] != "unexpected release directory contents" {
		t.Fatalf("unexpected staging refusal after scoped removal: %v", refusal.Data)
	}
	assertStageFile(t, store, before)
	assertStageFile(t, filepath.Join(bus, operatorBearer), []byte("test credential"))
	assertStageFile(t, filepath.Join(bus, "endpoint.json"), []byte("test endpoint"))
	assertApplyPointer(t, root, oldPlan.Release.ID)
}

func TestStageRejectsNonPrivateFileModes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX modes")
	}
	root, _, release, _ := stageTestRelease(t)
	path, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
	maintenanceOK(t, err)
	for name, mode := range map[string]os.FileMode{installedBinaryName(): 0755, releaseManifestName: 0644} {
		t.Run(name, func(t *testing.T) {
			file := filepath.Join(path, name)
			info, err := os.Stat(file)
			maintenanceOK(t, err)
			t.Cleanup(func() { maintenanceOK(t, os.Chmod(file, info.Mode().Perm())) })
			maintenanceOK(t, os.Chmod(file, mode))
			if verifyStagedRelease(path, release) {
				t.Fatal("staged release accepted non-private mode")
			}
		})
	}
}

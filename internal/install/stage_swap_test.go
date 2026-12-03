package install

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type stageSwapFileID struct{ volume, high, low uint32 }

// stageSwapFixture is a published final release directory and an equivalent
// owner-only twin beside the releases directory. The release source stays
// valid, so a discarded final directory can be staged again.
type stageSwapFixture struct {
	root, final, twin, displaced string
	release                      trustedRelease
	binary                       []byte
}

func newStageSwapFixture(t *testing.T, corrupt bool) stageSwapFixture {
	t.Helper()
	root, _, release, binary := stageTestRelease(t)
	final, err := stageRelease(t.Context(), root, stageTestOperation(t), release)
	if err != nil {
		t.Fatalf("publish fixture release: %v", err)
	}
	physical := filepath.Dir(filepath.Dir(final))
	f := stageSwapFixture{root: root, final: final, release: release, binary: binary,
		twin: filepath.Join(physical, "stage-twin"), displaced: filepath.Join(physical, "stage-original")}
	contents := map[string][]byte{releaseManifestName: release.raw, installedBinaryName(): binary}
	if corrupt {
		// Same length and short ID with different bytes: verified corrupt content.
		damaged := append([]byte(nil), binary...)
		damaged[len(damaged)-1] ^= 1
		contents[installedBinaryName()] = damaged
		maintenanceOK(t, os.WriteFile(filepath.Join(final, installedBinaryName()), damaged, 0700))
	}
	maintenanceOK(t, platform.CreateOwnerOnlyDir(f.twin))
	for name, data := range contents {
		file, err := platform.CreateOwnerOnly(filepath.Join(f.twin, name))
		maintenanceOK(t, err)
		_, err = file.Write(data)
		maintenanceOK(t, errors.Join(err, file.Close()))
	}
	return f
}

func stageSwapContents(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	maintenanceOK(t, err)
	contents := map[string]string{}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil || !entry.Type().IsRegular() {
			t.Fatalf("read fixture entry %s: %v", entry.Name(), err)
		}
		contents[entry.Name()] = string(raw)
	}
	return contents
}

// requireTwins checks that the final directory and its twin are distinct
// objects with equal contents, owner and DACL.
func (f stageSwapFixture) requireTwins(t *testing.T) (original, twin stageSwapFileID) {
	t.Helper()
	original, twin = stageSwapID(t, f.final), stageSwapID(t, f.twin)
	if original == twin {
		t.Fatal("final release directory and its twin share an identity")
	}
	for _, name := range []string{"", releaseManifestName, installedBinaryName()} {
		if stageSwapSecurity(t, filepath.Join(f.final, name)) != stageSwapSecurity(t, filepath.Join(f.twin, name)) {
			t.Fatalf("final release and its twin differ in owner or DACL at %q", name)
		}
	}
	if !maps.Equal(stageSwapContents(t, f.final), stageSwapContents(t, f.twin)) {
		t.Fatal("final release and its twin differ in contents")
	}
	return original, twin
}

// useStageSwapHook installs a hook that counts the final directory at the
// named boundary and, when swap is set, replaces it with the twin there
// before stageRelease resumes.
func (f stageSwapFixture) useStageSwapHook(t *testing.T, boundary string, swap bool, twin stageSwapFileID) (calls *int, swapped *bool) {
	t.Helper()
	calls, swapped = new(int), new(bool)
	saved := stageReleaseSwapHook
	t.Cleanup(func() { stageReleaseSwapHook = saved })
	stageReleaseSwapHook = func(at, path string) {
		if at != boundary || path != f.final {
			return
		}
		*calls++
		if !swap {
			return
		}
		maintenanceOK(t, os.Rename(f.final, f.displaced))
		maintenanceOK(t, os.Rename(f.twin, f.final))
		*swapped = stageSwapID(t, f.final) == twin
	}
	return calls, swapped
}

// observeStageAttempts counts discards of the final directory and entries to
// the publication checkpoint, passing each call through.
func observeStageAttempts(t *testing.T, id string) (discards, publishes *int) {
	t.Helper()
	discards, publishes = new(int), new(int)
	savedDiscard, savedCheckpoint := discardRelease, applyCheckpoint
	t.Cleanup(func() { discardRelease, applyCheckpoint = savedDiscard, savedCheckpoint })
	discardRelease = func(root *os.Root, name string) error {
		if name == id {
			*discards++
		}
		return savedDiscard(root, name)
	}
	applyCheckpoint = func(point string) error {
		if point == "before publish release" {
			*publishes++
		}
		return savedCheckpoint(point)
	}
	return discards, publishes
}

// TestStageReleaseFinalSwap replaces a corrupt existing final release
// directory with an equivalent twin after stageRelease first observes it.
// The swap must be refused with the twin left in place and no discard or
// publication. The unchanged control recovers through discard and publication.
func TestStageReleaseFinalSwap(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("release directory swap fixtures use Windows file identity and DACLs")
	}
	for _, swap := range []bool{true, false} {
		name := "unchanged"
		if swap {
			name = "swap"
		}
		t.Run(name, func(t *testing.T) {
			f := newStageSwapFixture(t, true)
			original, twin := f.requireTwins(t)
			want := stageSwapContents(t, f.twin)
			discards, publishes := observeStageAttempts(t, f.release.ID())
			calls, swapped := f.useStageSwapHook(t, "captured", swap, twin)

			_, err := stageRelease(t.Context(), f.root, stageTestOperation(t), f.release)

			if *calls != 1 {
				t.Fatalf("hook saw the final directory %d times, want 1", *calls)
			}
			if !swap {
				if err != nil || *discards != 1 || *publishes != 1 {
					t.Fatalf("recovery = %v with %d discards and %d publications, want one of each", err, *discards, *publishes)
				}
				assertStageFile(t, filepath.Join(f.final, installedBinaryName()), f.binary)
				assertStageFile(t, filepath.Join(f.final, releaseManifestName), f.release.raw)
				return
			}
			if !*swapped {
				t.Fatal("twin was not in place before verification")
			}
			if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeUnsafeLocation {
				t.Errorf("swapped final directory: error = %v, want %s", err, contract.CodeUnsafeLocation)
			}
			if *discards != 0 || *publishes != 0 {
				t.Errorf("swapped final directory: %d discards and %d publications, want none", *discards, *publishes)
			}
			if got := stageSwapID(t, f.final); got != twin {
				t.Errorf("final directory identity = %v, want twin %v", got, twin)
			}
			if !maps.Equal(stageSwapContents(t, f.final), want) {
				t.Error("twin contents changed at the final name")
			}
			if got := stageSwapID(t, f.displaced); got != original {
				t.Errorf("displaced original identity = %v, want %v", got, original)
			}
		})
	}
}

// TestStageReleaseFinalReuse keeps an unchanged valid final release with the
// hook installed and records no discard or publication.
func TestStageReleaseFinalReuse(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("release directory swap fixtures use Windows file identity and DACLs")
	}
	f := newStageSwapFixture(t, false)
	original, twin := f.requireTwins(t)
	discards, publishes := observeStageAttempts(t, f.release.ID())
	calls, _ := f.useStageSwapHook(t, "captured", false, twin)
	path, err := stageRelease(t.Context(), f.root, stageTestOperation(t), f.release)
	if err != nil || path != f.final || *calls != 1 || *discards != 0 || *publishes != 0 {
		t.Fatalf("reuse = %q, %v with %d hook calls, %d discards, %d publications", path, err, *calls, *discards, *publishes)
	}
	if got := stageSwapID(t, f.final); got != original {
		t.Fatalf("reused final directory identity = %v, want %v", got, original)
	}
}

// TestStageReleaseCleanupSwap replaces a corrupt existing final release
// directory with an equivalent twin after verification finds it corrupt and
// before cleanup discards it. The cleanup identity re-check must refuse with
// the twin left in place and no discard or publication. The unchanged control
// discards the corrupt release and recovers through publication.
func TestStageReleaseCleanupSwap(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("release directory swap fixtures use Windows file identity and DACLs")
	}
	for _, swap := range []bool{true, false} {
		name := "unchanged"
		if swap {
			name = "swap"
		}
		t.Run(name, func(t *testing.T) {
			f := newStageSwapFixture(t, true)
			original, twin := f.requireTwins(t)
			want := stageSwapContents(t, f.twin)
			discards, publishes := observeStageAttempts(t, f.release.ID())
			calls, swapped := f.useStageSwapHook(t, "before discard", swap, twin)

			_, err := stageRelease(t.Context(), f.root, stageTestOperation(t), f.release)

			if *calls != 1 {
				t.Fatalf("hook saw the final directory before discard %d times, want 1", *calls)
			}
			if !swap {
				if err != nil || *discards != 1 || *publishes != 1 {
					t.Fatalf("recovery = %v with %d discards and %d publications, want one of each", err, *discards, *publishes)
				}
				assertStageFile(t, filepath.Join(f.final, installedBinaryName()), f.binary)
				assertStageFile(t, filepath.Join(f.final, releaseManifestName), f.release.raw)
				return
			}
			if !*swapped {
				t.Fatal("twin was not in place before cleanup")
			}
			if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeUnsafeLocation {
				t.Errorf("swapped before discard: error = %v, want %s", err, contract.CodeUnsafeLocation)
			}
			if *discards != 0 || *publishes != 0 {
				t.Errorf("swapped before discard: %d discards and %d publications, want none", *discards, *publishes)
			}
			if got := stageSwapID(t, f.final); got != twin {
				t.Errorf("final directory identity = %v, want twin %v", got, twin)
			}
			if !maps.Equal(stageSwapContents(t, f.final), want) {
				t.Error("twin contents changed at the final name")
			}
			if got := stageSwapID(t, f.displaced); got != original {
				t.Errorf("displaced original identity = %v, want %v", got, original)
			}
		})
	}
}

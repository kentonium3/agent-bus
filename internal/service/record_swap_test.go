package service_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

type fixtureFileID struct{ volume, high, low uint32 }

// registrationFixture is an install root with a nested registered bus and an
// equivalent units twin outside the walked tree.
type registrationFixture struct {
	root, units, twin, displaced string
	bus, sentinel, probe         string
}

func registrationSwapFixture(t *testing.T) registrationFixture {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("resolve temporary fixture path")
	}
	root := filepath.Join(parent, "install")
	f := registrationFixture{
		root: root, units: filepath.Join(root, "units"),
		twin: filepath.Join(parent, "units-twin"), displaced: filepath.Join(parent, "units-original"),
		bus: filepath.Join(root, "suite"), sentinel: filepath.Join(root, "walk-sentinel"),
	}
	f.probe = filepath.Join(f.bus, "probe")
	for _, dir := range []string{f.root, f.units, f.twin, f.bus} {
		if err := platform.CreateOwnerOnlyDir(dir); err != nil {
			t.Fatalf("create fixture directory %s: %v", dir, err)
		}
	}
	// A pointer record without a current pointer is install evidence that
	// leaves pruning out of the repair under test.
	manifest := strings.Repeat("a", 64)
	evidence := `{"schema_version":1,"current":{"release_id":"1.0.0-` + manifest[:12] + `","manifest_sha256":"` + manifest +
		`","version":"1.0.0","store_format":1,"root":null,"migration":null},"previous":null,` +
		`"operation_id":"a-0123456789abcdefghijklmnop","updated_at":"2026-01-01T00:00:00Z"}`
	writeSwapFixture(t, filepath.Join(root, "install-pointer.json"), []byte(evidence))
	busPath := platform.ToContractPath(f.bus)
	unit, err := service.UnitName(service.DefaultPrefix, busPath)
	if err != nil {
		t.Fatal("derive fixture unit name")
	}
	raw, err := json.Marshal(service.Record{
		SchemaVersion: 1, Unit: unit, Manager: service.NoManager, BusRoot: busPath,
		InstallRoot: platform.ToContractPath(root), Exec: filepath.Join(root, "current", "agent-bus.exe"),
		RegisteredAt: "2026-01-01T00:00:00.000Z",
	})
	if err != nil {
		t.Fatal("encode fixture registration")
	}
	for _, dir := range []string{f.units, f.twin} {
		writeSwapFixture(t, filepath.Join(dir, unit+".json"), raw)
	}
	for _, path := range []string{f.sentinel, f.probe} {
		writeSwapFixture(t, path, []byte("fixture"))
		widenFixtureDACL(t, path)
	}
	return f
}

func writeSwapFixture(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := platform.WriteAtomicStrict(path, data, 0600); err != nil {
		t.Fatalf("write fixture %s: %v", path, err)
	}
}

func swapFixtureContents(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("list fixture %s: %v", dir, err)
	}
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

func mustFixtureID(t *testing.T, path string) fixtureFileID {
	t.Helper()
	id, err := fixtureID(path)
	if err != nil {
		t.Fatalf("identify fixture %s: %v", path, err)
	}
	return id
}

// repairWithNotes runs the registered install.repair handler and returns the
// diagnostics it writes to the process standard error.
func repairWithNotes(t *testing.T, root string) (string, error) {
	t.Helper()
	notes, err := os.CreateTemp(t.TempDir(), "notes")
	if err != nil {
		t.Fatal("create diagnostic capture")
	}
	previous := os.Stderr
	os.Stderr = notes
	_, repairErr := func() (contract.Result, error) {
		defer func() { os.Stderr = previous }()
		return install.Handlers()["install.repair"](t.Context(), map[string]string{"install-root": root}, nil)
	}()
	if err := notes.Close(); err != nil {
		t.Fatal("close diagnostic capture")
	}
	raw, err := os.ReadFile(notes.Name())
	if err != nil {
		t.Fatal("read diagnostic capture")
	}
	return string(raw), repairErr
}

// TestRepairRegistrationDirectorySwap replaces units with an equivalent twin
// at each verified open of RegisteredBusRoots. Repair must report units and
// stop before its tree walk. Each unchanged control reaches the walk and
// excludes the registered bus.
func TestRepairRegistrationDirectorySwap(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("registration directory swap fixtures use Windows file identity and DACLs")
	}
	for _, boundary := range []string{service.RegistrationCaptured, service.RegistrationOpened} {
		t.Run(boundary, func(t *testing.T) {
			for _, swap := range []bool{true, false} {
				name := "unchanged"
				if swap {
					name = "swap"
				}
				t.Run(name, func(t *testing.T) { runRegistrationSwap(t, boundary, swap) })
			}
		})
	}
}

func runRegistrationSwap(t *testing.T, boundary string, swap bool) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	f := registrationSwapFixture(t)
	originalID, twinID := mustFixtureID(t, f.units), mustFixtureID(t, f.twin)
	if originalID == twinID {
		t.Fatal("units and its twin share an identity")
	}
	if fixtureSecurity(t, f.units) != fixtureSecurity(t, f.twin) {
		t.Fatal("units and its twin differ in owner or DACL")
	}
	if !maps.Equal(swapFixtureContents(t, f.units), swapFixtureContents(t, f.twin)) {
		t.Fatal("units and its twin differ in contents")
	}
	sentinelBefore, probeBefore := fixtureSecurity(t, f.sentinel), fixtureSecurity(t, f.probe)

	calls, swapped := 0, false
	service.SetRegistrationSwapHook(t, func(at, path string) {
		if at != boundary || !service.SameRecordPath(path, f.units) {
			return
		}
		calls++
		if !swap {
			return
		}
		if err := os.Rename(f.units, f.displaced); err != nil {
			t.Errorf("displace units at %s: %v", boundary, err)
			return
		}
		if err := os.Rename(f.twin, f.units); err != nil {
			t.Errorf("move twin into units at %s: %v", boundary, err)
			return
		}
		replaced, err := fixtureID(f.units)
		swapped = err == nil && replaced == twinID
	})
	notes, err := repairWithNotes(t, f.root)

	if calls != 1 {
		t.Fatalf("hook saw units %d times at %s, want 1", calls, boundary)
	}
	report := fmt.Sprintf("Skipped untrusted registration %q\n", platform.ToContractPath(f.units))
	var refusal *contract.Refusal
	refused := errors.As(err, &refusal) && refusal.Code == contract.CodeProtectedPathUnsafe
	if probe := fixtureSecurity(t, f.probe); probe != probeBefore {
		t.Errorf("repair changed the DACL inside the registered bus: %s -> %s", probeBefore, probe)
	}
	sentinel := fixtureSecurity(t, f.sentinel)
	if !swap {
		if err != nil {
			t.Fatalf("unchanged control repair returned %v", err)
		}
		if strings.Contains(notes, report) {
			t.Errorf("unchanged control reported units as untrusted: %q", notes)
		}
		if sentinel == sentinelBefore || platform.CheckOwnerOnly(f.sentinel) != nil {
			t.Error("unchanged control did not reach the tree walk to repair the sentinel")
		}
		if mustFixtureID(t, f.units) != originalID {
			t.Error("unchanged control replaced units")
		}
		return
	}
	if !swapped {
		t.Fatalf("units was not replaced by its twin at %s", boundary)
	}
	if !strings.Contains(notes, report) {
		t.Errorf("swap at %s did not report units as untrusted; diagnostics %q", boundary, notes)
	}
	if !refused || refusal.Data.(map[string]any)["path"] != platform.ToContractPath(f.units) {
		t.Errorf("swap at %s returned %v, want unsafe refusal for %s", boundary, err, f.units)
	}
	if sentinel != sentinelBefore {
		t.Errorf("swap at %s let repair walk the install tree and rewrite the sentinel DACL", boundary)
	}
}

// TestRegisteredBusRootsOwnerOnlyShortcutSwap widens the units DACL so
// RegisteredBusRoots takes its Windows owner-only shortcut, then replaces
// units with an equivalent twin at that shortcut's identity recheck. The swap
// must return the read error for units, not an empty inventory. The unchanged
// control takes the same shortcut and returns an empty inventory.
func TestRegisteredBusRootsOwnerOnlyShortcutSwap(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("registration directory swap fixtures use Windows file identity and DACLs")
	}
	for _, swap := range []bool{true, false} {
		name := "unchanged"
		if swap {
			name = "swap"
		}
		t.Run(name, func(t *testing.T) { runOwnerOnlyShortcutSwap(t, swap) })
	}
}

func runOwnerOnlyShortcutSwap(t *testing.T, swap bool) {
	f := registrationSwapFixture(t)
	for _, dir := range []string{f.units, f.twin} {
		widenFixtureDACL(t, dir)
		if platform.CheckOwnerOnly(dir) == nil {
			t.Fatalf("fixture %s is still owner-only, so the shortcut would not run", dir)
		}
	}
	originalID, twinID := mustFixtureID(t, f.units), mustFixtureID(t, f.twin)
	if originalID == twinID {
		t.Fatal("units and its twin share an identity")
	}
	if fixtureSecurity(t, f.units) != fixtureSecurity(t, f.twin) {
		t.Fatal("units and its twin differ in owner or DACL")
	}
	if !maps.Equal(swapFixtureContents(t, f.units), swapFixtureContents(t, f.twin)) {
		t.Fatal("units and its twin differ in contents")
	}

	var boundaries []string
	swapped := false
	service.SetRegistrationSwapHook(t, func(at, path string) {
		if !service.SameRecordPath(path, f.units) {
			return
		}
		boundaries = append(boundaries, at)
		if at != service.RegistrationUnprotected || !swap {
			return
		}
		if err := os.Rename(f.units, f.displaced); err != nil {
			t.Errorf("displace units at %s: %v", at, err)
			return
		}
		if err := os.Rename(f.twin, f.units); err != nil {
			t.Errorf("move twin into units at %s: %v", at, err)
			return
		}
		replaced, err := fixtureID(f.units)
		swapped = err == nil && replaced == twinID
	})
	var reported []string
	roots, err := service.RegisteredBusRoots(f.root, func(path string) { reported = append(reported, path) })

	// The shortcut boundary fires only inside the owner-only branch, and the
	// verified open boundary never fires once the branch returns.
	want := []string{service.RegistrationCaptured, service.RegistrationUnprotected}
	if !slices.Equal(boundaries, want) {
		t.Fatalf("hook boundaries %v, want %v: the owner-only shortcut was not taken", boundaries, want)
	}
	if len(reported) != 1 || !service.SameRecordPath(reported[0], f.units) {
		t.Errorf("reported %q, want only %s", reported, f.units)
	}
	if roots != nil {
		t.Errorf("returned inventory %q, want none", roots)
	}
	if !swap {
		if err != nil {
			t.Fatalf("unchanged control returned %v, want an empty successful inventory", err)
		}
		if mustFixtureID(t, f.units) != originalID {
			t.Error("unchanged control replaced units")
		}
		return
	}
	if !swapped {
		t.Fatal("units was not replaced by its twin at the shortcut recheck")
	}
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) || pathErr.Op != "read registration" || !service.SameRecordPath(pathErr.Path, f.units) {
		t.Errorf("swap returned %v, want the registration read error for %s", err, f.units)
	}
}

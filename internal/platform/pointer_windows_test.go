//go:build windows

package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestSwapPointerPublishesJunctionThenRetargetsInPlace(t *testing.T) {
	root, oldTarget, newTarget := makePointerReleases(t)
	path := filepath.Join(root, "current")
	saved := flushPointer
	t.Cleanup(func() { flushPointer = saved })

	var original windows.ByHandleFileInformation
	flushPointer = func(handle windows.Handle) error {
		assertPathAbsent(t, path)
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 2 || !strings.HasPrefix(entries[0].Name(), "current.new-") {
			t.Fatalf("entries during first flush = %v, want temporary junction and releases", entries)
		}
		if err := windows.GetFileInformationByHandle(handle, &original); err != nil {
			t.Fatal(err)
		}
		if err := checkJunction(handle); err != nil {
			t.Fatalf("temporary directory is not a junction: %v", err)
		}
		if err := CheckPointerOwnerOnly(filepath.Join(root, entries[0].Name())); err != nil {
			t.Fatal("temporary junction is not owner-only while open")
		}
		t.Log("ACL temp: current junction")
		return saved(handle)
	}
	if err := SwapPointer(root, "current", oldTarget); err != nil {
		t.Fatal(err)
	}
	assertPointer(t, root, "current", oldTarget)
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 2 || entries[0].Name() != "current" {
		t.Fatalf("entries after first publish = %v, %v, want current and releases", entries, err)
	}

	flushPointer = func(handle windows.Handle) error {
		var current windows.ByHandleFileInformation
		if err := windows.GetFileInformationByHandle(handle, &current); err != nil {
			t.Fatal(err)
		}
		if current.FileIndexHigh != original.FileIndexHigh || current.FileIndexLow != original.FileIndexLow {
			t.Fatal("junction file ID changed")
		}
		return windows.ERROR_WRITE_FAULT
	}
	assertUnconfirmed(t, SwapPointer(root, "current", newTarget), windows.ERROR_WRITE_FAULT)
	assertPointer(t, root, "current", newTarget)
}

func TestSwapPointerRefusedFirstJunctionFlush(t *testing.T) {
	root, oldTarget, _ := makePointerReleases(t)
	saved := flushPointer
	t.Cleanup(func() { flushPointer = saved })
	flushPointer = func(windows.Handle) error { return windows.ERROR_WRITE_FAULT }
	err := SwapPointer(root, "current", oldTarget)
	var unconfirmed *PublishedUnconfirmed
	if !errors.Is(err, windows.ERROR_WRITE_FAULT) || errors.As(err, &unconfirmed) {
		t.Fatalf("first junction flush = %v, want a pre-publication write fault", err)
	}
	assertOnlyEntry(t, root, "releases")
}

func TestRepairPointerOwnerOnlyJunction(t *testing.T) {
	root := filepath.Join(t.TempDir(), "owner-only")
	target := filepath.Join("releases", "old")
	for _, dir := range []string{root, filepath.Join(root, "releases"), filepath.Join(root, target)} {
		if err := CreateOwnerOnlyDir(dir); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, "current")
	if err := SwapPointer(root, "current", target); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := RepairPointerOwnerOnly(path, before); err != nil || changed {
		t.Fatalf("healthy junction repair changed = %t, error = %v", changed, err)
	}
	sid, err := currentSID()
	if err != nil {
		t.Fatal(err)
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + sid.String() + ")(A;;FR;;;WD)")
	if err != nil {
		t.Fatal(err)
	}
	acl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	f, err := openWindowsObject(path, windows.READ_CONTROL|windows.FILE_READ_ATTRIBUTES|windows.WRITE_DAC, shareReplace)
	if err != nil {
		t.Fatal(err)
	}
	err = windows.SetSecurityInfo(windows.Handle(f.Fd()), windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
	f.Close()
	if err != nil {
		t.Fatalf("could not widen junction DACL: %v", err)
	}
	if err := CheckPointerOwnerOnly(path); err == nil {
		t.Fatal("junction with an additional principal passed the owner check")
	}
	if changed, err := RepairPointerOwnerOnly(path, before); err != nil || !changed {
		t.Fatalf("junction repair changed = %t, error = %v", changed, err)
	}
	if err := CheckPointerOwnerOnly(path); err != nil {
		t.Fatal(err)
	}
	assertPointer(t, root, "current", target)
	if _, err := RepairOwnerOnly(path, before, false); err == nil {
		t.Fatal("ordinary repair accepted the junction")
	}
}

//go:build windows

package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsCaptureIdentity(t *testing.T) {
	for _, entry := range []struct {
		name string
		mode os.FileMode
	}{
		{"file", 0},
		{"directory", os.ModeDir},
	} {
		t.Run(entry.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "original")
			twin := filepath.Join(root, "twin")
			moved := filepath.Join(root, "moved")
			for _, name := range []string{path, twin} {
				if entry.mode == os.ModeDir {
					if err := CreateOwnerOnlyDir(name); err != nil {
						t.Fatal(err)
					}
				} else {
					f, err := CreateOwnerOnly(name)
					if err != nil {
						t.Fatal(err)
					}
					closeCaptureFixture(t, f)
				}
			}
			originalID := captureFixtureID(t, path)
			twinID := captureFixtureID(t, twin)
			if os.SameFile(originalID, twinID) {
				t.Fatal("original and twin have the same fixture identity")
			}

			t.Run("unchanged", func(t *testing.T) {
				before, err := CaptureIdentity(path)
				if err != nil {
					t.Fatal(err)
				}
				if !os.SameFile(before, originalID) {
					t.Fatal("capture did not identify the unchanged original")
				}
				f, opened, err := OpenVerifiedOwner(path, before)
				if err != nil {
					t.Fatalf("verified open of unchanged original: %v", err)
				}
				closeCaptureFixture(t, f)
				if !os.SameFile(opened, originalID) {
					t.Fatal("verified open did not identify the unchanged original")
				}
			})

			t.Run("renamed", func(t *testing.T) {
				// A live reader requires the capture to allow read sharing.
				reader, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				before, err := CaptureIdentity(path)
				closeCaptureFixture(t, reader)
				if err != nil {
					t.Fatalf("capture with a live reader: %v", err)
				}
				// Exercise a separate data open before renaming. Keep before
				// out of identity comparisons until both renames complete.
				if reopened := captureFixtureID(t, path); !os.SameFile(reopened, originalID) {
					t.Fatal("subsequent data open did not identify the original")
				}
				lazy, err := os.Lstat(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(path, moved); err != nil {
					t.Fatalf("rename original after capture: %v", err)
				}
				if err := os.Rename(twin, path); err != nil {
					t.Fatalf("rename twin into original name: %v", err)
				}
				relocated := captureFixtureID(t, moved)
				replacement := captureFixtureID(t, path)
				if !os.SameFile(relocated, originalID) || !os.SameFile(replacement, twinID) {
					t.Fatal("the names do not identify the intended fixture objects after rename")
				}
				if got := before.Mode().Type(); got != entry.mode {
					t.Fatalf("capture type = %v, want %v", got, entry.mode)
				}
				if !os.SameFile(before, relocated) || os.SameFile(before, replacement) {
					t.Error("capture must identify the renamed original and reject the replacement")
				}
				if !os.SameFile(lazy, replacement) || os.SameFile(lazy, relocated) {
					t.Error("Lstat control must resolve the replacement on its first comparison")
				}
				if f, _, err := OpenVerifiedOwner(path, before); err == nil {
					closeCaptureFixture(t, f)
					t.Fatal("verified open accepted the replacement")
				} else if !errors.Is(err, os.ErrPermission) {
					t.Fatalf("verified open of replacement = %v, want ErrPermission", err)
				}
			})
		})
	}
}

func TestWindowsCaptureIdentityReparsePoints(t *testing.T) {
	for _, name := range []string{"junction", "symlink"} {
		t.Run(name, func(t *testing.T) {
			root, release, _ := makePointerReleases(t)
			target := filepath.Join(root, release)
			path := filepath.Join(root, "current")
			if name == "junction" {
				if err := SwapPointer(root, "current", release); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Symlink(target, path); err != nil {
				if errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) || errors.Is(err, windows.ERROR_NOT_SUPPORTED) {
					t.Skipf("symlink creation unavailable: %v", err)
				}
				t.Fatal(err)
			}
			before, err := CaptureIdentity(path)
			if err != nil {
				t.Fatal(err)
			}
			attrs := before.Sys().(*syscall.Win32FileAttributeData).FileAttributes
			if attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT == 0 || os.SameFile(before, captureFixtureID(t, target)) {
				t.Fatalf("capture must describe the %s itself, got attributes %#x", name, attrs)
			}
			link, err := os.Lstat(path)
			if err != nil || !os.SameFile(before, link) {
				t.Fatalf("capture must match the no-follow observation of the %s: %v", name, err)
			}
			if f, _, err := OpenVerifiedOwner(path, before); err == nil {
				closeCaptureFixture(t, f)
				t.Fatalf("ordinary verified open accepted the %s", name)
			} else if !errors.Is(err, os.ErrPermission) {
				t.Fatalf("ordinary verified open of %s = %v, want ErrPermission", name, err)
			}
			if name == "junction" {
				// The existing install-pointer regression also exercises DACL repair.
				if changed, err := RepairPointerOwnerOnly(path, before); err != nil || changed {
					t.Fatalf("healthy junction repair changed = %t, error = %v", changed, err)
				}
			}
		})
	}
}

func captureFixtureID(t *testing.T, path string) os.FileInfo {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	closeCaptureFixture(t, f)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func closeCaptureFixture(t *testing.T, f *os.File) {
	t.Helper()
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestWindowsOwnerDACL(t *testing.T) {
	sid, err := currentSID()
	if err != nil {
		t.Fatal(err)
	}
	self := "(A;;FA;;;" + sid.String() + ")"
	owner := "O:" + sid.String() + "D:"
	for _, tt := range []struct {
		name, descriptor string
		valid            bool
	}{
		{"protected", owner + "P" + self, true},
		{"unprotected", owner + self, false},
		{"other principal", owner + "P" + self + "(A;;FR;;;WD)", false},
		{"other owner", "O:WDD:P" + self, false},
		{"empty", owner + "P", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sd, err := windows.SecurityDescriptorFromString(tt.descriptor)
			if err != nil {
				t.Fatal(err)
			}
			err = checkOwnerDACL(sd, sid)
			if (tt.valid && err != nil) || (!tt.valid && !errors.Is(err, fs.ErrPermission)) {
				t.Fatalf("DACL check = %v, valid = %t", err, tt.valid)
			}
		})
	}
}

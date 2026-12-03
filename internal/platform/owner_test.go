package platform

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCreateOwnerOnly(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "protected")
	if err := CreateOwnerOnlyDir(dir); err != nil {
		t.Fatal(err)
	}
	if err := CreateOwnerOnlyDir(dir); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("second directory create = %v, want ErrExist", err)
	}
	path := filepath.Join(dir, "owner-file")
	f, err := CreateOwnerOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString("example")
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("write = %v, close = %v", err, closeErr)
	}
	if extra, err := CreateOwnerOnly(path); !errors.Is(err, fs.ErrExist) {
		if extra != nil {
			extra.Close()
		}
		t.Fatalf("second file create = %v, want ErrExist", err)
	}
	for _, tt := range []struct {
		path string
		mode os.FileMode
	}{{dir, 0700}, {path, 0600}} {
		if err := CheckOwnerOnly(tt.path); err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" {
			info, err := os.Stat(tt.path)
			if err != nil {
				t.Fatal(err)
			}
			if got := info.Mode().Perm(); got != tt.mode {
				t.Fatalf("mode = %o, want %o", got, tt.mode)
			}
		}
	}
	opened, err := OpenOwnerOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer opened.Close()
	body, err := io.ReadAll(opened)
	if err != nil || string(body) != "example" {
		t.Fatalf("opened = %q, %v", body, err)
	}
	if _, err := opened.WriteString("unexpected"); err == nil {
		t.Fatal("OpenOwnerOnly returned a writable handle")
	}
	assertOpenRejected(t, dir)
}

func TestOwnerOnlyRejectsUnsafeMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX mode bits")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		path string
		mode os.FileMode
	}{{dir, 0755}, {path, 0644}} {
		if err := os.Chmod(tt.path, tt.mode); err != nil {
			t.Fatal(err)
		}
		if err := CheckOwnerOnly(tt.path); !errors.Is(err, fs.ErrPermission) {
			t.Fatalf("mode %o check = %v, want ErrPermission", tt.mode, err)
		}
	}
	assertOpenRejected(t, path)
}

func TestOpenOwnerOnlyRejectsFinalSymlink(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	f, err := CreateOwnerOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(path, link); err != nil {
		if runtime.GOOS == "windows" && errors.Is(err, fs.ErrPermission) {
			t.Skip("symlink creation requires an unavailable Windows privilege")
		}
		t.Fatal(err)
	}
	assertOpenRejected(t, link)
	if err := CheckOwnerOnly(link); err == nil {
		t.Fatal("CheckOwnerOnly accepted a final symlink")
	}
	if unlock, err := Lock(link); err == nil {
		unlock()
		t.Fatal("Lock accepted a final symlink")
	}
}

func assertOpenRejected(t *testing.T, path string) {
	t.Helper()
	if f, err := OpenOwnerOnly(path); err == nil {
		f.Close()
		t.Fatal("OpenOwnerOnly accepted an unsafe file")
	}
}

func TestRepairOwnerOnlyVerifiedFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX mode bits")
	}
	path := filepath.Join(t.TempDir(), "executable")
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0755); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := RepairOwnerOnly(path, before, true); err != nil || !changed {
		t.Fatalf("repair changed = %t, error = %v", changed, err)
	}
	after, err := os.Lstat(path)
	if err != nil || !os.SameFile(before, after) || after.Mode().Perm() != 0700 {
		t.Fatalf("repair did not preserve identity and set mode: %v", err)
	}
	if changed, err := RepairOwnerOnly(path, after, true); err != nil || changed {
		t.Fatalf("repeated repair changed = %t, error = %v", changed, err)
	}
	link := filepath.Join(filepath.Dir(path), "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := RepairOwnerOnly(link, before, false); err == nil {
		t.Fatal("repaired through a substituted link")
	}
}

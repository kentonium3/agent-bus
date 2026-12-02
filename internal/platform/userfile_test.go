package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const userFileName = "controller.unit"

func TestPublishUserFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "units")
	if err := CreateOwnerOnlyDir(dir); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		setUserFileDirMode(t, dir, 0755)
	}
	path := filepath.Join(dir, userFileName)
	var previous os.FileInfo
	for _, body := range []string{"initial contents", "replacement"} {
		if err := PublishUserFile(dir, userFileName, []byte(body)); err != nil {
			t.Fatal(err)
		}
		assertUserFileContents(t, path, body)
		if err := CheckOwnerOnly(path); err != nil {
			t.Fatalf("published file must be owner-only: %v", err)
		}
		if runtime.GOOS != "windows" {
			info := assertUserFileMode(t, path, 0600)
			if previous != nil && os.SameFile(previous, info) {
				t.Fatal("publication modified the original file in place")
			}
			previous = info
			assertUserFileMode(t, dir, 0755)
		}
	}
}

func TestPublishUserFileRefusesWritableParent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX mode bits")
	}
	for _, tt := range []struct {
		name string
		mode os.FileMode
	}{{"group-writable", 0775}, {"other-writable", 0757}} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			setUserFileDirMode(t, dir, tt.mode)
			if err := PublishUserFile(dir, userFileName, []byte("fixture")); !errors.Is(err, fs.ErrPermission) {
				t.Fatalf("publish = %v, want ErrPermission", err)
			}
			assertUserFileMode(t, dir, tt.mode)
			assertUserFileDirEmpty(t, dir)
		})
	}
}

func TestPublishUserFileRefusesLinkedParent(t *testing.T) {
	root := filepath.Join(t.TempDir(), "publication")
	dir := filepath.Join(root, "units")
	link := filepath.Join(root, "linked-units")
	if err := CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	if err := CreateOwnerOnlyDir(dir); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		// A directory junction supplies a reparse point without requiring
		// the Windows symbolic-link privilege.
		if err := SwapPointer(root, "linked-units", "units"); err != nil {
			t.Fatal(err)
		}
	} else if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	err := PublishUserFile(link, userFileName, []byte("fixture"))
	if err == nil {
		t.Fatal("publication accepted a linked directory")
	}
	if runtime.GOOS == "windows" && !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("publish through junction = %v, want ErrPermission", err)
	}
	assertUserFileDirEmpty(t, dir)
	if err := PublishUserFile(dir, userFileName, []byte("fixture")); err != nil {
		t.Fatalf("publication to the real directory failed: %v", err)
	}
}

func TestPublishUserFileRefusesSymlinkTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX symlink fixture")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "original")
	if err := os.WriteFile(target, []byte("original contents"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, userFileName)
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := PublishUserFile(dir, userFileName, []byte("replacement")); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("publish = %v, want ErrPermission", err)
	}
	if got, err := os.Readlink(link); err != nil || got != target {
		t.Fatalf("published path no longer points to the original file: %v", err)
	}
	assertUserFileContents(t, target, "original contents")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected only the original file and its symlink, got %d entries: %v", len(entries), err)
	}
}

func setUserFileDirMode(t *testing.T, dir string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(dir, mode); err != nil {
		t.Fatal(err)
	}
	assertUserFileMode(t, dir, mode)
}

func assertUserFileMode(t *testing.T, path string, mode os.FileMode) os.FileInfo {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != mode {
		t.Fatalf("%s mode = %04o, want %04o", filepath.Base(path), got, mode)
	}
	return info
}

func assertUserFileContents(t *testing.T, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Fatalf("contents = %q, want %q: %v", got, want, err)
	}
}

func assertUserFileDirEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("expected empty directory, got %d entries: %v", len(entries), err)
	}
}

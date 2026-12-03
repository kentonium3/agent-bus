//go:build windows

package platform

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsOwnerOnlyWriteTemps(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		failWindowsFileOperation(t, "could not resolve fixture directory", err)
	}
	root := filepath.Join(parent, "owner-only")
	if err := CreateOwnerOnlyDir(root); err != nil {
		failWindowsFileOperation(t, "could not create owner-only fixture directory", err)
	}
	atomic, err := atomicTemp(root)
	if err != nil {
		failWindowsFileOperation(t, "could not create atomic replacement temp", err)
	}
	defer atomic.Close()
	if CheckOwnerOnlyFile(atomic) != nil || CheckOwnerOnly(atomic.Name()) != nil {
		t.Fatal("atomic replacement temp is not owner-only while open")
	}
	t.Log("ACL temp: atomic replacement")

	dir, err := OpenPublicationDir(filepath.Join(root, "publication"))
	if err != nil {
		failWindowsFileOperation(t, "could not open publication directory", err)
	}
	defer dir.Close()
	err = dir.Publish(func(w io.Writer) error {
		file, ok := w.(*os.File)
		if !ok || CheckOwnerOnlyFile(file) != nil || CheckOwnerOnly(file.Name()) != nil {
			t.Fatal("publication temp is not owner-only while open")
		}
		t.Log("ACL temp: publication")
		_, err := io.WriteString(w, "record")
		return err
	}, func() (string, error) { return "record.json", nil })
	if err != nil {
		failWindowsFileOperation(t, "could not publish record", err)
	}
	if err := CheckOwnerOnly(filepath.Join(dir.Name(), "record.json")); err != nil {
		t.Fatal("published record is not owner-only")
	}
}

func TestReplaceFileFallbackFlush(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"failure", windows.ERROR_WRITE_FAULT},
		{"success", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			from, to := filepath.Join(dir, "from"), filepath.Join(dir, "to")
			for path, data := range map[string]string{from: "replacement", to: "original"} {
				if err := WriteAtomic(path, []byte(data), 0600); err != nil {
					failWindowsFileOperation(t, "could not write replacement fixture", err)
				}
			}
			// An open destination needs the fallback's POSIX rename semantics.
			reader, err := OpenOwnerOnly(to)
			if err != nil {
				failWindowsFileOperation(t, "could not open replacement destination", err)
			}
			defer reader.Close()
			t.Cleanup(func() { flushReplacement = windows.FlushFileBuffers })
			calls := 0
			flushReplacement = func(handle windows.Handle) error {
				calls++
				if tc.err != nil {
					return tc.err
				}
				return windows.FlushFileBuffers(handle)
			}

			err = replaceFile(from, to, dir, false)
			var linkErr *os.LinkError
			if !errors.Is(err, tc.err) || tc.err != nil && !errors.As(err, &linkErr) {
				failWindowsFileOperation(t, "unexpected replacement result", err)
			}
			if calls != 1 {
				t.Fatalf("destination flush calls = %d, want 1", calls)
			}
			if data, err := ReadFile(to); err != nil || string(data) != "replacement" {
				failWindowsFileOperation(t, "destination does not contain replacement data", err)
			}
		})
	}
}

func TestWriteAtomicStrictRefusesOpenDestination(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	if err := WriteAtomicStrict(path, []byte("old"), 0600); err != nil {
		failWindowsFileOperation(t, "could not write strict replacement fixture", err)
	}
	reader, err := openWindowsFile(extendedReadPath(path), windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, windows.OPEN_EXISTING, 0, nil)
	if err != nil {
		failWindowsFileOperation(t, "could not open strict replacement destination", err)
	}
	defer reader.Close()
	if err := WriteAtomicStrict(path, []byte("replacement"), 0600); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) && !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		failWindowsFileOperation(t, "strict replacement did not report a sharing violation or access denied", err)
	}
	if data, err := ReadFile(path); err != nil || string(data) != "old" {
		failWindowsFileOperation(t, "strict replacement destination does not contain original data", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		failWindowsFileOperation(t, "could not check strict replacement cleanup", err)
	}
	if len(entries) != 1 || entries[0].Name() != "record.json" {
		t.Fatal("strict replacement did not leave only the original record")
	}
}

func failWindowsFileOperation(t *testing.T, operation string, err error) {
	t.Helper()
	var code syscall.Errno
	if errors.As(err, &code) {
		t.Fatalf("%s (Windows error %d)", operation, uint32(code))
	}
	t.Fatal(operation)
}

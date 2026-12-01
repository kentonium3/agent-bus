//go:build windows

package platform

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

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
					t.Fatal(err)
				}
			}
			// An open destination needs the fallback's POSIX rename semantics.
			reader, err := OpenOwnerOnly(to)
			if err != nil {
				t.Fatal(err)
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
				t.Fatalf("replaceFile error = %v, want %v wrapped in LinkError on failure", err, tc.err)
			}
			if calls != 1 {
				t.Fatalf("destination flush calls = %d, want 1", calls)
			}
			if data, err := ReadFile(to); err != nil || string(data) != "replacement" {
				t.Fatalf("destination = %q, %v", data, err)
			}
		})
	}
}

func TestWriteAtomicStrictRefusesOpenDestination(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	if err := WriteAtomicStrict(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	reader, err := openWindowsFile(extendedReadPath(path), windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, windows.OPEN_EXISTING, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := WriteAtomicStrict(path, []byte("replacement"), 0600); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) && !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Fatalf("replace with open destination = %v, want sharing violation or access denied", err)
	}
	if data, err := ReadFile(path); err != nil || string(data) != "old" {
		t.Fatalf("destination = %q, %v", data, err)
	}
	assertOnlyEntry(t, dir, "record.json")
}

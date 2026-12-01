package platform

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteAtomicWithOpenReader(t *testing.T) {
	if runtime.GOOS != "windows" {
		return
	}
	path := filepath.Join(t.TempDir(), "record.json")
	if err := WriteAtomic(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenOwnerOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := WriteAtomic(path, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	if data, err := ReadFile(path); err != nil || string(data) != "replacement" {
		t.Fatalf("replacement = %q, %v", data, err)
	}
	if data, err := io.ReadAll(reader); err != nil || string(data) != "old" {
		t.Fatalf("old handle = %q, %v", data, err)
	}
}

func TestWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	if err := WriteAtomic(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	old, err := OpenOwnerOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if err := old.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		defer old.Close()
	}
	if err := WriteAtomic(path, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "replacement" {
		t.Fatalf("replacement = %q, %v", data, err)
	}
	if runtime.GOOS != "windows" {
		prev := make([]byte, len("old"))
		if _, err := old.Read(prev); err != nil || string(prev) != "old" {
			t.Fatalf("old handle = %q, %v", prev, err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != 0600 {
			t.Fatalf("replacement mode = %o", got)
		}
	}
	if err := CheckOwnerOnly(path); err != nil {
		t.Fatal(err)
	}
	assertOnlyEntry(t, dir, "record.json")
}

func TestWriteAtomicCleansUpFailedReplace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "existing-dir")
	if err := CreateOwnerOnlyDir(path); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(path, []byte("example"), 0600); err == nil {
		t.Fatal("replacing an existing directory succeeded")
	}
	assertOnlyEntry(t, dir, "existing-dir")
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		t.Fatalf("destination directory = %v, %v", info, err)
	}
}

func TestWriteAtomicStrict(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "record.json")
	for _, data := range []string{"old", "replacement"} {
		if err := WriteAtomicStrict(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "replacement" {
		t.Fatalf("destination = %q, %v", data, err)
	}
	assertOnlyEntry(t, dir, "record.json")
}

func assertOnlyEntry(t *testing.T, dir, name string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != name {
		t.Fatalf("directory entries = %v, want only %s", entries, name)
	}
}

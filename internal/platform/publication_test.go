package platform

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPublicationStaysWithOpenedDirectory(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dest, moved := filepath.Join(parent, "snapshots"), filepath.Join(parent, "moved")
	dir, err := OpenPublicationDir(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()

	rotated := false
	err = dir.Publish(func(w io.Writer) error {
		_, err := io.WriteString(w, "manifest")
		return err
	}, func() (string, error) {
		if err := os.Rename(dest, moved); err != nil {
			if runtime.GOOS == "windows" {
				return "manifest.json", nil
			}
			return "", err
		}
		rotated = true
		return "manifest.json", CreateOwnerOnlyDir(dest)
	})
	if rotated {
		if _, err := os.Lstat(filepath.Join(dest, "manifest.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("publication escaped to the replacement directory: %v", err)
		}
		if err := dir.Verify(); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("verification after rotation: %v", err)
		}
		if runtime.GOOS == "windows" && errors.Is(err, os.ErrPermission) {
			return // The write-through publication refuses a changed directory.
		}
		dest = moved
	}
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "manifest.json"))
	if err != nil || string(got) != "manifest" {
		t.Fatalf("publication in opened directory = %q, %v", got, err)
	}
}

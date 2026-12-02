package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

func physicalTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("failed to resolve temporary directory symlinks")
	}
	return dir
}

func TestPhysicalTempDir(t *testing.T) {
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(t.TempDir(), alias); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, alias)
	}
	t.Run("from alias", func(t *testing.T) {
		dir := physicalTempDir(t)
		physical, err := filepath.EvalSymlinks(dir)
		if err != nil || dir != physical {
			t.Fatal("temporary directory path is not physical")
		}
	})
}

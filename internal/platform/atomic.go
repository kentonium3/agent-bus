package platform

import (
	"os"
	"path/filepath"
)

// WriteAtomic writes a sibling temporary file and durably replaces path.
// POSIX applies perm to the published file. Windows uses an owner-only DACL.
func WriteAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	f, err := atomicTemp(dir)
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()

	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := atomicMode(f, perm.Perm()); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return replaceFile(f.Name(), path, dir)
}

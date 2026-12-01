package platform

import (
	"os"
	"path/filepath"
)

// WriteAtomic writes a sibling temporary file and durably replaces path.
// POSIX applies perm to the published file. Windows uses an owner-only DACL.
// The Windows fallback for open destinations cannot confirm durability.
func WriteAtomic(path string, data []byte, perm os.FileMode) error {
	return writeAtomic(path, data, perm, false)
}

// WriteAtomicStrict replaces path using only the durable replacement operation.
func WriteAtomicStrict(path string, data []byte, perm os.FileMode) error {
	return writeAtomic(path, data, perm, true)
}

func writeAtomic(path string, data []byte, perm os.FileMode, strict bool) error {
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
	return replaceFile(f.Name(), path, dir, strict)
}

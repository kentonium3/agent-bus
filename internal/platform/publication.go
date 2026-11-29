package platform

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// EnsurePublicationDir creates or verifies an owner-only directory and
// persists its entry in the parent before files are published into it.
func EnsurePublicationDir(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	parent := filepath.Dir(path)
	if _, err := VerifiedPath(parent); err != nil {
		return "", err
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		if err := createPublicationDir(path); err != nil && !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	dir, err := OpenOwnerRoot(path)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	return dir.Name(), syncPublicationDir(parent)
}

// PublishAtomic durably publishes an owner-only stream. The caller must hold
// a reservation for path to serialize writers across the final existence check.
func PublishAtomic(path string, write func(io.Writer) error) error {
	dir := filepath.Dir(path)
	f, err := atomicTemp(dir)
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err := atomicMode(f, 0600); err != nil {
		return err
	}
	if err := write(f); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return errors.Join(err, fs.ErrExist)
	}
	return publishNew(f.Name(), path)
}

//go:build unix

package platform

import (
	"os"
	"path/filepath"
)

func syncReleaseFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return file.Sync()
}

func publishDir(staging, final string) error {
	if err := os.Rename(staging, final); err != nil {
		return err
	}
	parent := filepath.Dir(final)
	if err := syncPublishedParent(parent); err != nil {
		return &PublishedUnconfirmed{Err: err}
	}
	if sourceParent := filepath.Dir(staging); sourceParent != parent {
		if err := syncPublishedParent(sourceParent); err != nil {
			return &PublishedUnconfirmed{Err: err}
		}
	}
	return nil
}

func swapPointer(root, path, temp, target string) error {
	if err := os.Symlink(target, temp); err != nil {
		return err
	}
	defer os.Remove(temp)
	if err := os.Rename(temp, path); err != nil {
		return err
	}
	if err := syncPublishedParent(root); err != nil {
		return &PublishedUnconfirmed{Err: err}
	}
	return nil
}

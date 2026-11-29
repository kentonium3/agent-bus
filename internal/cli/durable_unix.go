//go:build unix

package cli

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/platform"
)

var syncAttemptDirectory = syncDirectory

func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func durableMkdir(path string) error {
	if err := platform.CreateOwnerOnlyDir(path); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	if err := syncAttemptDirectory(path); err != nil {
		return err
	}
	return syncAttemptDirectory(filepath.Dir(path))
}

func unlinkAttempt(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return syncAttemptDirectory(filepath.Dir(path))
}

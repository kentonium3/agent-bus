package cli

import (
	"crypto/rand"
	"errors"
	"os"

	"github.com/kentonium3/agent-bus/internal/platform"
	"golang.org/x/sys/windows"
)

// Publication and removal use write-through moves on Windows.
func moveDurably(from, to string) error {
	src, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(src, dst, windows.MOVEFILE_WRITE_THROUGH)
}

func durableMkdir(path string) error {
	tmp := path + ".new-" + rand.Text()
	if err := platform.CreateOwnerOnlyDir(tmp); err != nil {
		return err
	}
	defer os.Remove(tmp)
	err := moveDurably(tmp, path)
	if info, statErr := os.Stat(path); err != nil && statErr == nil && info.IsDir() {
		return nil
	}
	return err
}

func unlinkAttempt(path string) error {
	tmp := path + ".done-" + rand.Text()
	if err := moveDurably(path, tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_ = os.Remove(tmp)
	return nil
}

func syncAttemptDirectory(string) error { return nil }

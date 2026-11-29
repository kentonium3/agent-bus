package platform

import (
	"errors"
	"io/fs"
	"os"
	"time"
)

// StoreLockFile coordinates all database openers within a controller root.
const StoreLockFile = "store.lock"

var ErrLockTimeout = errors.New("file lock timeout")

func lockFile(path string, timeout time.Duration, try func() error, retry func(error) bool) error {
	deadline := time.Now().Add(timeout)
	for {
		err := try()
		if err == nil {
			return nil
		}
		if !retry(err) {
			return &os.PathError{Op: "lock", Path: path, Err: err}
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return &os.PathError{Op: "lock", Path: path, Err: ErrLockTimeout}
		}
		time.Sleep(min(remaining, 25*time.Millisecond))
	}
}

func openLockFile(path string, shared bool) (*os.File, error) {
	f, err := openExistingLock(path, shared)
	if errors.Is(err, fs.ErrNotExist) {
		f, err = createLockFile(path)
		if errors.Is(err, fs.ErrExist) {
			return openExistingLock(path, shared)
		}
	}
	return f, err
}

//go:build unix || windows

package platform

import (
	"errors"
	"io/fs"
	"os"
	"time"
)

// Lock acquires an exclusive lock on a stable owner-only file.
func Lock(path string) (Unlock func() error, err error) {
	return lock(path, false, -1)
}

// LockWithin acquires a stable owner-only file lock within timeout.
func LockWithin(path string, shared bool, timeout time.Duration) (func() error, error) {
	return lock(path, shared, timeout)
}

// LockHeld reports whether another handle holds the lock file at path
// exclusively. It tries a shared lock without waiting and releases it at once.
// It opens only an existing file, so it never creates one: a missing file is
// not held. Any failure other than contention is an error.
func LockHeld(path string) (bool, error) {
	probeOpening(path)
	f, err := openExistingLock(path, true)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	held, err := probeShared(f)
	if err != nil {
		err = &os.PathError{Op: "lock", Path: path, Err: err}
	}
	// Closing the handle releases a lock the probe took.
	return held, errors.Join(err, f.Close())
}

// probeOpening runs just before the probe opens the file; a test removes the file there.
var probeOpening = func(string) {}

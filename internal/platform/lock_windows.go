//go:build windows

package platform

import (
	"errors"
	"io/fs"
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

// Lock acquires an exclusive lock on a stable owner-only file.
func Lock(path string) (Unlock func() error, err error) {
	return lock(path, false, -1)
}

// LockWithin acquires a stable owner-only file lock within timeout.
func LockWithin(path string, shared bool, timeout time.Duration) (func() error, error) {
	return lock(path, shared, timeout)
}

func lock(path string, shared bool, timeout time.Duration) (func() error, error) {
	const share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE
	f, err := createOwnerOnly(path, share)
	if errors.Is(err, fs.ErrExist) {
		f, err = openOwnerOnly(path, windows.GENERIC_READ|windows.GENERIC_WRITE, share, false)
	}
	if err != nil {
		return nil, err
	}
	var region windows.Overlapped
	h := windows.Handle(f.Fd())
	var flags uint32
	if !shared {
		flags |= windows.LOCKFILE_EXCLUSIVE_LOCK
	}
	if timeout >= 0 {
		flags |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	try := func() error { return windows.LockFileEx(h, flags, 0, 1, 0, &region) }
	err = lockFile(path, timeout, try, func(err error) bool { return errors.Is(err, windows.ERROR_LOCK_VIOLATION) })
	if err != nil {
		f.Close()
		return nil, err
	}

	return sync.OnceValue(func() error {
		err := windows.UnlockFileEx(h, 0, 1, 0, &region)
		return errors.Join(err, f.Close())
	}), nil
}

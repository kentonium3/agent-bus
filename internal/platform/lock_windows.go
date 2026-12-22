//go:build windows

package platform

import (
	"errors"
	"os"
	"sync"
	"time"

	"golang.org/x/sys/windows"
)

func lock(path string, shared bool, timeout time.Duration) (func() error, error) {
	f, err := openLockFile(path, shared)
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

func probeShared(f *os.File) (held bool, err error) {
	var region windows.Overlapped
	h := windows.Handle(f.Fd())
	err = windows.LockFileEx(h, windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &region)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, windows.UnlockFileEx(h, 0, 1, 0, &region)
}

const lockShare = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE

func openExistingLock(path string, shared bool) (*os.File, error) {
	access := uint32(windows.GENERIC_READ | windows.GENERIC_WRITE)
	if shared {
		access = windows.GENERIC_READ
	}
	lockOpening(path)
	return openOwnerOnly(path, access, lockShare, false)
}

func createLockFile(path string) (*os.File, error) { return createOwnerOnly(path, lockShare) }

//go:build unix

package platform

import (
	"errors"
	"os"
	"sync"
	"time"

	"golang.org/x/sys/unix"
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
	f, err := openLockFile(path, shared)
	if err != nil {
		return nil, err
	}
	flags := unix.LOCK_EX
	if shared {
		flags = unix.LOCK_SH
	}
	if timeout >= 0 {
		flags |= unix.LOCK_NB
	}
	try := func() error {
		for {
			err := unix.Flock(int(f.Fd()), flags)
			if !errors.Is(err, unix.EINTR) {
				return err
			}
		}
	}
	err = lockFile(path, timeout, try, func(err error) bool { return errors.Is(err, unix.EWOULDBLOCK) })
	if err != nil {
		f.Close()
		return nil, err
	}

	// Closing this descriptor releases the lock.
	return sync.OnceValue(f.Close), nil
}

func openExistingLock(path string, shared bool) (*os.File, error) {
	access := unix.O_RDWR
	if shared {
		access = unix.O_RDONLY
	}
	return openOwnerOnly(path, access, false)
}

func createLockFile(path string) (*os.File, error) { return CreateOwnerOnly(path) }

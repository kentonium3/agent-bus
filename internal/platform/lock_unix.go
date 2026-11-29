//go:build unix

package platform

import (
	"errors"
	"io/fs"
	"os"
	"sync"

	"golang.org/x/sys/unix"
)

// Lock acquires an exclusive lock on a stable owner-only file.
func Lock(path string) (Unlock func() error, err error) {
	f, err := CreateOwnerOnly(path)
	if errors.Is(err, fs.ErrExist) {
		f, err = openOwnerOnly(path, unix.O_RDWR, false)
	}
	if err != nil {
		return nil, err
	}
	for {
		err = unix.Flock(int(f.Fd()), unix.LOCK_EX)
		if !errors.Is(err, unix.EINTR) {
			break
		}
	}
	if err != nil {
		f.Close()
		return nil, &os.PathError{Op: "lock", Path: path, Err: err}
	}
	// Closing this descriptor releases the lock.
	return sync.OnceValue(f.Close), nil
}

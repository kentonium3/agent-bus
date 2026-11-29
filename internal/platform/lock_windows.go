//go:build windows

package platform

import (
	"errors"
	"io/fs"
	"os"
	"sync"

	"golang.org/x/sys/windows"
)

// Lock acquires an exclusive lock on a stable owner-only file.
func Lock(path string) (Unlock func() error, err error) {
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
	if err := windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &region); err != nil {
		f.Close()
		return nil, &os.PathError{Op: "lock", Path: path, Err: err}
	}
	return sync.OnceValue(func() error {
		err := windows.UnlockFileEx(h, 0, 1, 0, &region)
		return errors.Join(err, f.Close())
	}), nil
}

//go:build unix || windows

package platform

import "time"

// Lock acquires an exclusive lock on a stable owner-only file.
func Lock(path string) (Unlock func() error, err error) {
	return lock(path, false, -1)
}

// LockWithin acquires a stable owner-only file lock within timeout.
func LockWithin(path string, shared bool, timeout time.Duration) (func() error, error) {
	return lock(path, shared, timeout)
}

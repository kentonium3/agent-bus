//go:build unix

package platform

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// ReadFile reads a file while allowing concurrent atomic replacement.
func ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// CaptureIdentity observes the named entry with os.Lstat semantics and retains
// its identity for os.SameFile.
func CaptureIdentity(path string) (os.FileInfo, error) { return os.Lstat(path) }

// OwnedByCaller reports whether the entry at path, a final symlink not
// followed, belongs to the calling account.
func OwnedByCaller(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Sys().(*syscall.Stat_t).Uid == uint32(os.Getuid())
}

// CreateOwnerOnly creates a new regular file with mode 0600.
func CreateOwnerOnly(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, err
	}
	if err := f.Chmod(0600); err != nil {
		f.Close()
		os.Remove(path)
		return nil, err
	}
	return f, nil
}

// CreateOwnerOnlyDir creates a new directory with mode 0700. The parent must exist.
func CreateOwnerOnlyDir(path string) error {
	if err := os.Mkdir(path, 0700); err != nil {
		return err
	}
	if err := os.Chmod(path, 0700); err != nil {
		os.Remove(path)
		return err
	}
	return nil
}

// OpenOwnerOnly opens a regular file read-only without following a final
// symlink and verifies ownership and permissions on the opened handle.
func OpenOwnerOnly(path string) (*os.File, error) {
	return openOwnerOnly(path, unix.O_RDONLY, false)
}

// CheckOwnerOnly verifies the owner and mode of a regular file or directory.
func CheckOwnerOnly(path string) error {
	f, err := openOwnerOnly(path, unix.O_RDONLY, true)
	if err != nil {
		return err
	}
	return f.Close()
}

// CheckOwnerOnlyFile verifies an open regular file's ownership and permissions.
func CheckOwnerOnlyFile(f *os.File) error { return checkOwnerFile(f, false) }

func openOwnerOnly(path string, access int, allowDir bool) (*os.File, error) {
	return openOwnerOnlyAt(unix.AT_FDCWD, path, access, allowDir)
}

func openOwnerOnlyAt(dir int, path string, access int, allowDir bool) (*os.File, error) {
	// Nonblocking prevents a FIFO from hanging the caller before the type check.
	fd, err := unix.Openat(dir, path, access|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	f := os.NewFile(uintptr(fd), path)
	if err := checkOwnerFile(f, allowDir); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// RepairOwnerOnly repairs a verified regular file or directory in place.
func RepairOwnerOnly(path string, before os.FileInfo, executable bool) (bool, error) {
	f, info, err := OpenVerifiedOwner(path, before)
	if err != nil {
		return false, err
	}
	defer f.Close()
	want := os.FileMode(0600)
	if info.IsDir() || executable {
		want = 0700
	}
	if info.Mode()&^os.ModeType == want {
		return false, nil
	}
	err = f.Chmod(want)
	return err == nil, err
}

// OpenVerifiedOwner opens the expected regular file or directory read-only,
// without following a final symlink or requiring owner-only permissions.
func OpenVerifiedOwner(path string, before os.FileInfo) (*os.File, os.FileInfo, error) {
	if !(before.IsDir() || before.Mode().IsRegular()) {
		return nil, nil, os.ErrPermission
	}
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	info, err := f.Stat()
	if err != nil || !os.SameFile(before, info) || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		f.Close()
		return nil, nil, os.ErrPermission
	}
	return f, info, nil
}

// RepairPointerOwnerOnly verifies the symlink owner. Unix links have no useful mode.
func RepairPointerOwnerOnly(path string, before os.FileInfo) (bool, error) {
	info, err := os.Lstat(path)
	if err != nil || !os.SameFile(before, info) || info.Mode()&os.ModeSymlink == 0 ||
		info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return false, os.ErrPermission
	}
	return false, nil
}

func checkOwnerFile(f *os.File, allowDir bool) error {
	info, err := f.Stat()
	if err == nil {
		mode := info.Mode()
		want := os.FileMode(0600)
		if allowDir && mode.IsDir() {
			want = 0700
		}
		if !(mode.IsRegular() || allowDir && mode.IsDir()) ||
			mode.Perm() != want || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
			err = &os.PathError{Op: "check owner-only access", Path: f.Name(), Err: os.ErrPermission}
		}
	}
	return err
}

//go:build unix

package platform

import (
	"crypto/rand"
	"errors"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func publishUserFile(dir, name string, data []byte) error {
	entry, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	fd, err := unix.Open(dir, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	parent := os.NewFile(uintptr(fd), dir)
	defer parent.Close()
	info, err := parent.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(entry, info) || info.Mode().Perm()&0022 != 0 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return os.ErrPermission
	}

	temp := "." + name + ".tmp-" + rand.Text()
	child, err := unix.Openat(fd, temp, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	defer unix.Unlinkat(fd, temp, 0)
	file := os.NewFile(uintptr(child), temp)
	defer file.Close()
	if err := file.Chmod(0600); err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}

	var target unix.Stat_t
	err = unix.Fstatat(fd, name, &target, unix.AT_SYMLINK_NOFOLLOW)
	switch {
	case err == nil && target.Mode&unix.S_IFMT != unix.S_IFREG:
		return os.ErrPermission
	case err != nil && !errors.Is(err, unix.ENOENT):
		return err
	}
	if err := unix.Renameat(fd, temp, fd, name); err != nil {
		return err
	}
	return parent.Sync()
}

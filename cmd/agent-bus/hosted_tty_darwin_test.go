//go:build hostedintegration && darwin

package main

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/unix"
)

const hostedGetTermios = unix.TIOCGETA

func hostedFlushInput(fd int) error { return unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, 1) } // 1 is FREAD

func hostedWaitReadable(fd int, timeoutMs int) (bool, error) {
	if fd < 0 || fd >= unix.FD_SETSIZE {
		return false, unix.EINVAL
	}
	var readSet unix.FdSet
	readSet.Set(fd)
	timeout := unix.NsecToTimeval(int64(timeoutMs) * 1_000_000)
	_, err := unix.Select(fd+1, &readSet, nil, nil, &timeout)
	if err == unix.EINTR {
		return false, nil
	}
	return err == nil && readSet.IsSet(fd), err
}

func hostedPTYName(master int) (string, error) {
	err := errors.Join(unix.IoctlSetInt(master, unix.TIOCPTYGRANT, 0), unix.IoctlSetInt(master, unix.TIOCPTYUNLK, 0))
	var name [128]byte
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(master), unix.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0]))); errno != 0 {
		err = errors.Join(err, errno)
	}
	return unix.ByteSliceToString(name[:]), err
}

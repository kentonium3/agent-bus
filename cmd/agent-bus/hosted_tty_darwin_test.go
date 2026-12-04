//go:build hostedintegration && darwin

package main

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/unix"
)

const hostedGetTermios = unix.TIOCGETA

func hostedFlushInput(fd int) error { return unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, 1) } // 1 is FREAD

func hostedPTYName(master int) (string, error) {
	err := errors.Join(unix.IoctlSetInt(master, unix.TIOCPTYGRANT, 0), unix.IoctlSetInt(master, unix.TIOCPTYUNLK, 0))
	var name [128]byte
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(master), unix.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0]))); errno != 0 {
		err = errors.Join(err, errno)
	}
	return unix.ByteSliceToString(name[:]), err
}

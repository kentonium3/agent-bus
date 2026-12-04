//go:build hostedintegration && linux

package main

import (
	"errors"
	"strconv"

	"golang.org/x/sys/unix"
)

const hostedGetTermios = unix.TCGETS

func hostedFlushInput(fd int) error { return unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH) }

func hostedPTYName(master int) (string, error) {
	number, err := unix.IoctlGetInt(master, unix.TIOCGPTN)
	return "/dev/pts/" + strconv.Itoa(number), errors.Join(err, unix.IoctlSetPointerInt(master, unix.TIOCSPTLCK, 0))
}

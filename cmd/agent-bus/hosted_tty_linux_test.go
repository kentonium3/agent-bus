//go:build hostedintegration && linux

package main

import (
	"errors"
	"strconv"

	"golang.org/x/sys/unix"
)

const hostedGetTermios = unix.TCGETS

func hostedFlushInput(fd int) error { return unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH) }

func hostedWaitReadable(fd int, timeoutMs int) (bool, error) {
	polls := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	n, err := unix.Poll(polls, timeoutMs)
	if err == unix.EINTR {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	events := polls[0].Revents
	readable := n > 0 && events&unix.POLLIN != 0
	if !readable && events&(unix.POLLNVAL|unix.POLLERR|unix.POLLHUP) != 0 {
		return false, errHostedTTY
	}
	return readable, nil
}

func hostedPTYName(master int) (string, error) {
	number, err := unix.IoctlGetInt(master, unix.TIOCGPTN)
	return "/dev/pts/" + strconv.Itoa(number), errors.Join(err, unix.IoctlSetPointerInt(master, unix.TIOCSPTLCK, 0))
}

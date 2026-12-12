//go:build linux

package cli

import "golang.org/x/sys/unix"

func flushTTYInput(fd int) error { return nil }

func waitTTYReadable(fd int, timeoutMs int) (bool, error) {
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
		return false, unix.EIO
	}
	return readable, nil
}

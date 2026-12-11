//go:build darwin

package cli

import "golang.org/x/sys/unix"

func flushTTYInput(fd int) error { return unix.IoctlSetPointerInt(fd, unix.TIOCFLUSH, 1) } // 1 is FREAD

func waitTTYReadable(fd int, timeoutMs int) (bool, error) {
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

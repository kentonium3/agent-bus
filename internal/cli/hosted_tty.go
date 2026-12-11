//go:build linux || darwin

package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sys/unix"
)

// ReadHostedTTY reads one bounded line from the foreground terminal with echo disabled.
// setAndFlush applies terminal modes; unread input is flushed by it on Linux and separately on Darwin.
func ReadHostedTTY(ctx context.Context, stdin *os.File, prompt string, get, setAndFlush uint) (line string, ok bool) {
	if group, err := unix.IoctlGetInt(int(stdin.Fd()), unix.TIOCGPGRP); err != nil || group != unix.Getpgrp() {
		return "", false
	}
	fd, err := unix.Open("/dev/tty", unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return "", false
	}
	defer unix.Close(fd)
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer stop()
	saved, err := unix.IoctlGetTermios(fd, get)
	if err != nil {
		return "", false
	}
	defer func() {
		setErr := unix.IoctlSetTermios(fd, setAndFlush, saved)
		flushErr := flushTTYInput(fd)
		if setErr != nil || flushErr != nil || ctx.Err() != nil {
			line, ok = "", false
		}
	}()
	private := *saved
	private.Lflag = (private.Lflag | unix.ICANON) &^ (unix.ECHO | unix.ECHONL)
	setErr := unix.IoctlSetTermios(fd, setAndFlush, &private)
	flushErr := flushTTYInput(fd)
	if setErr != nil || flushErr != nil {
		return "", false
	}
	if n, err := unix.Write(fd, []byte(prompt)); err != nil || n != len(prompt) {
		return "", false
	}
	defer unix.Write(fd, []byte("\n"))
	var input [129]byte
	defer clear(input[:])
	for tries := 0; tries < 6000 && ctx.Err() == nil; tries++ {
		ready, err := waitTTYReadable(fd, 50)
		if !ready && err == nil {
			continue
		}
		if err != nil {
			break
		}
		n, err := unix.Read(fd, input[:])
		if err == nil && n >= 2 && input[n-1] == '\n' {
			return string(input[:n-1]), true
		}
		break
	}
	return "", false
}

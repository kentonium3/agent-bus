//go:build hostedintegration && (linux || darwin)

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

var errHostedTTY = errors.New("private_terminal_refused")

func hostedStty(ctx context.Context, tty *os.File, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/stty", args...)
	cmd.Env, cmd.Stdin, cmd.WaitDelay = []string{"LC_ALL=C"}, tty, time.Second
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// readHostedTTY reads one bounded line with echo on the foreground controlling terminal.
// Cancellation is registered first; the saved mode is restored, and partial input flushed, on every path.
func readHostedTTY(ctx context.Context, stdin *os.File, prompt string) (line string, err error) {
	if group, err := unix.IoctlGetInt(int(stdin.Fd()), unix.TIOCGPGRP); err != nil || group != unix.Getpgrp() {
		return "", errHostedTTY
	}
	fd, err := unix.Open("/dev/tty", unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return "", errHostedTTY
	}
	tty := os.NewFile(uintptr(fd), "private-terminal")
	defer tty.Close()
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer stop()
	mode, err := hostedStty(ctx, tty, "-g")
	if err != nil || mode == "" {
		return "", errHostedTTY
	}
	defer func() {
		flushErr := hostedFlushInput(fd)
		if _, restoreErr := hostedStty(context.Background(), tty, mode); flushErr != nil || restoreErr != nil || ctx.Err() != nil {
			line, err = "", errHostedTTY
		}
	}()
	if _, err := hostedStty(ctx, tty, "echo", "echonl", "icanon"); err != nil {
		return "", errHostedTTY
	}
	if n, err := unix.Write(fd, []byte(prompt)); err != nil || n != len(prompt) {
		return "", errHostedTTY
	}
	answered := false
	defer func() {
		if !answered {
			_, _ = unix.Write(fd, []byte("\n"))
		}
	}()
	var input [129]byte
	for tries := 0; tries < 6000 && ctx.Err() == nil; tries++ { // 5 minutes per prompt (lead ruling 2026-12-04, live-run rehearsal)
		if n, err := unix.Poll([]unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}, 50); n != 0 && err != unix.EINTR {
			count, readErr := unix.Read(fd, input[:])
			answered = count > 0 && input[count-1] == '\n'
			if err != nil || readErr != nil || count < 2 || !answered {
				return "", errHostedTTY
			}
			return string(input[:count-1]), nil
		}
	}
	return "", errHostedTTY
}

func TestHostedTTY(t *testing.T) {
	const canary, prompt = "synthetic-terminal-input", "private input: "
	if mode := os.Getenv("AGENT_BUS_4E1_TTY_FIXTURE"); mode != "" {
		ctx, stop := signal.NotifyContext(t.Context(), syscall.SIGUSR1)
		defer stop()
		input, err := readHostedTTY(ctx, os.Stdin, prompt)
		must(t, (mode == "success") == (err == nil) && (err == nil || err == errHostedTTY) &&
			input == map[bool]string{true: canary}[err == nil], "terminal read outcome")
		return
	}
	for _, row := range []struct {
		name, input string
		signal      syscall.Signal
	}{
		{"success", canary + "\n", 0}, {"eof", "\x04", 0}, {"cancel", canary[:9], syscall.SIGUSR1},
		{"interrupt", "", syscall.SIGINT}, {"terminate", "", syscall.SIGTERM}, {"non-tty", "", 0},
		{"partial-interrupt", canary[:9], syscall.SIGINT},
	} {
		t.Run(row.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
			defer cancel()
			master := hostedValue(os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK, 0))(t)
			defer master.Close()
			slave := hostedValue(os.OpenFile(hostedValue(hostedPTYName(int(master.Fd())))(t), os.O_RDWR|unix.O_NOCTTY, 0))(t)
			defer slave.Close()
			must(t, hostedValue(hostedStty(ctx, slave, "-echo", "-echonl", "icanon", "eof", "^D"))(t) == "", "fixture terminal mode")
			mode := hostedValue(hostedStty(ctx, slave, "-g"))(t)
			var stdout, stderr bytes.Buffer
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestHostedTTY$")
			cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = []string{"AGENT_BUS_4E1_TTY_FIXTURE=" + row.name}, slave, &stdout, &stderr
			cmd.WaitDelay, cmd.SysProcAttr = time.Second, &syscall.SysProcAttr{Setsid: true, Setctty: true}
			if row.name == "non-tty" {
				cmd.Stdin, cmd.ExtraFiles, cmd.SysProcAttr.Ctty = nil, []*os.File{slave}, 3
			}
			must(t, cmd.Start() == nil, "start terminal child")
			// One Wait owner; every exit path cancels, then reaps within a bound.
			exited, exit := context.WithCancelCause(context.Background())
			go func() { exit(cmd.Wait()) }()
			defer func() {
				cancel()
				select {
				case <-exited.Done():
				case <-time.After(2 * time.Second):
					t.Error("terminal child reap timed out")
				}
			}()
			if row.name != "non-tty" {
				n := hostedValue(unix.Poll([]unix.PollFd{{Fd: int32(master.Fd()), Events: unix.POLLIN}}, 3000))(t)
				state := hostedValue(unix.IoctlGetTermios(int(slave.Fd()), hostedGetTermios))(t)
				must(t, n == 1 && state.Lflag&unix.ECHO != 0, "echo enabled before terminal input")
			}
			n, err := master.WriteString(row.input)
			must(t, err == nil && n == len(row.input), "inject synthetic input")
			time.Sleep(100 * time.Millisecond) // let injected bytes reach the line discipline before any interruption
			must(t, row.signal == 0 || cmd.Process.Signal(row.signal) == nil, "interrupt terminal child")
			select {
			case <-exited.Done():
				must(t, cmd.ProcessState.Success(), "terminal child completed")
			case <-ctx.Done():
				t.Fatal("terminal child timed out")
			}
			var terminal [1024]byte
			n, _ = unix.Read(int(master.Fd()), terminal[:])
			want := prompt + strings.TrimRight(row.input, "\n\x04") + "\n"
			if row.name == "non-tty" {
				want = ""
			}
			must(t, strings.ReplaceAll(string(terminal[:max(n, 0)]), "\r\n", "\n") == want, "terminal holds the prompt, echoed input and newline")
			for _, capture := range []string{stdout.String(), stderr.String()} {
				must(t, hostedCaptureFailure("terminal", capture, true, canary[:9], prompt) == "", "captured output excludes the prompt and input")
			}
			must(t, hostedValue(hostedStty(ctx, slave, "-g"))(t) == mode, "complete terminal mode restored")
			_, err = master.WriteString("\n") // partial input left unflushed would precede this newline
			fd := int(slave.Fd())             // cached: a later Fd() call would restore blocking mode
			polls := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
			ready := hostedValue(unix.Poll(polls, 1000))(t)
			must(t, err == nil && ready == 1 && polls[0].Revents&unix.POLLIN != 0 && unix.SetNonblock(fd, true) == nil, "newline readable")
			n, _ = unix.Read(fd, terminal[:])
			must(t, string(terminal[:max(n, 0)]) == "\n", "partial input discarded")
		})
	}
}

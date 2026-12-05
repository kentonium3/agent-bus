//go:build hostedintegration && (linux || darwin)

package main

import (
	"bytes"
	"context"
	"errors"
	"io"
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
		readable, err := hostedWaitReadable(fd, 50)
		if err != nil {
			return "", errHostedTTY
		}
		if readable {
			count, readErr := unix.Read(fd, input[:])
			answered = count > 0 && input[count-1] == '\n'
			if readErr != nil || count < 2 || !answered {
				return "", errHostedTTY
			}
			return string(input[:count-1]), nil
		}
	}
	return "", errHostedTTY
}

func TestHostedTTY(t *testing.T) {
	const canary, prompt = "synthetic-terminal-input", "private input: "
	const doneFD, releaseFD, slaveFD = 3, 4, 5 // cmd.ExtraFiles order
	if mode := os.Getenv("AGENT_BUS_4E1_TTY_FIXTURE"); mode != "" {
		done := os.NewFile(doneFD, "terminal-done")
		defer done.Close()
		must(t, unix.SetNonblock(releaseFD, true) == nil, "set terminal release nonblocking")
		release := os.NewFile(releaseFD, "terminal-release")
		defer release.Close()
		ctx, stop := signal.NotifyContext(t.Context(), syscall.SIGUSR1)
		defer stop()
		input, err := readHostedTTY(ctx, os.Stdin, prompt)
		must(t, (mode == "success") == (err == nil) && (err == nil || err == errHostedTTY) &&
			input == map[bool]string{true: canary}[err == nil], "terminal read outcome")
		must(t, release.SetReadDeadline(time.Now().Add(6*time.Second)) == nil, "set terminal release deadline")
		n, err := done.Write([]byte{1})
		must(t, n == 1 && err == nil, "report terminal read outcome")
		var unused [1]byte
		_, err = release.Read(unused[:])
		must(t, err == io.EOF, "wait for terminal release")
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
			masterFD := int(master.Fd())
			must(t, unix.SetNonblock(masterFD, true) == nil, "set terminal master nonblocking")
			slave := hostedValue(os.OpenFile(hostedValue(hostedPTYName(masterFD))(t), os.O_RDWR|unix.O_NOCTTY, 0))(t)
			defer slave.Close()
			must(t, hostedValue(hostedStty(ctx, slave, "-echo", "-echonl", "icanon", "eof", "^D"))(t) == "", "fixture terminal mode")
			mode := hostedValue(hostedStty(ctx, slave, "-g"))(t)
			doneR, doneW, err := os.Pipe()
			must(t, err == nil, "open terminal done pipe")
			defer doneR.Close()
			defer doneW.Close()
			releaseR, releaseW, err := os.Pipe()
			must(t, err == nil, "open terminal release pipe")
			defer releaseR.Close()
			defer releaseW.Close()
			var stdout, stderr bytes.Buffer
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestHostedTTY$")
			cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = []string{"AGENT_BUS_4E1_TTY_FIXTURE=" + row.name}, slave, &stdout, &stderr
			cmd.WaitDelay, cmd.SysProcAttr = time.Second, &syscall.SysProcAttr{Setsid: true, Setctty: true}
			cmd.ExtraFiles = []*os.File{doneW, releaseR}
			if row.name == "non-tty" {
				cmd.Stdin, cmd.SysProcAttr.Ctty = nil, slaveFD
				cmd.ExtraFiles = append(cmd.ExtraFiles, slave)
			}
			must(t, cmd.Start() == nil, "start terminal child")
			_ = doneW.Close()
			_ = releaseR.Close()
			// One Wait owner; every exit path cancels, then reaps within a bound.
			exited, exit := context.WithCancelCause(context.Background())
			go func() { exit(cmd.Wait()) }()
			defer func() {
				cancel()
				_ = master.Close() // discard pending output if the fixture failed before draining it
				select {
				case <-exited.Done():
				case <-time.After(2 * time.Second):
					t.Error("terminal child reap timed out")
				}
			}()
			if row.name != "non-tty" {
				n := hostedValue(unix.Poll([]unix.PollFd{{Fd: int32(masterFD), Events: unix.POLLIN}}, 3000))(t)
				state := hostedValue(unix.IoctlGetTermios(int(slave.Fd()), hostedGetTermios))(t)
				must(t, n == 1 && state.Lflag&unix.ECHO != 0, "echo enabled before terminal input")
			}
			n, err := unix.Write(masterFD, []byte(row.input))
			must(t, err == nil && n == len(row.input), "inject synthetic input")
			time.Sleep(100 * time.Millisecond) // let injected bytes reach the line discipline before any interruption
			must(t, row.signal == 0 || cmd.Process.Signal(row.signal) == nil, "interrupt terminal child")
			done := make(chan error, 1)
			go func() {
				var status [1]byte
				_, err := io.ReadFull(doneR, status[:])
				done <- err
			}()
			var doneErr error
			select {
			case doneErr = <-done:
			case <-exited.Done():
				t.Fatalf("terminal child exited before reporting its outcome: %v", context.Cause(exited))
			case <-ctx.Done():
				t.Fatal("terminal child timed out reporting its outcome")
			}
			// Darwin drains and revokes the controlling tty when the session leader exits.
			var terminal bytes.Buffer
			var chunk [1024]byte
			polls := []unix.PollFd{{Fd: int32(masterFD), Events: unix.POLLIN}}
			for ctx.Err() == nil {
				ready, err := unix.Poll(polls, 100)
				if err == unix.EINTR {
					continue
				}
				must(t, err == nil, "poll terminal output")
				if ready == 0 || polls[0].Revents&unix.POLLIN == 0 {
					break
				}
				n, err := unix.Read(masterFD, chunk[:])
				if err == unix.EINTR {
					continue
				}
				if err == unix.EAGAIN {
					break
				}
				must(t, err == nil, "read terminal output")
				if n == 0 {
					break
				}
				terminal.Write(chunk[:n])
			}
			if doneErr != nil {
				t.Fatalf("read terminal child outcome: %v", doneErr)
			}
			must(t, ctx.Err() == nil, "drain terminal output before deadline")
			want := prompt + strings.TrimRight(row.input, "\n\x04") + "\n"
			if row.name == "non-tty" {
				want = ""
			}
			output := strings.ReplaceAll(terminal.String(), "\r\n", "\n")
			if row.name == "eof" {
				// BSD ECHOCTL echoes EOF as ^D followed by two backspaces.
				output = hostedStripEOFEcho(output, prompt)
			}
			must(t, output == want, "terminal holds the prompt, echoed input and newline")
			must(t, hostedValue(hostedStty(ctx, slave, "-g"))(t) == mode, "complete terminal mode restored")
			_, err = unix.Write(masterFD, []byte("\n")) // unflushed input would precede this newline
			fd := int(slave.Fd())                       // cached: a later Fd() call would restore blocking mode
			polls[0] = unix.PollFd{Fd: int32(fd), Events: unix.POLLIN}
			ready := hostedValue(unix.Poll(polls, 1000))(t)
			must(t, err == nil && ready == 1 && polls[0].Revents&unix.POLLIN != 0 && unix.SetNonblock(fd, true) == nil, "newline readable")
			n, _ = unix.Read(fd, chunk[:])
			must(t, string(chunk[:max(n, 0)]) == "\n", "partial input discarded")
			must(t, releaseW.Close() == nil, "release terminal child")
			select {
			case <-exited.Done():
				must(t, cmd.ProcessState.Success(), "terminal child completed")
			case <-ctx.Done():
				t.Fatal("terminal child timed out after release")
			}
			for _, capture := range []string{stdout.String(), stderr.String()} {
				must(t, hostedCaptureFailure("terminal", capture, true, canary[:9], prompt) == "", "captured output excludes the prompt and input")
			}
		})
	}
}

func hostedStripEOFEcho(output, prompt string) string {
	if tail, ok := strings.CutPrefix(output, prompt+"^D\b\b"); ok {
		return prompt + tail
	}
	return output
}

func TestHostedTTYEOFEcho(t *testing.T) {
	const prompt, echo = "private input: ", "^D\b\b"
	midLine := prompt + "input-" + echo + "-text\n"
	must(t, hostedStripEOFEcho(prompt+echo+"\n", prompt) == prompt+"\n", "remove EOF echo after prompt")
	must(t, hostedStripEOFEcho(midLine, prompt) == midLine, "keep mid-line EOF bytes")
}

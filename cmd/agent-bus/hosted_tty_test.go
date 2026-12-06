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
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/install"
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
	const pairPrompt = "T3 pairing code: "
	const doneFD, releaseFD, slaveFD = 3, 4, 5 // cmd.ExtraFiles order
	if mode := os.Getenv("AGENT_BUS_4E1_TTY_FIXTURE"); mode != "" {
		done := os.NewFile(doneFD, "terminal-done")
		defer done.Close()
		must(t, unix.SetNonblock(releaseFD, true) == nil, "set terminal release nonblocking")
		release := os.NewFile(releaseFD, "terminal-release")
		defer release.Close()
		if strings.HasPrefix(mode, "pair-") {
			// Keep the controlling session alive through terminal inspection on Darwin.
			interrupt := make(chan os.Signal, 1)
			signal.Notify(interrupt, syscall.SIGINT)
			defer signal.Stop(interrupt)
			child := exec.CommandContext(t.Context(), os.Getenv("PAIR_FIXTURE_BIN"), "hosted", "pair", "--root", os.Getenv("PAIR_FIXTURE_ROOT"), "--json")
			child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
			err := child.Run()
			if mode == "pair-cancel" {
				exit, ok := errors.AsType[*exec.ExitError](err)
				must(t, ok && exit.ExitCode() == contract.ExitCode(contract.CodeInterrupted), "shipped pairing interrupted")
			} else {
				must(t, err == nil, "shipped pairing succeeded")
			}
		} else {
			ctx, stop := signal.NotifyContext(t.Context(), syscall.SIGUSR1)
			defer stop()
			input, err := readHostedTTY(ctx, os.Stdin, prompt)
			must(t, (mode == "success") == (err == nil) && (err == nil || err == errHostedTTY) &&
				input == map[bool]string{true: canary}[err == nil], "terminal read outcome")
		}
		must(t, release.SetReadDeadline(time.Now().Add(6*time.Second)) == nil, "set terminal release deadline")
		n, err := done.Write([]byte{1})
		must(t, n == 1 && err == nil, "report terminal read outcome")
		var unused [1]byte
		_, err = release.Read(unused[:])
		must(t, err == io.EOF, "wait for terminal release")
		return
	}
	// FR-007 and P5 guard the operator's code and persistent model settings on the shipped path.
	bin := filepath.Join(t.TempDir(), "agent-bus")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".")
	must(t, build.Run() == nil, "build shipped pairing command")
	dir := hostedValue(filepath.EvalSymlinks(t.TempDir()))(t)
	suite := newHostedSuiteIn(t, t.Context(), hostedProvider{}, dir, bin, bin)
	modelPath := filepath.Join(suite.state, "hosted.json")
	t.Run("missing-root-and-model", func(t *testing.T) {
		// V2 guards against reporting success when no pairing or model update was requested.
		cmd := exec.CommandContext(t.Context(), bin, "hosted", "pair", "--json")
		cmd.Env, cmd.Dir = suite.env, suite.dir
		out, err := cmd.Output()
		got, failure := cliOutcome(nil, "hosted pair without options", out, nil, err, contract.CodeUsageInvalid)
		must(t, failure == "", failure)
		step, _ := got["next_step"].(map[string]any)
		command, _ := step["command"].(string)
		must(t, strings.Contains(command, "--root") && strings.Contains(command, "--model"), "next step names both pairing options")
	})
	t.Run("model-only", func(t *testing.T) {
		checkModels := func(claude, codex string) {
			info := hostedValue(os.Stat(modelPath))(t)
			data := hostedValue(os.ReadFile(modelPath))(t)
			models := hostedDecode[struct{ Models map[string]string }](t, data).Models
			must(t, info.Mode().Perm() == 0600 && len(models) == 2 && models["claude_code"] == claude &&
				models["codex"] == codex, "only the owner can read both model settings")
		}
		run := func(args ...string) {
			cmd := exec.CommandContext(t.Context(), bin, append([]string{"hosted", "pair", "--json"}, args...)...)
			cmd.Env, cmd.Dir = suite.env, suite.dir
			out, err := cmd.Output()
			_, failure := cliOutcome(nil, "hosted pair model-only", out, nil, err, contract.CodeOK)
			must(t, failure == "", failure)
		}
		run("--model", "claude_code=claude-model", "--model", "codex=codex-model")
		checkModels("claude-model", "codex-model")
		run("--model", "codex=updated-model")
		checkModels("claude-model", "updated-model")
	})
	help, err := exec.CommandContext(t.Context(), bin, "hosted", "pair", "--help").Output()
	if err != nil || !bytes.Contains(help, []byte("--model")) {
		t.Fatal("shipped hosted pair is missing its pairing and model options")
	}
	for _, row := range []struct {
		name, input string
		signal      syscall.Signal
	}{
		{"success", canary + "\n", 0}, {"eof", "\x04", 0}, {"cancel", canary[:9], syscall.SIGUSR1},
		{"interrupt", "", syscall.SIGINT}, {"terminate", "", syscall.SIGTERM}, {"non-tty", "", 0},
		{"partial-interrupt", canary[:9], syscall.SIGINT},
		{"pair-cancel", "", syscall.SIGINT}, {"pair-success", "", 0},
	} {
		t.Run(row.name, func(t *testing.T) {
			pairing := strings.HasPrefix(row.name, "pair-")
			var double *t3double.Fixture
			var base, tokenPath string
			input := row.input
			var pairSuite *hostedSuite
			if pairing {
				double = t3double.New(nil)
				base = double.Base(t)
				dir := hostedValue(filepath.EvalSymlinks(t.TempDir()))(t)
				pairSuite = newHostedSuiteIn(t, t.Context(), hostedProvider{}, dir, bin, bin)
				tokenPath = filepath.Join(pairSuite.root, "t3-pairing.json")
				input = double.Code() + "\n"
				if row.signal != 0 {
					input = double.Code() // Leave the full code pending when SIGINT arrives.
				}
				const origin = "https://fixture.invalid"
				pairSuite.call(bin, contract.CodeOK, "controller", "configure", "--hat", managedHat, "--origin", origin, "--listen", "127.0.0.1:1")
				cfg := cli.Config{SchemaVersion: 1, Hat: managedHat, Origin: origin, Machine: managedMachine,
					TrustRootFile: filepath.Join(pairSuite.root, "trust-root.crt"), ProviderProgram: bin}
				must(t, cli.NewLocal(pairSuite.state, pairSuite.state).WriteConfig(cfg, nil) == nil, "configure disposable pairing home")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
			defer cancel()
			master := hostedValue(os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK, 0))(t)
			defer master.Close()
			masterFD := int(master.Fd())
			must(t, unix.SetNonblock(masterFD, true) == nil, "set terminal master nonblocking")
			slave := hostedValue(os.OpenFile(hostedValue(hostedPTYName(masterFD))(t), os.O_RDWR|unix.O_NOCTTY, 0))(t)
			defer slave.Close()
			echo, echoNL := "-echo", "-echonl"
			if pairing {
				echo, echoNL = "echo", "echonl"
			}
			must(t, hostedValue(hostedStty(ctx, slave, echo, echoNL, "icanon", "eof", "^D"))(t) == "", "fixture terminal mode")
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
			if pairing {
				cmd.Env = append(cmd.Env, pairSuite.env...)
				cmd.Env = append(cmd.Env, "T3CODE_HOME="+base, "PAIR_FIXTURE_BIN="+bin, "PAIR_FIXTURE_ROOT="+pairSuite.root)
				cmd.Dir = pairSuite.dir
			}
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
				must(t, n == 1, "terminal prompt arrived before input")
				if pairing {
					must(t, state.Lflag&(unix.ECHO|unix.ECHONL) == 0, "pairing disabled echo before code input")
				} else {
					must(t, state.Lflag&unix.ECHO != 0, "live fixture enabled echo before input")
				}
			}
			n, err := unix.Write(masterFD, []byte(input))
			must(t, err == nil && n == len(input), "inject synthetic input")
			time.Sleep(100 * time.Millisecond) // let injected bytes reach the line discipline before any interruption
			if pairing && row.signal != 0 {
				must(t, syscall.Kill(-cmd.Process.Pid, row.signal) == nil, "interrupt shipped pairing in its terminal group")
			} else {
				must(t, row.signal == 0 || cmd.Process.Signal(row.signal) == nil, "interrupt terminal child")
			}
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
			if pairing {
				want = pairPrompt + "\n"
			}
			if row.name == "non-tty" {
				want = ""
			}
			output := strings.ReplaceAll(terminal.String(), "\r\n", "\n")
			if row.name == "eof" {
				// BSD ECHOCTL echoes EOF as ^D followed by two backspaces.
				output = hostedStripEOFEcho(output, prompt)
			}
			must(t, output == want, "terminal output is limited to expected input and prompt display")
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
			if pairing {
				for channel, capture := range map[string]string{"pty": terminal.String(), "stdout": stdout.String(), "stderr": stderr.String()} {
					must(t, hostedCaptureFailure(channel, capture, true, double.Code(), double.Bearer(), tokenPath, filepath.Base(tokenPath)) == "",
						"pairing code, bearer and token path absent from "+channel)
				}
				wantCode := contract.CodeOK
				if row.signal != 0 {
					wantCode = contract.CodeInterrupted
				}
				// The session fixture emits its own test status after the CLI result.
				result, _, _ := bytes.Cut(stdout.Bytes(), []byte("\n"))
				got := hostedDecode[struct{ Code contract.Code }](t, result)
				must(t, got.Code == wantCode, "shipped pairing result code")
				if row.signal == 0 {
					bearer, _, code := install.LoadT3Pairing(pairSuite.root, "", "", double.EnvironmentID())
					must(t, double.Counts().Exchange == 1 && double.Counts().Descriptor >= 2 &&
						code == contract.CodeOK && bearer == double.Bearer(), "exchange and descriptor recheck published the pairing")
				} else {
					_, err := os.Lstat(tokenPath)
					must(t, double.Counts().Exchange == 0 && os.IsNotExist(err), "interruption leaves no exchange or publication")
				}
				return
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

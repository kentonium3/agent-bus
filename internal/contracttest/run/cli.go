package run

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type actorDirs struct {
	home, config, state string
}

func (x *executor) actor(actor string) (actorDirs, error) {
	if actor == "" || actor == "." || !filepath.IsLocal(actor) || strings.ContainsAny(actor, "/\\:") {
		return actorDirs{}, errors.New("invalid actor")
	}
	base := filepath.Join(x.tmp, "actors", actor)
	dirs := actorDirs{filepath.Join(base, "home"), filepath.Join(base, "config"), filepath.Join(base, "state")}
	for _, dir := range []string{dirs.home, dirs.config, dirs.state} {
		if err := x.workspaceMkdir(dir, 0700); err != nil {
			return actorDirs{}, errors.New("cannot create actor directories")
		}
	}
	return dirs, nil
}

func (x *executor) command(ctx context.Context, actor string, args []string, extra map[string]string) (*exec.Cmd, error) {
	if x.cli == "" {
		return nil, errors.New("CLI binary required")
	}
	dirs, err := x.actor(actor)
	if err != nil {
		return nil, err
	}
	env := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dirs.home,
		"XDG_CONFIG_HOME=" + dirs.config, "XDG_STATE_HOME=" + dirs.state}
	if runtime.GOOS == "windows" {
		env = append(env, "SystemRoot="+os.Getenv("SystemRoot"))
	}
	for name, value := range extra {
		if !strings.HasPrefix(strings.ToUpper(name), "AGENT_BUS_") {
			env = append(env, name+"="+value)
		}
	}
	child := exec.CommandContext(ctx, x.cli, args...)
	child.Dir, child.Env = dirs.home, env
	child.WaitDelay = 2 * time.Second
	return child, nil
}

type signalArgs struct {
	Name         string
	On           string
	AfterSeconds json.RawMessage `json:"after_seconds"`
}

func (x *executor) runCLI(ctx context.Context, step *model.CLIStep, label string) (match.CLIResult, error) {
	var result match.CLIResult
	if len(step.Argv) == 0 || step.Argv[0] != "agent-bus" {
		return result, errors.New("argv[0] is not agent-bus")
	}
	key := scopedLabel(ctx, label)
	if label != "" {
		if err := x.labels.reserve(key); err != nil {
			return result, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, httpTimeout)
	defer cancel()
	child, err := x.command(ctx, step.Actor, step.Argv[1:], step.Env)
	if err != nil {
		return result, err
	}
	var stdout, stderr bytes.Buffer
	child.Stdout, child.Stderr = &stdout, &stderr
	if step.StdinText != nil {
		child.Stdin = strings.NewReader(*step.StdinText)
	}
	if step.StdinHold {
		reader, writer, err := os.Pipe()
		if err != nil {
			return result, errors.New("cannot open stdin pipe")
		}
		defer writer.Close()
		defer reader.Close()
		child.Stdin = reader
		if step.StdinText != nil {
			// A pipe whose write end remains open also supports a text prefix.
			go func() { _, _ = writer.WriteString(*step.StdinText) }()
		}
	}
	if step.StdoutClosed {
		reader, writer, err := os.Pipe()
		if err != nil {
			return result, errors.New("cannot open stdout pipe")
		}
		reader.Close()
		defer writer.Close()
		child.Stdout = writer
	}

	var signal syscall.Signal
	var delay time.Duration
	var replyHeld <-chan struct{}
	if len(step.Signal) > 0 && string(step.Signal) != "null" {
		var args signalArgs
		if json.Unmarshal(step.Signal, &args) != nil ||
			(args.On != "" && args.On != "relay_reply") || (args.On != "" && args.AfterSeconds != nil) {
			return result, errors.New("invalid CLI signal")
		}
		switch args.Name {
		case "SIGINT":
			signal = syscall.SIGINT
		case "SIGTERM":
			signal = syscall.SIGTERM
		case "SIGKILL":
			signal = syscall.SIGKILL
		default:
			return result, errors.New("unknown CLI signal")
		}
		if args.On == "relay_reply" {
			replyHeld = x.relayState().replyGeneration()
		} else if args.AfterSeconds != nil {
			var after float64
			if json.Unmarshal(args.AfterSeconds, &after) != nil {
				return result, errors.New("invalid CLI signal")
			}
			delay, err = seconds(after)
			if err != nil || delay < 0 {
				return result, errors.New("invalid CLI signal delay")
			}
		}
	}
	start := time.Now()
	if err := child.Start(); err != nil {
		return result, errors.New("cannot start CLI")
	}
	var sent chan bool
	var timer *time.Timer
	var childDone chan struct{}
	if replyHeld != nil {
		childDone = make(chan struct{})
		sent = make(chan bool, 1)
		go func() {
			select {
			case <-replyHeld:
				sent <- child.Process.Signal(signal) == nil
			case <-childDone:
				sent <- false
			case <-ctx.Done():
				sent <- false
			}
		}()
	} else if signal != 0 {
		sent = make(chan bool, 1)
		timer = time.AfterFunc(delay, func() { sent <- child.Process.Signal(signal) == nil })
	}
	waitErr := child.Wait()
	signalDelivered := timer != nil && !timer.Stop() && <-sent
	if childDone != nil {
		close(childDone)
		signalDelivered = <-sent
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return result, errors.New("timeout")
	}
	if ctx.Err() != nil {
		return result, errors.New("execution canceled")
	}
	var exit *exec.ExitError
	if waitErr != nil && !errors.As(waitErr, &exit) {
		return result, errors.New("cannot collect CLI result")
	}
	if signal != 0 && !signalDelivered {
		return result, errors.New("requested CLI signal was not delivered")
	}
	if signalDelivered {
		status, ok := child.ProcessState.Sys().(syscall.WaitStatus)
		result.Killed = ok && status.Signaled() && status.Signal() == signal
	}
	result.Exit, result.Elapsed = child.ProcessState.ExitCode(), time.Since(start)
	result.Stdout, result.Stderr = stdout.Bytes(), stderr.Bytes()
	result.StdoutClosed = step.StdoutClosed
	if label != "" {
		x.labels.capture(key, result.Stderr)
	}
	return result, nil
}

func (x *executor) assertStderr(ctx context.Context, label string, names []string) error {
	if !labelPattern.MatchString(label) {
		return errors.New("stderr_assert: invalid step label")
	}
	data, ok := x.labels.lookup(scopedLabel(ctx, label))
	if !ok {
		return fmt.Errorf("stderr_assert: unresolved step label %q", label)
	}
	if len(names) == 0 {
		return errors.New("stderr_assert: not_contains_vars is required")
	}
	values, err := x.vars.texts(names)
	if err != nil {
		return err
	}
	if err := match.StderrNotContains(data, values); err != nil {
		// Matcher's pointer contains only the forbidden needle index.
		if mismatch, ok := err.(match.Mismatch); ok {
			index := strings.TrimPrefix(mismatch.Pointer, "/stderr_not_contains/")
			return fmt.Errorf("stderr_assert: step %q stderr contains not_contains_vars[%s]", label, index)
		}
		return fmt.Errorf("stderr_assert: step %q stderr contains a forbidden value", label)
	}
	return nil
}

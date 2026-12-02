package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type Runner func(ctx context.Context, program string, args []string, env []string) (stdout []byte, exitCode int, err error)

type managerExec struct {
	program, base string
	run           Runner
	missing       bool
	timeout       time.Duration
}

func executable(program, base string, run Runner) managerExec {
	m := managerExec{program: program, base: base, run: run, missing: program == "", timeout: 20 * time.Second}
	if run == nil && !m.missing {
		info, err := os.Stat(program)
		m.missing = err != nil || !info.Mode().IsRegular()
		m.run = runManager
	}
	return m
}

func runManager(ctx context.Context, program string, args, env []string) ([]byte, int, error) {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env = append([]string{}, env...)
	cmd.Stderr = io.Discard
	cmd.WaitDelay = 50 * time.Millisecond
	out, err := cmd.Output() // Stderr is discarded.
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out, exit.ExitCode(), nil
	}
	return out, 0, err
}

func (m managerExec) call(ctx context.Context, env []string, args ...string) ([]byte, int, error) {
	callCtx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()
	if err := callCtx.Err(); err != nil {
		return nil, 0, err
	}
	if m.missing {
		return nil, 0, managerFailure(m.base, -1)
	}
	out, code, err := m.run(callCtx, m.program, args, env)
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	if _, ok := err.(*platform.PowerShellError); ok {
		return nil, code, err
	}
	if err := callCtx.Err(); err != nil {
		return nil, 0, err
	}
	if err != nil {
		return nil, 0, managerFailure(m.base, code)
	}
	return out, code, nil
}

func managerFailure(program string, code int) error {
	return fmt.Errorf("%s exit %d", program, code)
}

func (m managerExec) available(err error, manager, reason string) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return err
	}
	if m.missing {
		reason = "manager_missing"
	} else if err == nil {
		return err
	}
	return contract.Refuse(contract.CodeServiceUnavailable).WithData(map[string]string{"manager": manager, "reason": reason})
}

func positivePID(text string) int {
	pid, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || pid < 1 {
		return 0
	}
	return pid
}

func (m managerExec) checked(code int, err error) error {
	if err == nil && code != 0 {
		return managerFailure(m.base, code)
	}
	return err
}

package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type State string

const (
	Absent     State = "absent"
	Inactive   State = "inactive"
	Activating State = "activating"
	Active     State = "active"
	Failed     State = "failed"
	Unknown    State = "unknown"
)

type Status struct {
	State State
	PID   int // Zero when unavailable, including on Windows.
}

type Manager interface {
	Name() string
	Available(context.Context) error
	Register(context.Context, Unit, []byte) (file string, err error)
	Start(ctx context.Context, name string) error
	Stop(ctx context.Context, name string) error
	Active(ctx context.Context, name string) (Status, error)
	Registered(ctx context.Context, name string) (exec string, args []string, err error)
	// Remove uses the unit record's native file path for the Task Scheduler XML copy.
	Remove(ctx context.Context, name, file string) error
}

// ForOS selects an adapter. A nil runner uses the native manager executable.
func ForOS(goos string, run Runner) (Manager, error) {
	switch goos {
	case "linux":
		return newSystemd(run), nil
	case "darwin":
		return newLaunchd(run), nil
	case "windows":
		return newTaskScheduler(run), nil
	default:
		return nil, contract.Refuse(contract.CodeUnsupported)
	}
}

func SameCommand(exec string, args []string, wantExec, bus string) bool {
	return exec == wantExec && slices.Equal(args, []string{"controller", "run", "--root", bus})
}

// sameCommand compares a registered command with the unit's own kind.
func (u Unit) sameCommand(exec string, args []string) bool {
	if u.Kind == KindAutostart {
		return exec == u.Exe && slices.Equal(args, autostartArgs)
	}
	return SameCommand(exec, args, u.Exe, u.BusRoot)
}

func publishUnit(ctx context.Context, file string, content []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Dir(file)
	if os.MkdirAll(dir, 0700) != nil || platform.PublishUserFile(dir, filepath.Base(file), content) != nil {
		return errors.New("could not publish service unit")
	}
	return nil
}

func removeUnit(ctx context.Context, file string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("could not remove service unit file")
	}
	return nil
}

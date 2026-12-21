package launcher

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// Foreground is a provider running on the invoking terminal's own handles.
// It shares nothing with Child: no control data, no lock and no deadline.
type Foreground struct {
	Identity ProcessIdentity
	cmd      *exec.Cmd
}

// StartForeground spawns the provider with the terminal handles inherited.
// A nil environment inherits the invoking profile.
func StartForeground(launch Launch, stdin, stdout, stderr *os.File) (*Foreground, error) {
	if !contract.ValidLaunchID(launch.ID) || !filepath.IsAbs(launch.Program) || !filepath.IsAbs(launch.Directory) {
		return nil, errors.New("invalid foreground launch")
	}
	cmd := exec.Command(launch.Program, launch.Args...)
	cmd.Dir, cmd.Env = launch.Directory, launch.Environment
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	// An unreadable identity leaves the journal without one, which probes as unknown.
	identity, _ := IdentifyProcess(cmd.Process.Pid)
	return &Foreground{Identity: identity, cmd: cmd}, nil
}

// Wait returns when the provider exits. The operator ends it; nothing here does.
func (f *Foreground) Wait() { _ = f.cmd.Wait() }

// Interactive reports whether every file is a terminal-like character device.
func Interactive(files ...*os.File) bool {
	for _, file := range files {
		info, err := file.Stat()
		if err != nil || info.Mode()&os.ModeCharDevice == 0 {
			return false
		}
	}
	return true
}

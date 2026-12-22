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
	identity, err := IdentifyProcess(cmd.Process.Pid)
	f := &Foreground{Identity: identity, cmd: cmd}
	if err != nil { // No evidence could ever name this process, so it must not keep running.
		f.Abort()
	}
	return f, err
}

// Abort ends a provider whose launch cannot be recorded. The unreaped child
// keeps its pid, so this cannot reach another process.
func (f *Foreground) Abort() { _ = f.cmd.Process.Kill(); f.Wait() }

// Wait returns when the provider exits. The operator ends it; nothing here does.
func (f *Foreground) Wait() { _ = f.cmd.Wait() }

// Interactive reports whether every file is a real terminal. A redirect to a
// character device such as the null device is not one.
func Interactive(files ...*os.File) bool {
	for _, file := range files {
		if file == nil || !isTerminal(file.Fd()) {
			return false
		}
	}
	return true
}

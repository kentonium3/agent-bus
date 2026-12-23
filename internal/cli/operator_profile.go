package cli

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/core"
)

// OperatorProfile is the profile a seat's operator commands run in.
type OperatorProfile = core.OperatorProfile

// OperatorCommand renders an operator command for this machine's shell (C-6).
func OperatorCommand(profile *OperatorProfile, command string) string {
	return core.OperatorCommand(profile, runtime.GOOS == "windows", command)
}

// OperatorWord renders one argument of an operator command for this machine's shell.
func OperatorWord(value string) string { return core.ShellWord(runtime.GOOS == "windows", value) }

// OperatorProfile names this client profile for rendering operator commands.
// The default profile is nil, so its commands carry no prefix.
func (l *Local) OperatorProfile() *OperatorProfile {
	home := os.Getenv("HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	if l.configDir == filepath.Join(home, ".config", "agent-bus") && l.stateDir == filepath.Join(home, ".local", "state", "agent-bus") {
		return nil
	}
	return &OperatorProfile{ConfigHome: filepath.Dir(l.configDir), StateHome: filepath.Dir(l.stateDir)}
}

// SeatDir holds a seat's local provisioning files on its machine.
func (l *Local) SeatDir(seat string) string { return filepath.Join(l.stateDir, "seats", seat) }

// HasBaseCredential reports whether this profile holds the base credential a
// seat's first join presents.
func (l *Local) HasBaseCredential() (bool, error) {
	st, err := l.loadBearers()
	return st.Base != nil, err
}

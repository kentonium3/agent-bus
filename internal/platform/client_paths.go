package platform

import (
	"os"
	"path/filepath"
)

const (
	AttemptLocksDir   = "attempt-locks"
	AttemptLockSuffix = ".lock"
)

// ClientDirVariable names one directory for the client's config and state.
// An attended seat is given its own profile through it (#328).
const ClientDirVariable = "AGENT_BUS_CLIENT_DIR"

func ClientConfigDir() (string, error) { return clientDir("XDG_CONFIG_HOME", ".config") }

func ClientStateDir() (string, error) {
	return clientDir("XDG_STATE_HOME", filepath.Join(".local", "state"))
}

// ClientHome is the home folder that the client's default folders are under.
func ClientHome() (string, error) {
	if home := os.Getenv("HOME"); home != "" {
		return home, nil
	}
	return os.UserHomeDir()
}

func clientDir(variable, fallback string) (string, error) {
	if dir, selected := os.LookupEnv(ClientDirVariable); selected {
		if !filepath.IsAbs(dir) { // Empty or relative: never a fallback to the invoking profile.
			return "", os.ErrInvalid
		}
		return dir, nil
	}
	dir := os.Getenv(variable)
	if dir == "" {
		home, err := ClientHome()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, fallback)
	}
	return filepath.Join(dir, "agent-bus"), nil
}

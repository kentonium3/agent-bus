package platform

import (
	"os"
	"path/filepath"
)

const (
	AttemptLocksDir   = "attempt-locks"
	AttemptLockSuffix = ".lock"
)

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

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

func clientDir(variable, fallback string) (string, error) {
	dir := os.Getenv(variable)
	if dir == "" {
		home := os.Getenv("HOME")
		if home == "" {
			var err error
			home, err = os.UserHomeDir()
			if err != nil {
				return "", err
			}
		}
		dir = filepath.Join(home, fallback)
	}
	return filepath.Join(dir, "agent-bus"), nil
}

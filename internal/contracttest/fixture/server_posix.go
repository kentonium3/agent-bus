//go:build unix && !linux

package fixture

import "os/exec"

func startServerProcess(child *exec.Cmd, done chan struct{}) error {
	return startChild(child, done)
}

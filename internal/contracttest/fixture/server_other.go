//go:build !unix && !windows

package fixture

import "os/exec"

func startManagedServer(child *exec.Cmd, done chan struct{}, direct bool) error {
	return startChild(child, done)
}

func StopServer(child *exec.Cmd, done chan struct{}) error {
	killChild(child, done)
	return nil
}

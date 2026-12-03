//go:build !windows

package releasefixture

import "os/exec"

// RunChild forwards a command and waits for it.
func RunChild(child *exec.Cmd, _ bool) error { return child.Run() }

//go:build linux

package fixture

import (
	"os/exec"
	"runtime"
	"syscall"
)

func startServerProcess(child *exec.Cmd, done chan struct{}) error {
	child.SysProcAttr.Pdeathsig = syscall.SIGKILL
	started := make(chan error, 1)
	go func() {
		// Linux delivers Pdeathsig when the thread that forked the child exits.
		// Keep that thread alive and reserved until the child has been reaped.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		err := child.Start()
		started <- err
		if err == nil {
			waitServer(child, done)
		}
	}()
	return <-started
}

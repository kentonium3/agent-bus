//go:build linux

package run

import (
	"runtime"
	"syscall"
)

func startServerProcess(server *serverProcess) error {
	server.child.SysProcAttr.Pdeathsig = syscall.SIGKILL
	started := make(chan error, 1)
	go func() {
		// Linux delivers Pdeathsig when the thread that forked the child exits.
		// Keep that thread alive and reserved until the child has been reaped.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		err := server.child.Start()
		started <- err
		if err == nil {
			server.wait()
		}
	}()
	return <-started
}

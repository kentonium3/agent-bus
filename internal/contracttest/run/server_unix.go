//go:build unix

package run

import (
	"syscall"
	"time"
)

// Tests can restore direct-child shutdown and disable Linux parent-death signaling.
var disableManagedServerGroup string

func startManagedServer(server *serverProcess) error {
	if disableManagedServerGroup != "" {
		return server.start()
	}
	server.child.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return startServerProcess(server)
}

func stopManagedServer(server *serverProcess) error {
	child := server.child
	if child.SysProcAttr == nil || !child.SysProcAttr.Setpgid {
		server.killChild()
		return nil
	}

	pid := child.Process.Pid
	if pid <= 1 {
		return nil
	}
	group := -pid
	if err := syscall.Kill(group, syscall.SIGTERM); err != syscall.ESRCH {
		grace := time.NewTimer(2 * time.Second)
		defer grace.Stop()
		poll := time.NewTicker(20 * time.Millisecond)
		defer poll.Stop()
		// The leader can exit before other members of its group.
		for syscall.Kill(group, 0) != syscall.ESRCH {
			select {
			case <-grace.C:
				if syscall.Kill(group, 0) != syscall.ESRCH {
					_ = syscall.Kill(group, syscall.SIGKILL)
				}
				<-server.done
				return nil
			case <-poll.C:
			}
		}
	}
	<-server.done
	return nil
}

//go:build unix

package fixture

import (
	"os/exec"
	"syscall"
	"time"
)

func startManagedServer(child *exec.Cmd, done chan struct{}, direct bool) error {
	if direct {
		return startChild(child, done)
	}
	child.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return startServerProcess(child, done)
}

func StopServer(child *exec.Cmd, done chan struct{}) error {
	if child.SysProcAttr == nil || !child.SysProcAttr.Setpgid {
		killChild(child, done)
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
				<-done
				return nil
			case <-poll.C:
			}
		}
	}
	<-done
	return nil
}

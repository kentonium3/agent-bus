//go:build windows

package fixture

import (
	"os/exec"
	"syscall"
	"time"
)

var generateConsoleCtrlEvent = syscall.NewLazyDLL("kernel32.dll").NewProc("GenerateConsoleCtrlEvent")

func startManagedServer(child *exec.Cmd, done chan struct{}, direct bool) error {
	child.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	return startChild(child, done)
}

func StopServer(child *exec.Cmd, done chan struct{}) error {
	const ctrlBreakEvent = 1
	return GracefulStop(func() error {
		// Without a shared console this can fail, so fall back to a hard kill.
		sent, _, err := generateConsoleCtrlEvent.Call(ctrlBreakEvent, uintptr(child.Process.Pid))
		if sent == 0 {
			return err
		}
		return nil
	}, func() { killChild(child, done) }, done, 10*time.Second)
}

//go:build windows

package run

import (
	"syscall"
	"time"
)

var generateConsoleCtrlEvent = syscall.NewLazyDLL("kernel32.dll").NewProc("GenerateConsoleCtrlEvent")

func startManagedServer(server *serverProcess) error {
	server.child.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	return server.start()
}

func stopManagedServer(server *serverProcess) error {
	const ctrlBreakEvent = 1
	return gracefulStop(func() error {
		// Without a shared console this can fail, so fall back to a hard kill.
		sent, _, err := generateConsoleCtrlEvent.Call(ctrlBreakEvent, uintptr(server.child.Process.Pid))
		if sent == 0 {
			return err
		}
		return nil
	}, server.killChild, server.done, 10*time.Second)
}

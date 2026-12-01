package run

import (
	"errors"
	"io"
	"time"

	"golang.org/x/sys/windows"
)

func terminateStallHelper(pid int, _ io.Reader, deadline time.Time) error {
	helper, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return errors.New("cannot open stall helper process")
	}
	defer windows.CloseHandle(helper)
	if err := windows.TerminateProcess(helper, 1); err != nil {
		return errors.New("cannot terminate stall helper")
	}
	// Forced termination may reset the connection. The process handle is
	// signaled only after the helper has exited.
	wait := max(time.Duration(0), time.Until(deadline))
	if status, err := windows.WaitForSingleObject(helper, uint32(wait.Milliseconds())); err != nil || status != windows.WAIT_OBJECT_0 {
		return errors.New("stall helper did not exit after termination")
	}
	return nil
}

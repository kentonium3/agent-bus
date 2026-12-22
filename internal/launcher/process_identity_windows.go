package launcher

import (
	"strconv"
	"syscall"
	"time"
)

const bootIDExact = false

// An open handle keeps the pid from being reused until it is closed.
func terminate(p ProcessIdentity) error {
	const terminateAndQuery = 0x1001
	handle, err := syscall.OpenProcess(terminateAndQuery, false, uint32(p.PID))
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(handle)
	if p.Probe() != Alive {
		return errNoProcess
	}
	return syscall.TerminateProcess(handle, 1)
}

func isTerminal(fd uintptr) bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(fd), &mode) == nil
}

var getTickCount64 = syscall.NewLazyDLL("kernel32.dll").NewProc("GetTickCount64")

// Boot time is now minus the tick count, in whole seconds.
func systemBootID() (string, error) {
	if err := getTickCount64.Find(); err != nil {
		return "", err
	}
	ticks, _, _ := getTickCount64.Call()
	return strconv.FormatInt(time.Now().Add(-time.Duration(ticks)*time.Millisecond).Unix(), 10), nil
}

func systemProcessStart(pid int) (string, error) {
	const queryLimitedInformation, invalidParameter, stillActive = 0x1000, syscall.Errno(87), 259
	handle, err := syscall.OpenProcess(queryLimitedInformation, false, uint32(pid))
	if err == invalidParameter {
		return "", errNoProcess
	}
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(handle)
	var code uint32
	if err := syscall.GetExitCodeProcess(handle, &code); err != nil {
		return "", err
	}
	if code != stillActive {
		return "", errNoProcess
	}
	var created, exited, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(handle, &created, &exited, &kernel, &user); err != nil {
		return "", err
	}
	return strconv.FormatInt(created.Nanoseconds(), 10), nil
}

package launcher

import (
	"errors"
	"strconv"
	"unsafe"

	"golang.org/x/sys/unix"
)

const bootIDExact = false

// A bare pid can be reused between the check and the signal, so nothing is signalled.
func terminate(ProcessIdentity) error { return errors.New("no stable process handle") }

func isTerminal(fd uintptr) bool {
	_, err := unix.IoctlGetTermios(int(fd), unix.TIOCGETA)
	return err == nil
}

func systemBootID() (string, error) {
	boot, err := unix.SysctlTimeval("kern.boottime")
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(boot.Sec, 10), nil
}

func systemProcessStart(pid int) (string, error) {
	raw, err := unix.SysctlRaw("kern.proc.pid", pid)
	if errors.Is(err, unix.ESRCH) || err == nil && len(raw) == 0 {
		return "", errNoProcess
	}
	if err != nil || len(raw) != unix.SizeofKinfoProc {
		return "", errors.Join(err, errors.New("unreadable process record"))
	}
	info := (*unix.KinfoProc)(unsafe.Pointer(&raw[0]))
	const zombie = 5 // SZOMB
	if int(info.Proc.P_pid) != pid || info.Proc.P_stat == zombie {
		return "", errNoProcess
	}
	started := info.Proc.P_starttime
	return strconv.FormatInt(started.Sec, 10) + "." + strconv.FormatInt(int64(started.Usec), 10), nil
}

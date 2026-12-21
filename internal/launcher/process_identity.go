package launcher

import (
	"errors"
	"os"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

// ProcessIdentity names one provider process exactly, so evidence outlives
// its launcher: a reused pid or another boot is a different process.
type ProcessIdentity struct {
	PID         int
	Start, Boot string
}

var errNoProcess = errors.New("no such process")

// Tests replace the system readers to simulate reuse, reboot and denial.
var readBootID, readProcessStart = systemBootID, systemProcessStart

// BootID identifies the running boot, or is empty when it cannot be read.
func BootID() string {
	id, _ := readBootID()
	return id
}

func IdentifyProcess(pid int) (ProcessIdentity, error) {
	start, err := readProcessStart(pid)
	boot, bootErr := readBootID()
	return ProcessIdentity{PID: pid, Start: start, Boot: boot}, errors.Join(err, bootErr)
}

// SameBoot compares boot ids. A boot id derived from a boot time (macOS,
// Windows) moves with clock corrections; a real reboot moves it further.
func SameBoot(recorded, current string) bool {
	if recorded == current {
		return true
	}
	a, errA := strconv.ParseInt(recorded, 10, 64)
	b, errB := strconv.ParseInt(current, 10, 64)
	return bootSlackSeconds > 0 && errA == nil && errB == nil && max(a-b, b-a) <= bootSlackSeconds
}

// Probe reports absent only on proof: another boot, no such pid, or a pid
// that started at a different time. A failed read is unknown.
func (p ProcessIdentity) Probe() Observation {
	if p.PID <= 0 || p.Start == "" || p.Boot == "" {
		return Unknown
	}
	boot, err := readBootID()
	if err != nil || boot == "" {
		return Unknown
	}
	if !SameBoot(p.Boot, boot) {
		return Absent
	}
	start, err := readProcessStart(p.PID)
	switch {
	case errors.Is(err, errNoProcess):
		return Absent
	case err != nil:
		return Unknown
	case start != p.Start:
		return Absent
	}
	return Alive
}

// Stop terminates the verified process only. The handle is taken before the
// check, so the pid cannot be reused between verification and termination.
func (p ProcessIdentity) Stop() Observation {
	process, err := os.FindProcess(p.PID)
	if err != nil || p.Probe() != Alive {
		return p.Probe()
	}
	defer process.Release()
	if runtime.GOOS == "windows" {
		err = process.Kill()
	} else {
		err = process.Signal(syscall.SIGTERM)
	}
	for range 20 {
		if err != nil || p.Probe() != Alive {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return p.Probe()
}

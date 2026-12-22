package launcher

import (
	"errors"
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

// Rebooted reports proof of another boot. An id derived from the wall clock
// (macOS, Windows) drifts, so there the start stamp or the terminal decides.
func Rebooted(recorded string) bool {
	boot := BootID()
	return bootIDExact && recorded != "" && boot != "" && recorded != boot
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
	if bootIDExact && boot != p.Boot {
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

// Stop terminates the verified process only. Each system's terminate holds a
// handle that cannot move to another process while it verifies and signals.
// Where none exists nothing is signalled and a live process reads as unknown.
func (p ProcessIdentity) Stop() Observation {
	if seen := p.Probe(); seen != Alive {
		return seen
	}
	if terminate(p) != nil {
		if p.Probe() == Absent {
			return Absent
		}
		return Unknown
	}
	for range 20 {
		if p.Probe() != Alive {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return p.Probe()
}

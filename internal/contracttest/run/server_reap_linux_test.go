package run

import (
	"errors"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

func adoptTestOrphans(t *testing.T) {
	t.Helper()
	// Reap the known test PIDs ourselves even when the host's PID 1 does not.
	if err := unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 1, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 0, 0, 0, 0); err != nil {
			t.Error(err)
		}
	})
}

func reapTestOrphan(t *testing.T, pid int) (syscall.WaitStatus, bool) {
	t.Helper()
	var status syscall.WaitStatus
	n, err := syscall.Wait4(pid, &status, syscall.WNOHANG, nil)
	if err != nil && !errors.Is(err, syscall.ECHILD) && !errors.Is(err, syscall.EINTR) {
		t.Errorf("wait for test orphan %d: %v", pid, err)
	}
	return status, n == pid
}

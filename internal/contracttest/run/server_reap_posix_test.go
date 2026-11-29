//go:build unix && !linux

package run

import (
	"syscall"
	"testing"
)

func adoptTestOrphans(*testing.T) {}

func reapTestOrphan(*testing.T, int) (syscall.WaitStatus, bool) {
	return 0, false
}

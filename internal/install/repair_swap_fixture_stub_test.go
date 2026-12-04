//go:build !windows

package install

import "testing"

func snapshotRepairSwap(t *testing.T, _ string) repairSwapSnapshot {
	t.Helper()
	t.Fatal("Windows fixture called on another OS")
	return repairSwapSnapshot{}
}

func widenRepairSwapDACL(t *testing.T, _ string) {
	t.Helper()
	t.Fatal("Windows fixture called on another OS")
}

func replaceRepairSwapFile(t *testing.T, _, _ string) {
	t.Helper()
	t.Fatal("Windows fixture called on another OS")
}

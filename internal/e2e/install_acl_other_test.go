//go:build !windows

package e2e

import "testing"

func TestInstallACLWindows(t *testing.T) {
	t.Skip("protected DACLs and Task Scheduler are Windows-specific")
}

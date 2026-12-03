//go:build !windows

package install

import (
	"os"
	"testing"
)

// The hosted swap pairs skip off Windows; these stubs only keep them building.

func hostedIdentityPending(os.FileInfo) (pending, ok bool) { return false, false }

func hostedSecurity(t *testing.T, _ string) string {
	t.Helper()
	t.Skip("hosted swap fixtures require Windows")
	return ""
}

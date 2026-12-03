//go:build !windows

package install

import "testing"

// The staging swap tests skip before reaching these helpers on other systems.

func stageSwapID(t *testing.T, _ string) stageSwapFileID {
	t.Helper()
	t.Fatal("fixture identity is Windows-only")
	return stageSwapFileID{}
}

func stageSwapSecurity(t *testing.T, _ string) string {
	t.Helper()
	t.Fatal("fixture security is Windows-only")
	return ""
}

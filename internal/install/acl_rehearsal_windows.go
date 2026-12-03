//go:build install_acl_rehearsal

package install

import "os"

// Enable the apply interruption fixture only in the Windows ACL rehearsal build.
func init() {
	applyCheckpoint = func(point string) error {
		if point == os.Getenv("AGENT_BUS_TEST_APPLY_CHECKPOINT") {
			os.Exit(42)
		}
		return nil
	}
}

//go:build !hostedintegration

package core

import "testing"

func TestHostedLaunchAllowed(t *testing.T) {
	// Guard against a shipped provider opening without its flip WP.
	for _, goos := range []string{"linux", "darwin", "windows", "unknown"} {
		for _, provider := range []string{"claude_code", "codex", "unknown"} {
			t.Run(goos+"/"+provider, func(t *testing.T) {
				if got := HostedLaunchAllowed(goos, provider); got != false {
					t.Errorf("admission = %t, want false", got)
				}
			})
		}
	}
}

//go:build !hostedintegration

package core

import "testing"

func TestHostedLaunchAllowed(t *testing.T) {
	// Risk: the Claude Code flip accidentally admits Codex or Windows.
	for _, goos := range []string{"linux", "darwin", "windows", "unknown"} {
		for _, provider := range []string{"claude_code", "codex", "unknown"} {
			t.Run(goos+"/"+provider, func(t *testing.T) {
				want := provider == "claude_code" && (goos == "linux" || goos == "darwin")
				if got := HostedLaunchAllowed(goos, provider); got != want {
					t.Errorf("admission = %t, want %t", got, want)
				}
			})
		}
	}
}

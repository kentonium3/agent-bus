//go:build hostedintegration

package core

import "testing"

func TestHostedLaunchAllowed(t *testing.T) {
	// Prevent launch on unsupported platforms or for an unknown provider.
	for _, platform := range []struct {
		goos      string
		supported bool
	}{{"linux", true}, {"darwin", true}, {"windows", false}, {"unknown", false}} {
		for _, provider := range []struct {
			name string
			open bool
		}{{"claude_code", true}, {"codex", true}, {"unknown", false}} {
			t.Run(platform.goos+"/"+provider.name, func(t *testing.T) {
				want := platform.supported && provider.open
				if got := HostedLaunchAllowed(platform.goos, provider.name); got != want {
					t.Errorf("admission = %t, want %t", got, want)
				}
			})
		}
	}
}

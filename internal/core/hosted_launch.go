package core

import "github.com/kentonium3/agent-bus/internal/contract"

// HostedLaunchAllowed is the policy for effectful launch paths for both hosted providers.
func HostedLaunchAllowed(goos, provider string) bool {
	switch goos {
	case "linux", "darwin":
		switch provider {
		case "claude_code":
			return claudeCodeOpen
		case "codex":
			return codexOpen
		}
	}
	return false
}

type HostedSeat = contract.HostedSeat

package core

import "github.com/kentonium3/agent-bus/internal/contract"

// HostedLaunchAllowed is the policy for effectful launch paths for both hosted providers.
func HostedLaunchAllowed() bool { return false }

type HostedSeat = contract.HostedSeat

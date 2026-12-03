package core

// HostedLaunchAllowed is the policy for effectful launch paths for both hosted providers.
func HostedLaunchAllowed() bool { return false }

// HostedSeat contains the membership facts used to decide whether a suite can be disabled.
type HostedSeat struct {
	ID, Backend                   string
	Live, Outstanding, Unresolved bool
}

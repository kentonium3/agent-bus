package service

import "testing"

// Boundaries at which RegisteredBusRoots dispatches registrationSwapHook.
const (
	RegistrationCaptured    = registrationCaptured
	RegistrationOpened      = registrationOpened
	RegistrationUnprotected = registrationUnprotected
)

// SetRegistrationSwapHook installs hook for one serial test. The hook runs
// synchronously inside RegisteredBusRoots, so the previous value is restored
// after every user has returned.
func SetRegistrationSwapHook(t *testing.T, hook func(boundary, path string)) {
	t.Helper()
	previous := registrationSwapHook
	registrationSwapHook = hook
	t.Cleanup(func() { registrationSwapHook = previous })
}

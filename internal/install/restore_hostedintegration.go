//go:build hostedintegration && (linux || darwin)

package install

var HostedRestoreCheckpoint = &restoreCheckpoint

const (
	HostedRestorePairingInvalidated = restorePairingInvalidated
	HostedRestoreDatabasePublished  = restoreDatabasePublished
)

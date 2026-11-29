package storage

import (
	"errors"
	"path/filepath"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const openTimeout = time.Second

type serverRunning struct{}

func (serverRunning) Error() string { return contract.Message(contract.CodeBusy) }
func (serverRunning) Unwrap() error {
	refusal := contract.Refuse(contract.CodeBusy)
	refusal.RetryAfter = 1
	return refusal
}

// ErrServerRunning indicates that another opener holds the store lock.
var ErrServerRunning error = serverRunning{}

// LockRoot acquires the stable root lock exclusively without waiting.
func LockRoot(root string) (func() error, error) { return lockRoot(root, false) }

func lockRoot(root string, shared bool) (func() error, error) {
	unlock, err := platform.LockWithin(filepath.Join(root, platform.StoreLockFile), shared, 0)
	if errors.Is(err, platform.ErrLockTimeout) {
		return nil, ErrServerRunning
	}
	return unlock, err
}

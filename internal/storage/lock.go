package storage

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const openTimeout = time.Second

// LockFile is the stable coordination file in a controller root.
const LockFile = storeFile + ".lock"

// lockDatabase spans bbolt handles during migration. Its sidecar must stay
// in place after unlock so contenders always lock the same file.
func lockDatabase(path string, shared bool, timeout time.Duration) (func() error, error) {
	unlock, err := platform.LockWithin(filepath.Clean(path)+".lock", shared, timeout)
	if errors.Is(err, platform.ErrLockTimeout) {
		return nil, busy()
	}
	return unlock, err
}

func busy() *contract.Refusal {
	refusal := contract.Refuse(contract.CodeBusy)
	refusal.RetryAfter = 1
	return refusal
}

func lockExisting(path string, shared bool, timeout time.Duration) (func() error, error) {
	if _, err := os.Lstat(path); err != nil {
		return nil, err
	}
	return lockDatabase(path, shared, timeout)
}

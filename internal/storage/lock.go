package storage

import (
	"errors"
	"io/fs"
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

// ProbeRootLock acquires and releases the stable root lock without waiting.
func ProbeRootLock(root string) error {
	return probeRootLock(root, LockRoot)
}

func probeRootLock(root string, acquire func(string) (func() error, error)) error {
	unlock, err := acquire(root)
	if err != nil {
		return err
	}
	return unlock()
}

func lockRoot(root string, shared bool) (func() error, error) {
	unlock, err := platform.LockWithin(filepath.Join(root, platform.StoreLockFile), shared, 0)
	if errors.Is(err, platform.ErrLockTimeout) {
		return nil, ErrServerRunning
	}
	return unlock, err
}

// RestorePending reports that the root holds the record of a confirmed
// restore that has not finished (contract.RestorePendingFile). Record is that
// file as read under the root lock, or nil if it could not be read. The
// restore command alone may open such a store for writing: it replaces the
// store, the settings and the operator bearer as one set.
type RestorePending struct{ Record []byte }

func (*RestorePending) Error() string { return "a restore of this root has not finished" }

// PendingRestore returns a *RestorePending when root holds the record. The
// caller holds the root lock, or reads without it when the lock is taken. Open
// and WithMigrationStore call it for every
// exclusive open, before the store file is opened, so a store at another
// format, or no store, does not come first.
func PendingRestore(root string) error {
	// One read decides: a record that is cleared at this moment is either
	// read whole or not there. An entry that cannot be read still blocks.
	record, err := platform.ReadOwnerFile(filepath.Join(root, contract.RestorePendingFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		record = nil
	}
	return &RestorePending{Record: record}
}

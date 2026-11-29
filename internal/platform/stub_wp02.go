package platform

import (
	"os"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func WriteAtomic(path string, data []byte, perm os.FileMode) error { return contract.ErrNotBuilt }
func CreateOwnerOnly(path string) (*os.File, error)                { return nil, contract.ErrNotBuilt }
func CheckOwnerOnly(path string) error                             { return contract.ErrNotBuilt }
func Lock(path string) (Unlock func() error, err error)            { return nil, contract.ErrNotBuilt }
func (SystemClock) Now() time.Time                                 { panic(contract.ErrNotBuilt) }

// CreateOwnerOnlyDir creates a new directory with owner-only access (0700 on
// POSIX, a protected owner-only DACL on Windows). The parent must exist.
func CreateOwnerOnlyDir(path string) error { return contract.ErrNotBuilt }

// OpenOwnerOnly opens a regular file read-only, rejecting a final symlink or
// reparse point. It checks the owner and permissions of the opened handle
// before returning it. The caller closes a successful result.
func OpenOwnerOnly(path string) (*os.File, error) { return nil, contract.ErrNotBuilt }

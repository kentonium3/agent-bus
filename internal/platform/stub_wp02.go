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

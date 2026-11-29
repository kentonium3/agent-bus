package run

import (
	"errors"

	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
)

var (
	errStoreRunning  = errors.New("store lock is held")
	errNoStore       = errors.New("store.db is missing or empty")
	errUnknownFamily = errors.New("unknown store family")
)

type storeAccess interface {
	layout(bucket, family string) ([]keylayout.PartKind, error)
	open(root string, write bool) (storeHandle, error)
}

type storeHandle interface {
	scan(bucket, family string) ([]storedRecord, error)
	put(bucket, family string, key []any, value []byte) error
	close() error
}

type storedRecord struct {
	key []any // string or uint64 parts in layout order
	raw []byte
}

func (x *executor) storeAccess() storeAccess {
	return x.state("store.access", func() any { return bboltStore{} }).(storeAccess)
}

package run

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
	bolt "go.etcd.io/bbolt"
)

type bboltStore struct{}
type bboltHandle struct{ store *stoppedstore.Store }

func (bboltStore) layout(bucket, family string) ([]keylayout.PartKind, error) {
	parts, err := stoppedstore.KeyLayout(bucket, family)
	return parts, storeSeamError("read store key layout", err)
}

func (bboltStore) open(root string, write bool) (storeHandle, error) {
	mode := stoppedstore.ReadOnly
	if write {
		mode = stoppedstore.ReadWrite
	}
	store, err := stoppedstore.Open(root, mode)
	if err != nil {
		return nil, storeSeamError("open store", err)
	}
	return bboltHandle{store}, nil
}

func (h bboltHandle) scan(bucket, family string) ([]storedRecord, error) {
	records, err := h.store.Scan(bucket, family)
	if err != nil {
		return nil, storeSeamError("scan store", err)
	}
	out := make([]storedRecord, len(records))
	for i, record := range records {
		// Scan returns owned keys and bytes that outlive the database handle.
		out[i] = storedRecord{key: record.Key, raw: record.Raw}
	}
	return out, nil
}

func (h bboltHandle) put(bucket, family string, key []any, value []byte) error {
	return storeSeamError("write store", h.store.Put(bucket, family, key, value))
}

func (h bboltHandle) close() error {
	return storeSeamError("close store", h.store.Close())
}

func storeSeamError(operation string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, stoppedstore.ErrServerRunning):
		return errStoreRunning
	case errors.Is(err, stoppedstore.ErrNoStore):
		return errNoStore
	case errors.Is(err, stoppedstore.ErrUnknownFamily):
		return errUnknownFamily
	default:
		// Storage errors can carry a key, and a key can hold a bearer or retry
		// key (plaintext, or hex from a decode failure). Report only the
		// operation, never the storage text or a wrapped cause.
		return fmt.Errorf("%s failed", operation)
	}
}

// snapshotRecord reads a single raw row from a published snapshot. Snapshots
// have no controller root lock and are always opened read-only.
func snapshotRecord(root *os.Root, path string, access storeAccess, selector recordSelector) ([]byte, error) {
	key, err := storeKeyParts(access, selector.Bucket, selector.Family, selector.Key, true)
	if err != nil {
		return nil, err
	}
	encoded, err := stoppedstore.EncodeKey(selector.Bucket, selector.Family, key)
	if err != nil {
		return nil, errors.New("cannot encode snapshot record key")
	}
	db, err := bolt.Open(path, 0600, &bolt.Options{
		ReadOnly: true,
		Timeout:  250 * time.Millisecond,
		OpenFile: func(_ string, _ int, _ os.FileMode) (*os.File, error) {
			return openRegular(root, path, os.O_RDONLY)
		},
	})
	if err != nil {
		return nil, errors.New("cannot open migration snapshot database")
	}
	var raw []byte
	err = db.View(func(tx *bolt.Tx) error {
		if bucket := tx.Bucket([]byte(selector.Bucket)); bucket != nil {
			if family := bucket.Bucket([]byte(selector.Family)); family != nil {
				raw = bytes.Clone(family.Get(encoded))
			}
		}
		return nil
	})
	if errors.Join(err, db.Close()) != nil {
		return nil, errors.New("cannot read migration snapshot database")
	}
	if raw == nil {
		return nil, errors.New("migration snapshot record is missing")
	}
	return raw, nil
}

// Package formatstore gives synthetic CLI targets a minimal stopped store.
package formatstore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
	bolt "go.etcd.io/bbolt"
)

func Write(root string, format int) error {
	if root == "" {
		return errors.New("missing store root")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	key, err := keylayout.Encode("storage", "meta", []any{"meta"})
	if err != nil {
		return err
	}
	db, err := bolt.Open(filepath.Join(root, "store.db"), 0600, nil)
	if err != nil {
		return err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		top, err := tx.CreateBucketIfNotExists([]byte("storage"))
		if err != nil {
			return err
		}
		meta, err := top.CreateBucketIfNotExists([]byte("meta"))
		if err != nil {
			return err
		}
		return meta.Put(key, fmt.Appendf(nil, `{"format_version":%d}`, format))
	})
	return errors.Join(err, db.Close())
}

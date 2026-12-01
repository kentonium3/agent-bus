package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
	bolt "go.etcd.io/bbolt"
)

// The seeded project can be read and rewritten through the stopped-store seam.
// Each start publishes its observed bytes to seedObservedFile and exposes the
// current record at GET /v1/stub/seed.
const (
	seedBucket       = "governance"
	seedFamily       = "projects"
	seedKey          = "stub-seed"
	seedObservedFile = "stub-seed-observed.json"
)

func init() {
	registerStartHook(observeSeed)
	registerRoute("GET /v1/stub/seed", serveSeed)
}

func createStore(root, hat, origin string) error {
	db, err := bolt.Open(filepath.Join(root, storeFile), 0600, nil)
	if err != nil {
		return err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		common := func(id string) map[string]any {
			return map[string]any{
				"schema_version": 1, "id": id, "created_at": now, "updated_at": now, "revision": 1, "generation": 1,
				"last_change": map[string]any{"by": "command", "name": configureOp, "actor": nil},
			}
		}
		meta, seed := common("meta"), common(seedKey)
		meta["format_version"], meta["identity_epoch"], meta["hat"], meta["bus_origin"] = 3, 1, hat, origin
		seed["enabled"] = true
		if err := seedRecord(tx, "storage", "meta", "meta", meta); err != nil {
			return err
		}
		return seedRecord(tx, seedBucket, seedFamily, seedKey, seed)
	})
	return errors.Join(err, db.Close())
}

func seedRecord(tx *bolt.Tx, bucket, family, id string, record map[string]any) error {
	key, err := keylayout.Encode(bucket, family, []any{id})
	if err != nil {
		return err
	}
	top, err := tx.CreateBucketIfNotExists([]byte(bucket))
	if err != nil {
		return err
	}
	nested, err := top.CreateBucketIfNotExists([]byte(family))
	if err != nil {
		return err
	}
	// Sorted ASCII keys and strings, small integers, booleans and null make
	// this encoding canonical for these records (RFC 8785).
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(record); err != nil {
		return err
	}
	return nested.Put(key, bytes.TrimSuffix(buf.Bytes(), []byte("\n")))
}

func (s *stubServer) readRecord(bucket, family, id string) ([]byte, error) {
	key, err := keylayout.Encode(bucket, family, []any{id})
	if err != nil {
		return nil, err
	}
	var value []byte
	err = s.view(func(tx *bolt.Tx) error {
		if top := tx.Bucket([]byte(bucket)); top != nil {
			if nested := top.Bucket([]byte(family)); nested != nil {
				value = bytes.Clone(nested.Get(key))
			}
		}
		return nil
	})
	return value, err
}

func observeSeed(s *stubServer) error {
	value, err := s.readRecord(seedBucket, seedFamily, seedKey)
	if err != nil {
		return err
	}
	if value == nil {
		value = []byte(`{"absent":true}`)
	}
	return writeAtomic(filepath.Join(s.root, seedObservedFile), value)
}

func serveSeed(s *stubServer) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		raw, err := s.readRecord(seedBucket, seedFamily, seedKey)
		if err != nil || (raw != nil && !json.Valid(raw)) {
			writeHTTP(w, http.StatusInternalServerError, refused("stub.seed", "internal_error"))
			return
		}
		writeHTTP(w, http.StatusOK, ok("stub.seed", json.RawMessage(raw)))
	}
}

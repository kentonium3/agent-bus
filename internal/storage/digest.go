package storage

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"strings"
)

// ContentDigest returns the lowercase hex SHA-256 over each registered family
// in Name order: the family name followed by every key/value pair in key order.
// Each item has an 8-byte big-endian length prefix. The registered storage/meta
// family includes the generation. Unregistered buckets are excluded.
func (tx *Tx) ContentDigest() (string, error) {
	hash := sha256.New()
	var length [8]byte
	writeItem := func(item []byte) {
		binary.BigEndian.PutUint64(length[:], uint64(len(item)))
		hash.Write(length[:])
		hash.Write(item)
	}
	for _, family := range tx.store.Registered() {
		writeItem([]byte(family.Name))
		owner, name, _ := strings.Cut(family.Name, "/")
		if err := tx.engine.Scan(owner, name, nil, func(key, value []byte) (bool, error) {
			writeItem(key)
			writeItem(value)
			return true, nil
		}); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

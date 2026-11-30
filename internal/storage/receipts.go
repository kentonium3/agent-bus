package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

type Receipt struct {
	Hash, Operation, Owner, State string
	CommittedAt                   time.Time
	Data                          json.RawMessage
}

func ReceiptHash(scope []any, key string) (string, error) {
	input, err := contract.Canonical([]any{scope, key})
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(input)
	return hex.EncodeToString(hash[:]), nil
}

func (tx *Tx) Receipts(operation string) ([]Receipt, error) {
	bucket := &Bucket{&Owned{tx.store, "storage"}, tx}
	var receipts []Receipt
	err := bucket.Scan(retryFamily, nil, func(key []any, raw []byte) error {
		var saved receipt
		if err := json.Unmarshal(raw, &saved); err != nil || saved.ID != key[0] {
			return corrupt("storage", retryFamily)
		}
		at, err := contract.ParseTime(saved.CommittedAt)
		if err != nil {
			return corrupt("storage", retryFamily)
		}
		if operation == "" || operation == saved.Operation {
			receipts = append(receipts, Receipt{saved.ID, saved.Operation, saved.Owner, saved.State, at, saved.Result.Data})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return receipts, nil
}

func (tx *Tx) DropReceipt(hash string) error {
	bucket := &Bucket{&Owned{tx.store, "storage"}, tx}
	return bucket.Delete(retryFamily, []any{hash})
}

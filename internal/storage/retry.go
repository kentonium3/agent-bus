package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const (
	retryFamily      = "retry_keys"
	ReceiptCommitted = "committed"
	ReceiptPending   = "in_progress"
)

type receipt struct {
	ID           string         `json:"id"`
	Operation    string         `json:"operation"`
	IntentSHA256 string         `json:"intent_sha256"`
	Owner        string         `json:"owner"`
	State        string         `json:"state"`
	Result       ReservedResult `json:"result"`
	CommittedAt  string         `json:"committed_at"`
	Replays      uint64         `json:"replays"`
}

func (tx *Tx) retry(scope []any, key string) (*Bucket, []any, *receipt, error) {
	input, err := contract.Canonical([]any{scope, key})
	if err != nil {
		return nil, nil, nil, errors.New("cannot encode retry reservation identity")
	}
	hash := sha256.Sum256(input)
	id := []any{hex.EncodeToString(hash[:])}
	bucket := &Bucket{&Owned{tx.store, "storage"}, tx}
	raw, found, err := bucket.Get(retryFamily, id)
	if !found || err != nil {
		return bucket, id, nil, err
	}
	var saved receipt
	if err := json.Unmarshal(raw, &saved); err != nil || saved.ID != id[0] {
		return nil, nil, nil, corrupt("storage", retryFamily)
	}
	return bucket, id, &saved, nil
}

func (tx *Tx) Reservation(scope []any, key string) (*Reservation, bool, error) {
	_, _, saved, err := tx.retry(scope, key)
	if saved == nil {
		return nil, false, err
	}
	at, err := contract.ParseTime(saved.CommittedAt)
	if err != nil {
		return nil, false, corrupt("storage", retryFamily)
	}
	return &Reservation{saved.Operation, saved.IntentSHA256, saved.Owner, saved.State, saved.Result, at, saved.Replays}, true, nil
}

func (tx *Tx) Reserve(scope []any, key string, r Reservation) error {
	return tx.reserve(scope, key, r, ReceiptCommitted)
}

func (tx *Tx) ReservePending(scope []any, key string, r Reservation) error {
	return tx.reserve(scope, key, r, ReceiptPending)
}

func (tx *Tx) reserve(scope []any, key string, r Reservation, state string) error {
	bucket, id, saved, err := tx.retry(scope, key)
	if err != nil {
		return err
	}
	if saved != nil {
		return errors.New("retry reservation already exists")
	}
	rec := receipt{id[0].(string), r.Operation, r.IntentSHA256, r.Owner, state, r.Result, contract.FormatTime(tx.now), 0}
	return bucket.PutRecord(retryFamily, id, rec)
}

func (tx *Tx) Replay(scope []any, key string) error {
	bucket, id, saved, err := tx.retry(scope, key)
	if err != nil {
		return err
	}
	if saved == nil {
		return errors.New("retry reservation does not exist")
	}
	saved.Replays++
	return bucket.PutRecord(retryFamily, id, saved)
}

// SettleReceipt replaces a pending result without changing its key or intent.
func (tx *Tx) SettleReceipt(ref Receipt, result ReservedResult) error {
	bucket := &Bucket{&Owned{tx.store, "storage"}, tx}
	key := []any{ref.Hash}
	raw, found, err := bucket.Get(retryFamily, key)
	if err != nil {
		return err
	}
	var saved receipt
	if !found || json.Unmarshal(raw, &saved) != nil || saved.ID != ref.Hash ||
		saved.Operation != ref.Operation || saved.State != ReceiptPending {
		return errors.New("pending retry reservation does not exist")
	}
	saved.State, saved.Result, saved.CommittedAt = ReceiptCommitted, result, contract.FormatTime(tx.now)
	return bucket.PutRecord(retryFamily, key, saved)
}

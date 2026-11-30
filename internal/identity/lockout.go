package identity

import (
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// LockoutKey scopes a peer's authentication failures to the route's bearer class.
func LockoutKey(peer string, bearers op.BearerKind) string {
	if peer == "" {
		return ""
	}
	class := "agent"
	switch {
	case bearers == op.Registration:
		class = "registration"
	case bearers == op.Operator:
		class = "operator"
	case bearers&op.Operator != 0 && bearers&(op.Base|op.Session) != 0:
		class = "shared"
	}
	return bearerHash(peer + "/" + class)
}

const (
	lockoutThreshold = 5
	lockoutWindow    = 15 * time.Minute
	lockoutDuration  = 15 * time.Minute
)

type lockoutRecord struct {
	SchemaVersion int     `json:"schema_version"`
	Failures      int     `json:"failures"`
	WindowStart   string  `json:"window_start"`
	Until         *string `json:"until"`
}

func loadLockout(bucket *storage.Bucket, peer string) (lockoutRecord, error) {
	if peer == "" {
		return lockoutRecord{}, errors.New("authentication requires a peer key")
	}
	record, _, err := getRecord[lockoutRecord](bucket, "lockouts", peer)
	if err != nil {
		return lockoutRecord{}, errors.New("could not load authentication failures")
	}
	return record, nil
}

func (record lockoutRecord) remaining(now time.Time) (time.Duration, error) {
	if record.Until == nil {
		return 0, nil
	}
	until, err := contract.ParseTime(*record.Until)
	if err != nil {
		return 0, err
	}
	return until.Sub(now), nil
}

// CheckLockout runs before Issuer.Lookup and uses the key for the peer and route class.
// After lookup, record countable failures and clear failures on successful authentication.
func (s *Service) CheckLockout(tx *storage.Tx, peer string) error {
	record, err := loadLockout(s.owned.In(tx), peer)
	if err != nil {
		return err
	}
	remaining, err := record.remaining(tx.Now())
	if err != nil || remaining <= 0 {
		return err
	}
	refusal := contract.Refuse(contract.CodeBusy)
	refusal.RetryAfter = int((remaining-1)/time.Second) + 1
	return refusal
}

// HasAuthFailures reports whether the peer has a non-zero stored count.
func (s *Service) HasAuthFailures(tx *storage.Tx, peer string) (bool, error) {
	record, err := loadLockout(s.owned.In(tx), peer)
	return record.Failures != 0, err
}

// RecordAuthFailure counts unauthenticated outcomes for unknown presentations.
// The caller must commit the counter even when returning a refusal.
func (s *Service) RecordAuthFailure(tx *storage.Tx, peer string) error {
	bucket := s.owned.In(tx)
	record, err := loadLockout(bucket, peer)
	if err != nil {
		return err
	}
	now := tx.Now()
	remaining, err := record.remaining(now)
	if err != nil || remaining > 0 {
		return err
	}
	reset := record.Failures == 0 || record.Until != nil
	if !reset {
		start, err := contract.ParseTime(record.WindowStart)
		if err != nil {
			return err
		}
		reset = !now.Before(start.Add(lockoutWindow))
	}
	if reset {
		record = lockoutRecord{SchemaVersion: 1, WindowStart: contract.FormatTime(now)}
	}
	record.Failures = min(record.Failures+1, lockoutThreshold)
	if record.Failures == lockoutThreshold {
		until := contract.FormatTime(now.Add(lockoutDuration))
		record.Until = &until
	}
	// The lockout index stores a versioned object with its own fields.
	raw, err := contract.Canonical(record)
	if err != nil {
		return err
	}
	return bucket.Put("lockouts", []any{peer}, raw)
}

// ClearAuthFailures resets the peer's counter after successful authentication.
func (s *Service) ClearAuthFailures(tx *storage.Tx, peer string) error {
	if err := s.CheckLockout(tx, peer); err != nil {
		return err
	}
	return s.owned.In(tx).Delete("lockouts", []any{peer})
}

func clearLockouts(bucket *storage.Bucket) error {
	var keys [][]any
	if err := bucket.Scan("lockouts", nil, func(key []any, _ []byte) error {
		keys = append(keys, key)
		return nil
	}); err != nil {
		return err
	}
	for _, key := range keys {
		if err := bucket.Delete("lockouts", key); err != nil {
			return err
		}
	}
	return nil
}

package identity

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const ruleRestore = "restore"

// ResetCounts counts records newly revoked by ResetAll.
type ResetCounts struct{ Credentials, RegistrationKeys int }

func (s *Service) ResetAll(tx *storage.Tx) (ResetCounts, error) {
	previous := tx.CurrentChange()
	tx.Change(storage.Change{By: "rule", Name: ruleRestore})
	defer tx.Change(previous)

	bucket := s.owned.In(tx)
	revokedAt := contract.FormatTime(tx.Now())
	var credentials []credential
	if err := bucket.Scan("credentials", nil, func(key []any, raw []byte) error {
		var entry credential
		if err := json.Unmarshal(raw, &entry); err != nil {
			return err
		}
		if key[0] != entry.ID {
			return errors.New("restore credential key does not match record ID")
		}
		if entry.RevokedAt == nil {
			entry.RevokedAt = &revokedAt
			credentials = append(credentials, entry)
		}
		return nil
	}); err != nil {
		return ResetCounts{}, err
	}
	for _, entry := range credentials {
		if err := bucket.PutRecord("credentials", []any{entry.ID}, entry); err != nil {
			return ResetCounts{}, err
		}
	}

	var keys []registrationKey
	if err := bucket.Scan("registration_keys", nil, func(storageKey []any, raw []byte) error {
		var key registrationKey
		if err := json.Unmarshal(raw, &key); err != nil {
			return err
		}
		if storageKey[0] != key.ID {
			return errors.New("restore registration key does not match record ID")
		}
		if key.Status != "revoked" {
			key.Status = "revoked"
			keys = append(keys, key)
		}
		return nil
	}); err != nil {
		return ResetCounts{}, err
	}
	for _, key := range keys {
		if err := bucket.PutRecord("registration_keys", []any{key.ID}, key); err != nil {
			return ResetCounts{}, err
		}
	}
	if err := clearLockouts(bucket); err != nil {
		return ResetCounts{}, err
	}
	if err := tx.SetLastRestoreGeneration(tx.WriteGeneration()); err != nil {
		return ResetCounts{}, err
	}
	return ResetCounts{Credentials: len(credentials), RegistrationKeys: len(keys)}, nil
}

func (s *Service) MintOperator(tx *storage.Tx) (id, secret string, err error) {
	previous := tx.CurrentChange()
	tx.Change(storage.Change{By: "rule", Name: ruleRestore})
	defer tx.Change(previous)

	for range 3 {
		var raw [32]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return "", "", err
		}
		secret = base64.RawURLEncoding.EncodeToString(raw[:])
		id, err = s.CreateOperator(tx, bearerHash(secret), "")
		if err == nil {
			return id, secret, nil
		}
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != contract.CodeStateConflict {
			break
		}
	}
	return "", "", err
}

package identity

import (
	"encoding/json"
	"errors"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type audience struct {
	Origin string `json:"origin"`
	Hat    string `json:"hat"`
}

type credential struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind"`
	Subject      string   `json:"subject"`
	Hash         string   `json:"hash"`
	Epoch        uint64   `json:"epoch"`
	Capabilities []string `json:"capabilities"`
	Audience     audience `json:"audience"`
	IssuedAt     string   `json:"issued_at"`
	ExpiresAt    *string  `json:"expires_at"`
	RevokedAt    *string  `json:"revoked_at"`
	RenewedAt    *string  `json:"renewed_at,omitempty"`
}

type registrationView struct {
	ID               string `json:"id"`
	MaxRegistrations int    `json:"max_registrations"`
	Uses             int    `json:"uses"`
	ExpiresAt        string `json:"expires_at"`
	Status           string `json:"status"`
}

type registrationKey struct {
	registrationView
	Hash  string `json:"hash"`
	Epoch uint64 `json:"epoch"`
}

type credentialIndex struct {
	Target string `json:"target"`
}

func getRecord[T any](bucket *storage.Bucket, family, key string) (T, bool, error) {
	var record T
	raw, exists, err := bucket.Get(family, []any{key})
	if err == nil && exists {
		err = json.Unmarshal(raw, &record)
	}
	return record, exists, err
}

// BaseExists reports whether the ID names a stored base, including revoked bases.
func (s *Service) BaseExists(tx *storage.Tx, id string) (bool, error) {
	record, exists, err := getRecord[struct {
		Kind string `json:"kind"`
	}](s.owned.In(tx), "credentials", id)
	return exists && record.Kind == "base", err
}

func (s *Service) findCredential(tx *storage.Tx, match func(credential) bool) (credential, error) {
	var found credential
	err := s.owned.In(tx).Scan("credentials", nil, func(_ []any, raw []byte) error {
		var entry credential
		if err := json.Unmarshal(raw, &entry); err != nil {
			return err
		}
		if match(entry) {
			if found.ID != "" {
				return errors.New("multiple matching credentials")
			}
			found = entry
		}
		return nil
	})
	return found, err
}

func findRegistrationKey(bucket *storage.Bucket, hash string) (registrationKey, error) {
	var found registrationKey
	err := bucket.Scan("registration_keys", nil, func(_ []any, raw []byte) error {
		var entry registrationKey
		if err := json.Unmarshal(raw, &entry); err != nil {
			return err
		}
		if entry.Hash == hash {
			found = entry
		}
		return nil
	})
	return found, err
}

func newCredential(tx *storage.Tx, id, kind, subject, hash, origin string) (credential, error) {
	meta, err := tx.Meta()
	if err != nil {
		return credential{}, err
	}
	if origin == "" {
		origin = meta.BusOrigin
	}
	return credential{ID: id, Kind: kind, Subject: subject, Hash: hash, Epoch: meta.IdentityEpoch, Capabilities: []string{},
		Audience: audience{Origin: origin, Hat: meta.Hat}, IssuedAt: contract.FormatTime(tx.Now())}, nil
}

func (s *Service) putNewCredential(tx *storage.Tx, entry credential) error {
	bucket := s.owned.In(tx)
	indexKey := []any{entry.Hash}
	if _, exists, err := bucket.Get("credential_by_hash", indexKey); err != nil {
		return err
	} else if exists {
		return errors.New("credential hash is already indexed")
	}
	if err := bucket.PutRecord("credentials", []any{entry.ID}, entry); err != nil {
		return err
	}
	return bucket.PutIndex("credential_by_hash", indexKey, entry.ID)
}

func (s *Service) CreateOperator(tx *storage.Tx, hash, origin string) (string, error) {
	if err := s.requireAvailableHash(tx, hash); err != nil {
		return "", err
	}
	id, err := contract.NewID('c')
	if err != nil {
		return "", err
	}
	entry, err := newCredential(tx, id, "operator", id, hash, origin)
	if err != nil {
		return "", err
	}
	if err := s.putNewCredential(tx, entry); err != nil {
		return "", err
	}
	return id, nil
}

func (s *Service) OperatorID(tx *storage.Tx) (string, error) {
	epoch, err := tx.IdentityEpoch()
	if err != nil {
		return "", err
	}
	entry, err := s.findCredential(tx, func(entry credential) bool {
		return entry.Kind == "operator" && entry.Epoch == epoch && entry.RevokedAt == nil
	})
	if err == nil && entry.ID == "" {
		err = errors.New("operator credential is missing")
	}
	return entry.ID, err
}

func (s *Service) RevokeSession(tx *storage.Tx, credID string) error {
	bucket := s.owned.In(tx)
	entry, exists, err := getRecord[credential](bucket, "credentials", credID)
	if err != nil {
		return err
	}
	if !exists || entry.Kind != "session" {
		return errors.New("session credential is missing")
	}
	return revokeSessionCredential(tx, bucket, entry)
}

func revokeSessionCredential(tx *storage.Tx, bucket *storage.Bucket, entry credential) error {
	if entry.RevokedAt != nil {
		return nil
	}
	now := contract.FormatTime(tx.Now())
	entry.RevokedAt = &now
	return bucket.PutRecord("credentials", []any{entry.ID}, entry)
}

// SessionBearer reports whether hash is the current, unrevoked credential of
// the agent's session. A hash that renewal or a rejoin replaced is not.
func (s *Service) SessionBearer(tx *storage.Tx, hash, agent, session string) (bool, error) {
	bucket := s.owned.In(tx)
	index, exists, err := getRecord[credentialIndex](bucket, "credential_by_hash", hash)
	if err != nil || !exists {
		return false, err
	}
	entry, exists, err := getRecord[credential](bucket, "credentials", index.Target)
	return exists && entry.Kind == "session" && entry.Subject == agent+"/"+session && entry.Hash == hash && entry.RevokedAt == nil, err
}

func (s *Service) requireAvailableHash(tx *storage.Tx, hash string) error {
	taken, err := s.HashTaken(tx, hash)
	if err == nil && taken {
		err = contract.Refuse(contract.CodeStateConflict)
	}
	return err
}

func (s *Service) HashTaken(tx *storage.Tx, hash string) (bool, error) {
	bucket := s.owned.In(tx)
	if _, exists, err := bucket.Get("credential_by_hash", []any{hash}); exists || err != nil {
		return exists, err
	}
	key, err := findRegistrationKey(bucket, hash)
	return key.ID != "", err
}

// BaseRevoked reports whether the agent's base credential is revoked. A
// session credential is not revoked with it and still resolves, so membership
// asks before it lets a retired session resume (D109).
func (s *Service) BaseRevoked(tx *storage.Tx, agent string) (bool, error) {
	entry, err := s.findCredential(tx, func(entry credential) bool { return entry.Kind == "base" && entry.Subject == agent })
	return entry.ID != "" && entry.RevokedAt != nil, err
}

func (s *Service) CreateSession(tx *storage.Tx, hash, agent, sessionID string) (string, error) {
	entry, err := s.newSessionCredential(tx, hash, agent+"/"+sessionID)
	if err != nil {
		return "", err
	}
	if err := s.putNewCredential(tx, entry); err != nil {
		return "", err
	}
	return entry.ID, nil
}

func (s *Service) newSessionCredential(tx *storage.Tx, hash, subject string) (credential, error) {
	if err := s.requireAvailableHash(tx, hash); err != nil {
		return credential{}, err
	}
	id, err := contract.NewID('c')
	if err != nil {
		return credential{}, err
	}
	return newCredential(tx, id, "session", subject, hash, "")
}

func (s *Service) ReplaceSession(tx *storage.Tx, oldCredID, hash string) (string, error) {
	bucket := s.owned.In(tx)
	old, exists, err := getRecord[credential](bucket, "credentials", oldCredID)
	if err != nil {
		return "", err
	}
	if !exists || old.Kind != "session" {
		return "", errors.New("session credential is missing")
	}
	entry, err := s.newSessionCredential(tx, hash, old.Subject)
	if err != nil {
		return "", err
	}
	if err := revokeSessionCredential(tx, bucket, old); err != nil {
		return "", err
	}
	if err := s.putNewCredential(tx, entry); err != nil {
		return "", err
	}
	return entry.ID, nil
}

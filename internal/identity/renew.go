package identity

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

const retiredMarker = "c-retiredcredentialmarker000"

func (s *Service) renew(c *op.Call) (contract.Result, error) {
	var req struct {
		Hash string `json:"bearer_sha256"`
	}
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	bucket := s.owned.In(c.Tx)
	entry, exists, err := getRecord[credential](bucket, "credentials", c.Principal.CredentialID)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists || entry.RevokedAt != nil {
		return contract.Result{}, unauthenticated()
	}
	epoch, err := c.Tx.IdentityEpoch()
	if err != nil {
		return contract.Result{}, err
	}
	if entry.Epoch != epoch {
		return contract.Result{}, knownRefusal{unauthenticated()}
	}
	if err := s.requireAvailableHash(c.Tx, req.Hash); err != nil {
		return contract.Result{}, err
	}
	if err := bucket.PutIndex("credential_by_hash", []any{entry.Hash}, retiredMarker); err != nil {
		return contract.Result{}, err
	}
	now := contract.FormatTime(c.Now)
	entry.Hash, entry.RenewedAt = req.Hash, &now
	if err := bucket.PutRecord("credentials", []any{entry.ID}, entry); err != nil {
		return contract.Result{}, err
	}
	if err := bucket.PutIndex("credential_by_hash", []any{entry.Hash}, entry.ID); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{
		"credential": map[string]string{"id": entry.ID, "kind": entry.Kind, "renewed_at": now},
	}}, nil
}

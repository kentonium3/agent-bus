package identity

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

type credentialView struct {
	ID        string  `json:"id"`
	Kind      string  `json:"kind"`
	Subject   string  `json:"subject"`
	IssuedAt  string  `json:"issued_at"`
	ExpiresAt *string `json:"expires_at"`
	RevokedAt *string `json:"revoked_at"`
	RenewedAt *string `json:"renewed_at"`
}

func (s *Service) list(c *op.Call) (contract.Result, error) {
	views := []credentialView{}
	err := s.owned.In(c.Tx).Scan("credentials", nil, func(_ []any, raw []byte) error {
		var entry credential
		if err := json.Unmarshal(raw, &entry); err != nil {
			return err
		}
		views = append(views, credentialView{
			ID: entry.ID, Kind: entry.Kind, Subject: entry.Subject, IssuedAt: entry.IssuedAt,
			ExpiresAt: entry.ExpiresAt, RevokedAt: entry.RevokedAt, RenewedAt: entry.RenewedAt,
		})
		return nil
	})
	if err != nil {
		return contract.Result{}, err
	}
	slices.SortFunc(views, func(a, b credentialView) int {
		return cmp.Or(cmp.Compare(a.IssuedAt, b.IssuedAt), cmp.Compare(a.ID, b.ID))
	})
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"credentials": views}}, nil
}

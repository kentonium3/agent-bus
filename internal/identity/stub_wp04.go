package identity

import (
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (*Issuer) Lookup(tx *storage.Tx, route op.BearerKind, bearer string) (op.Principal, error) {
	return op.Principal{}, contract.ErrNotBuilt
}
func (*Service) HashTaken(tx *storage.Tx, hash string) (bool, error) {
	return false, contract.ErrNotBuilt
}
func (*Service) CreateSession(tx *storage.Tx, hash, agent, sessionID string) (string, error) {
	return "", contract.ErrNotBuilt
}
func (*Service) ReplaceSession(tx *storage.Tx, oldCredID, hash string) (string, error) {
	return "", contract.ErrNotBuilt
}
func (*Service) RevokeSession(tx *storage.Tx, credID string) error { return contract.ErrNotBuilt }

// identityOps registers identity.issue, identity.register and identity.revoke.
func (s *Service) identityOps() []op.Op  { return nil }
func identityFamilies() []storage.Family { return nil }
func (s *Service) CreateOperator(tx *storage.Tx, hash, audience string) (string, error) {
	return "", contract.ErrNotBuilt
}

// OperatorID reads the provisioned operator credential ID from the identity
// owner for this store, without requiring the operator bearer.
func (s *Service) OperatorID(tx *storage.Tx) (string, error) {
	return "", contract.ErrNotBuilt
}

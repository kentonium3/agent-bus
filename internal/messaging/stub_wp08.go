package messaging

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (*Service) HeldClaims(tx *storage.Tx, sessionID string) ([]core.HeldClaim, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) StallHeldBy(tx *storage.Tx, sessionID string, at time.Time) ([]contract.Effect, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) DeliveryState(tx *storage.Tx, deliveryID string) (core.DeliveryState, error) {
	return core.DeliveryState{}, contract.ErrNotBuilt
}
func (*Service) OpenObligations(tx *storage.Tx, sessionID string) (int, error) {
	return 0, contract.ErrNotBuilt
}
func (*Service) Due(tx *storage.Tx, upTo time.Time) ([]core.Due, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) Apply(tx *storage.Tx, due core.Due) error { return contract.ErrNotBuilt }

// workOps registers work.assign, work.begin, work.finish, work.cancel and work.read.
func (s *Service) workOps() []op.Op { panic(contract.ErrNotBuilt) }

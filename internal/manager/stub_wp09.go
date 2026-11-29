package manager

import (
	"context"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (*Service) LeadArrived(tx *storage.Tx, project, sessionID string, at time.Time) error {
	return contract.ErrNotBuilt
}
func (*Service) Stalled(tx *storage.Tx, ref core.DeliveryRef, rule string, at time.Time) error {
	return contract.ErrNotBuilt
}
func (Ticker) Ticks(ctx context.Context) <-chan time.Time            { panic(contract.ErrNotBuilt) }
func (s *Service) PublishPending(tx *storage.Tx, at time.Time) error { return contract.ErrNotBuilt }
func (s *Sweeper) Run(ctx context.Context) error                     { return contract.ErrNotBuilt }
func (s *Sweeper) Sweep(upTo time.Time) error                        { return contract.ErrNotBuilt }
func (s *Sweeper) CatchUp(tx *storage.Tx, restart time.Time) error   { return contract.ErrNotBuilt }
func managerFamilies() []storage.Family                              { panic(contract.ErrNotBuilt) }

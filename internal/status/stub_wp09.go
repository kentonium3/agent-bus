package status

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (*Service) LastNotified(tx *storage.Tx, sessionID string) (*time.Time, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) Readiness(tx *storage.Tx, sessionID string, now time.Time) (core.ReadinessView, error) {
	return core.ReadinessView{}, contract.ErrNotBuilt
}

// observationOps registers observation.report.
func (s *Service) observationOps() []op.Op { panic(contract.ErrNotBuilt) }
func statusFamilies() []storage.Family     { panic(contract.ErrNotBuilt) }

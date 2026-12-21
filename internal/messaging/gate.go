package messaging

import (
	"errors"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// CapacityStanding reads whether a session's project acknowledgement is
// current. Only capacity proposals use it: #239 froze PP-2 and PP-3 (stale
// standing refuses capacity.request, its replay and capacity.read) before
// D97 made project acknowledgement advisory for every other write and read.
// Whether capacity follows D97 is agent-bus#250.
type CapacityStanding interface {
	Current(tx *storage.Tx, sessionID string) (bool, error)
}

func (s *Service) SetCapacityStanding(standing CapacityStanding) { s.deps.CapacityStanding = standing }

// requireStanding is the capacity-only gate described on CapacityStanding.
func (s *Service) requireStanding(c *op.Call) error {
	if s.deps.CapacityStanding == nil {
		return errors.New("capacity standing not wired")
	}
	current, err := s.deps.CapacityStanding.Current(c.Tx, c.Principal.SessionID)
	if err != nil {
		return err
	}
	if !current {
		return contract.Refuse(contract.CodeAcknowledgementRequired)
	}
	return nil
}

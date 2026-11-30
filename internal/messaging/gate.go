package messaging

import (
	"errors"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func (s *Service) requireStanding(c *op.Call) error {
	if s.deps.Standing == nil {
		return errors.New("standing not wired")
	}
	standing, err := s.deps.Standing.Standing(c.Tx, c.Principal.SessionID)
	if err != nil {
		return err
	}
	if !standing.Current {
		return contract.Refuse(contract.CodeAcknowledgementRequired)
	}
	return nil
}

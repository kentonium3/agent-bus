package roster

import (
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (*Service) Check(tx *storage.Tx, project, sessionID string, opts core.EligibilityOptions) ([]string, error) {
	return nil, contract.ErrNotBuilt
}

// rosterOps registers project.roster.
func (s *Service) rosterOps() []op.Op  { panic(contract.ErrNotBuilt) }
func rosterFamilies() []storage.Family { panic(contract.ErrNotBuilt) }

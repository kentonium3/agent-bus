package membership

import (
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (*Service) CreateAgent(tx *storage.Tx, spec core.AgentSpec) (string, error) {
	return "", contract.ErrNotBuilt
}
func (*Service) Intent(tx *storage.Tx, project, intentID string) (core.IntentView, bool, error) {
	return core.IntentView{}, false, contract.ErrNotBuilt
}
func (*Service) ApproveIntent(tx *storage.Tx, project, intentID, approvalID string) (core.IntentView, error) {
	return core.IntentView{}, contract.ErrNotBuilt
}
func (*Service) ConversationOfIntent(tx *storage.Tx, intentID string) (agent, conv string, ok bool, err error) {
	return "", "", false, contract.ErrNotBuilt
}

// joinOps registers session.join and governance.acknowledge.
func (s *Service) joinOps() []op.Op { panic(contract.ErrNotBuilt) }
func (s *Service) applyIntentDeadline(tx *storage.Tx, due core.Due) error {
	return contract.ErrNotBuilt
}

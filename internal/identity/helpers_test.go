package identity

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type fakeAgents struct {
	Agents
	CreateAgentFunc         func(tx *storage.Tx, spec core.AgentSpec) (string, error)
	RetireAgentSessionsFunc func(tx *storage.Tx, agentID string, at time.Time) ([]contract.Effect, error)
}

var _ Agents = (*fakeAgents)(nil)

func (f *fakeAgents) CreateAgent(tx *storage.Tx, spec core.AgentSpec) (string, error) {
	if f.CreateAgentFunc != nil {
		return f.CreateAgentFunc(tx, spec)
	}
	return f.Agents.CreateAgent(tx, spec)
}
func (f *fakeAgents) RetireAgentSessions(tx *storage.Tx, agentID string, at time.Time) ([]contract.Effect, error) {
	if f.RetireAgentSessionsFunc != nil {
		return f.RetireAgentSessionsFunc(tx, agentID, at)
	}
	return f.Agents.RetireAgentSessions(tx, agentID, at)
}

package identity

import (
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func tempStore(t testing.TB, families []storage.Family, first func(*storage.Store, *storage.Tx) error) *storage.Store {
	t.Helper()
	store, err := storage.Create(t.TempDir(), storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, first)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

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

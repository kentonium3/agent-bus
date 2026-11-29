package identity

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type Agents interface {
	CreateAgent(tx *storage.Tx, spec core.AgentSpec) (string, error)
	RetireAgentSessions(tx *storage.Tx, agentID string, at time.Time) ([]contract.Effect, error)
}

type Deps struct {
	Agents Agents
}

type Service struct {
	owned *storage.Owned
	clock platform.Clock
	deps  Deps
}

func New(owned *storage.Owned, clock platform.Clock, deps Deps) *Service {
	return &Service{owned: owned, clock: clock, deps: deps}
}
func (s *Service) Ops() []op.Op               { return s.identityOps() }
func Families() []storage.Family              { return identityFamilies() }
func (s *Service) Families() []storage.Family { return Families() }

type Issuer struct{ service *Service }

func (s *Service) Issuer() *Issuer { return &Issuer{service: s} }

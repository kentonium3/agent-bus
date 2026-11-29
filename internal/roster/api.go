package roster

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type Sessions interface {
	Candidates(tx *storage.Tx, project, role string) ([]core.SessionView, error)
	IdleSince(tx *storage.Tx, sessionID string) (*time.Time, error)
	Available(tx *storage.Tx, project string) ([]core.AgentWaiting, error)
	Agent(tx *storage.Tx, agentID string) (core.AgentView, error)
}

type Roles interface {
	Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error)
}

type Load interface {
	OpenObligations(tx *storage.Tx, sessionID string) (int, error)
}

type Readiness interface {
	Readiness(tx *storage.Tx, sessionID string, now time.Time) (core.ReadinessView, error)
}

type Deps struct {
	Sessions  Sessions
	Roles     Roles
	Load      Load
	Readiness Readiness
}

type Service struct {
	owned *storage.Owned
	clock platform.Clock
	deps  Deps
}

// New accepts a nil owner because roster has no registered record families.
func New(owned *storage.Owned, clock platform.Clock, deps Deps) *Service {
	return &Service{owned: owned, clock: clock, deps: deps}
}
func (s *Service) Ops() []op.Op               { return s.rosterOps() }
func Families() []storage.Family              { return rosterFamilies() }
func (s *Service) Families() []storage.Family { return Families() }

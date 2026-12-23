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
	EffectiveSession(tx *storage.Tx, id string, now time.Time) (core.SessionView, bool, error)
	IdleSince(tx *storage.Tx, sessionID string) (*time.Time, error)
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

// Standing reads a session's current acknowledgement standing and effective grants.
type Standing interface {
	EffectiveStanding(tx *storage.Tx, sessionID string) (current bool, grants []string, err error)
}

// Selections reads waiting agents and the opaque handles membership resolves in session.offer.
type Selections interface {
	Waiting(tx *storage.Tx, project string) ([]WaitingSelection, error)
}

type WaitingSelection struct {
	Agent        core.AgentView
	WaitingSince string
	Handle       string
}

type SeatHolds interface {
	SeatHold(tx *storage.Tx, sessionID string) (state string, held bool, err error)
}

// Commitments lists the active commitments a session owns and the open waits
// held for it or declared by it: facts, never an exclusion.
type Commitments interface {
	Owned(tx *storage.Tx, project string, session core.SessionView) ([]string, error)
	Waiting(tx *storage.Tx, project string, session core.SessionView) ([]string, error)
}

type Deps struct {
	Commitments Commitments
	Holds       SeatHolds
	Standing    Standing
	Selections  Selections
	Sessions    Sessions
	Roles       Roles
	Load        Load
	Readiness   Readiness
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

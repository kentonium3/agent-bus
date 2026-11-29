package status

import (
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type Deps struct {
}

type Service struct {
	owned *storage.Owned
	clock platform.Clock
	deps  Deps
}

func New(owned *storage.Owned, clock platform.Clock, deps Deps) *Service {
	return &Service{owned: owned, clock: clock, deps: deps}
}
func (s *Service) Ops() []op.Op               { return s.observationOps() }
func Families() []storage.Family              { return statusFamilies() }
func (s *Service) Families() []storage.Family { return Families() }

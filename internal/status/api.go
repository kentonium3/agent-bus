package status

import (
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type Deps struct {
	HostedStatus     func(hat, origin string) (setting, source, health string)
	ReadinessAllowed func(*op.Call, bool) (bool, error)
	LaunchReadiness  func(*storage.Tx, string, string, time.Time) error
	Sessions         func(*storage.Tx) (SessionCounts, error)
	Ended            func(*storage.Tx) ([]string, error) // IDs of left or retired sessions.
	Pending          func(tx *storage.Tx, before time.Time) ([]PendingGroup, error)
	Migrations       func(*storage.Tx) ([]storage.MigrationView, error)
	Wake             func(*storage.Tx, string) (core.WakeSession, bool, error)
	WakeProject      func(*storage.Tx, string) ([]core.WakeSession, error)
	ProjectExists    func(*storage.Tx, string) (bool, error)
	CurrentLead      func(*storage.Tx, string, string, time.Time) (bool, error)
	Logger           *platform.Logger
	Server           ServerInfo
	Root             string
	Snapshot         func(dest string) (Snapshot, error)
	Ready            func() error
	FileBytes        func() (int64, error)
	ReopenTime       func() time.Duration
	Settings         func(*storage.Tx) (Settings, error) // The loaded settings file; nil shows none.
}

// SetSettings installs the settings read once the services it reads exist.
func (s *Service) SetSettings(read func(*storage.Tx) (Settings, error)) { s.deps.Settings = read }

type Service struct {
	owned *storage.Owned
	clock platform.Clock
	deps  Deps

	mu              sync.Mutex
	beats           map[string]Beat
	pending         map[string]uint64
	carry           *carryBatch
	retention       map[string]RetentionView
	flushGeneration uint64
	flushing        counterFlush
	intervals       struct{ Beat, RetentionFirst, Retention time.Duration }
}

func New(owned *storage.Owned, clock platform.Clock, deps Deps) *Service {
	s := &Service{
		owned: owned, clock: clock, deps: deps,
		beats: make(map[string]Beat), pending: make(map[string]uint64),
		retention: make(map[string]RetentionView),
	}
	s.intervals.Beat = MaintenanceInterval
	s.intervals.RetentionFirst = 5 * time.Second
	s.intervals.Retention = 600 * time.Second
	return s
}
func (s *Service) Ops() []op.Op {
	return append(s.observationOps(), s.wakeStatusOp(), s.wakeSelfOp())
}
func Families() []storage.Family              { return statusFamilies() }
func (s *Service) Families() []storage.Family { return Families() }

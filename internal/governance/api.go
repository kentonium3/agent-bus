package governance

import (
	"encoding/json"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance/admission"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Intents.Intent supports the unchanged response without moving the intent.
// ApproveIntent also sets presented_digest to the intent's effective digest.
type Intents interface {
	Intent(tx *storage.Tx, project, intentID string) (core.IntentView, bool, error)
	ApproveIntent(tx *storage.Tx, project, intentID, approvalID string) (core.IntentView, error)
}

// WorkspaceIntents is implemented by the intent owner. It reads the base and
// reference captured on the intent and advances it in the approval transaction.
type WorkspaceIntents interface {
	WorkspaceIntent(tx *storage.Tx, project, intentID string) (WorkspaceIntent, bool, error)
	ApproveWorkspace(tx *storage.Tx, project, intentID, mappingID string) (core.IntentView, error)
}

type WorkspaceIntent struct {
	Intent          core.IntentView
	Base, Reference string
}

// Sessions resolves an authenticated session to its policy scope and reports
// the acknowledgement standing computed by the session owner.
type Sessions interface {
	SessionScope(tx *storage.Tx, id string) (project, role, base, conversation string, exists bool, err error)
	Standing(tx *storage.Tx, project string) ([]SessionStanding, error)
}

type SessionStanding struct {
	Session  string `json:"session"`
	Standing string `json:"standing"`
}

type Bases interface {
	BaseExists(tx *storage.Tx, id string) (bool, error)
}

// Acknowledgements updates standing in the caller's transaction. The lookup
// returns the effective digest for a live session, or empty to skip it.
// MarkStale returns the sessions owed a notice and records their notified digests.
type Acknowledgements interface {
	MarkStale(tx *storage.Tx, project, scope string, digestFor func(session, role string) (string, error), at time.Time) ([]string, error)
}

type ProgramHolder struct {
	Session, Project, Role, LeaseDeadline, Digest string
}

type ProgramStanding interface {
	ProgramHolders(tx *storage.Tx, programID string) ([]ProgramHolder, error)
}

// Notifier commits the message in the same transaction as the policy and standing.
type Notifier interface {
	PublishInstructionChanged(tx *storage.Tx, project, session, scope, digest string) (string, error)
}

type Deps struct {
	Intents          Intents
	WorkspaceIntents WorkspaceIntents
	Sessions         Sessions
	Bases            Bases
	Source           Source
	Acknowledgements Acknowledgements
	ProgramStanding  ProgramStanding
	Notifier         Notifier
	// Settings is the admin settings value loaded at start. Nil gives the built-ins.
	Settings *adminsettings.Settings
	Seats    Seats
}

type Service struct {
	owned *storage.Owned
	clock platform.Clock
	deps  Deps
}

func New(owned *storage.Owned, clock platform.Clock, deps Deps) *Service {
	return &Service{owned: owned, clock: clock, deps: deps}
}
func (s *Service) Ops() []op.Op               { return s.governanceOps() }
func Families() []storage.Family              { return governanceFamilies() }
func (s *Service) Families() []storage.Family { return Families() }

type Source interface {
	Compile(export json.RawMessage) (Compiled, error)
}
type Compiled struct {
	Project       string
	Source        ExportSource
	ProjectDigest string
	Roles         []PolicyRole
	RoleDigests   []RoleDigest
	Policy        json.RawMessage
}
type ExportSource struct {
	Name     string `json:"name"`
	Revision string `json:"revision"`
}
type RoleDigest struct {
	Role   string `json:"role"`
	Digest string `json:"digest"`
}

type ProgramView struct {
	ID         string            `json:"id"`
	Projects   []string          `json:"projects"`
	Directives []string          `json:"directives"`
	Digest     string            `json:"digest"`
	Revision   uint64            `json:"revision"`
	RoleFilter []RoleFilterEntry `json:"role_filter,omitempty"`
}

type RoleFilterEntry = admission.Entry

type SpecKittyExport struct{}

var _ Source = SpecKittyExport{}

// SetIntents completes wiring before use.
func (s *Service) SetIntents(intents Intents) { s.deps.Intents = intents }

func (s *Service) SetWorkspaceIntents(intents WorkspaceIntents) { s.deps.WorkspaceIntents = intents }
func (s *Service) SetSessions(sessions Sessions)                { s.deps.Sessions = sessions }
func (s *Service) SetBases(bases Bases)                         { s.deps.Bases = bases }
func (s *Service) SetAcknowledgements(acks Acknowledgements)    { s.deps.Acknowledgements = acks }
func (s *Service) SetProgramStanding(standing ProgramStanding)  { s.deps.ProgramStanding = standing }
func (s *Service) SetNotifier(notifier Notifier)                { s.deps.Notifier = notifier }
func (s *Service) SetSeats(seats Seats)                         { s.deps.Seats = seats }

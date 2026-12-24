package membership

import (
	"slices"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type Credentials interface {
	HashTaken(tx *storage.Tx, hash string) (bool, error)
	CreateSession(tx *storage.Tx, hash, agent, sessionID string) (string, error)
	ReplaceSession(tx *storage.Tx, oldCredID, hash string) (string, error)
	RevokeSession(tx *storage.Tx, credID string) error
	// BaseRevoked reports whether the agent's base credential is revoked. A
	// session bearer outlives that revocation, so the resume decision asks.
	BaseRevoked(tx *storage.Tx, agent string) (bool, error)
}

// Policies.Current returns the project's published policy and per-role digests.
// Policies.Project distinguishes unknown projects from known projects the caller cannot access.
// Policies.Expiry returns every timer the controller evaluates for the project,
// from the admin settings. It needs no published policy: a project the settings
// do not name, and the empty project, get the defaults.
type Policies interface {
	Current(tx *storage.Tx, project string) (core.PolicyView, bool, error)
	Expiry(tx *storage.Tx, project string) (core.Expiry, bool, error)
	Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error)
	Roles(tx *storage.Tx) ([]core.ProjectRole, error)
	Approval(tx *storage.Tx, intentID string) (core.ApprovalView, bool, error)
	ConsumeApproval(tx *storage.Tx, id string) error
	Project(tx *storage.Tx, project string) (bool, error)
}

type Effective interface {
	EffectivePolicy(tx *storage.Tx, project, role, base string, now time.Time) (core.PolicyView, bool, error)
}

type Holds interface {
	HeldClaims(tx *storage.Tx, sessionID string) ([]core.HeldClaim, error)
	StallHeldBy(tx *storage.Tx, sessionID string, at time.Time) ([]contract.Effect, error)
}

// AssigneeHolds extends claim tracking for implementations that own pending work.
type AssigneeHolds interface {
	Holds
	NoteAssigneeGone(tx *storage.Tx, sessionID string, at time.Time) error
	NoteAssigneeReturn(tx *storage.Tx, sessionID string, at time.Time) error
}

func (s *Service) noteAssignee(tx *storage.Tx, id string, at time.Time, returned bool) error {
	work, ok := s.deps.Holds.(AssigneeHolds)
	if !ok {
		return nil
	}
	if returned {
		return work.NoteAssigneeReturn(tx, id, at)
	}
	return work.NoteAssigneeGone(tx, id, at)
}

// leadDeparted reports a departing live lead (research F-13); callers decide
// before the departure, so a session already gone is not reported again. A
// service built without the hook (unit tests) reports nothing.
func (s *Service) leadDeparted(tx *storage.Tx, project string, lead bool, at time.Time) error {
	if !lead || s.deps.LeadHook == nil {
		return nil
	}
	return s.deps.LeadHook.LeadDeparted(tx, project, at)
}

type LeadHook interface {
	LeadArrived(tx *storage.Tx, project, sessionID string, at time.Time) error
	LeadDeparted(tx *storage.Tx, project string, at time.Time) error
}

type Notifications interface {
	LastNotified(tx *storage.Tx, sessionID string) (*time.Time, error)
}

type Workspaces interface {
	ResolveWorkspace(tx *storage.Tx, intent, base, project, reference string) (mappingID string, ok bool, err error)
}

type Programs interface {
	Program(tx *storage.Tx, id string) (ProgramView, bool, error)
}

type Readiness interface {
	Readiness(tx *storage.Tx, sessionID string, now time.Time) (core.ReadinessView, error)
	ReadinessForLaunch(tx *storage.Tx, sessionID, launchID string, now time.Time) (core.ReadinessView, error)
}

type Deps struct {
	SeatEvidence   func(*storage.Tx, string, core.SeatReport) error
	ClearReadiness func(*storage.Tx, string) error
	Readiness      Readiness
	Programs       Programs
	Workspaces     Workspaces
	Credentials    Credentials
	Policies       Policies
	Effective      Effective
	Holds          Holds
	LeadHook       LeadHook
	Notifications  Notifications
	SeatGrants     SeatGrants
	Origin, Hat    string
}

// SeatGrants is governance, the one writer of approval grants. It returns no
// grant when the seat does not carry the launch-bound join.
type SeatGrants interface {
	IssueSeatGrant(tx *storage.Tx, intent, seat, launch, conversation string, scope core.IntentScope, at time.Time) (string, error)
}

type Service struct {
	owned     *storage.Owned
	clock     platform.Clock
	deps      Deps
	idleMu    sync.RWMutex
	idleSince map[string]time.Time

	// Accessed only by the store's serialized writer and its commit hooks.
	liveByProject map[string]map[string]struct{}
}

func New(owned *storage.Owned, clock platform.Clock, deps Deps) *Service {
	return &Service{owned: owned, clock: clock, deps: deps}
}
func (s *Service) Ops() []op.Op {
	return slices.Concat(s.joinOps(), s.sessionOps(), s.offerOps(), s.cancelOps(), s.programOps(), s.seatOps(), []op.Op{s.wakeConfigureOp()})
}
func Families() []storage.Family              { return membershipFamilies() }
func (s *Service) Families() []storage.Family { return Families() }

// Setters complete wiring before use.
func (s *Service) SetCredentials(credentials Credentials) { s.deps.Credentials = credentials }
func (s *Service) SetHolds(holds Holds)                   { s.deps.Holds = holds }
func (s *Service) SetLeadHook(hook LeadHook)              { s.deps.LeadHook = hook }
func (s *Service) SetSeatGrants(grants SeatGrants)        { s.deps.SeatGrants = grants }

func (s *Service) SetWorkspaces(workspaces Workspaces) { s.deps.Workspaces = workspaces }
func (s *Service) SetPrograms(programs Programs)       { s.deps.Programs = programs }
func (s *Service) SetReadiness(readiness Readiness)    { s.deps.Readiness = readiness }
func (s *Service) SetEffective(effective Effective)    { s.deps.Effective = effective }

type intentWorkspaceRecord struct {
	Reference string  `json:"reference"`
	MappingID *string `json:"mapping_id"`
}

type agentRecord struct {
	storage.RecordMeta
	Machine              string   `json:"machine"`
	Provider             string   `json:"provider"`
	Model                string   `json:"model"`
	CapabilitiesDeclared []string `json:"capabilities_declared"`
	Base                 string   `json:"base"`
}
type intentPrincipal struct {
	Agent string `json:"agent"`
	Base  string `json:"base"`
}
type intentChoice struct {
	Number   int     `json:"number"`
	Label    string  `json:"label"`
	Command  *string `json:"command"`
	Approver string  `json:"approver"`
}
type intentRecord struct {
	storage.RecordMeta
	State           string                 `json:"state"`
	Principal       intentPrincipal        `json:"principal"`
	ConversationRef string                 `json:"conversation_ref"`
	Hat             string                 `json:"hat"`
	Origin          string                 `json:"origin"`
	Scope           *core.IntentScope      `json:"scope"`
	PresentedDigest *string                `json:"presented_digest"`
	Approval        *string                `json:"approval"`
	Choices         []intentChoice         `json:"choices"`
	Deadline        string                 `json:"deadline"`
	LaunchID        *string                `json:"launch_id"`
	BearerSHA256    string                 `json:"bearer_sha256"`
	Workspace       *intentWorkspaceRecord `json:"workspace,omitempty"`
	Offer           *intentOffer           `json:"offer,omitempty"`
	Session         *string                `json:"session"`
}
type sessionRecord struct {
	storage.RecordMeta
	Agent           string                `json:"agent"`
	ConversationRef string                `json:"conversation_ref"`
	Project         string                `json:"project"`
	Role            string                `json:"role"`
	State           string                `json:"state"`
	Presence        string                `json:"presence"`
	Restriction     string                `json:"restriction"`
	LeaseDeadline   string                `json:"lease_deadline"`
	RetireDeadline  *string               `json:"retire_deadline"`
	Incarnation     uint64                `json:"incarnation"`
	Seat            *string               `json:"seat"`
	Wake            *core.WakePreferences `json:"wake,omitempty"`
	// Store format 5 (D109). AwaySince is the lapsed lease deadline, set only
	// while away. AwayEpisode counts lapses and is never null. Retirement is
	// set while retired; only cause "rule" can resume. ReturnedAt is the last
	// in-place return, the baseline for leased-claim inactivity.
	AwaySince   *string                 `json:"away_since"`
	AwayEpisode uint64                  `json:"away_episode"`
	Retirement  *core.SessionRetirement `json:"retirement"`
	ReturnedAt  *string                 `json:"returned_at"`
}
type acknowledgementRecord struct {
	storage.RecordMeta
	Session        string `json:"session"`
	Scope          string `json:"scope"`
	Digest         string `json:"digest"`
	NotifiedDigest string `json:"notified_digest,omitempty"`
	State          string `json:"state"`
	AcknowledgedAt string `json:"acknowledged_at"`
}
type seatRecord struct {
	storage.RecordMeta
	seatConfiguration
	State           string      `json:"state"`
	Hold            bool        `json:"hold"`
	HoldEpoch       uint64      `json:"hold_epoch"`
	Reservation     *seatLaunch `json:"reservation"`
	BoundSession    *string     `json:"bound_session"`
	ConversationRef *string     `json:"conversation_ref"`
	// Store format 6 (D110): written on every seat.
	Autostart       bool             `json:"autostart"`
	RoleApproval    *seatApproval    `json:"role_approval"`
	OperatorProfile *operatorProfile `json:"operator_profile"`
	// Store format 8 (D122): the session this seat adopts at its first launch.
	PendingAdoption *pendingAdoption `json:"pending_adoption,omitempty"`
}

// pendingAdoption is not a binding: wake, readiness and seat approval never
// read it. Credential is "source" while the session's usable credential is the
// hand profile's and "seat" once it has moved. It holds no credential or digest.
type pendingAdoption struct {
	Session    string `json:"session"`
	Credential string `json:"credential"`
	RecordedAt string `json:"recorded_at"`
}

// seatApproval is the operator's standing approval of the seat's role. Only
// seat.configure writes it, from the authenticated credential and the clock.
type seatApproval struct {
	By string `json:"by"`
	At string `json:"at"`
}

// operatorProfile names the client profile that held the operator credential
// when the seat was added. It only renders operator commands.
type operatorProfile struct {
	ConfigHome string `json:"config_home"`
	StateHome  string `json:"state_home"`
}
type sessionByConversationRecord struct {
	SchemaVersion int    `json:"schema_version"`
	Target        string `json:"target"`
}

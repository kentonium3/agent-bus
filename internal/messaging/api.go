package messaging

import (
	"encoding/json"
	"slices"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Members.LiveInRole returns the live sessions without issuing role refusals.
type Members interface {
	Session(tx *storage.Tx, id string) (core.SessionView, bool, error)
	CurrentLead(tx *storage.Tx, sessionID, project string, at time.Time) (bool, error)
	LiveInRole(tx *storage.Tx, project, role string) ([]string, error)
	LiveInProject(tx *storage.Tx, project string) ([]string, error)
	Activity(tx *storage.Tx, sessionID string, presence *string, at time.Time) (core.SessionView, error)
}

// Policy.Role is checked first. An unknown role is recipient_unknown at
// /to/<i>. A known role with no eligible live recipients is role_vacant.
// Expiry supplies the not_begun deadline interval.
type Policy interface {
	Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error)
	Expiry(tx *storage.Tx, project string) (core.Expiry, bool, error)
}

type Eligibility interface {
	Check(tx *storage.Tx, project, sessionID string, opts core.EligibilityOptions) ([]string, error)
}

// Standing reads a session's acknowledgement standing at authorization time.
type Standing interface {
	Standing(tx *storage.Tx, sessionID string) (SessionStanding, error)
}

type SessionStanding struct {
	Current bool     // effective digest acknowledged and not stale
	Grants  []string // current effective grants, including exceptions
}

// StallHook.Stalled receives core.RuleDeliveryStalled or core.RuleNotBegun.
// The manager records one alert per delivery, rule and episode.
type StallHook interface {
	Stalled(tx *storage.Tx, ref core.DeliveryRef, rule string, at time.Time) error
}

// ProviderProof checks a trusted, local record. Epoch is nonzero for a conclusive
// rejection, and zero for a receipt or provider-enforced key deduplication.
// Return false when verification is unavailable or inconclusive.
type ProviderProof func(reference, kind, effectKey string, epoch uint64) bool

type Deps struct {
	ProviderProof ProviderProof
	Members       Members
	Policy        Policy
	Eligibility   Eligibility
	Standing      Standing
	Programs      Programs
	StallHook     StallHook
	Notifier      *Notifier
}

type Service struct {
	owned *storage.Owned
	clock platform.Clock
	deps  Deps
}

func New(owned *storage.Owned, clock platform.Clock, deps Deps) *Service {
	return &Service{owned: owned, clock: clock, deps: deps}
}
func (s *Service) Ops() []op.Op {
	return slices.Concat(s.messageOps(), s.workOps(), s.handoverOps(), s.programReadOps())
}
func Families() []storage.Family              { return messagingFamilies() }
func (s *Service) Families() []storage.Family { return Families() }

// These setters complete wiring before use.
func (s *Service) SetEligibility(eligibility Eligibility) { s.deps.Eligibility = eligibility }
func (s *Service) SetStanding(standing Standing)          { s.deps.Standing = standing }
func (s *Service) SetPrograms(programs Programs)          { s.deps.Programs = programs }
func (s *Service) SetStallHook(hook StallHook)            { s.deps.StallHook = hook }

// Notifier is zero-value ready. Subscribe captures the current generation and
// its wake channel. The API broadcasts after a committed change, including
// one from a committing refusal. An empty, write-free reread keeps waiting
// without broadcasting. The sweeper broadcasts after a deadline commit.
type Notifier struct {
	mu         sync.Mutex
	generation uint64
	changed    chan struct{}
}

type messageRecord struct {
	storage.RecordMeta
	Sequence     uint64             `json:"sequence"`
	Conversation string             `json:"conversation"`
	Kind         string             `json:"kind"`
	Sender       core.MessageSender `json:"sender"`
	To           []string           `json:"to"`
	Recipients   []string           `json:"recipients"`
	Subject      *string            `json:"subject"`
	Body         string             `json:"body"`
	ReplyTo      *string            `json:"reply_to"`
	Outcome      *string            `json:"outcome"`
	WorkRef      *string            `json:"work_ref"`
	Alert        *core.AlertEvent   `json:"alert"`
	IntentSHA256 *string            `json:"intent_sha256"`
}
type messagePointer struct {
	ID       string `json:"id"`
	Sequence uint64 `json:"sequence"`
}
type claimRecord struct {
	Holder     string `json:"holder"`
	ClaimEpoch uint64 `json:"claim_epoch"`
}
type handoverLease struct {
	Holder        string `json:"holder"`
	HandoverEpoch uint64 `json:"handover_epoch"`
	Deadline      string `json:"deadline"`
}
type deliveryRecord struct {
	storage.RecordMeta
	Message        messagePointer    `json:"message"`
	Recipient      string            `json:"recipient"`
	Consumption    string            `json:"consumption"`
	PendingSince   string            `json:"pending_since,omitempty"`
	Handover       string            `json:"handover"`
	EffectKey      string            `json:"effect_key"`
	Claim          *claimRecord      `json:"claim"`
	ClaimEpoch     uint64            `json:"claim_epoch"`
	HandoverLease  *handoverLease    `json:"handover_lease"`
	HandoverEpoch  uint64            `json:"handover_epoch"`
	Evidence       []json.RawMessage `json:"evidence"`
	ExternalEffect *string           `json:"external_effect"`
}
type cursorRecord struct {
	storage.RecordMeta
	Sequence uint64 `json:"sequence"`
}
type obligationRecord struct {
	storage.RecordMeta
	Request         string  `json:"request"`
	Assignee        string  `json:"assignee"`
	Requester       string  `json:"requester"`
	State           string  `json:"state"`
	Delivery        string  `json:"delivery"`
	CancelRequested bool    `json:"cancel_requested"`
	Reply           *string `json:"reply"`
}
type messageIDRecord struct {
	SchemaVersion int    `json:"schema_version"`
	Target        uint64 `json:"target"`
}
type messageProjection struct {
	ID           string             `json:"id"`
	Sequence     uint64             `json:"sequence"`
	Conversation string             `json:"conversation"`
	Kind         string             `json:"kind"`
	Sender       core.MessageSender `json:"sender"`
	To           []string           `json:"to"`
	Subject      *string            `json:"subject"`
	Body         string             `json:"body"`
	ReplyTo      *string            `json:"reply_to"`
	Outcome      *string            `json:"outcome"`
	WorkRef      *string            `json:"work_ref"`
	Alert        *core.AlertEvent   `json:"alert"`
	CreatedAt    string             `json:"created_at"`
}
type deliveryProjection struct {
	ID          string `json:"id"`
	Consumption string `json:"consumption"`
	Handover    string `json:"handover"`
}

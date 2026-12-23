package messaging

import (
	"encoding/json"
	"slices"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Members.LiveInRole returns the live sessions without issuing role refusals.
// EffectiveSession judges another session as it stands at now and never
// changes it (D109). ReturnedAt is a holder's last in-place return from away.
type Members interface {
	Session(tx *storage.Tx, id string) (core.SessionView, bool, error)
	EffectiveSession(tx *storage.Tx, id string, now time.Time) (core.SessionView, bool, error)
	ReturnedAt(tx *storage.Tx, id string) (time.Time, bool, error)
	CurrentLead(tx *storage.Tx, sessionID, project string, at time.Time) (bool, error)
	LiveInRole(tx *storage.Tx, project, role string) ([]string, error)
	LiveInProject(tx *storage.Tx, project string) ([]string, error)
	Activity(tx *storage.Tx, sessionID string, presence *string, at time.Time) (core.SessionView, error)
	LiveLeadAt(tx *storage.Tx, project string, at time.Time) (string, bool, error)
}

// Policy.Role is checked first. An unknown role is recipient_unknown at
// /to/<i>. A known role with no eligible live recipients is role_vacant.
// Expiry supplies the not_begun deadline interval. ProjectRoles lists the
// current policy's roles, with capacity, for the capacity read.
type Policy interface {
	Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error)
	Expiry(tx *storage.Tx, project string) (core.Expiry, bool, error)
	ProjectRoles(tx *storage.Tx, project string) ([]core.RoleEntry, error)
}

type Eligibility interface {
	Check(tx *storage.Tx, project, sessionID string, opts core.EligibilityOptions) ([]string, error)
}

// StallHook.Stalled receives core.RuleDeliveryStalled or core.RuleNotBegun.
// The manager records one alert per delivery, rule and episode.
type StallHook interface {
	Stalled(tx *storage.Tx, ref core.DeliveryRef, rule string, at time.Time) error
}

// Commitments counts progress (F-07, F-08): a work step on a request whose
// work_ref equals a tracked ref, and a message tagged with a commitment, whose
// refusals (not_found, state_conflict) the send returns unchanged.
type Commitments interface {
	WorkProgress(tx *storage.Tx, project, workRef string, at time.Time) error
	Tagged(tx *storage.Tx, project, commitment string, at time.Time) error
}

// Waits is manager's side of a request-subject wait.
type Waits interface {
	Held(tx *storage.Tx, project, delivery string) (bool, error)
	OpenWaits(tx *storage.Tx, project, delivery string) ([]core.WaitSummary, error)
	Closed(tx *storage.Tx, request, delivery, outcome string) error
	Released(tx *storage.Tx, delivery string) error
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
	Programs      Programs
	StallHook     StallHook
	Commitments   Commitments
	Waits         Waits
	Notifier      *Notifier
	// AcknowledgementStale returns the inspect command of each stale scope, project
	// first (D99 warning on capacity.request, one per scope by D107).
	AcknowledgementStale func(tx *storage.Tx, session string) ([]string, error)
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
	return slices.Concat(s.messageOps(), s.workOps(), s.handoverOps(), s.programReadOps(), s.capacityOps())
}
func Families() []storage.Family {
	return append(messagingFamilies(), storage.Family{Name: "messaging/capacity", Additive: true, Kind: storage.Record, Shape: storage.RecordShape(contract.PatternedString(`^cp-[0-9a-z]{26}$`),
		contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape), contract.RequiredMember("proposer", sessionIDShape),
		contract.RequiredMember("proposed_capacity", &contract.Shape{Kind: contract.Integer, HasMin: true, HasMax: true, Max: 64}),
		contract.RequiredMember("reason", boundedText(1, 2000)), contract.RequiredMember("at", timeShape))})
}
func (s *Service) Families() []storage.Family { return Families() }

// These setters complete wiring before use.
func (s *Service) SetEligibility(eligibility Eligibility) { s.deps.Eligibility = eligibility }
func (s *Service) SetPrograms(programs Programs)          { s.deps.Programs = programs }
func (s *Service) SetStallHook(hook StallHook)            { s.deps.StallHook = hook }
func (s *Service) SetCommitments(c Commitments)           { s.deps.Commitments = c }
func (s *Service) SetWaits(w Waits)                       { s.deps.Waits = w }

// RequestInProject checks the subject or awaited request before returning any holder facts.
func (s *Service) RequestInProject(tx *storage.Tx, project, request string) (bool, error) {
	if !messageIDShape.Pattern.MatchString(request) {
		return false, nil
	}
	m, found, err := s.loadMessageByID(tx, request)
	return found && m.Kind == "request" && m.Conversation == project, err
}

// RequestEnded reports a request whose every obligation has closed: its end
// has already been reported to waits and will not be reported again. view is
// the work.read view that shows it to session, when one does.
func (s *Service) RequestEnded(tx *storage.Tx, request, session string) (ended bool, view string, err error) {
	open, closed := false, false
	err = s.scanObligations(tx, []any{request}, func(o obligationRecord) error {
		open, closed = open || o.State == "open", closed || o.State != "open"
		if session != "" && o.Requester == session {
			view = "requested"
		} else if session != "" && o.Assignee == session {
			view = "assigned"
		}
		return nil
	})
	return closed && !open, view, err
}

// Holder resolves a session's obligation or, for an operator, the single leased open obligation.
func (s *Service) Holder(tx *storage.Tx, request, session string) (delivery, seat string, leasedOpen bool, err error) {
	m, found, err := s.loadMessageByID(tx, request)
	if err != nil {
		return "", "", false, err
	}
	if !found || m.Kind != "request" {
		return "", "", false, contract.Refuse(contract.CodeNotFound)
	}
	if session == "" {
		err := s.scanObligations(tx, []any{request}, func(o obligationRecord) error {
			if o.State != "open" {
				return nil
			}
			d, err := s.obligationDelivery(tx, o)
			if err != nil || d.Consumption != "leased" || !heldBy(d, o.Assignee) {
				return err
			}
			if delivery != "" {
				return contract.Refuse(contract.CodeStateConflict)
			}
			delivery, session = o.Delivery, o.Assignee
			return nil
		})
		if err != nil {
			return "", "", false, err
		}
		if delivery == "" {
			return "", "", false, contract.Refuse(contract.CodeStateConflict)
		}
	}
	member, found, err := s.deps.Members.Session(tx, session)
	if err != nil {
		return "", "", false, err
	}
	if !found || m.Conversation != member.Project {
		return "", "", false, contract.Refuse(contract.CodeNotFound)
	}
	if delivery != "" {
		return delivery, waitSeat(member), true, nil
	}
	o, found, err := s.loadObligation(tx, request, session)
	if err != nil {
		return "", "", false, err
	}
	if !found {
		return "", "", false, contract.Refuse(contract.CodeForbidden).WithData(data{"capability": "owner"})
	}
	d, err := s.obligationDelivery(tx, o)
	return o.Delivery, waitSeat(member), o.State == "open" && d.Consumption == "leased" && heldBy(d, session), err
}

func waitSeat(member core.SessionView) string {
	if member.Seat != nil {
		return *member.Seat
	}
	return ""
}

// Leased reports the current holder's seat and role for callbacks without a caller session.
func (s *Service) Leased(tx *storage.Tx, delivery string) (seat, role string, leasedOpen bool, err error) {
	d, found, err := s.loadDelivery(tx, delivery)
	if err != nil || !found || d.Consumption != "leased" || !heldBy(d, d.Recipient) {
		return "", "", false, err
	}
	o, found, err := s.loadObligation(tx, d.Message.ID, d.Recipient)
	if err != nil || !found || o.State != "open" || o.Delivery != delivery {
		return "", "", false, err
	}
	member, found, err := s.deps.Members.Session(tx, d.Recipient)
	return waitSeat(member), member.Role, found, err
}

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
	RelatesTo *requestRelation `json:"relates_to,omitempty"`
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
type requestRelation struct {
	Request    string `json:"request,omitempty"`
	Commitment string `json:"commitment,omitempty"`
}
type deferRecord struct {
	At string `json:"at"`
	By string `json:"by"`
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
	LastActivityAt string       `json:"last_activity_at,omitempty"`
	EpisodeSeq     uint64       `json:"episode_seq,omitempty"`
	LastDefer      *deferRecord `json:"last_defer,omitempty"`
	Stall          *stallRecord `json:"stall,omitempty"`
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

// episode treats records written before slice 3 as the first episode.
func (d deliveryRecord) episode() uint64 {
	if d.EpisodeSeq == 0 {
		return 1
	}
	return d.EpisodeSeq
}

type cursorRecord struct {
	storage.RecordMeta
	Sequence uint64 `json:"sequence"`
}
type obligationRecord struct {
	CancelRequestedBy string `json:"cancel_requested_by,omitempty"`
	CancelRequestedAt string `json:"cancel_requested_at,omitempty"`
	CancelReason      string `json:"cancel_reason,omitempty"`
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
	RelatesTo    *requestRelation   `json:"relates_to,omitempty"`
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

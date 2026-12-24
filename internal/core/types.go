package core

import (
	"encoding/json"
	"time"
)

type SessionView struct {
	ID              string  `json:"id"`
	Agent           string  `json:"agent"`
	ConversationRef string  `json:"conversation_ref"`
	Project         string  `json:"project"`
	Role            string  `json:"role"`
	State           string  `json:"state"`
	Presence        string  `json:"presence"`
	LeaseDeadline   string  `json:"lease_deadline"`
	RetireDeadline  *string `json:"retire_deadline"`
	Incarnation     uint64  `json:"incarnation"`
	Seat            *string `json:"seat"`
	LastNotifiedAt  *string `json:"last_notified_at"`
	// Away is present exactly while the session is away, and Retirement
	// exactly while it is retired (D109).
	Away       *AwayView          `json:"away,omitempty"`
	Retirement *SessionRetirement `json:"retirement,omitempty"`
}

// AwayView is the away detail of a session: HeldUntil is Since plus the away hold.
type AwayView struct {
	Since     string `json:"since"`
	HeldUntil string `json:"held_until"`
}

// SessionRetirement is the stored retirement of a session. Cause is "rule" or
// "deliberate"; only a rule retirement can resume.
type SessionRetirement struct {
	Cause string `json:"cause"`
	At    string `json:"at"`
}
type IntentScope struct {
	Project string `json:"project"`
	Role    string `json:"role"`
}
type IntentView struct {
	ID       string       `json:"id"`
	State    string       `json:"state"`
	Scope    *IntentScope `json:"scope"`
	Deadline string       `json:"deadline"`
	LaunchID *string      `json:"launch_id"`

	approvalID string
}

// WithApprovalReference carries the membership-owned reference inside Go only.
func (v IntentView) WithApprovalReference(id string) IntentView {
	v.approvalID = id
	return v
}

func (v IntentView) ApprovalReference() string { return v.approvalID }

func (v IntentView) MatchesApproval(a ApprovalView) bool {
	return v.approvalID != "" && v.approvalID == a.ID && a.Kind == "intent" &&
		a.BoundTo == v.ID && a.State == "approved" && v.Scope != nil &&
		a.Project == v.Scope.Project && a.Role == v.Scope.Role
}

type AgentView struct {
	ID                   string   `json:"id"`
	Machine              string   `json:"machine"`
	Provider             string   `json:"provider"`
	Model                string   `json:"model"`
	CapabilitiesDeclared []string `json:"capabilities_declared"`
	RegisteredAt         string   `json:"registered_at"`
}
type AgentSpec struct {
	BaseID, Machine, Provider, Model string
	CapabilitiesDeclared             []string
}
type AgentWaiting struct {
	Agent        AgentView `json:"agent"`
	WaitingSince string    `json:"waiting_since"`
}
type PolicyView struct {
	Digest      string // Project digest for the policy returned by Current.
	Role        RoleEntry
	Expiry      Expiry
	RoleDigests map[string]string // Published digests keyed by role name.
	Repos       []RepoPointer     // Project repo pointers; in no acknowledgement digest (AD-11).
}

// RepoPointer names one project repo and where its instructions live. It
// carries paths only: no repo fact is copied into the policy.
type RepoPointer struct {
	Repo     string `json:"repo"`
	AgentsMD string `json:"agents_md"`
	Charter  string `json:"charter,omitempty"`
}
type RoleEntry struct {
	Role          string   `json:"role"`
	Limit         int      `json:"limit"`
	Capacity      int      `json:"capacity"`
	NeedsApproval bool     `json:"needs_approval"`
	Instructions  string   `json:"instructions"`
	Grants        []string `json:"grants"`
}
type Expiry struct {
	StallInactiveSeconds       int `json:"stall_inactive_seconds,omitempty"`
	SessionLeaseSeconds        int `json:"session_lease_seconds"`
	HeartbeatSeconds           int `json:"heartbeat_seconds"`
	RetirementSeconds          int `json:"retirement_seconds"`
	ObservationIntervalSeconds int `json:"observation_interval_seconds"`
	HandoverLeaseSeconds       int `json:"handover_lease_seconds"`
	JoinIntentSeconds          int `json:"join_intent_seconds"`
	LaunchJoinSeconds          int `json:"launch_join_seconds"`
	StallNotBegunSeconds       int `json:"stall_not_begun_seconds"`
	// The optional members are presented only when the admin settings file
	// sets them. Governance's Expiry read fills every member.
	CommitmentWindowSeconds       int `json:"commitment_window_seconds,omitempty"`
	CommitmentUnresponsiveWindows int `json:"commitment_unresponsive_windows,omitempty"`
	CommitmentAbandonedSeconds    int `json:"commitment_abandoned_seconds,omitempty"`
	CommitmentAwayLimitSeconds    int `json:"commitment_away_limit_seconds,omitempty"`
	LeadAbsentSeconds             int `json:"lead_absent_seconds,omitempty"`
}

// ProgramFloors bounds the two operator-facing commitment thresholds from below.
type ProgramFloors struct {
	UnresponsiveWindows int `json:"commitment_unresponsive_windows,omitempty"`
	LeadAbsentSeconds   int `json:"lead_absent_seconds,omitempty"`
}

type ApprovalView struct {
	ID, Kind, BoundTo, ApprovedBy, ApprovedAt, State string
	Project, Role                                    string
}
type DeliveryRef struct {
	ID, MessageID string
	Sequence      uint64
	Recipient     string
	Request       *string
	Project       string
	HandoverEpoch uint64
}
type DeliveryState struct {
	Consumption      string
	Episode          uint64
	Project, Request string
}
type WaitAwaited struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
}
type WaitSummary struct {
	ID       string      `json:"id"`
	Awaited  WaitAwaited `json:"awaited"`
	Deadline string      `json:"deadline"`
	Renewals int         `json:"renewals"`
}

const RuleSeatUnready = "seat_unready"

type AlertEvent struct {
	Seat             string  `json:"seat,omitempty"`
	LaunchID         string  `json:"launch_id,omitempty"`
	Since            string  `json:"since,omitempty"`
	Rule             string  `json:"rule"`
	Delivery         string  `json:"delivery,omitempty"`
	Request          *string `json:"request"`
	Episode          uint64  `json:"episode"`
	Commitment       string  `json:"commitment,omitempty"`
	Project          string  `json:"project,omitempty"`
	OwnerUnreachable bool    `json:"owner_unreachable,omitempty"`
	// Commitment rules: who is told, the exact read command, and why abandoned.
	// Cause is shared with seat_unready, where it is why the seat is not ready.
	RecipientRole string `json:"recipient_role,omitempty"`
	Command       string `json:"command,omitempty"`
	Cause         string `json:"cause,omitempty"`
	// session_away (D109): the session and its detail, in place of Delivery.
	Session string    `json:"session,omitempty"`
	Away    *AwayNote `json:"away,omitempty"`
	// external_signal: the signal this message reports, with a null Request.
	Signal *AlertSignal `json:"signal,omitempty"`
}

// The levels of a signal. A producer reports the first three; the bus sets
// unknown when the last report expires.
const (
	SignalNotice  = "notice"
	SignalUrgent  = "urgent"
	SignalClear   = "clear"
	SignalUnknown = "unknown"
)

// AlertSignal is the signal object of an external_signal alert. Deadline is
// set only at urgent, ExpiresAt only at notice and urgent, and AcknowledgeBy
// only for a lead whose lead step is running.
type AlertSignal struct {
	Type          string `json:"type"`
	Level         string `json:"level"`
	RaisedAt      string `json:"raised_at"`
	Deadline      string `json:"deadline,omitempty"`
	ExpiresAt     string `json:"expires_at,omitempty"`
	AcknowledgeBy string `json:"acknowledge_by,omitempty"`
}

// AwayNote is the subject of a session_away alert, captured at the lapse.
type AwayNote struct {
	Project   string  `json:"project"`
	Role      string  `json:"role"`
	Seat      *string `json:"seat"`
	Since     string  `json:"since"`
	HeldUntil string  `json:"held_until"`
}

// Seat alerts have no delivery, request or numeric episode.
func (e AlertEvent) MarshalJSON() ([]byte, error) {
	if e.Rule == RuleSeatUnready {
		return json.Marshal(struct {
			Rule     string `json:"rule"`
			Seat     string `json:"seat"`
			LaunchID string `json:"launch_id"`
			Cause    string `json:"cause"`
			Since    string `json:"since"`
		}{e.Rule, e.Seat, e.LaunchID, e.Cause, e.Since})
	}
	type event AlertEvent
	return json.Marshal(event(e))
}

type ReadinessView struct {
	Value      *string `json:"value"`
	ObservedAt *string `json:"observed_at"`
	ReceivedAt *string `json:"received_at"`
	Fresh      bool    `json:"fresh"`
}
type Due struct {
	Deadline             time.Time
	Rule, Subject, Owner string
	HandoverEpoch        uint64
}
type NewMessage struct {
	Project, Kind, Body                     string
	Sender                                  MessageSender
	To, Recipients                          []string
	Subject, ReplyTo, WorkRef, IntentSHA256 *string
	Outcome                                 *string
	Alert                                   *AlertEvent
}
type Published struct {
	ID         string
	Sequence   uint64
	Deliveries []DeliveryRef
}
type HeldClaim struct {
	DeliveryID      string
	RequestSequence uint64
}
type ProjectRole struct {
	Project, Role string
	Limit         int
	NeedsApproval bool
}

// EligibilityOptions carries the assignee's resolved session and request filters.
type EligibilityOptions struct {
	Session                       SessionView
	AllowNotWakeReady             bool
	Machine, Provider, Capability string
}

type MessageSender struct {
	Kind      string `json:"kind"`
	Agent     string `json:"agent,omitempty"`
	Session   string `json:"session,omitempty"`
	Role      string `json:"role,omitempty"`
	Component string `json:"component,omitempty"`
}

type WakePreferences struct {
	Conduct       string `json:"conduct"`
	Wake          string `json:"wake"`
	GroupProgress bool   `json:"wake_group_progress"`
}

type WakesFor struct {
	Wake    string   `json:"wake"`
	Direct  any      `json:"direct"` // "every kind" or an empty array.
	Group   []string `json:"group"`
	Source  string   `json:"source"`
	Summary string   `json:"summary"`
}

type WakeConfiguration struct {
	Session     string          `json:"session"`
	Preferences WakePreferences `json:"preferences"`
	WakesFor    WakesFor        `json:"wakes_for"`
}

type WakeSession struct {
	WakeConfiguration
	Project  string `json:"-"`
	Role     string `json:"role"`
	State    string `json:"state"`
	Presence string `json:"presence"`
}

type SeatReport struct {
	LaunchID  string  `json:"launch_id"`
	HoldEpoch uint64  `json:"hold_epoch"`
	Dispatch  *string `json:"dispatch"`
	Process   *string `json:"process"`
	Applied   bool    `json:"applied"`
}

// conversationOption renders --conversation for a command the bus returns
// (D109): the one rule every builder below shares. A reference that starts
// with "-" is attached with "=", so the CLI reads it as the value, not an option.
func conversationOption(conversation string) string {
	if conversation != "" && conversation[0] == '-' {
		return "--conversation=" + conversation
	}
	return "--conversation " + conversation
}

// JoinCommand is the session_expired next step.
func JoinCommand(conversation string) string {
	return "agent-bus session join " + conversationOption(conversation)
}

// EnrolCommand is the session_retired next step: a fresh enrolment (A-6).
func EnrolCommand(conversation, project, role string) string {
	return "agent-bus enroll advance " + conversationOption(conversation) + " --project " + project + " --role " + role
}

// LeaveCommand is the next step when a live session holds the conversation.
func LeaveCommand(conversation string) string {
	return "agent-bus session leave " + conversationOption(conversation)
}

// AwayStatusCommand is the away note's last line, for the lead that reads it.
func AwayStatusCommand(project, conversation, session string) string {
	return "agent-bus session status --project " + project + " " + conversationOption(conversation) + " --session " + session + " --include-departed"
}

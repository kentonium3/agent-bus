package op

import (
	"encoding/json"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type BearerKind uint8

const (
	Operator BearerKind = 1 << iota
	Registration
	Base
	Session
	Producer // reports signals; a route accepts it alone, with LocalOnly
)

type Principal struct {
	Kind         BearerKind
	CredentialID string // operator, base or session credential, or registration key id
	AgentID      string // base and session
	SessionID    string // session, including gone, left or retired
	SessionState string // stored state at authentication
	Grants       []string
	SignalTypes  []string // producer: the signal types it was issued for
}

// MayReport reports whether a producer credential was issued for the type.
func (p Principal) MayReport(signalType string) bool {
	return p.Kind == Producer && slices.Contains(p.SignalTypes, signalType)
}

// HeldScan is private to one held request: the last record key an empty
// snapshot examined, so later snapshots scan only newer records. It never
// reaches the wire.
type HeldScan struct {
	Position uint64
	Examined int // records examined by the last snapshot; read by tests
}

type Call struct {
	Tx                  *storage.Tx
	Now                 time.Time // sampled after acquiring the write transaction
	Principal           Principal
	Body                json.RawMessage           // validated
	Query               map[string]string         // built after contract.DecodeQuery validates the raw query in wire order
	RenewalTime         func() (time.Time, error) // set by the HTTP pipeline for writes
	Pending             bool                      // commit this keyed result as an in-progress receipt
	HostedStartSeat     string                    // eligible hosted start awaiting suite admission
	HostedStartProvider string                    // provider read from the stored seat
	HostedAdmitted      bool                      // feature lock held through this transaction
	CheckOnly           bool                      // seat.start may replay or check its decision but cannot reserve a new launch
	Renewed             *core.SessionView         // set when renewed in this transaction
	Held                *HeldScan                 // set only for snapshots of a held request; nil otherwise
}

// WriteRenewalTime samples and stamps the time immediately before a write renews.
func (c *Call) WriteRenewalTime() (time.Time, error) {
	if c.RenewalTime == nil {
		return c.Now, nil
	}
	at, err := c.RenewalTime()
	if err == nil {
		c.Tx.SetNow(at)
	}
	return at, err
}

type HeaderRule uint8

const (
	HeaderRequired HeaderRule = iota
	HeaderForbidden
)

type KeySource uint8

const (
	KeyFromHeader KeySource = iota
	KeyFromObservationID
	KeyNone
)

type RenewRule uint8

const (
	RenewNever RenewRule = iota
	RenewOnSuccess
	RenewIfStillLive
	RenewByHandler
)

// Policy is resolved after decoding. A session.remove dry run uses
// {HeaderForbidden, KeyNone, RenewNever}; a confirmed removal uses
// {HeaderRequired, KeyFromHeader, RenewIfStillLive}. observation.report uses
// {HeaderForbidden, KeyFromObservationID, RenewNever}.
type Policy struct {
	Header HeaderRule
	Key    KeySource
	Renew  RenewRule
}
type Op struct {
	PureRead   bool // keep the domain read transaction read-only and skip lease renewal
	LocalOnly  bool // refuse a peer that is not the controller's own host, before lockout and authentication
	Name       string
	Method     string
	Bearers    BearerKind
	Policy     func(body json.RawMessage, p Principal) Policy
	Scope      func(c *Call) ([]any, error)
	Owner      string
	Grant      string // checked for session principals only
	OK         int
	Shape      *contract.Shape
	WriteQuery *contract.Shape
	// Obsolete reads the parsed body before Shape and refuses members that
	// have left the request, all in one refusal.
	Obsolete func(body any) *contract.Refusal
	Handle   func(c *Call) (contract.Result, error)
	// Explain completes a refusal that decoding raised, once the caller is
	// authorized. It only reads: no write and no lease renewal.
	Explain func(c *Call, refusal *contract.Refusal) error
	// Outside runs after the authorizing read closes. Call.Tx is nil.
	Outside func(c *Call) (contract.Result, error)
	Replay  func(c *Call, saved contract.Result) (contract.Result, error)
	// Project runs in the authorizing transaction after receipt handling.
	Project  func(c *Call, result contract.Result) (contract.Result, error)
	Warnings func(body json.RawMessage, saved any) []contract.Warning
	// Wait is only for message.read and program.read. An empty items array means no matches.
	Wait func(c *Call) time.Duration
}

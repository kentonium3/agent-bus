package api

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Authenticator looks up only registration keys on the registration route.
// Any other bearer receives the same unauthenticated refusal and
// WWW-Authenticate: Bearer. Active, unexpired registration keys authenticate
// regardless of remaining uses. A departed session's current bearer still
// resolves to the session kind.
type Authenticator interface {
	Lookup(tx *storage.Tx, route op.BearerKind, bearer string) (op.Principal, error)
}

// SessionGate.Authorize applies the admission rule (D109): every due
// session_lease, away_hold and retirement transition, then the call's kind. A
// first admission returns an away session in place; a join and a recheck do
// not. wrote reports an applied transition or return. In a read-only
// transaction it returns membership.ErrAdmissionWrite when it has a write to
// make. It can commit a refusal only after applying a transition.
type SessionGate interface {
	Authorize(tx *storage.Tx, sessionID string, now time.Time, kind membership.Admission) (view core.SessionView, wrote bool, err error)
	Renew(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)
	Grants(tx *storage.Tx, sessionID string) ([]string, error)
	ConversationOfIntent(tx *storage.Tx, intentID string) (agent, conv string, ok bool, err error)
	State(tx *storage.Tx, sessionID string) (state string, ok bool, err error)
}

// requestNotifier is shared by request handling and long polls. Subscribe
// before taking a snapshot. After Update returns, broadcast when Tx.Wrote
// reports committed writes, including when Update returns a committing
// refusal. A write-free reread must wait on its subscription without
// broadcasting. Entry and final reads can renew the lease. Intermediate
// empty reads cannot renew it, and the final read must return any match it sees.
type requestNotifier interface {
	Subscribe() (generation uint64, changed <-chan struct{})
	Broadcast()
}

// HostedFeature is the protected, suite-local feature read supplied by install.
type HostedFeature struct {
	Present, Enabled bool
	Program, Home    string
}

// HostedAdmission is supplied at the binary boundary for the provisioned suite.
type HostedAdmission struct {
	// Acquire takes a non-waiting shared suite lock and reads the protected record.
	// It uses the status health vocabulary and catalogued busy and unsafe refusals.
	Acquire func() (feature HostedFeature, health string, release func() error, err error)
	// CheckTarget validates local path metadata for the configured launch account.
	// It does not execute or contact the configured target.
	CheckTarget func(HostedFeature) error
}

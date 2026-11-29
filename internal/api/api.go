package api

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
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

// SessionGate.Authorize can commit a refusal only after applying a due
// session_lease or retirement transition.
type SessionGate interface {
	Authorize(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)
	Renew(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)
	Grants(tx *storage.Tx, sessionID string) ([]string, error)
	ConversationOfIntent(tx *storage.Tx, intentID string) (agent, conv string, ok bool, err error)
	State(tx *storage.Tx, sessionID string) (state string, ok bool, err error)
}

type Config struct {
	Root   string
	Listen string
	Clock  platform.Clock
}

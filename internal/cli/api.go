package cli

import (
	"context"
	"encoding/json"
	"io"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const Version = "0.0.0-dev"

// Handler receives grammar-validated options for a local operation. The
// entry point supplies handlers so the CLI does not depend on server packages.
// WP11 can adapt the controller runner in the CLI to render data.root through
// this signature while the command entry point supplies the runner itself.
type Handler func(context.Context, map[string]string, io.Reader) (contract.Result, error)
type Handlers map[string]Handler

type Local struct {
	configDir, stateDir string
	participant         bool // the Local of a participant operation (D136); only markParticipant sets it
}

// Client.Call routes keyed operations, including session.refresh from Wake,
// through WP12's durable write path. An empty Request.RetryKey generates a key.
// WP11 sends unkeyed governance.plan without an attempt and maps its transport
// failures the same way as a read's.
type Client struct {
	local *Local
	clock platform.Clock
}
type Config struct {
	SchemaVersion          int     `json:"schema_version"`
	Origin                 string  `json:"origin"`
	Hat                    string  `json:"hat"`
	Machine                string  `json:"machine"`
	Connect                *string `json:"connect"`
	TrustRootFile          string  `json:"trust_root_file"`
	ProviderProgram        string  `json:"provider_program"`
	TerminalProgram        string  `json:"terminal_program,omitempty"`
	LaunchAccount          *string `json:"launch_account,omitempty"`
	AccountSwitchProgram   string  `json:"account_switch_program,omitempty"`
	ResponseTimeoutSeconds int     `json:"response_timeout_seconds,omitempty"`
}

// Request holds input for a first call. RetryKey optionally supplies the
// key for a keyed operation. Durable replay uses Client.ReplayAttempt.
type Request struct {
	Operation, Conversation, Root, RetryKey string
	Body                                    json.RawMessage
	Query                                   map[string]string
}

// Warning carries the message and optional command received from the server.
type Warning struct {
	Code    contract.Code `json:"code"`
	Message string        `json:"message"`
	Command string        `json:"command,omitempty"`
}

type Reply struct {
	Raw               json.RawMessage // Original validated server envelope for JSON output.
	Attempt           json.RawMessage // Retained attempt reference as a JSON string, when present.
	Operation, Status string
	Code              contract.Code
	Data              json.RawMessage
	Scope             *contract.Scope
	Warnings          []Warning
	Replayed          bool
	RetryAfter        int
	Command           string
	humanCommand      string
}
type Conversation struct {
	Agent, Session, Intent string
	Project, Role          string
	Pending                bool
}

// JoinScope carries the requested project and role for both pending joins and
// continuity rejoins.
type JoinScope = core.IntentScope

type ProvisioningTuple struct {
	Origin, Hat, TrustRootSHA256 string
}

// writeCommand carries the grammar-validated input from WP11 into the
// attempt, secret, and destructive-write handling owned by WP12.
//
// WP11's raw transport reports whether zero, some, or all request bytes were
// written, along with the response outcome. It calls WP12's sent hook after
// writing the last byte and before reading the response. If the hook fails,
// the request still counts as fully written.
type writeCommand struct {
	Request Request
	Options map[string]string
	Stdin   io.Reader
	Stderr  io.Writer
	auto    *autoStart // Set by autostart run only; a manual start leaves it nil.
	// dispatched, when set, is told whether a seat start's attempt records a dispatch.
	dispatched *bool
}

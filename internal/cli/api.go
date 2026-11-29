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
type Handler func(context.Context, map[string]string, io.Reader) (contract.Result, error)
type Handlers map[string]Handler

type Local struct {
	configDir, stateDir string
}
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
type Request struct {
	Operation, Conversation, Root, RetryKey string
	Body                                    json.RawMessage
	Query                                   map[string]string
}
type Reply struct {
	Raw               json.RawMessage // Original validated server envelope for JSON output.
	Attempt           json.RawMessage // Attempt information for a locally rendered envelope.
	Operation, Status string
	Code              contract.Code
	Data              json.RawMessage
	Scope             *contract.Scope
	Warnings          []contract.Code
	Replayed          bool
	RetryAfter        int
	Command           string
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
type writeCommand struct {
	Request Request
	Path    []string
	Options map[string]string
	Stdin   io.Reader
	Stderr  io.Writer
}

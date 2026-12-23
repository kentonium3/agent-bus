package contract

import (
	"errors"
	"net/http"
)

// Scope identifies the bus and optional resource for successful GETs. The
// HTTP pipeline fills Origin from controller configuration. A root_not_found
// refusal carries only the digest of the unverified root path.
type Scope struct {
	Origin     string `json:"origin,omitempty"`
	Project    string `json:"project,omitempty"`
	Session    string `json:"session,omitempty"`
	Seat       string `json:"seat,omitempty"`
	RootSHA256 string `json:"root_sha256,omitempty"`
}
type Refusal struct {
	Code       Code
	Data       any
	Command    string
	Header     http.Header
	RetryAfter int
	Commit     bool
	Scope      *Scope
}

func (r *Refusal) Error() string                       { return Message(r.Code) }
func Refuse(c Code) *Refusal                           { return &Refusal{Code: c, Header: make(http.Header)} }
func (r *Refusal) WithData(data any) *Refusal          { r.Data = data; return r }
func (r *Refusal) WithCommand(command string) *Refusal { r.Command = command; return r }
func (r *Refusal) WithScope(scope *Scope) *Refusal     { r.Scope = scope; return r }
func (r *Refusal) Committing() *Refusal                { r.Commit = true; return r }

type Warning struct {
	Code    Code
	Command string
	Message string // A relayed warning's received text; empty means the catalogue text.
}

type Result struct {
	Code         Code
	Data         any
	Scope        *Scope
	Warnings     []Warning
	Replayed     bool
	HumanCommand string `json:"-"` // Rendered by the CLI in text output only.
}
type Effect struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Result string `json:"result"`
}

var ErrNotBuilt = errors.New("not built")

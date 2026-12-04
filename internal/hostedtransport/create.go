//go:build hostedintegration && (linux || darwin)

package hostedtransport

import (
	"context"
	"encoding/json"
	"slices"
)

type Kind string

const (
	DiscoveryRefused   Kind = "T3 discovery refused"
	AuthRefused        Kind = "T3 credential refused"
	Expired            Kind = "T3 credential expired"
	EnvironmentChanged Kind = "T3 environment changed"
	Unavailable        Kind = "T3 could not be checked"
	VersionUnsupported Kind = "T3 protocol unsupported"
	TimedOut           Kind = "T3 request timed out"
	Disconnected       Kind = "T3 disconnected"
	ResponseInvalid    Kind = "T3 response invalid"
	RPCFailed          Kind = "T3 RPC failed"
	ProviderMissing    Kind = "T3 provider or model missing"
	ProviderDisabled   Kind = "T3 provider disabled"
	ProviderAmbiguous  Kind = "T3 provider ambiguous"
	ProviderSignedOut  Kind = "T3 provider unauthenticated"
	ProjectionMissing  Kind = "T3 thread projection missing"
	ProjectionMismatch Kind = "T3 thread projection mismatched"
)

func (k Kind) Error() string { return string(k) }

// RPCError records whether a launch may have reached T3.
type RPCError struct {
	Kind
	MayHaveWritten bool
}

func (e RPCError) Unwrap() error { return e.Kind }
func (e Environment) SelectProvider(ctx context.Context, c Credential, provider, model string) (string, error) {
	driver := map[string]string{"claude_code": "claudeAgent", "codex": "codex"}[provider]
	type instance struct {
		Driver, InstanceID, Status string
		Availability               json.RawMessage
		Enabled, Installed         *bool
		Models                     []struct{ Slug string }
		Auth                       struct{ Status string }
	}
	var config struct {
		Environment struct{ EnvironmentID string }
		Providers   []instance
	}
	if err := e.rpc(ctx, c, "server.getConfig", []byte("{}"), &config, "", nil); err != nil {
		return "", err
	}
	if config.Environment.EnvironmentID == "" || config.Providers == nil {
		return "", ResponseInvalid
	}
	if config.Environment.EnvironmentID != e.id {
		return "", EnvironmentChanged
	}
	var selected *instance
	refusal := ProviderMissing
	for _, p := range config.Providers {
		if p.Driver == "" || p.Enabled == nil || p.Installed == nil || p.Status == "" || p.Models == nil {
			return "", ResponseInvalid
		}
		if model == "" || p.Driver != driver || !slices.Contains(p.Models, struct{ Slug string }{model}) {
			continue
		}
		switch {
		case !*p.Enabled || p.Status == "disabled":
			if refusal == ProviderMissing {
				refusal = ProviderDisabled
			}
		case !*p.Installed || (p.Status != "ready" && p.Status != "warning") ||
			(p.Availability != nil && string(p.Availability) != `"available"`):
			refusal = Unavailable
		case selected != nil:
			return "", ProviderAmbiguous
		default:
			selected = &p
		}
	}
	switch {
	case selected == nil:
		return "", refusal
	case selected.InstanceID == "" || selected.Auth.Status == "":
		return "", ResponseInvalid
	case selected.Auth.Status == "authenticated":
		return selected.InstanceID, nil
	case selected.Auth.Status == "unauthenticated":
		return "", ProviderSignedOut
	default:
		return "", Unavailable
	}
}

type ModelSelection struct {
	InstanceID string `json:"instanceId"`
	Model      string `json:"model"`
}
type CreateInput struct {
	CommandID      string         `json:"commandId"`
	ThreadID       string         `json:"threadId"`
	ProjectID      string         `json:"projectId"`
	Title          string         `json:"title"`
	ModelSelection ModelSelection `json:"modelSelection"`
}

func EncodeCreate(input CreateInput) ([]byte, error) {
	return json.Marshal(struct {
		CreateInput
		RuntimeMode       string          `json:"runtimeMode"`
		InteractionMode   string          `json:"interactionMode"`
		WorkspaceStrategy json.RawMessage `json:"workspaceStrategy"`
	}{input, "approval-required", "default", json.RawMessage(`{"type":"root"}`)})
}

const launchMethod = "orchestration.launchThread"

type Projection struct {
	Thread         struct{ ID string }
	Messages, Runs []struct{}
}
type CreateResult struct {
	ThreadID   string
	Projection Projection
	Resumed    *bool
	Sequence   json.RawMessage
}

// Launch prepares the exact payload after the authenticated socket is open.
func (e Environment) Launch(ctx context.Context, c Credential, threadID string, prepare func(context.Context) ([]byte, error)) (CreateResult, error) {
	if threadID == "" || prepare == nil {
		return CreateResult{}, ResponseInvalid
	}
	var reply CreateResult
	if err := e.rpc(ctx, c, launchMethod, nil, &reply, "", prepare); err != nil {
		return CreateResult{}, err
	}
	if reply.ThreadID != threadID || !reply.Projection.matches(threadID) || reply.Resumed == nil || reply.Sequence != nil {
		return CreateResult{}, RPCError{ResponseInvalid, true}
	}
	return reply, nil
}
func (e Environment) Lookup(ctx context.Context, c Credential, threadID string) (Projection, error) {
	payload, _ := json.Marshal(map[string]string{"threadId": threadID})
	var p Projection
	if err := e.rpc(ctx, c, "orchestration.getThreadProjection", payload, &p, threadID, nil); err != nil {
		return Projection{}, err
	}
	if p.matches(threadID) {
		return p, nil
	}
	return Projection{}, ProjectionMismatch
}
func (p Projection) matches(id string) bool {
	return id != "" && p.Thread.ID == id && p.Messages != nil && p.Runs != nil
}

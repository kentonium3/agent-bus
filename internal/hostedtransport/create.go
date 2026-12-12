//go:build linux || darwin

package hostedtransport

import (
	"context"
	"encoding/json"
	"slices"
	"time"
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

// RPCError records whether a write may have reached T3.
type RPCError struct {
	Kind
	MayHaveWritten bool
}

func (e RPCError) Unwrap() error { return e.Kind }

type Project struct {
	ID            string `json:"id"`
	WorkspaceRoot string `json:"workspaceRoot"`
}

func (e Environment) Projects(ctx context.Context, c Credential) ([]Project, error) {
	var snapshot struct{ Projects []Project }
	// T3's getArchivedShellSnapshot/listShells returns every project (59651c17, apps/server/src/ws.ts:1938).
	err := e.rpc(ctx, c, "orchestration.getArchivedShellSnapshot", []byte("{}"), &snapshot, "", nil)
	return snapshot.Projects, err
}

func (e Environment) SelectProvider(ctx context.Context, c Credential, provider, model string, dedicated ...DedicatedProvider) (string, error) {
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
		Settings    json.RawMessage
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
		if len(dedicated) != 0 && p.InstanceID != dedicated[0].ID || model == "" || p.Driver != driver || !slices.Contains(p.Models, struct{ Slug string }{model}) {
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
	if selected != nil && len(dedicated) != 0 {
		type instances map[string]struct{ Config struct{ LaunchArgs string } }
		var settings struct{ ProviderInstances instances }
		if json.Unmarshal(config.Settings, &settings) != nil || settings.ProviderInstances[selected.InstanceID].Config.LaunchArgs != dedicated[0].LaunchArgs {
			return "", ResponseInvalid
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

type DedicatedProvider struct{ ID, LaunchArgs string }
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

type Projection struct {
	Thread struct {
		ID         string
		ArchivedAt json.RawMessage `json:"archivedAt"`
	}
	Messages []struct{}
	Runs     []Run
}

type Run struct {
	ID            string `json:"id"`
	UserMessageID string `json:"userMessageId"`
	State         string `json:"status"`
	QueueHeld     bool   `json:"queueHeld"`
}

// Terminal follows OrchestrationV2RunStatus in packages/contracts/src/orchestrationV2.ts:792 at v0.1.14 (c0eed73).
func (r Run) Terminal() bool {
	switch r.State {
	case "completed", "interrupted", "failed", "cancelled", "rolled_back":
		return true
	}
	return false
}

// ArchiveState follows archivedAt (Schema.NullOr(Schema.DateTimeUtc)) in packages/contracts/src/orchestrationV2.ts:600 at v0.1.14 (c0eed73).
func (p Projection) ArchiveState() (archived, known bool) {
	if string(p.Thread.ArchivedAt) == "null" {
		return false, true
	}
	var at time.Time
	return true, len(p.Thread.ArchivedAt) != 0 && json.Unmarshal(p.Thread.ArchivedAt, &at) == nil
}

func (p Projection) RunFor(messageID string) (Run, bool) {
	matchesMessage := func(run Run) bool { return messageID != "" && run.UserMessageID == messageID }
	i := slices.IndexFunc(p.Runs, matchesMessage)
	if i < 0 || p.Runs[i].ID == "" || slices.ContainsFunc(p.Runs[i+1:], matchesMessage) {
		return Run{}, false
	}
	return p.Runs[i], true
}

func (p Projection) NonTerminal() []Run {
	var runs []Run
	for _, run := range p.Runs {
		if !run.Terminal() {
			runs = append(runs, run)
		}
	}
	return runs
}

type createResult = struct {
	ThreadID   string
	Projection Projection
	Resumed    *bool
	Sequence   json.RawMessage
}

// Launch prepares the exact payload after the authenticated socket is open.
func (e Environment) Launch(ctx context.Context, c Credential, threadID string, prepare func(context.Context) ([]byte, error)) error {
	if threadID == "" || prepare == nil {
		return ResponseInvalid
	}
	var reply createResult
	if err := e.rpc(ctx, c, launchMethod, nil, &reply, "", prepare); err != nil {
		return err
	}
	if reply.ThreadID != threadID || !reply.Projection.matches(threadID) || reply.Resumed == nil || reply.Sequence != nil {
		return RPCError{ResponseInvalid, true}
	}
	return nil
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

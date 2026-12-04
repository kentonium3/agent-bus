package wake

import (
	"context"
	"encoding/json"
	"slices"
	"sync"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

type deliveryCandidate struct {
	id, kind       string
	to             []string
	hint, handover bool
}

type notifyPreferences struct {
	Wake          string
	GroupProgress bool `json:"wake_group_progress"`
}

func (p notifyPreferences) allows(session string, candidate deliveryCandidate) bool {
	if p.Wake != "on" {
		return false
	}
	if slices.Contains(candidate.to, session) {
		return true
	}
	switch candidate.kind {
	case "question", "request", "blocker":
		return true
	case "progress":
		return p.GroupProgress
	}
	return false
}

type ownWakeStatus struct {
	Session     string
	Preferences notifyPreferences
	WakesFor    json.RawMessage `json:"wakes_for"`
}

// The readiness worker and poller share the last successful read for this binding.
type preferenceCache struct {
	mu      sync.Mutex
	last    notifyPreferences
	episode bool
}

func (s *supervisor) readWakeStatus(ctx context.Context, session string) (ownWakeStatus, contract.Code) {
	reply, err := s.client.Call(ctx, cli.Request{Operation: "wake.status", Conversation: s.conversation})
	if code := codeOf(reply, err); code != contract.CodeOK {
		return ownWakeStatus{}, code
	}
	var result struct{ Sessions []ownWakeStatus }
	if json.Unmarshal(reply.Data, &result) != nil || len(result.Sessions) != 1 || result.Sessions[0].Session != session {
		return ownWakeStatus{}, contract.CodeResponseInvalid
	}
	return result.Sessions[0], contract.CodeOK
}

func (c *preferenceCache) read(ctx context.Context, s *supervisor, session string) (ownWakeStatus, contract.Code) {
	status, code := s.readWakeStatus(ctx, session)
	c.mu.Lock()
	defer c.mu.Unlock()
	if code == contract.CodeOK {
		c.last, c.episode = status.Preferences, false
	} else if !sessionFailure(code) && ctx.Err() == nil {
		if !c.episode {
			s.log.write("could not read wake.status (" + string(code) + ").")
			c.episode = true
		}
		if transient(code) || code == contract.CodeInternalError || code == contract.CodeBusy {
			status.Preferences = c.last
		}
	}
	return status, code
}

func (s *supervisor) printWakesFor(ctx context.Context, session string, preferences *preferenceCache) {
	if s.wakesForPrinted {
		return
	}
	status, code := preferences.read(ctx, s, session)
	if code == contract.CodeOK && ctx.Err() == nil {
		// Re-encode the raw object so even a pretty-printed reply occupies one line.
		data, err := json.Marshal(status.WakesFor)
		if err == nil {
			s.log.write("wakes_for " + string(data))
			s.wakesForPrinted = true
		}
	}
}

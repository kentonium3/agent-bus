package launcher

import (
	"errors"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func requireUnsupported(t *testing.T, err error) {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeUnsupported {
		t.Fatalf("expected unsupported, got %v", err)
	}
}

func TestProviderFor(t *testing.T) {
	provider, err := ProviderFor("claude_code")
	if err != nil {
		t.Fatal(err)
	}
	if provider.Name() != "claude_code" || provider.VersionFloor() != "1.0.0" || provider.ChannelMethod() != "notifications/claude/channel" {
		t.Fatal("unexpected Claude Code adapter metadata")
	}
	for _, name := range []string{"codex", ""} {
		_, err := ProviderFor(name)
		requireUnsupported(t, err)
	}
}

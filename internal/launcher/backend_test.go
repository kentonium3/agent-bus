package launcher

import (
	"context"
	"testing"
)

func TestTerminalWithoutEndpoint(t *testing.T) {
	backend := Terminal{}
	ctx := context.Background()
	if process, err := backend.Start(ctx, Launch{}); err == nil || process != (Process{}) {
		t.Fatal("start with no private endpoint must fail")
	}
	if running := backend.Probe(ctx, Process{}); running != Unknown {
		t.Fatalf("probe with no private endpoint = %s", running)
	}
	if backend.Stop(ctx, Process{}) == nil {
		t.Fatal("stop with no private endpoint must fail")
	}
}

package launcher

import (
	"context"
	"testing"
)

func TestTerminalUnsupported(t *testing.T) {
	backend := Terminal{}
	ctx := context.Background()
	process, err := backend.Start(ctx, Launch{})
	requireUnsupported(t, err)
	if process != (Process{}) {
		t.Fatal("unsupported start returned a process")
	}
	running, err := backend.Probe(ctx, process)
	requireUnsupported(t, err)
	if running {
		t.Fatal("unsupported probe returned running")
	}
	requireUnsupported(t, backend.Stop(ctx, process))
}

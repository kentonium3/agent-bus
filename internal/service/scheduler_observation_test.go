package service

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestSchedulerOwnsRunAtSchedulerPrecision(t *testing.T) {
	bus := serviceRoot(t)
	last := "2026-01-01T00:00:15Z"
	state := "Running"
	manager, err := ForOS("windows", func(_ context.Context, _ string, args, _ []string) ([]byte, int, error) {
		switch {
		case slices.Contains(args, taskActive):
			return []byte(state), 0, nil
		case slices.Contains(args, taskLastRun):
			return []byte(last), 0, nil
		default:
			t.Error("unexpected scheduler observation command")
			return nil, 1, nil
		}
	})
	if err != nil {
		t.Fatal("could not create fake scheduler")
	}
	for _, tc := range []struct {
		started string
		want    bool
	}{
		{"2026-01-01T00:00:14.999Z", false},
		{"2026-01-01T00:00:15.999Z", true},
		{"2026-01-01T00:00:45.999Z", true},
		{"2026-01-01T00:00:46.000Z", false},
	} {
		started, err := contract.ParseTime(tc.started)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(RunRecord{SchemaVersion: 1, PID: 42, RunID: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", StartedAt: contract.FormatTime(started)})
		if err != nil || platform.WriteAtomic(filepath.Join(bus, runFile), raw, 0600) != nil {
			t.Fatal("could not write run evidence")
		}
		if got := OwnsRun(t.Context(), manager, "agent-bus-controller-000000000001", bus, 30*time.Second); got != tc.want {
			t.Errorf("unexpected correlation at %s", tc.started)
		}
	}
}

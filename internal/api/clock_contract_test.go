//go:build contractclock

package api_test

import (
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestManagedControllerAuthorizesWithLogicalClock(t *testing.T) {
	wire := clockwire.Wire(filepath.Join(t.TempDir(), "clock"))
	if err := platform.CreateOwnerOnlyDir(string(wire)); err != nil {
		t.Fatal(err)
	}
	t.Setenv(clockwire.Env, string(wire))
	t.Setenv(clockwire.ElapsedEnv, "")
	synctest.Test(t, func(t *testing.T) {
		start := time.Now().UTC()
		if err := wire.Mark(clockwire.Time, start); err != nil {
			t.Fatal(err)
		}
		config, _, _ := clockwire.Candidate(func(root string) api.Config { return api.Config{Root: root} }, nil)
		api.AssertSessionAuthorizationUsesClock(t, config(t.TempDir()), func() error {
			// Past the lease and the away hold: the read meets a gone session (D109).
			return wire.Mark(clockwire.Time, start.Add(61*time.Second+membership.AwayHold))
		})
	})
}

//go:build contractclock

package api_test

import (
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
)

func TestHandoverConfirmFence(t *testing.T) {
	wire := clockwire.Wire(t.TempDir())
	advance := func(at time.Time) error { return wire.Mark(clockwire.Time, at) }
	if err := advance(time.Date(2026, 1, 1, 0, 0, 0, 123000000, time.UTC)); err != nil {
		t.Fatal(err)
	}
	api.AssertHandoverConfirmFence(t, wire, advance)
}

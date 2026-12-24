//go:build contractclock

package clockwire

import (
	"context"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestCandidateElapsedClockLeavesControllerTimeFixed(t *testing.T) {
	wire, start := testWire(t)
	t.Setenv(Env, string(wire))
	t.Setenv(ElapsedEnv, "1")
	synctest.Test(t, func(t *testing.T) {
		config, clock, _ := Candidate(nil, nil)
		controller := config("").Clock
		if got := clock.Now(); !got.Equal(start) {
			t.Fatalf("initial CLI time = %s, want %s", got, start)
		}
		const joinWindow = 4 * time.Second
		time.Sleep(joinWindow)
		if got := clock.Now(); !got.Equal(start.Add(joinWindow)) {
			t.Fatalf("CLI time at deadline = %s, want %s", got, start.Add(joinWindow))
		}
		if got := controller.Now(); !got.Equal(start) {
			t.Fatalf("controller time = %s, want %s", got, start)
		}
	})
}

func testWire(t *testing.T) (Wire, time.Time) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "clock")
	if err := platform.CreateOwnerOnlyDir(dir); err != nil {
		t.Fatal(err)
	}
	wire, start := Wire(dir), time.Now().UTC()
	if err := wire.Mark(Time, start); err != nil {
		t.Fatal(err)
	}
	return wire, start
}

func TestCandidateHeldPollWaitsForRelease(t *testing.T) {
	wire, start := testWire(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	request := httptest.NewRequestWithContext(ctx, "GET", "/v1/message/read?wait_seconds=12", nil)
	request.Header.Set(PollHeader, "poll-1")
	clock := contractPollClock(newProcessClock(wire))(request)
	released := make(chan error, 1)
	go func() { released <- clock.AfterScan(ctx) }()
	if at, err := wire.Wait(ctx, "poll-1-held", start); err != nil || !at.Equal(start) {
		t.Fatalf("held marker = %s, %v", at, err)
	}
	select {
	case err := <-released:
		t.Fatalf("poll left the barrier before release: %v", err)
	default:
	}
	if err := wire.Mark("poll-1-release", start); err != nil {
		t.Fatal(err)
	}
	if err := <-released; err != nil || !wire.Now().Equal(start) {
		t.Fatalf("released with %v at %s, want %s", err, wire.Now(), start)
	}
	advanced := start.Add(12 * time.Second)
	elapsed := clock.WaitUntil(ctx, advanced)
	if at, err := wire.Wait(ctx, "poll-1-waiting", start); err != nil || !at.Equal(advanced) {
		t.Fatalf("timer armed for %s, %v, want %s", at, err, advanced)
	}
	select {
	case err := <-elapsed:
		t.Fatalf("timer fired before advance: %v", err)
	default:
	}
	if err := wire.Mark(Time, advanced); err != nil {
		t.Fatal(err)
	}
	if err := <-elapsed; err != nil {
		t.Fatal(err)
	}
}

func TestCandidateSweepsRequestedTime(t *testing.T) {
	wire, start := testWire(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	swept := make(chan time.Time, 2)
	done := make(chan error, 1)
	go func() {
		done <- contractSweeper(newProcessClock(wire))(ctx, func(at time.Time) error {
			swept <- at
			return nil
		})
	}()
	if _, err := wire.Wait(ctx, Controller, start); err != nil {
		t.Fatal(err)
	}
	advanced := start.Add(7 * time.Second)
	if err := wire.Mark(Time, advanced); err != nil {
		t.Fatal(err)
	}
	if err := wire.Mark(Sweep, advanced); err != nil {
		t.Fatal(err)
	}
	if _, err := wire.Wait(ctx, Swept, advanced); err != nil {
		t.Fatal(err)
	}
	if first, second := <-swept, <-swept; !first.Equal(start) || !second.Equal(advanced) {
		t.Fatalf("sweeps at %s and %s, want %s and %s", first, second, start, advanced)
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("sweeper shutdown: %v", err)
	}
}

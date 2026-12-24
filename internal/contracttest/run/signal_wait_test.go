package run

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
)

// Risk: a signal vector spends its lead step, settling time or expiry in real
// time, so the longest one cannot finish inside the vector deadline; or the
// wait returns before the controller has swept at the new time.
func TestSignalVectorWaitIsLogicalOnly(t *testing.T) {
	for id, quick := range map[string]bool{"sig-expired-then-clear": true, "lx-restart-floor": false} {
		t.Run(id, func(t *testing.T) {
			x := &executor{vectorID: id, server: &serverProcess{done: make(chan struct{})}}
			if err := x.clock.start(filepath.Join(t.TempDir(), "clock")); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			// The controller's part: answer each sweep request at its time.
			swept := make(chan time.Time, 1)
			go func() {
				for ctx.Err() == nil {
					if at, err := x.clock.wire.Read(clockwire.Sweep); err == nil {
						swept <- at // before the mark, which lets the wait return
						_ = x.clock.wire.Mark(clockwire.Swept, at)
						return
					}
					time.Sleep(5 * time.Millisecond)
				}
			}()
			delay := 962 * time.Second
			if !quick {
				delay = 2 * time.Second
			}
			want, began := x.clock.now().Add(delay), time.Now()
			if err := x.waitLogical(ctx, delay); err != nil {
				t.Fatal(err)
			}
			elapsed := time.Since(began)
			if quick && elapsed > 5*time.Second {
				t.Errorf("a %s logical wait took %s of real time", delay, elapsed)
			}
			if !quick && elapsed < delay {
				t.Errorf("another vector's %s wait took only %s: its timing changed", delay, elapsed)
			}
			if got := x.clock.now(); !got.Equal(want) {
				t.Errorf("clock = %s, want %s", got, want)
			}
			select {
			case at := <-swept:
				if !at.Equal(want) {
					t.Errorf("swept at %s, want %s", at, want)
				}
			default:
				t.Error("the wait returned without a sweep at the new time")
			}
		})
	}
}

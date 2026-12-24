//go:build !contractclock

package cli

import (
	"context"
	"time"
)

// autostartPause sleeps between two tries to reach the bus. It returns the
// time it skipped rather than slept, which is none.
func autostartPause(ctx context.Context, d time.Duration) time.Duration {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
	return 0
}

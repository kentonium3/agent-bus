//go:build contractclock

package cli

import (
	"context"
	"time"
)

// autostartPause advances the wait's logical time and sleeps for none of it
// (research R-7). The contract clock stands still during one command, so a
// black-box vector reaches the five-minute limit inside its step limit.
func autostartPause(_ context.Context, d time.Duration) time.Duration { return d }

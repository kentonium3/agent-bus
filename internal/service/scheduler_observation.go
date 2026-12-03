package service

import (
	"context"
	"strings"
	"time"
)

const taskLastRun = taskPreamble + taskLookup +
	`if ($t.State -ne 'Running') { exit 1 }; (Get-ScheduledTaskInfo -InputObject $t).LastRunTime.ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ', [Globalization.CultureInfo]::InvariantCulture)`

func (m *taskScheduler) LastRun(ctx context.Context, name string) (time.Time, error) {
	out, code, err := m.command(ctx, taskLastRun, name, "")
	if err := m.checked(code, err); err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, strings.TrimSpace(string(out)))
}

// OwnsRun correlates a held store lock with an active, already matched unit.
func OwnsRun(ctx context.Context, m Manager, name, bus string, timeout time.Duration) bool {
	status, err := m.Active(ctx, name)
	run, runErr := ReadRun(bus)
	if err != nil || runErr != nil || status.State != Active || run == nil {
		return false
	}
	if m.Name() != "task_scheduler" {
		return status.PID > 0 && status.PID == run.PID
	}
	scheduler, ok := m.(interface {
		LastRun(context.Context, string) (time.Time, error)
	})
	if !ok {
		return false
	}
	last, err := scheduler.LastRun(ctx, name)
	started, startErr := time.Parse(time.RFC3339Nano, run.StartedAt)
	elapsed := started.UTC().Truncate(time.Second).Sub(last.UTC().Truncate(time.Second))
	return ctx.Err() == nil && err == nil && startErr == nil && !last.IsZero() && elapsed >= 0 && elapsed <= timeout
}

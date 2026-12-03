package run

import (
	"context"
	"testing"
	"time"
)

func TestVectorDeadlineCancelsWaitAndAllowsNextVector(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	x := &executor{}
	steps := testSteps(t, `[{"harness":{"action":"wait","args":{"seconds":60}}}]`)
	outcome, reason := withinVectorDeadline(ctx, 25*time.Millisecond, func(vectorCtx context.Context) (string, string) {
		if err := x.runSteps(vectorCtx, steps, nil, "/vectors/0"); err != nil {
			return "failed", err.Error()
		}
		return "passed", ""
	})
	if outcome != "failed" || reason != "timed out after 25ms" {
		t.Fatalf("blocked vector = %s (%s)", outcome, reason)
	}
	outcome, reason = withinVectorDeadline(ctx, time.Second, func(vectorCtx context.Context) (string, string) {
		if vectorCtx.Err() != nil {
			return "failed", "next vector inherited cancellation"
		}
		return "passed", ""
	})
	if outcome != "passed" || reason != "" {
		t.Fatalf("following vector = %s (%s)", outcome, reason)
	}
}

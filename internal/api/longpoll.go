package api

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
)

func emptyPoll(result any) (bool, error) {
	raw, err := json.Marshal(result)
	if err != nil {
		return false, err
	}
	var data struct{ Items []json.RawMessage }
	if err := json.Unmarshal(raw, &data); err != nil {
		return false, err
	}
	if data.Items == nil {
		return false, errors.New("poll result must contain an items array")
	}
	return len(data.Items) == 0, nil
}

func (h *handler) execute(ctx context.Context, operation op.Op, input requestInput) (reply, error) {
	if operation.Wait == nil {
		return h.snapshot(ctx, operation, input, false)
	}
	_, changed := h.app.Notifier.Subscribe()
	out, err := h.snapshot(ctx, operation, input, false)
	if err != nil || out.pollUntil.IsZero() {
		return out, err
	}

	if input.afterPollScan != nil {
		if err := input.afterPollScan(); err != nil {
			return reply{}, err
		}
	}
	deadline := out.pollUntil
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return reply{}, ctx.Err()
		case <-timer.C:
			return h.snapshot(ctx, operation, input, false)
		case <-changed:
			if !time.Now().Before(deadline) {
				break
			}
			_, changed = h.app.Notifier.Subscribe()
			out, err = h.snapshot(ctx, operation, input, true)
			if err != nil || out.pollUntil.IsZero() {
				return out, err
			}
		}
	}
	return h.snapshot(ctx, operation, input, false)
}

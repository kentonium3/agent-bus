package api

import (
	"context"
	"encoding/json"
	"errors"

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

	deadline := out.pollUntil
	wait, stop, err := input.poll.Start(ctx, deadline)
	if err != nil {
		return reply{}, err
	}
	defer stop()
	for {
		expired, err := wait(changed)
		if err != nil {
			return reply{}, err
		}
		at := input.poll.Now()
		expired = expired || !at.Before(deadline)
		if !expired {
			_, changed = h.app.Notifier.Subscribe()
		}
		out, err = h.snapshot(ctx, operation, input, !expired)
		if expired || err != nil || out.pollUntil.IsZero() {
			return out, errors.Join(err, input.poll.Finished(at))
		}
	}
}

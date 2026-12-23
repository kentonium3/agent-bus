package api

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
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
		out, err := h.snapshot(ctx, operation, input, false, false, false)
		if err != nil || out.hostedSeat == "" {
			return out, err
		}
		return h.admitHosted(ctx, out.hostedSeat, out.hostedProvider, func() (reply, error) {
			return h.snapshot(ctx, operation, input, false, true, false)
		})
	}
	input.held = &op.HeldScan{}
	_, changed := h.app.Notifier.Subscribe()
	out, err := h.snapshot(ctx, operation, input, false, false, false)
	if err != nil || out.pollUntil.IsZero() {
		return out, err
	}
	held := out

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
		// Every snapshot after the wait is an internal recheck, the quiet timeout
		// included: it never returns an away caller. A caller that went away
		// gets the held empty page, and its next request returns it. A gone
		// caller (a confirmed stop, or the hold's end) gets its refusal.
		out, err = h.snapshot(ctx, operation, input, !expired, false, true)
		if refusal, ok := errors.AsType[*contract.Refusal](err); ok && refusal.Code == contract.CodeSessionExpired && out.away {
			return held, input.poll.Finished(at)
		}
		if expired || err != nil || out.pollUntil.IsZero() {
			return out, errors.Join(err, input.poll.Finished(at))
		}
	}
}

func (h *handler) admitHosted(ctx context.Context, seat, provider string, start func() (reply, error)) (reply, error) {
	if err := ctx.Err(); err != nil {
		return reply{}, err
	}
	port := h.app.Hosted
	if port == nil || port.Acquire == nil {
		return reply{}, hostedAdmissionRefusal(seat, nil)
	}
	feature, health, unlock, err := port.Acquire()
	if unlock != nil {
		defer unlock()
	}
	refusal, _ := errors.AsType[*contract.Refusal](err)
	if refusal != nil && refusal.Code == contract.CodeBusy {
		busy := contract.Refuse(contract.CodeBusy)
		busy.RetryAfter = 1
		return reply{}, busy
	}
	if health == "unsafe" && err == nil {
		err = contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "config"})
	}
	if err != nil || unlock == nil || health != "ok" {
		return reply{}, hostedAdmissionRefusal(seat, err)
	}
	if !feature.Present || !feature.Enabled {
		command := "agent-bus controller configure --root ROOT --hosted-backend on"
		if !feature.Present {
			command += " --hosted-program <absolute-t3-program> --hosted-home <absolute-t3-home>"
		}
		return reply{}, contract.Refuse(contract.CodeDisabled).WithCommand(command)
	}
	if port.CheckTarget != nil {
		if err := port.CheckTarget(feature); err != nil {
			return reply{}, hostedAdmissionRefusal(seat, err)
		}
	}
	if err := ctx.Err(); err != nil {
		return reply{}, err
	}
	if !core.HostedLaunchAllowed(runtime.GOOS, provider) {
		return reply{}, hostedAdmissionRefusal(seat, nil)
	}
	return start()
}

func hostedAdmissionRefusal(seat string, err error) error {
	if refusal, ok := errors.AsType[*contract.Refusal](err); ok && refusal.Code == contract.CodeUnsafeLocation {
		data, _ := refusal.Data.(map[string]string)
		switch role := data["role"]; role {
		case "root", "store", "attempts", "retry_key_file", "config", "bearer_store", "output_file", "launch_account", "workspace":
			return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": role})
		}
	}
	return contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": seat}).
		WithCommand("agent-bus controller status --root ROOT")
}

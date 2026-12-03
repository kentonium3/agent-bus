package run

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type heartbeatArgs struct {
	Actor        string
	Refresh      bool
	Read         bool
	Readiness    *string
	EverySeconds float64 `json:"every_seconds"`
}

type heartbeat struct {
	stop  chan struct{}
	done  chan struct{}
	args  heartbeatArgs
	every time.Duration
	next  time.Time
}

func fixtureHeartbeatSteps(steps []model.Step) []model.Step {
	// Start each statically declared lease heartbeat as soon as the fixture
	// obtains the session. Keep readiness reports at their declared position
	// so they cannot displace an observation seeded earlier in the fixture.
	ack := make(map[string]int)
	early := make(map[int][]model.Step)
	moved := make(map[int]bool)
	for i, step := range steps {
		if h := step.HTTP; h != nil && h.Actor != "" && h.Method == http.MethodPost && h.Path == "/v1/governance/acknowledge" {
			ack[h.Actor] = i
		}
		if step.Harness != nil && step.Harness.Action == "heartbeat_stop" {
			var args heartbeatArgs
			if json.Unmarshal(step.Harness.Args, &args) == nil {
				delete(ack, args.Actor)
			}
		}
		if step.Harness == nil || step.Harness.Action != "heartbeat" || len(step.Subst) != 0 {
			continue
		}
		var args heartbeatArgs
		if json.Unmarshal(step.Harness.Args, &args) != nil {
			continue
		}
		at, found := ack[args.Actor]
		delete(ack, args.Actor)
		if !found || at+1 == i || (!args.Read && !args.Refresh) {
			continue
		}
		if args.Readiness == nil {
			moved[i] = true
		} else {
			args.Readiness = nil
			var pulse model.Step
			wire, err := json.Marshal(map[string]any{"harness": map[string]any{"action": "heartbeat", "args": args}})
			if err != nil || json.Unmarshal(wire, &pulse) != nil {
				continue
			}
			pulse.Pointer = step.Pointer
			step = pulse
		}
		early[at] = append(early[at], step)
	}
	if len(early) == 0 {
		return steps
	}
	ordered := make([]model.Step, 0, len(steps))
	for i, step := range steps {
		if !moved[i] {
			ordered = append(ordered, step)
		}
		ordered = append(ordered, early[i]...)
	}
	return ordered
}

func (x *executor) startHeartbeat(raw []byte) error {
	var args heartbeatArgs
	if json.Unmarshal(raw, &args) != nil || args.Actor == "" {
		return errors.New("invalid heartbeat arguments")
	}
	every, err := seconds(args.EverySeconds)
	if err != nil || every <= 0 {
		return errors.New("invalid heartbeat interval")
	}
	x.heartbeatMu.Lock()
	defer x.heartbeatMu.Unlock()
	if x.heartbeatClosed || x.ctx.Err() != nil {
		return nil
	}
	x.stopHeartbeatLocked(args.Actor)
	if x.clock.isLogical() {
		if err := x.heartbeatRound(x.ctx, nil, args); err != nil {
			return err
		}
		x.heartbeats[args.Actor] = heartbeat{args: args, every: every, next: x.clock.now().Add(every)}
		return nil
	}
	h := heartbeat{args: args, every: every, stop: make(chan struct{}), done: make(chan struct{})}
	x.heartbeats[args.Actor] = h
	go func() {
		defer close(h.done)
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			_ = x.heartbeatRound(x.ctx, h.stop, args)
			select {
			case <-h.stop:
				return
			case <-x.ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return nil
}

func (x *executor) stopHeartbeat(actor string) {
	x.heartbeatMu.Lock()
	defer x.heartbeatMu.Unlock()
	x.stopHeartbeatLocked(actor)
}

func (x *executor) stopHeartbeatLocked(actor string) {
	if h, ok := x.heartbeats[actor]; ok {
		if h.stop != nil {
			close(h.stop)
			<-h.done
		}
		delete(x.heartbeats, actor)
	}
}

func (x *executor) stopHeartbeats() {
	x.heartbeatMu.Lock()
	defer x.heartbeatMu.Unlock()
	x.heartbeatClosed = true
	for _, h := range x.heartbeats {
		if h.stop != nil {
			close(h.stop)
		}
	}
	for actor, h := range x.heartbeats {
		if h.done != nil {
			<-h.done
		}
		delete(x.heartbeats, actor)
	}
}

func (x *executor) heartbeatRound(ctx context.Context, stop <-chan struct{}, args heartbeatArgs) error {
	logical := x.clock.isLogical()
	bearer := args.Actor + ".session_bearer"
	auth, _ := json.Marshal(map[string]string{"bearer": bearer})
	send := func(step model.HTTPStep, query string) error {
		select {
		case <-stop:
			return nil
		default:
		}
		budget := 5 * time.Second
		if logical {
			budget = responseMargin
		}
		ctx, cancel := context.WithTimeout(ctx, budget)
		defer cancel()
		step.Auth = auth
		resp, err := x.sendHTTP(ctx, &step, query, false)
		if err == nil && logical && resp.Status >= http.StatusInternalServerError {
			err = fmt.Errorf("%s returned HTTP %d", step.Path, resp.Status)
		}
		return err
	}
	if args.Refresh {
		key := randomKey()
		if err := send(model.HTTPStep{
			Method: http.MethodPost, Path: "/v1/session/refresh", IdempotencyKey: &key,
			Body: json.RawMessage(`{"schema_version":1}`),
		}, ""); err != nil && logical {
			return err
		}
	}
	if args.Readiness != nil {
		body, _ := json.Marshal(map[string]any{
			"schema_version": 1, "observation_id": observationID(), "subject": "wake_readiness",
			"value": *args.Readiness, "observed_at": x.clock.stamp(0), "interval_seconds": 2,
		})
		if query, err := x.fixtureLaunchReadinessQuery(bearer, *args.Readiness, body); err == nil {
			_ = send(model.HTTPStep{Method: http.MethodPost, Path: "/v1/observation/report", Body: body}, query)
		}
	}
	if args.Read {
		return send(model.HTTPStep{Method: http.MethodGet, Path: "/v1/message/read"}, "wait_seconds=0")
	}
	return nil
}

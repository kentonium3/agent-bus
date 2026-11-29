package run

import (
	"context"
	"encoding/json"
	"errors"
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
	stop chan struct{}
	done chan struct{}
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
	h := heartbeat{make(chan struct{}), make(chan struct{})}
	x.heartbeats[args.Actor] = h
	go func() {
		defer close(h.done)
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			x.heartbeatRound(h.stop, args)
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
		close(h.stop)
		<-h.done
		delete(x.heartbeats, actor)
	}
}

func (x *executor) stopHeartbeats() {
	x.heartbeatMu.Lock()
	defer x.heartbeatMu.Unlock()
	x.heartbeatClosed = true
	for _, h := range x.heartbeats {
		close(h.stop)
	}
	for actor, h := range x.heartbeats {
		<-h.done
		delete(x.heartbeats, actor)
	}
}

func (x *executor) heartbeatRound(stop <-chan struct{}, args heartbeatArgs) {
	auth, _ := json.Marshal(map[string]string{"bearer": args.Actor + ".session_bearer"})
	send := func(step model.HTTPStep, query string) {
		select {
		case <-stop:
			return
		default:
		}
		ctx, cancel := context.WithTimeout(x.ctx, 5*time.Second)
		defer cancel()
		step.Auth = auth
		_, _ = x.sendHTTP(ctx, &step, query, false)
	}
	if args.Refresh {
		key := randomKey()
		send(model.HTTPStep{
			Method: http.MethodPost, Path: "/v1/session/refresh", IdempotencyKey: &key,
			Body: json.RawMessage(`{"schema_version":1}`),
		}, "")
	}
	if args.Readiness != nil {
		body, _ := json.Marshal(map[string]any{
			"schema_version": 1, "observation_id": observationID(), "subject": "wake_readiness",
			"value": *args.Readiness, "observed_at": x.clock.stamp(0), "interval_seconds": 2,
		})
		send(model.HTTPStep{Method: http.MethodPost, Path: "/v1/observation/report", Body: body}, "")
	}
	if args.Read {
		send(model.HTTPStep{Method: http.MethodGet, Path: "/v1/message/read"}, "wait_seconds=0")
	}
}

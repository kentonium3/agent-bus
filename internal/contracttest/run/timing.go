package run

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func (x *executor) advance(ctx context.Context, delay time.Duration) error {
	x.advanceMu.Lock()
	defer x.advanceMu.Unlock()
	target := x.clock.now().Add(delay)
	x.heartbeatMu.Lock()
	defer x.heartbeatMu.Unlock()
	// DIAG #320 (do not merge): split catch-up cost between clock moves and heartbeat rounds.
	var diagRounds int
	var diagMove, diagBeat, diagMoveMax, diagBeatMax time.Duration
	diagStart := time.Now()
	defer func() {
		if diagRounds >= 50 {
			fmt.Fprintf(os.Stderr, "DIAG320 vector=%s rounds=%d total=%s move=%s beat=%s other=%s move_avg=%s beat_avg=%s move_max=%s beat_max=%s\n",
				x.vectorID, diagRounds, time.Since(diagStart).Round(time.Millisecond), diagMove.Round(time.Millisecond), diagBeat.Round(time.Millisecond),
				(time.Since(diagStart) - diagMove - diagBeat).Round(time.Millisecond),
				(diagMove / time.Duration(diagRounds)).Round(time.Microsecond), (diagBeat / time.Duration(diagRounds)).Round(time.Microsecond),
				diagMoveMax.Round(time.Microsecond), diagBeatMax.Round(time.Microsecond))
		}
	}()
	for x.clock.wire == "" || x.serverRunning() {
		var actor string
		var due time.Time
		for name, h := range x.heartbeats {
			if !h.next.After(target) && (due.IsZero() || h.next.Before(due) || h.next.Equal(due) && name < actor) {
				actor, due = name, h.next
			}
		}
		if due.IsZero() {
			break
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		t0 := time.Now()
		if err := x.clock.move(due); err != nil {
			return err
		}
		t1 := time.Now()
		h := x.heartbeats[actor]
		if err := x.heartbeatRound(ctx, nil, h.args); err != nil {
			return fmt.Errorf("fixture heartbeat: %w", err)
		}
		t2 := time.Now()
		diagRounds++
		diagMove += t1.Sub(t0)
		diagBeat += t2.Sub(t1)
		diagMoveMax = max(diagMoveMax, t1.Sub(t0))
		diagBeatMax = max(diagBeatMax, t2.Sub(t1))
		h.next = x.clock.now().Add(h.every)
		x.heartbeats[actor] = h
	}
	return x.clock.move(target)
}

func (x *executor) serverRunning() bool {
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if x.server == nil || x.server.stopped {
		return false
	}
	select {
	case <-x.server.done:
		return false
	default:
		return true
	}
}

func (x *executor) sweepClock(ctx context.Context) error {
	if x.clock.wire == "" || !x.clock.isLogical() || !x.serverRunning() {
		return nil
	}
	x.advanceMu.Lock()
	defer x.advanceMu.Unlock()
	at := x.clock.now()
	if err := x.clock.wire.Mark(clockwire.Sweep, at); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, promiseWait)
	defer cancel()
	if _, err := x.clock.wire.Wait(ctx, clockwire.Swept, at); err != nil {
		return fmt.Errorf("wait for controller sweep: %w", err)
	}
	return nil
}

type scheduledPollAction struct {
	delay time.Duration
	run   func(context.Context) error
}

func (x *executor) sendVectorHTTP(ctx context.Context, step model.Step, query string) (match.HTTPResponse, error) {
	path := step.HTTP.Path
	if x.clock.wire == "" || (path != "/v1/message/read" && path != "/v1/program/read") || !x.heldPollVector() {
		return x.sendHTTP(ctx, step.HTTP, query, step.OmitContentType)
	}
	secondsText, _ := url.ParseQuery(query)
	wait, _ := strconv.Atoi(secondsText.Get("wait_seconds"))
	if wait <= 0 || wait > int(maxLongPoll/time.Second) {
		return x.sendHTTP(ctx, step.HTTP, query, step.OmitContentType)
	}
	delay := time.Duration(wait) * time.Second
	id := fmt.Sprintf("poll-%d", x.pollID.Add(1))
	action := x.scheduledPoll
	x.scheduledPoll = nil
	request := *step.HTTP
	request.Headers = maps.Clone(request.Headers)
	if request.Headers == nil {
		request.Headers = make(map[string]string)
	}
	request.Headers[clockwire.PollHeader] = id
	requestCtx, cancelRequest := context.WithCancel(ctx)
	defer cancelRequest()
	waitCtx, stopWaiting := context.WithCancel(ctx)
	defer stopWaiting()
	var started time.Time
	var barrierErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if barrierErr != nil {
				cancelRequest()
			}
		}()
		started, barrierErr = x.releasePoll(ctx, waitCtx, id, delay, action)
	}()
	response, err := x.sendHTTP(requestCtx, &request, query, step.OmitContentType)
	stopWaiting()
	<-done
	if barrierErr != nil && !(err == nil && errors.Is(barrierErr, context.Canceled)) {
		return response, fmt.Errorf("held-read barrier: %w", barrierErr)
	}
	response.Elapsed = 0
	if err != nil || started.IsZero() {
		return response, err
	}
	finished, markerErr := x.clock.wire.Read(id + "-finished")
	if markerErr == nil {
		response.Elapsed = finished.Sub(started)
	} else if !errors.Is(markerErr, os.ErrNotExist) {
		return response, fmt.Errorf("read held-poll completion: %w", markerErr)
	}
	return response, nil
}

func (x *executor) heldPollVector() bool {
	switch x.vectorID {
	case "join-pinned-read-continuity", "lx-lead-reads-renew", "msg-wait-empty":
		return true
	default:
		return x.schedulesHeldPoll()
	}
}

func (x *executor) schedulesHeldPoll() bool {
	switch x.vectorID {
	case "msg-held-read", "msg-program-listen", "msg-program-held-revoked":
		return true
	default:
		return false
	}
}

func (x *executor) releasePoll(ctx, waitCtx context.Context, id string, delay time.Duration, action *scheduledPollAction) (time.Time, error) {
	wait := func(suffix string) (time.Time, error) {
		bounded, cancel := context.WithTimeout(waitCtx, promiseWait)
		defer cancel()
		return x.clock.wire.Wait(bounded, id+suffix, time.Time{})
	}
	// The product marks the poll start before the scheduled action can wake it.
	started, err := wait("-held")
	if err != nil {
		return time.Time{}, err
	}
	if action != nil {
		// Deliver the scheduled message before reauthorization. Heartbeat
		// commits during the advance can also wake the subscribed poll.
		if err := x.advance(ctx, action.delay); err != nil {
			return started, err
		}
		if err := action.run(ctx); err != nil {
			return started, err
		}
	}
	if err := x.clock.wire.Mark(id+"-release", x.clock.now()); err != nil {
		return started, err
	}
	deadline, err := wait("-waiting")
	if err != nil {
		// A notification can finish the poll before the runner observes
		// the timer marker. Keep the start even if the response canceled this wait.
		return started, err
	}
	if action == nil {
		// The product has armed its timer. An early response with no
		// timer cancels the marker wait and earns no logical elapsed time.
		delay = min(delay, max(0, deadline.Sub(x.clock.now())))
		if err := x.advance(ctx, delay); err != nil {
			return started, err
		}
	}
	return started, nil
}

func (x *executor) waitLogical(ctx context.Context, delay time.Duration) error {
	if pulse := x.attachRefreshWitness(delay); pulse != "" {
		// These vectors leave lease renewal to the real attach child.
		// Each complete heartbeat interval needs a successful response.
		deadline := time.Now().Add(delay)
		for remaining := delay; remaining > 0; remaining -= 2 * time.Second {
			if err := x.advance(ctx, min(remaining, 2*time.Second)); err != nil {
				return err
			}
			if remaining < 2*time.Second {
				break
			}
			wait, cancel := context.WithTimeout(ctx, promiseWait)
			_, err := x.clock.wire.Wait(wait, pulse, x.clock.now())
			cancel()
			if err != nil {
				return fmt.Errorf("wait for attach refresh: %w", err)
			}
		}
		if err := pause(ctx, max(0, time.Until(deadline))); err != nil {
			return err
		}
	} else if x.clock.wire != "" && x.vectorID == "wake-notify-no-cache" {
		// This vector observes the real wake fallback policy while the relay
		// consumes its declared status failures. Let its timers run between
		// clock advances without requiring an attach refresh.
		deadline := time.Now()
		for remaining := delay; remaining > 0; remaining -= time.Second {
			interval := min(remaining, time.Second)
			deadline = deadline.Add(interval)
			if err := pause(ctx, max(0, time.Until(deadline))); err != nil {
				return err
			}
			if err := x.advance(ctx, interval); err != nil {
				return err
			}
		}
	} else {
		deadline := time.Now().Add(delay)
		if x.clock.wire != "" && x.vectorID == "rec-attach-rotation-lost" && delay == 2*time.Second {
			if err := x.waitForDroppedJoin(ctx); err != nil {
				return err
			}
		}
		if err := x.advance(ctx, delay); err != nil {
			return err
		}
		if err := pause(ctx, max(0, time.Until(deadline))); err != nil {
			return err
		}
	}
	return x.sweepClock(ctx)
}

func (x *executor) attachRefreshWitness(delay time.Duration) string {
	if x.clock.wire == "" {
		return ""
	}
	switch x.vectorID {
	case "attach-ack-out-of-band", "attach-wrong-nonce", "attach-muted-replacement", "attach-readiness-timing", "rec-attach-rotation-lost":
		// Short waits settle readiness, notifications or the rejoin before restart.
		if delay < 7*time.Second {
			return ""
		}
	case "wake-notify-default-progress", "wake-notify-group-policy", "wake-notify-muted", "wake-notify-cached-on", "wake-notify-cached-off":
		// The fixture pauses for two seconds before acknowledgement.
		if delay < 4*time.Second {
			return ""
		}
	default:
		return ""
	}
	state := x.provider()
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.latest == nil {
		return ""
	}
	return state.latest.refreshMarker
}

func (x *executor) waitForDroppedJoin(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, promiseWait)
	defer cancel()
	relay := x.relayState()
	for {
		changed := relay.replyGeneration()
		if slices.ContainsFunc(relay.droppedReplies(), func(drop relayDrop) bool {
			return drop.Method == "POST" && drop.Path == "/v1/session/join"
		}) {
			return nil
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return fmt.Errorf("wait for the committed rejoin reply to drop: %w", ctx.Err())
		}
	}
}

var errClockCandidate = errors.New("managed logical time requires an agent-bus candidate built with -tags contractclock")

//go:build linux || darwin

package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func init() { hostedResumeHook = resumeHosted }

const hostedOwnRunDeadline = 4 * time.Second

func resumeHosted(ctx context.Context, run *writeRun, path, seat string, launch seatLaunch, journal launchJournal, env t3.Environment, credential t3.Credential) Reply {
	result := func(code contract.Code) Reply { return hostedReply(run, code, false) }
	priorPath, err := run.client.local.stateFile("launches", launch.Predecessor, ".journal", false)
	if err != nil || !contract.ValidLaunchID(launch.Predecessor) || launch.Mode != "resume" {
		return result(contract.CodeStateConflict)
	}
	prior, err := readDispatchJournal(priorPath, launch.Predecessor)
	if err != nil || prior.Hosted == nil || prior.HostedTurn == nil || prior.Hosted.Environment != env.ID() {
		return result(contract.CodeStateConflict)
	}
	previous, attemptErr := run.client.local.readAttempt(prior.Attempt)
	var intent startIntent
	if attemptErr != nil || previous.Operation != "seat.start" ||
		json.Unmarshal(previous.Intent.Body, &intent) != nil || intent.Seat != seat {
		return result(contract.CodeStateConflict)
	}
	thread := prior.Hosted.Thread
	p, err := env.Lookup(ctx, credential, thread)
	if err != nil {
		return result(contract.CodeStateConflict)
	}
	var paused []string
	for _, item := range p.Runs {
		if item.State == "queued" && item.QueueHeld {
			paused = append(paused, item.UserMessageID)
		}
	}
	if len(paused) != 0 {
		// Send a case-2 stop to release the still-unbound reservation without touching T3.
		// It names that expectation: no bound session.
		stop, _ := commandFor("session.stop")
		body := jsonValue(map[string]any{"schema_version": 1, "seat": seat, "launch_id": launch.ID,
			"hold_epoch": journal.Epoch, "dispatch": "unknown", "process": "unknown", "bound_session": nil})
		_ = send(ctx, run.dst, request{method: stop.method, path: stop.route, bearer: run.bearer, retryKey: rand.Text(), body: body})
		refusal := contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"reason": "t3_paused_work", "paused": paused})
		reply := withAttempt(localReply("seat.start", refusal), run.cmd, run.attempt.Ref, false)
		var envelope map[string]json.RawMessage
		if json.Unmarshal(reply.Raw, &envelope) == nil {
			envelope["next_step"] = jsonValue(map[string]string{"text": "Release or cancel the paused work in T3, then resume.", "command": "agent-bus start --seat " + seat + " --resume"})
			reply.Raw = jsonValue(envelope)
		}
		return reply
	}
	if old, ok := p.RunFor(prior.HostedTurn.Message); !ok || !old.Terminal() || len(p.NonTerminal()) != 0 {
		return result(contract.CodeStateConflict)
	}
	journal.Hosted = prior.Hosted
	if platform.WriteAtomic(path, jsonValue(journal), 0600) != nil {
		return result(contract.CodeUnsafeLocation)
	}
	claim, err := hostedClaim(ctx, run, seat, journal)
	if err != nil || claim.Code != contract.CodeOK {
		if err != nil {
			return result(contract.CodeOutcomeUnknown)
		}
		return result(claim.Code)
	}
	// A lost dispatch reply can still be settled by the journaled message.
	_ = hostedAttachHook(ctx, run, path, seat, launch, &journal, env, credential)
	step := "abandon"
	pollStarted := time.Now()
	poll, cancel := context.WithDeadline(ctx, pollStarted.Add(hostedOwnRunDeadline))
	var own t3.Run
	for journal.HostedTurn != nil {
		p, err = env.Lookup(poll, credential, thread)
		own, _ = p.RunFor(journal.HostedTurn.Message)
		anotherStarted := slices.ContainsFunc(p.Runs, func(run t3.Run) bool {
			return run.ID != own.ID && (run.State == "starting" || run.State == "running")
		})
		if err != nil || anotherStarted || own.Terminal() {
			break
		}
		// Arm only after the own run is seen starting or running.
		if own.State == "starting" || own.State == "running" {
			if run.stderr != nil {
				_, _ = fmt.Fprintf(run.stderr, "hosted_resume_own_run_ms=%d\n", time.Since(pollStarted).Milliseconds())
			}
			step = "arm"
			break
		}
		if !resumeWait(poll) {
			break
		}
	}
	cancel()
	report, reportErr := hostedReport(ctx, run, seat, &journal, map[string]any{"hosted_step": step})
	if step == "abandon" && own.ID != "" && !own.Terminal() && !queuedBeside(p, own) {
		write, cancel := context.WithTimeout(ctx, 2*time.Second)
		_, _ = env.Interrupt(write, credential, thread, own.ID)
		cancel()
	}
	statusCmd, _ := commandFor("seat.status")
	for {
		status, err := callTarget(ctx, statusCmd, Request{Query: map[string]string{"seat": seat}}, run.dst, run.bearer)
		var data seatData
		if err != nil || status.Code != contract.CodeOK || json.Unmarshal(status.Data, &data) != nil ||
			data.Seat.ID != seat || data.Seat.Launch == nil || data.Seat.Launch.ID != launch.ID {
			return result(contract.CodeOutcomeUnknown)
		}
		if data.Seat.State == "ready" {
			var raw struct{ Seat json.RawMessage }
			var view, reservation map[string]json.RawMessage
			_ = json.Unmarshal(status.Data, &raw)
			_ = json.Unmarshal(raw.Seat, &view)
			_ = json.Unmarshal(view["reservation"], &reservation)
			delete(reservation, "hosted_create_claim")
			view["reservation"] = jsonValue(reservation)
			resultData := map[string]json.RawMessage{"seat": jsonValue(view), "launch": view["reservation"], "current": nil}
			if err := run.client.record(&run.attempt, "settled"); err != nil {
				return result(contract.CodeUnsafeLocation)
			}
			return hostedReply(run, contract.CodeOK, false, resultData)
		}
		if data.Seat.State != "starting" || step == "abandon" || reportErr == nil && report.Code == contract.CodeStateConflict || !resumeWait(ctx) {
			return withAttempt(localReply("seat.start", contract.Refuse(contract.CodeCouldNotCheck).WithData(data)), run.cmd, run.attempt.Ref, false)
		}
	}
}

func resumeWait(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(125 * time.Millisecond):
		return true
	}
}

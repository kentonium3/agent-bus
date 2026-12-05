//go:build hostedintegration && (linux || darwin)

package cli

import (
	"context"
	"slices"
	"time"

	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

func hostedEvidence(ctx context.Context, env t3.Environment, credential t3.Credential, journal launchJournal, interrupt bool) (string, launcher.Observation) {
	thread, message := journal.Hosted.Thread, journal.HostedTurn.Message
	p, err := env.Lookup(ctx, credential, thread)
	run, ok := p.RunFor(message)
	if err != nil || !ok {
		return "unknown", launcher.Unknown
	}
	if interrupt && queuedBeside(p, run) {
		return "unknown", launcher.Unknown
	}
	if interrupt && !run.Terminal() {
		write, cancel := context.WithTimeout(ctx, 2*time.Second)
		_, _ = env.Interrupt(write, credential, thread, run.ID)
		cancel()
		published("hosted_interrupt")

		id := run.ID
		for range 3 {
			select {
			case <-ctx.Done():
				return "unknown", launcher.Unknown
			case <-time.After(100 * time.Millisecond):
			}
			p, err = env.Lookup(ctx, credential, thread)
			run, ok = p.RunFor(message)
			if err != nil || !ok || run.ID != id {
				return "unknown", launcher.Unknown
			}
			if run.Terminal() {
				break
			}
		}
		if !run.Terminal() && !queuedBeside(p, run) {
			write, cancel := context.WithTimeout(ctx, 2*time.Second)
			_, _ = env.ForceStop(write, credential, thread, id)
			cancel()
			p, err = env.Lookup(ctx, credential, thread)
			run, ok = p.RunFor(message)
			if err != nil || !ok || run.ID != id {
				return "unknown", launcher.Unknown
			}
		}
	}
	if !run.Terminal() || len(p.NonTerminal()) != 0 {
		return "unknown", launcher.Unknown
	}
	if run.State == "completed" {
		return "completed", launcher.Absent
	}
	return "abandoned", launcher.Absent
}

func queuedBeside(p t3.Projection, run t3.Run) bool {
	return slices.ContainsFunc(p.Runs, func(other t3.Run) bool {
		return other.ID != run.ID && other.State == "queued"
	})
}

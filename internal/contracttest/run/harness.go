package run

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type groupArgs struct {
	Name         string
	Steps        []model.Step
	AfterSeconds float64 `json:"after_seconds"`
	Inline       bool
	At           time.Time
}

func (x *executor) bind(name string, value any) error {
	if name == "" {
		return errors.New("missing binding name")
	}
	return x.vars.commit(map[string]match.Value{name: {V: value}})
}

func (x *executor) runHarness(ctx context.Context, step model.Step, original []byte, pointer string) error {
	entry, ok := x.actionRegistry().lookup(step.Harness.Action)
	if !ok || entry.handler == nil {
		return errors.New("unknown harness action")
	}
	return entry.handler(ctx, x, step, original, pointer)
}

func handleGroup(ctx context.Context, x *executor, step model.Step, original []byte, pointer string) error {
	var args groupArgs
	if json.Unmarshal(step.Harness.Args, &args) != nil {
		return errors.New("invalid background arguments")
	}
	if len(args.Steps) == 0 {
		return errors.New("background or schedule requires steps")
	}
	delay, err := seconds(args.AfterSeconds)
	if err != nil || delay < 0 {
		return errors.New("invalid background delay")
	}
	if step.Harness.Action == "background" && args.Name == "" {
		return errors.New("missing background name")
	}
	if step.Harness.Action == "schedule" {
		args.Name = ""
	}
	var before struct {
		Harness struct{ Args groupArgs }
	}
	_ = json.Unmarshal(original, &before)
	if step.Harness.Action == "schedule" && args.Inline {
		// Inline schedules keep all assertions at the same logical instant.
		if !args.At.IsZero() {
			delay := args.At.Sub(x.clock.now())
			if x.clock.wire == "" || delay < 0 {
				return errors.New("inline deadline requires tagged logical time and cannot be past")
			}
			if err := x.advance(ctx, delay); err != nil {
				return err
			}
		}
		for i, sub := range args.Steps {
			p := fmt.Sprintf("%s/harness/args/steps/%d", pointer, i)
			raw := sub.Raw
			if i < len(before.Harness.Args.Steps) {
				raw = before.Harness.Args.Steps[i].Raw
			}
			if err := x.runStep(ctx, sub, raw, p); err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
		}
		return nil
	}
	run := func(ctx context.Context) error {
		return x.runSteps(ctx, args.Steps, before.Harness.Args.Steps, pointer+"/harness/args")
	}
	if x.clock.wire != "" && x.schedulesHeldPoll() && step.Harness.Action == "schedule" {
		if x.scheduledPoll != nil {
			return errors.New("held read already has a scheduled action")
		}
		x.scheduledPoll = &scheduledPollAction{delay: delay, run: run}
		return nil
	}
	return x.startBackground(ctx, args.Name, func(ctx context.Context) error {
		if err := pause(ctx, delay); err != nil {
			return err
		}
		return run(ctx)
	})
}

type harnessArgs struct {
	Actor, Path, Content, Mode, Into, Name, Step, Connect string
	Secondary                                             string `json:"secondary_executable"`
	Seconds                                               float64
	OffsetSeconds                                         float64  `json:"offset_seconds"`
	NotContains                                           []string `json:"not_contains"`
	NotContainsVars                                       []string `json:"not_contains_vars"`
	ExpectState                                           *string  `json:"expect_state"`
	// Absent makes write_file remove the file instead of writing it.
	Absent bool
}

func withHarnessArgs(handle func(context.Context, *executor, model.Step, harnessArgs, string) error) handlerFunc {
	return func(ctx context.Context, x *executor, step model.Step, _ []byte, pointer string) error {
		var args harnessArgs
		if len(step.Harness.Args) != 0 && json.Unmarshal(step.Harness.Args, &args) != nil {
			return errors.New("invalid harness arguments")
		}
		return handle(ctx, x, step, args, pointer)
	}
}

func handleServerStart(ctx context.Context, x *executor, _ model.Step, args harnessArgs, _ string) error {
	if args.Secondary == "" {
		return x.startServer(ctx)
	}
	return x.startHistoricalServer(ctx, args.Secondary)
}

func handleServerStop(_ context.Context, x *executor, _ model.Step, _ harnessArgs, _ string) error {
	historical := x.historicalServer.Load()
	if err := x.stopServer(); err != nil || !historical {
		return err
	}
	// Logical time resumes at the wall-time handoff, as for the hosted base fixture.
	if x.clock.wire != "" {
		if err := x.resumeHostedClock(); err != nil {
			return err
		}
	}
	x.historicalServer.Store(false)
	return nil
}

func handleServerRestartAfter(ctx context.Context, x *executor, _ model.Step, args harnessArgs, pointer string) error {
	delay, err := seconds(args.Seconds)
	if err != nil || delay < 0 {
		return errors.New("invalid restart delay")
	}
	return x.startBackground(ctx, "", func(ctx context.Context) error {
		if err := pause(ctx, delay); err != nil {
			return err
		}
		if err := x.restartServer(ctx); err != nil {
			return fmt.Errorf("%s: %w", pointer, err)
		}
		return nil
	})
}

func handleWaitReady(ctx context.Context, x *executor, _ model.Step, _ harnessArgs, _ string) error {
	return x.waitReady(ctx, nil)
}

func handleServerLogAssert(_ context.Context, x *executor, _ model.Step, args harnessArgs, pointer string) error {
	return x.assertServerLog(pointer, args.NotContains, args.NotContainsVars)
}

func handleWait(ctx context.Context, x *executor, _ model.Step, args harnessArgs, _ string) error {
	delay, err := seconds(args.Seconds)
	if err != nil || delay < 0 {
		return errors.New("invalid wait duration")
	}
	if x.clock.isLogical() {
		return x.waitLogical(ctx, delay)
	}
	return pause(ctx, delay)
}

func handleSetTime(_ context.Context, x *executor, _ model.Step, args harnessArgs, _ string) error {
	offset, err := seconds(args.OffsetSeconds)
	if err != nil {
		return err
	}
	return x.bind(args.Into, x.clock.stamp(offset))
}

func handleReadFile(_ context.Context, x *executor, _ model.Step, args harnessArgs, _ string) error {
	return x.readFile(args.Path, args.Into)
}

func handleChangeFile(_ context.Context, x *executor, step model.Step, args harnessArgs, _ string) error {
	if args.Absent {
		if step.Harness.Action != "write_file" || args.Content != "" || args.Mode != "" {
			return errors.New("absent takes a write_file path alone")
		}
		relative, err := x.workspacePath(args.Path)
		if err == nil {
			err = x.workspace.Remove(relative)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("write_file: %w", fixtureFileCause(err))
		}
		return nil
	}
	return x.changeFile(step.Harness.Action, args.Actor, args.Path, args.Content, args.Mode)
}

func handleSetCLIConnect(_ context.Context, x *executor, _ model.Step, args harnessArgs, _ string) error {
	return x.updateClient(args.Actor, "connect", args.Connect)
}

func handleReplaceTrustRoot(_ context.Context, x *executor, _ model.Step, args harnessArgs, _ string) error {
	return x.replaceTrustRoot(args.Actor)
}

func handleWriteCLIState(_ context.Context, x *executor, step model.Step, _ harnessArgs, _ string) error {
	return x.writeCLIState(step.Harness.Args)
}

func handleReadAttempt(_ context.Context, x *executor, step model.Step, _ harnessArgs, _ string) error {
	return x.readAttempt(step.Harness.Args)
}

func handleStderrAssert(ctx context.Context, x *executor, _ model.Step, args harnessArgs, _ string) error {
	return x.assertStderr(ctx, args.Step, args.NotContainsVars)
}

func handleHeartbeat(_ context.Context, x *executor, step model.Step, _ harnessArgs, _ string) error {
	return x.startHeartbeat(step.Harness.Args)
}

func handleHeartbeatStop(_ context.Context, x *executor, _ model.Step, args harnessArgs, _ string) error {
	x.stopHeartbeat(args.Actor)
	return nil
}

func handleJoinBackground(ctx context.Context, x *executor, _ model.Step, args harnessArgs, _ string) error {
	return x.joinBackground(ctx, args.Name)
}

func pause(ctx context.Context, delay time.Duration) error {
	if delay == 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return errors.New("execution canceled")
	case <-timer.C:
		return nil
	}
}

type backgroundGroup struct {
	done chan struct{}
}

func (x *executor) startBackground(ctx context.Context, name string, work func(context.Context) error) error {
	x.backgroundMu.Lock()
	defer x.backgroundMu.Unlock()
	group := &backgroundGroup{done: make(chan struct{})}
	if name != "" {
		if _, exists := x.groups[name]; exists {
			return errors.New("duplicate background name")
		}
		x.groups[name] = group
	}
	x.background.Go(func() {
		defer close(group.done)
		if err := work(ctx); err != nil {
			x.backgroundMu.Lock()
			defer x.backgroundMu.Unlock()
			if x.ctx.Err() == nil {
				x.backgroundErr = err
				x.cancel()
			}
		}
	})
	return nil
}

func (x *executor) joinBackground(ctx context.Context, name string) error {
	x.backgroundMu.Lock()
	group := x.groups[name]
	x.backgroundMu.Unlock()
	if group == nil {
		return errors.New("unknown background name")
	}
	select {
	case <-group.done:
		return ctx.Err()
	case <-ctx.Done():
		return errors.New("execution canceled")
	}
}

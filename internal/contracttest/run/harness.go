package run

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type groupArgs struct {
	Name         string
	Steps        []model.Step
	AfterSeconds float64 `json:"after_seconds"`
}

func (x *executor) bind(name string, value any) error {
	if name == "" {
		return errors.New("missing binding name")
	}
	x.vars.commit(map[string]match.Value{name: {V: value}})
	return nil
}

func (x *executor) runHarness(ctx context.Context, step *model.HarnessStep, original []byte, pointer string) error {
	if step.Action == "background" || step.Action == "schedule" {
		var args groupArgs
		if json.Unmarshal(step.Args, &args) != nil {
			return errors.New("invalid background arguments")
		}
		if len(args.Steps) == 0 {
			return errors.New("background or schedule requires steps")
		}
		delay, err := seconds(args.AfterSeconds)
		if err != nil || delay < 0 {
			return errors.New("invalid background delay")
		}
		if step.Action == "background" && args.Name == "" {
			return errors.New("missing background name")
		}
		if step.Action == "schedule" {
			args.Name = ""
		}
		var before struct {
			Harness struct{ Args groupArgs }
		}
		_ = json.Unmarshal(original, &before)
		return x.startBackground(ctx, args.Name, func(ctx context.Context) error {
			if err := pause(ctx, delay); err != nil {
				return err
			}
			return x.runSteps(ctx, args.Steps, before.Harness.Args.Steps, pointer+"/harness/args")
		})
	}
	var args struct {
		Actor, Path, Content, Mode, Into, Name, Step, Connect string
		Seconds                                               float64
		OffsetSeconds                                         float64  `json:"offset_seconds"`
		NotContains                                           []string `json:"not_contains"`
		NotContainsVars                                       []string `json:"not_contains_vars"`
		ExpectState                                           *string  `json:"expect_state"`
	}
	if len(step.Args) != 0 && json.Unmarshal(step.Args, &args) != nil {
		return errors.New("invalid harness arguments")
	}
	switch step.Action {
	case "server_start":
		return x.startServer(ctx)
	case "server_stop":
		return x.stopServer()
	case "server_restart_after":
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
	case "wait_ready":
		return x.waitReady(ctx, nil)
	case "server_log_assert":
		return x.assertServerLog(pointer, args.NotContains, args.NotContainsVars)
	case "wait":
		delay, err := seconds(args.Seconds)
		if err != nil || delay < 0 {
			return errors.New("invalid wait duration")
		}
		return pause(ctx, delay)
	case "set_time":
		offset, err := seconds(args.OffsetSeconds)
		if err != nil {
			return err
		}
		return x.bind(args.Into, x.clock.stamp(offset))
	case "read_file":
		return x.readFile(args.Path, args.Into)
	case "write_file", "make_dir", "loosen_config_dir":
		return x.changeFile(step.Action, args.Actor, args.Path, args.Content, args.Mode)
	case "set_cli_connect":
		return x.updateClient(args.Actor, "connect", args.Connect)
	case "replace_trust_root":
		return x.replaceTrustRoot(args.Actor)
	case "write_cli_state":
		return x.writeCLIState(step.Args)
	case "read_attempt":
		return x.readAttempt(args.Actor, args.Into, args.ExpectState)
	case "stderr_assert":
		return x.assertStderr(ctx, args.Step, args.NotContainsVars)
	case "heartbeat":
		return x.startHeartbeat(step.Args)
	case "heartbeat_stop":
		x.stopHeartbeat(args.Actor)
		return nil
	case "join_background":
		return x.joinBackground(ctx, args.Name)
	default:
		return errors.New("unknown harness action")
	}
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

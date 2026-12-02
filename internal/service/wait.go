package service

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	runFile   = "controller.run"
	stopFile  = "controller.stop"
	stopGrace = 5 * time.Second
)

var runID = regexp.MustCompile(`^[0-9a-f]{32}$`)

type RunRecord struct {
	SchemaVersion int    `json:"schema_version"`
	RunID         string `json:"run_id"`
	PID           int    `json:"pid"`
	StartedAt     string `json:"started_at"`
}

// ReadRun returns the current run or nil. Callers persist its ID before launch.
func ReadRun(bus string) (*RunRecord, error) {
	root, err := platform.OpenOwnerRoot(bus)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return readRun(root)
}

func readRun(root *os.Root) (*RunRecord, error) {
	f, err := openRegular(root, runFile)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var r RunRecord
	err = json.UnmarshalRead(f, &r, json.RejectUnknownMembers(true))
	_, timeErr := contract.ParseTime(r.StartedAt)
	if err != nil || timeErr != nil || r.SchemaVersion != 1 || r.PID < 1 || !runID.MatchString(r.RunID) {
		return nil, errors.New("invalid controller run record")
	}
	return &r, nil
}

func PreLaunchCheck(ctx context.Context, bus string) error {
	if _, err := cli.RootReady(ctx, bus); err == nil {
		return contract.Refuse(contract.CodeControllerUnmanaged).WithData(map[string]string{
			"root": platform.ToContractPath(bus), "reason": "listener_in_use",
		})
	}
	return ctx.Err()
}

type Observed struct {
	State         State  `json:"state"`
	WaitedSeconds int    `json:"waited_seconds"`
	Generation    uint64 `json:"-"`
}

func WaitReady(ctx context.Context, m Manager, unit, bus string, baseline *string, deadline time.Time) (Observed, error) {
	return waitService(ctx, m, unit, bus, "start", baseline, deadline)
}

func WaitStopped(ctx context.Context, m Manager, unit, bus string, deadline time.Time) (Observed, error) {
	return waitService(ctx, m, unit, bus, "stop", nil, deadline)
}

func waitService(ctx context.Context, m Manager, unit, bus, action string, baseline *string, deadline time.Time) (Observed, error) {
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	start, nextManager := time.Now(), time.Time{}
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	manager := m.Name()
	windows, launchd := manager == "task_scheduler", manager == "launchd"
	interval := time.Second
	if windows {
		interval *= 2
	}
	last, seenActive := Unknown, false
	for ctx.Err() == nil {
		var run *RunRecord
		var generation uint64
		if action == "start" {
			run, generation = readyRun(ctx, bus, baseline)
		}
		if !time.Now().Before(nextManager) && ctx.Err() == nil {
			status, err := m.Active(ctx, unit)
			nextManager = time.Now().Add(interval)
			if err == nil {
				last = status.State
			}
			switch action {
			case "start":
				if last == Failed || last == Inactive && seenActive {
					return unverified(action, last, start)
				}
				seenActive = seenActive || last == Active
				if err == nil && last == Active && run != nil && (windows || run.PID == status.PID) && ctx.Err() == nil {
					o := observed(last, start)
					o.Generation = generation
					return o, nil
				}
			case "stop":
				if err != nil || last == Unknown && !launchd {
					return unverified(action, Unknown, start)
				}
			}
		}
		// A launchd job can still be listed while bootout is settling, with or
		// without a readable process state. Require the label to be unloaded.
		if action == "stop" && (!launchd || last == Absent) && quiescent(ctx, last, bus) {
			return observed(last, start), nil
		}
		select {
		case <-ctx.Done():
		case <-tick.C:
		}
	}
	return unverified(action, last, start)
}

func readyRun(ctx context.Context, bus string, baseline *string) (*RunRecord, uint64) {
	run, _ := ReadRun(bus)
	if run != nil && (baseline == nil || *baseline != run.RunID) {
		if ready, err := cli.RootReady(ctx, bus); err == nil && errors.Is(probeLock(bus), storage.ErrServerRunning) {
			return run, ready.Generation
		}
	}
	return nil, 0
}

func quiescent(ctx context.Context, state State, bus string) bool {
	return (state == Absent || state == Inactive || state == Failed) && probeLock(bus) == nil && ctx.Err() == nil
}

func probeLock(bus string) error {
	if unlock, err := storage.LockRoot(bus); err != nil {
		return err
	} else {
		return unlock()
	}
}

func observed(state State, start time.Time) Observed {
	return Observed{State: state, WaitedSeconds: int(time.Since(start) / time.Second)}
}

func unverified(action string, state State, start time.Time) (Observed, error) {
	o := observed(state, start)
	return o, contract.Refuse(contract.CodeServiceUnverified).WithData(map[string]any{
		"action": action, "observed": state, "waited_seconds": o.WaitedSeconds,
	})
}

// GracefulStop confirms a Unix manager stop or requests a run-bound Windows stop.
// The caller must have checked ownership and resolved the guarded unit name.
func GracefulStop(ctx context.Context, m Manager, unit, bus string, deadline time.Time) (string, error) {
	start := time.Now()
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	deadline, _ = ctx.Deadline()
	if m.Name() == "task_scheduler" {
		status, err := m.Active(ctx, unit)
		if err != nil || status.State == Unknown || requestStop(ctx, bus) != nil {
			_, err := unverified("stop", status.State, start)
			return "", err
		}
		graceDeadline := deadline.Add(-stopGrace)
		if _, err := WaitStopped(ctx, m, unit, bus, graceDeadline); err != nil {
			if time.Now().Before(graceDeadline) || ctx.Err() != nil {
				return "", err
			}
			// Force only after a fresh Running or Queued observation.
			status, err := m.Active(ctx, unit)
			if err != nil || ctx.Err() != nil {
				status.State = Unknown
			}
			if status.State == Active || status.State == Activating {
				if m.Stop(ctx, unit) == nil {
					_, err := WaitStopped(ctx, m, unit, bus, deadline)
					return "forced", err
				}
				status.State = Unknown
			}
			if !quiescent(ctx, status.State, bus) {
				_, err := unverified("stop", status.State, start)
				return "", err
			}
		}
	} else if _, err := WaitStopped(ctx, m, unit, bus, deadline); err != nil {
		return "", err
	}
	if run, err := ReadRun(bus); err != nil || run != nil {
		return "unclean", nil
	}
	return "graceful", nil
}

func requestStop(ctx context.Context, bus string) error {
	root, err := platform.OpenOwnerRoot(bus)
	if err != nil {
		return err
	}
	defer root.Close()
	run, err := readRun(root)
	if err != nil || run == nil {
		return err
	}
	f, err := openRegular(root, stopFile)
	if err == nil {
		f.Close()
	} else if !os.IsNotExist(err) {
		return err
	}
	if info, err := root.Stat("."); err != nil || platform.MatchOwnerPath(root.Name(), info) != nil {
		return os.ErrPermission
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, _ := json.Marshal(map[string]string{"run_id": run.RunID})
	return platform.WriteAtomicStrict(filepath.Join(root.Name(), stopFile), raw, 0600)
}

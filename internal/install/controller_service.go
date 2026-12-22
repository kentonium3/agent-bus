package install

import (
	"context"
	"errors"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var controllerManager = service.ForOS

func controllerStart(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	return controllerService(ctx, options, "start")
}

func controllerStop(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	return controllerService(ctx, options, "stop")
}

func controllerService(ctx context.Context, options map[string]string, action string) (contract.Result, error) {
	var result contract.Result
	wait := 30
	if value, set := options["wait-seconds"]; set {
		var err error
		if wait, err = strconv.Atoi(value); err != nil || wait < 1 || wait > 300 {
			return result, contract.Refuse(contract.CodeUsageInvalid)
		}
	}
	givenRoot := options["root"]
	bus, err := canonicalServiceRoot(givenRoot)
	if err != nil {
		return result, err
	}
	root, err := normalizedInstallRoot(options["install-root"])
	if err != nil {
		return result, err
	}
	switch runtime.GOOS {
	case "linux", "darwin", "windows":
	default:
		return result, contract.Refuse(contract.CodeUnsupported)
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(wait+5)*time.Second)
	defer cancel()
	unit, err := controllerUnit(root, bus)
	if err != nil {
		return result, err
	}

	if unit.Check(runtime.GOOS) != nil {
		return result, contract.Refuse(contract.CodeUsageInvalid).WithData(map[string]string{"reason": "unrepresentable_path"})
	}

	if err := os.MkdirAll(filepath.Dir(root), 0700); err != nil {
		return result, serviceInstallLocation(root)
	}
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return result, serviceInstallLocation(root)
	}
	defer dir.Close()
	unlock, err := lockInstall(root)
	if err != nil {
		return result, err
	}
	defer unlock()
	if err := dir.Verify(); err != nil {
		return result, serviceInstallLocation(root)
	}

	if action == "start" {
		if _, _, err := serviceStartInstall(ctx, root, contract.CodeReleaseInvalid); err != nil {
			return result, err
		}
	}
	if _, err := os.Lstat(filepath.Join(bus, "endpoint.json")); errors.Is(err, os.ErrNotExist) {
		return result, serviceRootNotFound(givenRoot)
	} else if err != nil {
		return result, err
	}
	rec, err := service.Lookup(root, bus)
	if err != nil {
		return result, err
	}
	if rec != nil {
		unit.Name = rec.Unit
		unit.BusRoot, _ = platform.FromContractPath(rec.BusRoot)
		if rec.Manager == service.NoManager && !service.SameRecordPath(rec.Exec, unit.Exe) {
			return result, unmanagedService(bus, "other_install")
		}
	}
	if rec == nil || rec.Manager == service.NoManager {
		if err := probeServiceStore(bus); err != nil {
			return result, err
		}
		if action == "stop" {
			return contract.Result{Code: contract.CodeUnchanged, Data: map[string]any{"unit": nil}}, nil
		}
	}
	m, err := controllerManager(runtime.GOOS, nil)
	if err != nil {
		return result, err
	}
	info := serviceUnitData(m, unit, rec)
	if err := m.Available(ctx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return result, serviceUnverified(info, unit, action, service.Observed{State: service.Unknown})
		}
		var refusal *contract.Refusal
		if errors.As(err, &refusal) {
			return result, err
		}
		reason := map[string]string{"systemd": "no_user_manager", "launchd": "no_gui_domain", "task_scheduler": "scheduler_unavailable"}
		return result, contract.Refuse(contract.CodeServiceUnavailable).WithData(map[string]string{
			"manager": m.Name(), "reason": reason[m.Name()],
		})
	}
	state, registered, err := ourUnit(ctx, m, unit, rec)
	if err != nil {
		return result, err
	}
	if state == service.Unknown {
		return result, serviceUnverified(info, unit, action, service.Observed{State: state})
	}
	if (rec == nil || rec.Manager == service.NoManager) && service.CheckUnitSlot(ctx, m, unit, true) != nil {
		return result, unmanagedService(bus, "other_install")
	}
	if action == "stop" {
		return stopController(ctx, m, unit, info, state, registered)
	}
	return launchController(ctx, m, unit, info, rec, state, options["restart"] != "", givenRoot, options["install-root"])
}

func controllerUnit(root, bus string) (service.Unit, error) {
	name, err := service.ResolveUnitName(root, bus)
	if err != nil {
		return service.Unit{}, err
	}
	unit := service.Unit{Name: name, Exe: filepath.Join(root, currentPointer, installedBinaryName()), BusRoot: bus, InstallRoot: root}
	if runtime.GOOS == "darwin" {
		unit.Log = filepath.Join(root, "logs", name+".log")
	}
	return unit, nil
}

func canonicalServiceRoot(given string) (string, error) {
	bus, err := absoluteInstallPath(given)
	if given == "" || err != nil {
		return "", contract.Refuse(contract.CodeUsageInvalid)
	}
	if resolved, err := filepath.EvalSymlinks(bus); err == nil {
		bus = resolved
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", contract.Refuse(contract.CodeUsageInvalid)
	}
	return bus, nil
}

func serviceRootNotFound(given string) *contract.Refusal {
	return contract.Refuse(contract.CodeRootNotFound).
		WithScope(&contract.Scope{RootSHA256: releaseDigest([]byte(given))})
}

func serviceStartInstall(ctx context.Context, root string, invalid contract.Code) (string, *pointerRecord, error) {
	entry, err := findOpenJournal(root)
	if err != nil {
		return "", nil, err
	}
	if entry != nil {
		return "", nil, pendingInstall(root, entry)
	}
	current, record, err := readInstallPointer(root)
	session := applySession{root: root}
	if err != nil || record == nil || !pointerAgrees(current, record) || !session.verifyPrevious(ctx, record.Current) {
		return "", nil, contract.Refuse(invalid)
	}
	return current, record, nil
}

func serviceInstallLocation(root string) *contract.Refusal {
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{
		"role": "install_root", "path": platform.ToContractPath(root),
	})
}

func unmanagedService(bus, reason string) *contract.Refusal {
	return contract.Refuse(contract.CodeControllerUnmanaged).WithData(map[string]string{
		"root": platform.ToContractPath(bus), "reason": reason,
	})
}

func probeServiceStore(bus string) error {
	err := storage.ProbeRootLock(bus)
	if errors.Is(err, storage.ErrServerRunning) {
		return unmanagedService(bus, "not_ours")
	}
	return err
}

// ourUnit permits mutations only after a matching registration or confirmed absence.
func ourUnit(ctx context.Context, m service.Manager, unit service.Unit, rec *service.Record) (service.State, bool, error) {
	exe, args, readErr := m.Registered(ctx, unit.Name)
	if readErr == nil && (rec == nil || rec.Manager != m.Name() ||
		!service.SameRecordPath(rec.Exec, unit.Exe) || !service.SameCommand(exe, args, rec.Exec, unit.BusRoot)) {
		return service.Unknown, false, unmanagedService(unit.BusRoot, "other_install")
	}
	status, err := m.Active(ctx, unit.Name)
	if err != nil || status.State == service.Unknown {
		return service.Unknown, false, nil
	}
	if readErr != nil {
		if status.State != service.Absent {
			return status.State, false, unmanagedService(unit.BusRoot, "other_install")
		}
		// An unloaded launchd job can still have a plist. An unreadable
		// definition is not proof that the label is free to register.
		if m.Name() == "launchd" {
			file := launchAgentFile(unit.Name)
			if file == "" {
				return service.Unknown, false, nil
			}
			if _, err := os.Lstat(file); !errors.Is(err, os.ErrNotExist) {
				return status.State, false, unmanagedService(unit.BusRoot, "other_install")
			}
		}
	}
	return status.State, readErr == nil, nil
}

func serviceRunning(state service.State) bool {
	return state == service.Active || state == service.Activating
}

func launchController(ctx context.Context, m service.Manager, unit service.Unit, info map[string]string,
	rec *service.Record, state service.State, restart bool, givenRoot, givenInstall string) (contract.Result, error) {
	var result contract.Result
	var err error
	deadline, _ := ctx.Deadline()
	// An unfinished restore comes before every check of the store or the
	// settings: the controller would refuse to run on a mixed set. A service
	// that is activating may be one that keeps failing on it; the root lock is
	// left to that controller. An active controller has no unfinished restore.
	if state != service.Active {
		if err := refusePendingRestore(unit.BusRoot, commandRoot(givenRoot, unit.BusRoot), !serviceRunning(state)); err != nil {
			return result, err
		}
	}
	if !serviceRunning(state) {
		if err := probeServiceStore(unit.BusRoot); err != nil {
			return result, err
		}
		if err := service.PreLaunchCheck(ctx, unit.BusRoot); err != nil {
			return result, err
		}
	}
	if m.Name() == "task_scheduler" {
		account, err := user.Current()
		if err != nil {
			return result, err
		}
		unit.SID = account.Uid
	}
	content, err := service.Render(runtime.GOOS, unit)
	if err != nil {
		return result, err
	}
	digest := releaseDigest(content)
	refresh := rec == nil || rec.ContentSHA256 != digest || state == service.Absent
	unchanged := serviceRunning(state) && !refresh && !restart
	if !unchanged {
		// This call will start, stop or replace the controller. The store's
		// format and the settings file are settled before any of that, so a
		// refusal leaves a running controller running. A plain start of a
		// running, unchanged unit changes nothing and reads neither.
		if err := requireStartSettings(ctx, unit.BusRoot, givenRoot, givenInstall); err != nil {
			return result, err
		}
	}
	code, registered := contract.CodeOK, "current"
	var observation service.Observed
	var baseline *string
	if unchanged {
		code = contract.CodeUnchanged
		observation, err = service.WaitReady(ctx, m, unit.Name, unit.BusRoot, nil, deadline)
	} else {
		if serviceRunning(state) {
			if _, observed, err := stopUnit(ctx, m, unit.Name, unit.BusRoot, deadline); err != nil {
				return result, serviceUnverified(info, unit, "start", observed)
			}
		}
		if refresh {
			// The install lock scopes registration to this install root. Concurrent
			// first registration for the same bus from different install roots is
			// a documented limit. Moving or sharing a unit is deferred.
			file, err := m.Register(ctx, unit, content)
			if err != nil {
				if file != "" && rec != nil && rec.Manager == service.NoManager {
					service.CleanFailedRegistration(ctx, m, unit.Name, file, digest)
				}
				return result, err
			}
			info["file"] = file
			record := service.Record{
				SchemaVersion: 1, Unit: unit.Name, Manager: m.Name(), BusRoot: info["bus_root"],
				InstallRoot: info["install_root"], File: info["file"], Exec: info["exec"],
				ContentSHA256: digest, RegisteredAt: contract.FormatTime(time.Now()),
			}
			if err := service.WriteRecord(unit.InstallRoot, record); err != nil {
				return result, err
			}
			registered = "refreshed"
			if rec == nil || rec.Manager == service.NoManager {
				registered = "new"
			}
		}
		run, readErr := service.ReadRun(unit.BusRoot)
		if readErr != nil {
			return result, serviceUnverified(info, unit, "start", service.Observed{State: service.Unknown})
		}
		if run != nil {
			baseline = &run.RunID
		}
		observation, err = startUnit(ctx, m, unit.Name, unit.BusRoot, baseline, deadline)
	}
	if err != nil {
		return result, serviceUnverified(info, unit, "start", observation)
	}
	data := map[string]any{
		"unit": info, "registered": registered, "log": serviceLog(m.Name(), unit),
		"ready": map[string]uint64{"generation": observation.Generation},
	}
	if linger, _ := service.Linger(); linger != nil {
		data["linger"] = linger
	}
	return contract.Result{Code: code, Data: data}, nil
}

func startUnit(ctx context.Context, m service.Manager, unit, bus string, baseline *string, deadline time.Time) (service.Observed, error) {
	started := time.Now()
	if err := m.Start(ctx, unit); err != nil {
		return service.Observed{State: service.Unknown, WaitedSeconds: int(time.Since(started) / time.Second)}, err
	}
	return service.WaitReady(ctx, m, unit, bus, baseline, deadline)
}

func stopController(ctx context.Context, m service.Manager, unit service.Unit, info map[string]string,
	state service.State, registered bool) (contract.Result, error) {
	data := map[string]any{"unit": info, "log": serviceLog(m.Name(), unit)}
	if !serviceRunning(state) {
		if registered && m.Stop(ctx, unit.Name) != nil {
			return contract.Result{}, serviceUnverified(info, unit, "stop", service.Observed{State: state})
		}
		if err := probeServiceStore(unit.BusRoot); err != nil {
			return contract.Result{}, err
		}
		return contract.Result{Code: contract.CodeUnchanged, Data: data}, nil
	}
	deadline, _ := ctx.Deadline()
	stop, observed, err := stopUnit(ctx, m, unit.Name, unit.BusRoot, deadline)
	if err != nil {
		return contract.Result{}, serviceUnverified(info, unit, "stop", observed)
	}
	data["stop"] = stop
	return contract.Result{Code: contract.CodeOK, Data: data}, nil
}

func stopUnit(ctx context.Context, m service.Manager, unit, bus string, deadline time.Time) (string, service.Observed, error) {
	stop := ""
	windows := m.Name() == "task_scheduler"
	if windows {
		var err error
		stop, err = service.GracefulStop(ctx, m, unit, bus, deadline)
		if err != nil {
			o := service.Observed{State: service.Unknown}
			var refusal *contract.Refusal
			if errors.As(err, &refusal) {
				if data, ok := refusal.Data.(map[string]any); ok {
					if state, ok := data["observed"].(service.State); ok && state != "" {
						o.State = state
					}
					o.WaitedSeconds, _ = data["waited_seconds"].(int)
				}
			}
			return stop, o, err
		}
	}
	if stop != "forced" {
		if err := m.Stop(ctx, unit); err != nil {
			return "", service.Observed{State: service.Unknown}, err
		}
	}
	observed, err := service.WaitStopped(ctx, m, unit, bus, deadline)
	if err != nil || windows {
		return stop, observed, err
	}
	if run, err := service.ReadRun(bus); err != nil || run != nil {
		return "unclean", observed, nil
	}
	return "graceful", observed, nil
}

func serviceUnitData(m service.Manager, unit service.Unit, rec *service.Record) map[string]string {
	info := map[string]string{
		"name": unit.Name, "manager": m.Name(), "exec": unit.Exe,
		"bus_root": platform.ToContractPath(unit.BusRoot), "install_root": platform.ToContractPath(unit.InstallRoot),
	}
	if rec != nil && rec.Manager != service.NoManager {
		info["file"] = rec.File
	}
	return info
}

func launchAgentFile(name string) string {
	account, err := user.Current()
	if err != nil || !filepath.IsAbs(account.HomeDir) {
		return ""
	}
	return filepath.Join(account.HomeDir, "Library", "LaunchAgents", name+".plist")
}

func serviceLog(manager string, unit service.Unit) any {
	switch manager {
	case "systemd":
		return "journalctl --user -u " + unit.Name
	case "launchd":
		return unit.Log
	default:
		return nil
	}
}

func serviceUnverified(info map[string]string, unit service.Unit, action string, observed service.Observed) *contract.Refusal {
	return contract.Refuse(contract.CodeServiceUnverified).WithData(map[string]any{
		"unit": info, "action": action, "observed": observed.State, "waited_seconds": observed.WaitedSeconds,
		"log": serviceLog(info["manager"], unit),
	})
}

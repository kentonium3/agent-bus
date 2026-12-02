package install

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"
	"unicode/utf16"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() {
	removeHandler = func(ctx context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		local, err := cli.DefaultLocal()
		if err != nil {
			return contract.Result{}, err
		}
		return removeApproved(ctx, opts, local.ProtectedPaths())
	}
}

type removeSuite struct {
	Registration service.Record `json:"registration"`
	State        string         `json:"state"`
}

type removePlan struct {
	Operation   string          `json:"operation"`
	InstallRoot string          `json:"install_root"`
	Scope       installScope    `json:"scope"`
	Suites      []removeSuite   `json:"suites"`
	Remove      []removalTarget `json:"remove"`
	Keep        []removalTarget `json:"keep"`
}

func removeApproved(ctx context.Context, opts map[string]string, protected []string) (result contract.Result, err error) {
	bus, err := canonicalServiceRoot(opts["root"])
	if err != nil {
		return result, err
	}
	root, err := normalizedInstallRoot(opts["install-root"])
	if err != nil {
		return result, err
	}
	approve, yes := opts["approve"], opts["yes"] != ""
	if approve != "" && yes {
		unlock, err := lockInstall(root)
		if errors.Is(err, os.ErrNotExist) {
			return result, serviceRootNotFound(bus)
		}
		if err != nil {
			return result, err
		}
		defer unlock()
	}
	entry, err := findOpenJournal(root)
	if err != nil {
		return result, err
	}
	u := applySession{root: root, journal: entry}
	argv := []string{"install", "remove", "--install-root", root, "--root", bus, "--approve", approve, "--yes"}
	var plan removePlan
	if entry != nil {
		if entry.Operation != removeOperation || !entry.hasResume() {
			return result, installBusy("")
		}
		if !yes || approve == "" || !slices.Equal(entry.Resume.Argv, argv) {
			return result, pendingRemoval(ctx, entry, nil)
		}
		if json.Unmarshal(entry.Plan, &plan) != nil || plan.InstallRoot != platform.ToContractPath(root) ||
			dereference(plan.Scope.BusRoot) != platform.ToContractPath(bus) || approve != entry.Approval.Digest {
			return result, os.ErrInvalid
		}
		saved, err := contract.Canonical(entry.Plan)
		if err != nil || approve != releaseDigest(saved) {
			return result, os.ErrInvalid
		}
	}
	rec, err := service.Lookup(root, bus)
	if err != nil {
		return result, removeUnsafe(filepath.Join(root, "units"))
	}
	if rec == nil {
		if entry == nil || plan.Suites[0].Registration.Manager != service.NoManager && u.step("unit_removed") == nil {
			return result, serviceRootNotFound(bus)
		}
		target := removeTarget("registration", filepath.Join(root, "units", plan.Suites[0].Registration.Unit+".json"))
		if !slices.Contains(plan.Remove, target) {
			return result, os.ErrInvalid
		}
		if err := u.removedTarget("registration", "registration_removed", *plan.Scope.BusRoot, target); err != nil {
			return result, err
		}
		return u.closeRemoval(plan)
	}
	ctx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
	defer cancel()
	m, unit, running, err := removalController(ctx, root, bus, rec)
	if err != nil {
		return result, err
	}
	observed, err := planRemoval(root, bus, *rec, running, protected)
	if err != nil {
		return result, err
	}
	if entry == nil {
		plan = observed
		result, err = u.approveRemoval(plan, argv, approve, yes)
		if err != nil || u.journal == nil {
			return result, err
		}
	} else if *rec != plan.Suites[0].Registration || !slices.Equal(plan.Remove, observed.Remove) {
		return result, removeUnsafe(filepath.Join(root, "units", rec.Unit+".json"))
	} else if running {
		if plan.Suites[0].State != "running" || u.step("controller_stopped") != nil {
			return result, suiteBusy(bus, "controller_running", "Stop the controller for data.bus_root where it was started, then retry.")
		}
		if err := verifyRemovalUnit(*rec); err != nil {
			return result, err
		}
	}
	if err := u.removeSuite(ctx, m, unit, *rec, running, plan.Remove); err != nil {
		return result, err
	}
	return u.closeRemoval(plan)
}

func (u *applySession) closeRemoval(plan removePlan) (contract.Result, error) {
	return u.closeApply(contract.CodeOK, map[string]any{"operation_id": u.journal.OperationID, "removed": plan.Remove, "kept": plan.Keep}, nil)
}

func (u *applySession) approveRemoval(plan removePlan, args []string, approve string, yes bool) (result contract.Result, err error) {
	raw, err := json.Marshal(plan)
	if err != nil {
		return result, err
	}
	canonical, err := contract.Canonical(json.RawMessage(raw))
	if err != nil {
		return result, err
	}
	digest := releaseDigest(canonical)
	args[7] = digest
	if approve != digest || !yes {
		exe, err := os.Executable()
		if err != nil {
			return result, err
		}
		data := map[string]any{"plan": struct {
			removePlan
			Digest string `json:"digest"`
		}{plan, digest}, "choices": []any{map[string]any{"number": 1, "approver": operatorApprover,
			"scope": plan.Scope, "digest": digest, "command": shellCommand(exe, args, runtime.GOOS == "windows")}}}
		switch {
		case approve == "":
			return contract.Result{Code: contract.CodeOK, Data: data}, nil
		case !yes:
			return result, contract.Refuse(contract.CodeApprovalRequired).WithData(data)
		default:
			return result, contract.Refuse(contract.CodeApprovalStale).WithData(data)
		}
	}
	if err := verifyRemovalUnit(plan.Suites[0].Registration); err != nil {
		return result, err
	}
	id, err := contract.NewID('o')
	if err != nil {
		return result, err
	}
	exe, err := retainInstaller(u.root)
	if err != nil {
		return result, err
	}
	u.journal = &updateJournal{SchemaVersion: 1, OperationID: id, Operation: removeOperation, State: "open",
		Approval: journalApproval{digest, time.Now().UTC(), operatorApprover}, Plan: raw, Resume: newResumeCommand(exe, args)}
	return result, u.saveStep(journalStep{Name: "approved"})
}

func verifyRemovalUnit(rec service.Record) error {
	if rec.File == "" {
		return nil
	}
	f, err := platform.OpenOwnerOnly(rec.File)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return removeUnsafe(rec.File)
	}
	defer f.Close()
	info, err := f.Stat()
	raw, readErr := io.ReadAll(io.LimitReader(f, 1<<20+1))
	if err != nil || readErr != nil || len(raw) > 1<<20 || platform.MatchOwnerPath(rec.File, info) != nil {
		return removeUnsafe(rec.File)
	}
	if rec.Manager == "task_scheduler" {
		// Task Scheduler stores UTF-16LE XML. Its record hashes the UTF-8 render.
		if len(raw) < 2 || len(raw)%2 != 0 {
			return removeUnsafe(rec.File)
		}
		words := make([]uint16, (len(raw)-2)/2)
		if _, err := binary.Decode(raw[2:], binary.LittleEndian, words); err != nil {
			return removeUnsafe(rec.File)
		}
		content := []byte(string(utf16.Decode(words)))
		if !bytes.Equal(service.EncodeTaskFile(content), raw) {
			return removeUnsafe(rec.File)
		}
		raw = content
	}
	if releaseDigest(raw) != rec.ContentSHA256 {
		return removeUnsafe(rec.File)
	}
	return nil
}

func removalController(ctx context.Context, root, bus string, rec *service.Record) (service.Manager, service.Unit, bool, error) {
	m, unit, state := recordedUnit(ctx, root, bus, rec)
	busy := suiteBusy(bus, "controller_running", "Stop the controller for data.bus_root where it was started, then retry.")
	if rec.Manager == service.NoManager {
		m = nil
	} else if m == nil {
		m, _ = controllerManager(runtime.GOOS, nil)
		if m == nil || m.Name() != rec.Manager {
			return nil, unit, false, busy
		}
		if status, err := m.Active(ctx, unit.Name); err != nil || status.State != service.Absent {
			return nil, unit, false, busy
		}
	}
	if _, err := os.Lstat(filepath.Join(bus, platform.StoreLockFile)); err != nil {
		return nil, unit, false, removeUnsafe(bus)
	}
	lockErr := probeServiceStoreLock(bus)
	if lockErr != nil && (!errors.Is(lockErr, storage.ErrServerRunning) ||
		m == nil || !service.OwnsRun(ctx, m, unit.Name, bus, serviceStepTimeout)) {
		return nil, unit, false, busy
	}
	return m, unit, m != nil && (serviceRunning(state) || lockErr != nil), nil
}

func (u *applySession) removeSuite(ctx context.Context, m service.Manager, unit service.Unit, rec service.Record, running bool, targets []removalTarget) error {
	if running {
		if err := u.removalIntent("controller_stopping", rec.BusRoot, targets[0]); err != nil {
			return err
		}
		deadline, _ := ctx.Deadline()
		if _, err := stopUpdateUnit(ctx, m, unit, deadline); err != nil {
			return installBusy("")
		}
	}
	if u.step("controller_stopping") != nil {
		if err := u.removedTarget("controller", "controller_stopped", rec.BusRoot, targets[0]); err != nil {
			return err
		}
	}
	lock, err := storage.LockRootForEvidence(unit.BusRoot)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	for _, target := range targets {
		if err := u.removalIntent(target.Kind+"_removing", rec.BusRoot, target); err != nil {
			return err
		}
		if target.Kind == "unit" {
			if service.RemoveUnit(ctx, m, u.root, rec) != nil {
				return removeUnsafe(rec.File)
			}
		} else if err := service.RemoveRecord(u.root, rec); err != nil {
			return err
		}
		path, _ := platform.FromContractPath(target.Path)
		if err := applyCheckpoint("after remove " + filepath.Base(path)); err != nil {
			return err
		}
		if err := u.removedTarget(target.Kind, target.Kind+"_removed", rec.BusRoot, target); err != nil {
			return err
		}
	}
	return nil
}

func (u *applySession) removalIntent(step, bus string, target removalTarget) error {
	if u.step(step) != nil {
		return nil
	}
	return u.saveStep(journalStep{Name: step, Outcome: "pending", BusRoot: bus, Target: &target})
}

func (u *applySession) removedTarget(effect, step, bus string, target removalTarget) error {
	if u.step(step) != nil {
		return nil
	}
	u.journal.Effects = append(u.journal.Effects, effect)
	return u.saveStep(journalStep{Name: step, BusRoot: bus, Target: &target})
}

func removeTarget(kind, path string) removalTarget {
	return removalTarget{Kind: kind, Path: platform.ToContractPath(path)}
}

func removeUnsafe(path string) error {
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "remove_target", "path": platform.ToContractPath(path)})
}

func planRemoval(root, bus string, rec service.Record, running bool, protected []string) (removePlan, error) {
	key := platform.ToContractPath(bus)
	p := removePlan{removeOperation, platform.ToContractPath(root), installScope{"suite", &key},
		[]removeSuite{{rec, "stopped"}}, nil, nil}
	if running {
		p.Suites[0].State = "running"
	}
	if rec.File != "" {
		p.Remove = append(p.Remove, removeTarget("unit", rec.File))
	}
	p.Remove = append(p.Remove, removeTarget("registration", filepath.Join(root, "units", rec.Unit+".json")))
	records, err := service.List(root)
	if err != nil {
		return p, removeUnsafe(filepath.Join(root, "units"))
	}
	for _, r := range records {
		p.Keep = append(p.Keep, removalTarget{Kind: "bus_root", Path: r.BusRoot})
	}
	if pointer, err := readPointerRecord(root); err != nil {
		return p, removeUnsafe(filepath.Join(root, pointerRecordFile))
	} else if pointer != nil {
		for _, release := range []*recordedRelease{&pointer.Current, pointer.Previous} {
			if release != nil && release.Root != nil {
				p.Keep = append(p.Keep, removalTarget{Kind: "bus_root", Path: *release.Root})
			}
		}
	}
	for _, path := range protected {
		p.Keep = append(p.Keep, removeTarget("client_config", path))
	}
	for _, keep := range p.Keep {
		path, _ := platform.FromContractPath(keep.Path)
		physical, err := filepath.EvalSymlinks(path)
		if err != nil && !os.IsNotExist(err) {
			return p, removeUnsafe(path)
		}
		for _, target := range p.Remove {
			name, _ := platform.FromContractPath(target.Path)
			if repairWithin(name, path) || physical != "" && repairWithin(name, physical) ||
				keep.Kind == "bus_root" && (repairWithin(path, name) || physical != "" && repairWithin(physical, name)) {
				return p, removeUnsafe(name)
			}
		}
	}
	p.Keep = append(p.Keep, removeTarget("install_root", root))
	for _, inventory := range [][]removalTarget{p.Remove, p.Keep} {
		// Descending kind keeps unit removal ahead of registration removal.
		slices.SortFunc(inventory, func(a, b removalTarget) int {
			return cmp.Or(cmp.Compare(b.Kind, a.Kind), cmp.Compare(a.Path, b.Path))
		})
	}
	return p, nil
}

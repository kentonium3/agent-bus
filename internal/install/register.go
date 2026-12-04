package install

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func registerSuite(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	var result contract.Result
	conflict := contract.Refuse(contract.CodeStateConflict)
	bus, err := canonicalServiceRoot(options["root"])
	if err != nil {
		return result, err
	}
	root, err := normalizedInstallRoot(options["install-root"])
	if err != nil {
		return result, err
	}
	if _, err := os.Lstat(root); errors.Is(err, os.ErrNotExist) {
		return result, conflict
	} else if err != nil {
		return result, serviceInstallLocation(root)
	}
	unlock, err := lockInstall(root)
	if err != nil {
		return result, err
	}
	defer unlock()
	if _, _, err := serviceStartInstall(ctx, root, contract.CodeStateConflict); err != nil {
		return result, err
	}
	unit, err := controllerUnit(root, bus)
	if err != nil {
		return result, err
	}
	if unit.Check(runtime.GOOS) != nil {
		return result, contract.Refuse(contract.CodeUsageInvalid)
	}
	var ep endpoint
	raw, err := platform.ReadOwnerFile(filepath.Join(bus, "endpoint.json"))
	if errors.Is(err, os.ErrNotExist) {
		return result, serviceRootNotFound(options["root"])
	}
	if err != nil || decodeMachine(raw, endpointShape, &ep) != nil ||
		platform.CheckOwnerOnly(bus) != nil {
		return result, conflict
	}
	// LockRoot can create a legacy lock. Registration requires an existing one.
	for _, name := range []string{platform.StoreLockFile, "store.db"} {
		f, err := platform.OpenOwnerOnly(filepath.Join(bus, name))
		if err != nil {
			return result, conflict
		}
		f.Close()
	}
	locked, err := storage.LockRootForEvidence(bus)
	held := errors.Is(err, storage.ErrServerRunning)
	if !held && err != nil {
		return result, err
	}
	if !held {
		defer locked.Unlock()
		evidence, err := locked.Evidence()
		if err != nil || evidence.Hat != ep.Hat || evidence.BusOrigin != ep.Origin {
			return result, conflict
		}
	}
	rec, err := service.Lookup(root, bus)
	if err != nil || rec != nil && !service.SameRecordPath(rec.Exec, unit.Exe) {
		return result, conflict
	}
	timeout := serviceStepTimeout
	if runtime.GOOS == "windows" {
		// Allow the full PowerShell call budget for a cold ScheduledTasks load.
		timeout = platform.PowerShellTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	m, err := controllerManager(runtime.GOOS, nil)
	if err != nil {
		return result, err
	}
	managed := rec != nil && rec.Manager != service.NoManager
	if managed {
		unit.Name = rec.Unit
		unit.BusRoot, _ = platform.FromContractPath(rec.BusRoot)
		state, _, err := ourUnit(ctx, m, unit, rec)
		if err != nil || state == service.Unknown || rec.Manager != m.Name() {
			return result, conflict
		}
		if held {
			status, err := m.Active(ctx, rec.Unit)
			run, runErr := service.ReadRun(bus)
			if err != nil || status.State != service.Active || runErr != nil || run == nil ||
				(status.PID != 0 && status.PID != run.PID) {
				return result, installBusy("")
			}
		}
	} else if service.CheckUnitSlot(ctx, m, unit, false) != nil {
		return result, conflict
	} else if held {
		return result, installBusy("")
	}
	code := contract.CodeUnchanged
	if rec == nil {
		rec = &service.Record{
			SchemaVersion: 1, Unit: unit.Name, Manager: service.NoManager,
			BusRoot: platform.ToContractPath(bus), InstallRoot: platform.ToContractPath(root),
			Exec: unit.Exe, RegisteredAt: contract.FormatTime(time.Now()),
		}
		if err := service.WriteRecord(root, *rec); err != nil {
			return result, err
		}
		code = contract.CodeOK
	}
	return contract.Result{Code: code, Data: map[string]any{"registration": rec}}, nil
}

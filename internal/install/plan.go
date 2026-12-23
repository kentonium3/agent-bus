package install

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func planHandler(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	data, _, err := buildInstallPlan(ctx, options)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: data}, nil
}

func buildInstallPlan(ctx context.Context, options map[string]string) (planData, trustedRelease, error) {
	var data planData
	var release trustedRelease
	root, err := normalizedInstallRoot(options["install-root"])
	if err != nil {
		return data, release, err
	}
	source := options["source"]
	pin, hasPin := options["sha256"]
	pin = strings.ToLower(pin)
	if hasPin && !releaseDigestShape.Pattern.MatchString(pin) {
		return data, release, contract.Refuse(contract.CodeUsageInvalid)
	}
	if _, err := newReleaseSource(source, nil); err != nil {
		return data, release, err
	}
	if !hasPin {
		args := installSourceArgs("plan", root, source, "<manifest-sha256>", options["root"])
		return data, release, contract.Refuse(contract.CodeApprovalRequired).WithData(map[string]any{
			"choices": []map[string]any{
				{"number": 1, "approver": operatorApprover, "command": cli.ShellCommand("agent-bus", args, runtime.GOOS == "windows")},
			},
		})
	}
	release, err = loadRelease(ctx, source, pin, nil)
	if err != nil {
		return data, release, err
	}
	record, err := readPointerRecord(root)
	if err != nil {
		return data, release, err
	}
	plan := approvalPlan{
		Operation:   applyOperation,
		InstallRoot: platform.ToContractPath(root),
		Scope:       installScope{Kind: "binary"},
		Release: planRelease{
			ID: release.ID(), Version: release.Manifest.Version, StoreFormat: release.Manifest.StoreFormat,
			ManifestSHA256: release.ManifestSHA256, ArtefactSHA256: release.Artefact.SHA256, Source: source,
		},
		TargetFormat: release.Manifest.StoreFormat,
		Steps:        []string{"stage", "switch", "check"},
	}
	if record != nil {
		plan.From = &record.Current.releaseRef
	}
	machine := plan
	if err := machine.machineChoices(ctx, root, record); err == nil {
		if err := data.addChoice(machine, root, ""); err != nil {
			return data, release, err
		}
	} else if options["root"] == "" {
		return data, release, err
	}
	if requested := options["root"]; requested != "" {
		busRoot, err := absoluteInstallPath(requested)
		if err != nil {
			return data, release, contract.Refuse(contract.CodeUsageInvalid)
		}
		stamp, controller, err := probePlanStore(ctx, root, busRoot)
		if errors.Is(err, os.ErrNotExist) {
			return data, release, contract.Refuse(contract.CodeUsageInvalid)
		}
		if err != nil {
			return data, release, err
		}
		contractRoot := platform.ToContractPath(busRoot)
		plan.Scope = installScope{Kind: "binary+store", BusRoot: &contractRoot}
		plan.setStore(stamp)
		plan.Controller = controller
		if err := data.addChoice(plan, root, busRoot); err != nil {
			return data, release, err
		}
	}
	return data, release, nil
}

func (data *planData) addChoice(plan approvalPlan, installRoot, busRoot string) error {
	digest, err := digestPlan(plan)
	if err != nil {
		return err
	}
	args := installSourceArgs("apply", installRoot, plan.Release.Source, plan.Release.ManifestSHA256, busRoot)
	data.Plan = digestedPlan{plan, digest}
	args = append(args, "--approve", data.Plan.approvalArg(), "--yes")
	data.Choices = append(data.Choices, planChoice{
		Number: len(data.Choices) + 1, Release: plan.Release, Scope: plan.Scope, Digest: digest,
		Approver: operatorApprover, Command: cli.ShellCommand("agent-bus", args, runtime.GOOS == "windows"),
	})
	return nil
}

func installSourceArgs(action, installRoot, source, pin, busRoot string) []string {
	args := []string{"install", action, "--install-root", installRoot, "--source", source, "--sha256", pin}
	if busRoot != "" {
		args = append(args, "--root", busRoot)
	}
	return args
}

func (p *approvalPlan) setStore(stamp storeStamp) {
	p.Store = &stamp
	p.Steps = []string{"stage", "switch", "check"}
	if stamp.Format < p.TargetFormat {
		p.Steps = []string{"stage", "switch", "migrate", "check"}
	}
}

func offlinePlanStamp(bus string) (migrate.Stamp, error) {
	// The shared migration probe can create a missing legacy lock. Planning
	// only probes roots that already have the stable lock file.
	if _, err := os.Lstat(filepath.Join(bus, platform.StoreLockFile)); err != nil {
		return migrate.Stamp{}, err
	}
	return migrate.ReadStamp(bus)
}

func probePlanStore(ctx context.Context, root, bus string) (storeStamp, *planController, error) {
	stamp, err := offlinePlanStamp(bus)
	held := errors.Is(err, storage.ErrServerRunning)
	if err != nil && !held {
		return storeStamp{}, nil, err
	}
	// A pending retry can have released the lock without losing its ownership.
	if resolved, resolveErr := filepath.EvalSymlinks(bus); resolveErr == nil {
		bus = resolved
	}
	rec, lookupErr := service.Lookup(root, bus)
	if lookupErr != nil {
		return storeStamp{}, nil, lookupErr
	}
	if rec != nil {
		managerCtx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
		defer cancel()
		m, _, state := recordedUnit(managerCtx, root, bus, rec)
		if m != nil && (serviceRunning(state) || state == service.Unknown) {
			if held {
				live, _, _, err := readLiveStatus(ctx, bus)
				return live, &planController{rec.Unit, rec.Manager}, err
			}
			return storeStamp(stamp), &planController{rec.Unit, rec.Manager}, nil
		}
	}
	if held {
		return storeStamp{}, nil, installBusy("controller_running")
	}
	return storeStamp(stamp), nil, nil
}

func absoluteInstallPath(path string) (string, error) {
	if !utf8.ValidString(path) || strings.ContainsRune(path, 0) {
		return "", os.ErrInvalid
	}
	if runtime.GOOS == "windows" && strings.HasPrefix(path, "/") {
		native, err := platform.FromContractPath(path)
		if err != nil {
			return "", err
		}
		path = native
	}
	return filepath.Abs(path)
}

func normalizedInstallRoot(path string) (string, error) {
	if path == "" {
		state, err := platform.ClientStateDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(state, "install")
	}
	absolute, err := absoluteInstallPath(path)
	if err != nil {
		return "", contract.Refuse(contract.CodeUsageInvalid)
	}
	root, err := resolveInstallRoot(absolute)
	if err != nil || !localVolume(absolute) || !localVolume(root) {
		return "", contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{
			"role": "install_root", "path": platform.ToContractPath(absolute),
		})
	}
	return root, nil
}

// Resolve ancestors such as the system temp path on macOS, including for a root
// that does not yet exist. The install root itself must be a real owner-only directory.
func resolveInstallRoot(path string) (string, error) {
	info, err := os.Lstat(path)
	if err == nil {
		if !info.IsDir() {
			return "", os.ErrInvalid
		}
		if err := platform.CheckOwnerOnly(path); err != nil {
			return "", err
		}
		return filepath.EvalSymlinks(path)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	parent := filepath.Dir(path)
	for {
		resolved, err := filepath.EvalSymlinks(parent)
		if err == nil {
			info, err := os.Stat(resolved)
			if err != nil || !info.IsDir() {
				return "", os.ErrInvalid
			}
			tail, err := filepath.Rel(parent, path)
			if err != nil {
				return "", err
			}
			return filepath.Join(resolved, tail), nil
		}
		// A dangling link at any level is unsafe.
		if _, statErr := os.Lstat(parent); !errors.Is(statErr, os.ErrNotExist) || parent == filepath.Dir(parent) {
			return "", err
		}
		parent = filepath.Dir(parent)
	}
}

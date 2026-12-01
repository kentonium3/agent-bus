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

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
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
				{"number": 1, "approver": operatorApprover, "command": shellCommand("agent-bus", args, runtime.GOOS == "windows")},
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
	if err := data.addChoice(plan, root, ""); err != nil {
		return data, release, err
	}
	if requested := options["root"]; requested != "" {
		busRoot, err := absoluteInstallPath(requested)
		if err != nil {
			return data, release, contract.Refuse(contract.CodeUsageInvalid)
		}
		stamp, err := probePlanStore(busRoot)
		if errors.Is(err, os.ErrNotExist) {
			return data, release, contract.Refuse(contract.CodeUsageInvalid)
		}
		if err != nil {
			return data, release, err
		}
		contractRoot := platform.ToContractPath(busRoot)
		plan.Scope = installScope{Kind: "binary+store", BusRoot: &contractRoot}
		plan.Store = &stamp
		if stamp.Format < plan.TargetFormat {
			plan.Steps = []string{"stage", "switch", "migrate", "check"}
		}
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
	args = append(args, "--approve", digest, "--yes")
	data.Plan = digestedPlan{plan, digest}
	data.Choices = append(data.Choices, planChoice{
		Number: len(data.Choices) + 1, Release: plan.Release, Scope: plan.Scope, Digest: digest,
		Approver: operatorApprover, Command: shellCommand("agent-bus", args, runtime.GOOS == "windows"),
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

func probePlanStore(root string) (storeStamp, error) {
	// The shared migration probe can create a missing legacy lock. Planning
	// only probes roots that already have the stable lock file.
	if _, err := os.Lstat(filepath.Join(root, platform.StoreLockFile)); err != nil {
		return storeStamp{}, err
	}
	stamp, err := migrate.ReadStamp(root)
	return storeStamp(stamp), err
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

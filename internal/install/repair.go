package install

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

func init() { repairHandler = repairInstall }

type repairEntry struct {
	Path string `json:"path"`
	Role string `json:"role"`
}

func repairInstall(_ context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	local, err := cli.DefaultLocal()
	if err != nil {
		return contract.Result{}, err
	}
	return repair(options["install-root"], local.ProtectedPaths(), os.Stderr)
}

func repair(path string, protected []string, notes io.Writer) (result contract.Result, err error) {
	if path == "" {
		path = filepath.Join(protected[1], "install")
	}
	root, err := absoluteInstallPath(path)
	if err != nil {
		return result, contract.Refuse(contract.CodeUsageInvalid)
	}
	permissions := []repairEntry{}
	unsafe := func(path, role string) error {
		return contract.Refuse(contract.CodeProtectedPathUnsafe).WithData(map[string]any{
			"path": platform.ToContractPath(path), "role": role, "permissions": permissions,
		})
	}
	const install, credentials = "install_root", "credential_store"
	parent, err := filepath.EvalSymlinks(filepath.Dir(root))
	if err != nil || !localVolume(root) || !localVolume(parent) || filepath.Dir(root) == root {
		return result, unsafe(root, install)
	}
	root = filepath.Join(parent, filepath.Base(root))
	fix := func(path, role string, directory, optional bool) error {
		info, err := os.Lstat(path)
		if optional && os.IsNotExist(err) {
			return nil
		}
		if err != nil || directory != info.IsDir() {
			return unsafe(path, role)
		}
		var changed bool
		if path == filepath.Join(root, currentPointer) {
			if id, readErr := readCurrentRelease(root); readErr != nil || id == "" {
				return unsafe(path, role)
			}
			changed, err = platform.RepairPointerOwnerOnly(path, info)
		} else {
			executable := filepath.Base(path) == installedBinaryName() &&
				(repairWithin(filepath.Join(root, "releases"), path) || repairWithin(filepath.Join(root, "installer"), path))
			changed, err = platform.RepairOwnerOnly(path, info, executable)
		}
		if err != nil {
			return unsafe(path, role)
		}
		if changed {
			permissions = append(permissions, repairEntry{Path: platform.ToContractPath(path), Role: role})
		}
		return nil
	}
	lock := filepath.Join(root, "install.lock")
	if err = fix(root, install, true, false); err != nil {
		return result, err
	}
	if err = fix(lock, install, false, true); err != nil {
		return result, err
	}
	unlock, err := lockInstall(root)
	if err != nil {
		return result, err
	}
	defer unlock()
	buses, err := service.RegisteredBusRoots(root, func(path string) {
		fmt.Fprintf(notes, "Skipped untrusted registration %q\n", platform.ToContractPath(path))
	})
	if err != nil {
		path := filepath.Join(root, "units")
		var readErr *os.PathError
		if errors.As(err, &readErr) {
			path = readErr.Path
		}
		return result, unsafe(path, install)
	}
	buses = slices.DeleteFunc(buses, func(bus string) bool {
		rel, err := filepath.Rel(root, bus)
		return err != nil || rel == "." || !filepath.IsLocal(rel)
	})
	for _, bus := range buses {
		fmt.Fprintln(notes, "Skipped registered bus root", platform.ToContractPath(bus))
	}
	excluded := func(path string) bool {
		return slices.ContainsFunc(buses, func(bus string) bool { return repairWithin(bus, path) })
	}
	var inventory []string
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case excluded(path):
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		case err != nil:
			return unsafe(path, install)
		case path == root || path == lock:
			return nil
		}
		parent := filepath.Dir(path)
		if entry.IsDir() && (parent == filepath.Join(root, "releases") || parent == filepath.Join(root, "installer")) {
			inventory = append(inventory, filepath.Join(filepath.Base(parent), entry.Name()))
		}
		return fix(path, install, entry.IsDir(), false)
	})
	if err != nil {
		return result, err
	}
	for _, path := range []string{protected[0], protected[3], protected[4]} {
		if excluded(path) {
			continue
		}
		parent, err := filepath.EvalSymlinks(filepath.Dir(path))
		if os.IsNotExist(err) || excluded(filepath.Join(parent, filepath.Base(path))) {
			continue
		}
		if err != nil || !localVolume(parent) {
			return result, unsafe(path, credentials)
		}
		if err := fix(filepath.Join(parent, filepath.Base(path)), credentials, path == protected[0], true); err != nil {
			return result, err
		}
	}
	code := contract.CodeUnchanged
	pruned := []prunedEntry{}
	data := map[string]any{"permissions": permissions, "pruned": pruned}
	current, record, err := readInstallPointer(root)
	if err != nil {
		return result, err
	}
	if pointerAgrees(current, record) {
		executable, err := os.Executable()
		if err != nil {
			return result, err
		}
		pruned, err = pruneInstall(root, executable, current, record, buses, inventory)
		if err != nil {
			return result, err
		}
		data["pruned"] = pruned
	} else if len(permissions) > 0 {
		data["prune_skipped_reason"] = "Pruning skipped because current disagrees with install-pointer.json. Run agent-bus install status for the same install root."
	}
	if len(permissions)+len(pruned) > 0 {
		code = contract.CodeOK
	}
	return contract.Result{Code: code, Data: data}, nil
}

func repairWithin(parent, path string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && filepath.IsLocal(rel)
}

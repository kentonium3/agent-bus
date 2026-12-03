package install

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

type repairEntry struct {
	Path string `json:"path"`
	Role string `json:"role"`
}

type repairBoundary string

const (
	repairEntryCaptured    repairBoundary = "entry captured"
	repairEvidenceCaptured repairBoundary = "evidence captured"
	repairRootAccepted     repairBoundary = "root accepted"
)

var repairSwapHook func(repairBoundary, string)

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
	label := func(path string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
				return unicode.ReplacementChar
			}
			return r
		}, platform.ToContractPath(path))
	}
	unsafe := func(path, role string) error {
		return contract.Refuse(contract.CodeProtectedPathUnsafe).WithData(map[string]any{
			"path": label(path), "role": role, "permissions": permissions,
		})
	}
	const install, credentials = "install_root", "credential_store"
	parent, err := filepath.EvalSymlinks(filepath.Dir(root))
	if os.IsNotExist(err) {
		return result, contract.Refuse(contract.CodeRootNotFound)
	}
	if err != nil || !localVolume(root) || !localVolume(parent) || filepath.Dir(root) == root {
		return result, unsafe(root, install)
	}
	root = filepath.Join(parent, filepath.Base(root))
	rootInfo, err := platform.CaptureIdentity(root)
	if errors.Is(err, os.ErrNotExist) {
		return result, contract.Refuse(contract.CodeRootNotFound)
	}
	if err != nil || !rootInfo.IsDir() {
		return result, unsafe(root, install)
	}
	if !hasInstallEvidence(root) {
		return result, contract.Refuse(contract.CodeRootNotFound)
	}
	journal, units := filepath.Join(root, journalDir), filepath.Join(root, "units")
	releases, installer := filepath.Join(root, "releases"), filepath.Join(root, "installer")
	var untrusted []string
	fix := func(path, role string, directory, optional bool, info os.FileInfo) error {
		var err error
		if info == nil {
			info, err = platform.CaptureIdentity(path)
			if optional && errors.Is(err, os.ErrNotExist) {
				return nil
			}
			if err != nil {
				return unsafe(path, role)
			}
			if repairSwapHook != nil {
				repairSwapHook(repairEntryCaptured, path)
			}
		}
		if directory != info.IsDir() {
			return unsafe(path, role)
		}
		var changed bool
		if repairPathMatches(path, filepath.Join(root, currentPointer)) {
			if id, readErr := readCurrentRelease(root); readErr != nil || id == "" {
				return unsafe(path, role)
			}
			changed, err = platform.RepairPointerOwnerOnly(path, info)
		} else {
			parent, name := filepath.Dir(path), strings.ToLower(filepath.Base(path))
			canonical := filepath.Join(parent, name)
			relative, _ := filepath.Rel(root, path)
			section, _, _ := strings.Cut(relative, string(filepath.Separator))
			sectionPath := filepath.Join(root, section)
			executable := name == installedBinaryName() && repairPathMatches(path, canonical) &&
				(repairPathMatches(sectionPath, releases) || repairPathMatches(sectionPath, installer))
			id, jsonRecord := strings.CutSuffix(name, ".json")
			managedRecord := jsonRecord && stageOperationID.MatchString(id) && repairPathMatches(parent, journal) ||
				service.IsRegistrationFile(name) && repairPathMatches(parent, units)
			record := repairPathMatches(path, filepath.Join(root, pointerRecordFile)) ||
				managedRecord && repairPathMatches(path, canonical)
			if !directory && (executable || record) {
				if runtime.GOOS == "windows" {
					if platform.CheckOwnerOnly(path) != nil {
						untrusted = append(untrusted, path)
					}
					return nil
				}
				if info.Mode().Perm()&0o022 != 0 {
					untrusted = append(untrusted, path)
					return nil
				}
			}
			changed, err = platform.RepairOwnerOnly(path, info, executable)
		}
		if err != nil {
			return unsafe(path, role)
		}
		if changed {
			permissions = append(permissions, repairEntry{Path: label(path), Role: role})
		}
		return nil
	}
	lock := filepath.Join(root, "install.lock")
	if repairSwapHook != nil {
		repairSwapHook(repairRootAccepted, root)
	}
	if err = fix(root, install, true, false, rootInfo); err != nil {
		return result, err
	}
	if err = fix(lock, install, false, true, nil); err != nil {
		return result, err
	}
	unlock, err := lockInstall(root)
	if err != nil {
		return result, err
	}
	defer unlock()
	if err = fix(units, install, true, true, nil); err != nil {
		return result, err
	}
	buses, err := service.RegisteredBusRoots(root, func(path string) {
		fmt.Fprintf(notes, "Skipped untrusted registration %q\n", label(path))
	})
	if err != nil {
		path := units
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
	excluded := func(path string) bool {
		return slices.ContainsFunc(buses, func(bus string) bool { return repairWithin(bus, path) }) ||
			slices.ContainsFunc(untrusted, func(record string) bool { return repairWithin(record, path) })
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
		case path == root || repairPathMatches(path, lock) || repairPathMatches(path, units):
			return nil
		}
		parent := filepath.Dir(path)
		if entry.IsDir() && (parent == releases || parent == installer) {
			inventory = append(inventory, filepath.Join(filepath.Base(parent), entry.Name()))
		}
		return fix(path, install, entry.IsDir(), false, nil)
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
		if err := fix(filepath.Join(parent, filepath.Base(path)), credentials, path == protected[0], true, nil); err != nil {
			return result, err
		}
	}
	if len(untrusted) > 0 {
		return result, unsafe(untrusted[0], install)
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

func hasInstallEvidence(root string) bool {
	if raw, err := readRepairEvidence(filepath.Join(root, pointerRecordFile)); err == nil {
		if _, err := decodePointerRecord(raw); err == nil {
			return true
		}
	}
	if current, err := readCurrentRelease(root); err == nil && pruneReleaseID(current) && hasCurrentReleaseEvidence(root, current) {
		return true
	}
	dir := filepath.Join(root, journalDir)
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	// A readable journal can establish the install's presence even when its
	// permissions prevent repair from trusting it for recovery or pruning.
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !stageOperationID.MatchString(id) {
			continue
		}
		raw, err := readRepairEvidence(filepath.Join(dir, entry.Name()))
		var journal updateJournal
		if err == nil && decodeJournal(raw, &journal) == nil && journal.OperationID == id && journal.valid() {
			return true
		}
	}
	return false
}

// Evidence identifies an install before repair applies its permission checks.
func readRepairEvidence(path string) ([]byte, error) {
	info, err := platform.CaptureIdentity(path)
	if err != nil {
		return nil, os.ErrInvalid
	}
	if repairSwapHook != nil {
		repairSwapHook(repairEvidenceCaptured, path)
	}
	if !info.Mode().IsRegular() {
		return nil, os.ErrInvalid
	}
	file, _, err := platform.OpenVerifiedOwner(path, info)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

func hasCurrentReleaseEvidence(root, id string) bool {
	dir := filepath.Join(root, "releases", id)
	// Go's EvalSymlinks does not follow Windows junctions. Read the target
	// explicitly before resolving it against the expected release directory.
	target, err := platform.ReadPointer(filepath.Join(root, currentPointer))
	if err != nil {
		return false
	}
	if !filepath.IsAbs(target) {
		// Preserve the raw target so EvalSymlinks sees missing components.
		target = root + string(filepath.Separator) + target
	}
	physical, err := filepath.EvalSymlinks(target)
	if err != nil || !service.SameRecordPath(physical, dir) {
		return false
	}
	file, err := directoryReleaseSource(dir).open(context.Background(), releaseManifestName)
	if err != nil {
		return false
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxManifestSize+1))
	if err != nil || len(raw) > maxManifestSize {
		return false
	}
	manifest, err := decodeReleaseManifest(raw)
	if err != nil {
		return false
	}
	artefact, err := manifest.artefactFor(runtime.GOOS, runtime.GOARCH)
	release := trustedRelease{Manifest: manifest, ManifestSHA256: releaseDigest(raw), Artefact: artefact, raw: raw}
	return err == nil && release.ID() == id && verifyStagedRelease(dir, release)
}

func repairWithin(parent, path string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && filepath.IsLocal(rel)
}

// Match canonical install names on case-insensitive filesystems.
func repairPathMatches(path, canonical string) bool {
	if path == canonical {
		return true
	}
	if !strings.EqualFold(path, canonical) {
		return false
	}
	actual, err := os.Lstat(path)
	if err != nil {
		return false
	}
	expected, err := os.Lstat(canonical)
	return err == nil && os.SameFile(actual, expected)
}

package install

import (
	"cmp"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/platform"
)

var (
	installerHash  = regexp.MustCompile("^[0-9a-f]{12}$")
	installerStage = regexp.MustCompile("^[.]copy-[A-Z2-7]{26}$")
)

type prunedEntry struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

func pruneInstall(root, executable, current string, record *pointerRecord, pins, inventory []string) ([]prunedEntry, error) {
	releases := filepath.Join(root, "releases")
	pins = slices.Clone(pins)
	if current != "" {
		pins = append(pins, filepath.Join(releases, current))
	}
	pin := func(path string) {
		if pruneReleaseID(path) {
			pins = append(pins, filepath.Join(releases, path))
			return
		}
		if native, err := platform.FromContractPath(path); err == nil {
			path = native
		}
		if filepath.IsAbs(path) && !repairWithin(path, root) {
			pins = append(pins, path)
			if physical, err := filepath.EvalSymlinks(path); err == nil && physical != path && !repairWithin(physical, root) {
				pins = append(pins, physical)
			}
		}
	}
	pin(executable)
	journal := filepath.Join(root, journalDir)
	pruned := []prunedEntry{}
	if slices.ContainsFunc(pins, func(path string) bool { return repairWithin(path, journal) }) {
		return pruned, nil
	}
	if record != nil && record.Previous != nil {
		pins = append(pins, filepath.Join(releases, record.Previous.ReleaseID),
			filepath.Join(journal, record.OperationID+".json"))
	}
	var closed []journalHistory
	var open, wholeRemoval bool
	err := walkJournalHistory(root, func(history journalHistory) error {
		if !history.ClosedAt.IsZero() {
			closed = append(closed, history)
			return nil
		}
		entry := history.Journal
		if open || entry == nil || entry.State != "open" {
			return os.ErrInvalid
		}
		open = true
		wholeRemoval = entry.Operation == removeOperation && !entry.hasResume()
		if wholeRemoval {
			return nil
		}
		pins = append(pins, filepath.Join(releases, ".staging-"+entry.OperationID),
			filepath.Join(releases, ".failed-"+entry.OperationID))
		if !journalPath(entry.Resume.Executable) {
			return os.ErrInvalid
		}
		pin(entry.Resume.Executable)
		for _, arg := range entry.Resume.Argv {
			pin(arg)
		}
		if entry.Migration != nil {
			pin(dereference(entry.Migration.Snapshot))
		}
		for _, step := range entry.Steps {
			pin(dereference(step.From))
			pin(dereference(step.To))
		}
		var plan map[string]any
		if err := json.Unmarshal(entry.Plan, &plan); err != nil || plan["operation"] != entry.Operation {
			return os.ErrInvalid
		}
		if entry.Operation == applyOperation {
			release, _ := plan["release"].(map[string]any)
			id, _ := release["id"].(string)
			source, _ := release["source"].(string)
			if _, err := newReleaseSource(source, nil); err != nil || !pruneReleaseID(id) ||
				plan["install_root"] != platform.ToContractPath(root) {
				return os.ErrInvalid
			}
		}
		if entry.Operation == applyOperation || entry.Operation == rollbackOperation {
			for _, field := range []string{"from", "to"} {
				if entry.Operation == applyOperation && (field == "to" || plan[field] == nil) {
					continue
				}
				ref, _ := plan[field].(map[string]any)
				id, _ := ref["release_id"].(string)
				if !pruneReleaseID(id) {
					return os.ErrInvalid
				}
			}
		}
		// The install root identifies the transaction. The remaining values
		// include inputs and targets, including nested suite and removal paths.
		delete(plan, "install_root")
		var collect func(any)
		collect = func(value any) {
			switch value := value.(type) {
			case string:
				pin(value)
			case []any:
				for _, child := range value {
					collect(child)
				}
			case map[string]any:
				for _, child := range value {
					collect(child)
				}
			}
		}
		collect(plan)
		return nil
	})
	if err != nil || wholeRemoval {
		return pruned, err
	}
	slices.SortFunc(closed, func(a, b journalHistory) int {
		return cmp.Or(b.ClosedAt.Compare(a.ClosedAt), cmp.Compare(b.OperationID, a.OperationID))
	})
	dir, err := platform.OpenOwnerRoot(root)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	remove := func(name, kind string) error {
		path := filepath.Join(root, name)
		if slices.ContainsFunc(pins, func(pin string) bool { return repairWithin(path, pin) || repairWithin(pin, path) }) {
			return nil
		}
		deleted, err := pruneCandidate(dir, name, kind)
		if deleted {
			pruned = append(pruned, prunedEntry{platform.ToContractPath(path), kind})
		}
		return err
	}
	for _, path := range inventory {
		name := filepath.Base(path)
		op, staged := strings.CutPrefix(name, ".staging-")
		if !staged {
			op, staged = strings.CutPrefix(name, ".failed-")
		}
		switch {
		case filepath.Dir(path) == "releases" && (pruneReleaseID(name) || staged && stageOperationID.MatchString(op)):
			err = remove(path, "release")
		case filepath.Dir(path) == "installer" && (installerHash.MatchString(name) || !open && installerStage.MatchString(name)):
			err = remove(path, "installer")
		}
		if err != nil {
			return nil, err
		}
	}
	for _, entry := range closed[min(20, len(closed)):] {
		if err := remove(filepath.Join(journalDir, entry.OperationID+".json"), "journal"); err != nil {
			return nil, err
		}
	}
	return pruned, nil
}

func pruneReleaseID(name string) bool {
	dash := strings.LastIndexByte(name, '-')
	return dash >= 0 && validReleaseVersion(name[:dash]) && installerHash.MatchString(name[dash+1:])
}

func pruneCandidate(dir *os.Root, name, kind string) (bool, error) {
	path := filepath.Join(dir.Name(), name)
	info, err := dir.Lstat(name)
	if err != nil {
		return false, err
	}
	if kind == "journal" && !info.Mode().IsRegular() || kind != "journal" && !info.IsDir() {
		return false, nil
	}
	if err := platform.CheckOwnerOnly(path); err != nil {
		return false, err
	}
	if info.IsDir() {
		files, err := fs.ReadDir(dir.FS(), name)
		if err != nil {
			return false, err
		}
		if kind == "installer" && installerHash.MatchString(filepath.Base(name)) && len(files) != 1 {
			return false, nil
		}
		for _, file := range files {
			mode := os.FileMode(0600)
			if file.Name() == installedBinaryName() {
				mode = 0700
			} else if kind != "release" || file.Name() != releaseManifestName {
				return false, nil
			}
			info, err := dir.Lstat(filepath.Join(name, file.Name()))
			if err != nil {
				return false, err
			}
			if !regularReleaseFile(info) || !privateReleaseMode(filepath.Join(path, file.Name()), info, mode) {
				return false, os.ErrPermission
			}
		}
	}
	if err := platform.MatchOwnerPath(path, info); err != nil {
		return false, err
	}
	if kind == "journal" {
		err = dir.Remove(name)
	} else {
		err = dir.RemoveAll(name)
	}
	return err == nil, err
}

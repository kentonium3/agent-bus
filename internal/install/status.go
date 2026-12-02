package install

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

func init() { statusHandler = installStatus }

var readStatusLinger = service.Linger

type statusReleases struct {
	Current  *recordedRelease    `json:"current"`
	Previous *recordedRelease    `json:"previous"`
	Linger   *service.LingerInfo `json:"linger,omitempty"`
}

func installStatus(_ context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	var result contract.Result
	root, err := normalizedInstallRoot(options["install-root"])
	if err != nil {
		return result, err
	}
	entry, err := findOpenJournal(root)
	if err != nil {
		return result, err
	}
	current, record, err := readInstallPointer(root)
	var releases statusReleases
	if runtime.GOOS == "linux" {
		releases.Linger, _ = readStatusLinger()
	}
	if entry == nil {
		if err != nil || !pointerAgrees(current, record) {
			return result, contract.Refuse(contract.CodeReleaseInvalid)
		}
		var bus string
		if record != nil {
			releases.Current, releases.Previous = &record.Current, record.Previous
			if releases.Current.Root != nil {
				// readPointerRecord has already validated the recorded path.
				bus, _ = platform.FromContractPath(*releases.Current.Root)
			}
		}
		return contract.Result{Code: contract.CodeOK, Data: releases, HumanCommand: restartCommand(root, bus, runtime.GOOS == "windows")}, nil
	}

	// A crash can separate the pointer publication from its record. Report
	// only a current release that agrees with the pointer we actually read.
	if err == nil && record != nil {
		switch {
		case current == record.Current.ReleaseID:
			releases.Current, releases.Previous = &record.Current, record.Previous
		case record.Previous != nil && current == record.Previous.ReleaseID:
			releases.Current = record.Previous
		}
	}
	return result, contract.Refuse(contract.CodeUpdateIncomplete).WithCommand(entry.Resume.nextStepCommand()).WithData(struct {
		statusReleases
		OperationID string        `json:"operation_id"`
		Effects     []string      `json:"effects"`
		Resume      resumeCommand `json:"resume"`
	}{releases, entry.OperationID, pendingEffects(root, entry), entry.Resume})
}

func readInstallPointer(root string) (string, *pointerRecord, error) {
	current, err := readCurrentRelease(root)
	if err != nil {
		return "", nil, err
	}
	record, err := readPointerRecord(root)
	return current, record, err
}

func pointerAgrees(current string, record *pointerRecord) bool {
	return record == nil && current == "" || record != nil && current == record.Current.ReleaseID
}

func pendingInstall(root string, entry *updateJournal) *contract.Refusal {
	return incompleteUpdate(entry.OperationID, pendingEffects(root, entry), entry.Resume)
}

func pendingEffects(root string, entry *updateJournal) []string {
	u := applySession{root: root, journal: entry}
	if entry.Operation == applyOperation {
		if !validApplyStepNames(entry.Steps) || json.Unmarshal(entry.Plan, &u.plan) != nil || u.validatePlan() != nil {
			return append([]string{}, entry.Effects...)
		}
		// The evidence probe must not create a lock in a missing or replaced store.
		if u.step("migrating") != nil {
			if _, err := os.Lstat(filepath.Join(u.busRoot, platform.StoreLockFile)); err != nil {
				return append([]string{}, entry.Effects...)
			}
		}
	}
	return u.observedEffects()
}

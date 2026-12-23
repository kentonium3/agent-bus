package install

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var compactCopy = (*storage.Store).CompactTo

func ControllerCompact(families []storage.Family) cli.Handler {
	return func(_ context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
		fault := contract.Refuse(contract.CodeInternalError)
		root, unlock, err := lockMaintenanceRoot(options["root"], fault)
		if err != nil {
			if errors.Is(err, storage.ErrServerRunning) {
				return contract.Result{}, err
			}
			var refusal *contract.Refusal
			if errors.As(err, &refusal) {
				return contract.Result{}, refusal
			}
			return contract.Result{}, fault
		}
		defer unlock()
		// An unfinished restore owns the root: checked first, under the lock.
		if err := pendingRestoreRefusal(storage.PendingRestore(root), commandRoot(options["root"], root)); err != nil {
			return contract.Result{}, err
		}

		live := filepath.Join(root, maintenanceDB)
		next := live + ".next"
		if err := removeMaintenanceFile(next); err != nil {
			return contract.Result{}, fault
		}
		info, err := os.Stat(live)
		if err != nil {
			return contract.Result{}, fault
		}
		before, err := compactMaintenanceDB(live, next, families)
		defer os.Remove(next)
		if err != nil {
			return contract.Result{}, fault
		}
		after, err := inspectMaintenanceDB(next, families, true)
		if err != nil || after.digest != before.digest || after.generation != before.generation {
			return contract.Result{}, fault
		}

		backup, err := backupMaintenanceDB(root, before, platform.SystemClock{}.Now())
		if err != nil {
			return contract.Result{}, fault
		}
		// Preserve the open-reader replacement behavior of compaction.
		size, err := replaceMaintenanceDB(live, next, after.hash, platform.WriteAtomic)
		if err != nil {
			return contract.Result{}, fault
		}
		return contract.Result{Code: contract.CodeOK, Data: map[string]any{
			"root": platform.ToContractPath(root), "digest": after.digest, "generation": after.generation,
			"bytes_before": info.Size(), "bytes_after": size, "backup": backup,
		}}, nil
	}
}

func compactMaintenanceDB(live, next string, families []storage.Family) (maintenanceState, error) {
	st, hash, err := openMaintenanceDB(live, families, storage.Options{ReadOnly: true})
	if err != nil {
		return maintenanceState{}, err
	}
	before := maintenanceState{hash: hash}
	err = before.read(st, true)
	if err == nil {
		err = compactCopy(st, next)
	}
	return before, errors.Join(err, st.Close())
}

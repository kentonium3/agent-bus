package install

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() { verifyHandler = verifyInstall }

func verifyInstall(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	var result contract.Result
	root, err := normalizedInstallRoot(options["install-root"])
	if err != nil {
		return result, err
	}
	if entry, err := findOpenJournal(root); err != nil {
		return result, err
	} else if entry != nil {
		return result, pendingInstall(root, entry)
	}
	current, record, err := readInstallPointer(root)
	invalid := contract.Refuse(contract.CodeReleaseInvalid)
	u := applySession{root: root}
	if err != nil || record == nil || !pointerAgrees(current, record) || !u.verifyPrevious(ctx, record.Current) {
		return result, invalid
	}

	var bus string
	if record.Current.Root != nil {
		bus, err = platform.FromContractPath(*record.Current.Root)
		if err != nil {
			return result, invalid
		}
		if _, err := os.Lstat(filepath.Join(bus, platform.StoreLockFile)); err != nil {
			return result, invalid
		}
	}
	executable := filepath.Join(root, "releases", current, installedBinaryName())
	if err := checkInstalledBinary(ctx, executable, bus, record.Current.StoreFormat); err != nil {
		if errors.Is(err, storage.ErrServerRunning) {
			busy := contract.Refuse(contract.CodeBusy)
			busy.RetryAfter = 1
			return result, busy
		}
		return result, invalid
	}
	if entry, err := findOpenJournal(root); err != nil {
		return result, err
	} else if entry != nil {
		return result, pendingInstall(root, entry)
	}
	seen, after, err := readInstallPointer(root)
	if err != nil || seen != current || !reflect.DeepEqual(record, after) {
		return result, invalid
	}
	return contract.Result{Code: contract.CodeOK, Data: struct {
		Current recordedRelease `json:"current"`
	}{record.Current}, HumanCommand: restartCommand(root, bus, runtime.GOOS == "windows")}, nil
}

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

type liveVerification struct {
	Format       int    `json:"format"`
	BinaryFormat int    `json:"binary_format"`
	Generation   uint64 `json:"generation"`
	Version      string `json:"version"`
	Current      *bool  `json:"current"`
}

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
		err = probeServiceStoreLock(bus)
	}
	executable := filepath.Join(root, "releases", current, installedBinaryName())
	if err == nil {
		err = checkInstalledBinary(ctx, executable, bus, record.Current.StoreFormat)
	}
	var live *liveVerification
	var liveErr error
	switch {
	case bus != "" && errors.Is(err, storage.ErrServerRunning):
		stamp, binaryFormat, version, err := readLiveStatus(ctx, bus)
		switch {
		case err != nil:
			liveErr = installBusy("")
		case stamp.Format != record.Current.StoreFormat || binaryFormat != stamp.Format || version == "":
			liveErr = invalid
		default:
			live = &liveVerification{Format: stamp.Format, BinaryFormat: binaryFormat, Generation: stamp.Generation, Version: version}
			if version != "0.0.0-dev" && validReleaseVersion(version) {
				matches := version == record.Current.Version
				live.Current = &matches
			}
		}
	case err != nil:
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
	if liveErr != nil {
		return result, liveErr
	}
	return contract.Result{Code: contract.CodeOK, Data: struct {
		Current recordedRelease   `json:"current"`
		Live    *liveVerification `json:"live,omitempty"`
	}{record.Current, live}, HumanCommand: restartCommand(root, bus, runtime.GOOS == "windows")}, nil
}

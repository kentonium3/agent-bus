package install

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

// SettingsFacts reads what the store of root knows about the names a settings
// file uses. It returns nil when the store cannot be read now: another
// process holds it, or it is not at the format this binary runs.
type SettingsFacts func(root string) (*adminsettings.Facts, error)

// settingsRoot resolves --root of a settings command to a configured root and
// reads the hat its settings file must name.
func settingsRoot(given string) (root, hat string, err error) {
	abs, err := filepath.Abs(given)
	if given == "" || err != nil {
		return "", "", contract.Refuse(contract.CodeUsageInvalid)
	}
	if root, err = physicalRoot(abs); err == nil {
		_, err = os.Lstat(filepath.Join(root, "endpoint.json"))
	}
	if errors.Is(err, fs.ErrNotExist) {
		return "", "", serviceRootNotFound(given)
	}
	if err != nil || platform.CheckOwnerOnly(root) != nil {
		return "", "", unsafeLocation("root")
	}
	hat, err = endpointHat(root)
	return root, hat, err
}

func endpointHat(root string) (string, error) {
	raw, err := platform.ReadOwnerFile(filepath.Join(root, "endpoint.json"))
	if err != nil {
		return "", unsafeLocation("root")
	}
	var ep endpoint
	if decodeMachine(raw, endpointShape, &ep) != nil {
		return "", contract.Refuse(contract.CodeInternalError)
	}
	return ep.Hat, nil
}

// storeFormat refuses a store that is not at the format this binary runs. An
// older one gets the exact migrate command; no migration helps a newer one.
// running reports that another process holds the store, so nothing was read.
func storeFormat(root, given string) (running bool, err error) {
	stamp, err := migrate.ReadStamp(root)
	switch {
	case errors.Is(err, storage.ErrServerRunning):
		return true, nil
	case err == nil && stamp.Format < storage.CurrentFormat:
		return false, adminsettings.MigrationRequired(stamp.Format, given)
	case err == nil && stamp.Format > storage.CurrentFormat:
		return false, storage.FormatRequired(stamp.Format)
	}
	return false, err
}

// requireStartSettings refuses a start the controller itself would refuse:
// first a store that needs the migration, then a missing or invalid settings
// file. It runs before any service action, so a refusal leaves a running
// controller running. A running controller holds the store; only the file
// is checked then.
func requireStartSettings(root, given string) error {
	if _, err := storeFormat(root, given); err != nil {
		return err
	}
	hat, err := endpointHat(root)
	if err != nil {
		return err
	}
	_, err = adminsettings.Require(root, hat, given)
	return err
}

// settingsInit creates the settings file with the built-in defaults. It never
// replaces a file, and it writes none beside a store that still needs the
// migration: that store's values are not the defaults.
func settingsInit(_ context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	root, hat, err := settingsRoot(options["root"])
	if err != nil {
		return contract.Result{}, err
	}
	path := adminsettings.Path(root)
	exists := contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"path": platform.ToContractPath(path)})
	if _, err := os.Lstat(path); err == nil {
		return contract.Result{}, exists
	}
	if _, err := storeFormat(root, options["root"]); err != nil {
		return contract.Result{}, err
	}
	data := adminsettings.Encode(adminsettings.Default(hat))
	if err := adminsettings.Create(root, data); errors.Is(err, fs.ErrExist) {
		return contract.Result{}, exists
	} else if err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]string{
		"path": platform.ToContractPath(path), "sha256": releaseDigest(data),
	}}, nil
}

// SettingsCheck validates the settings file without a controller. It lists
// every failure, or every project's effective values with their sources and
// the warnings. It changes nothing.
func SettingsCheck(facts SettingsFacts) cli.Handler {
	return func(_ context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
		root, hat, err := settingsRoot(options["root"])
		if err != nil {
			return contract.Result{}, err
		}
		settings, err := adminsettings.Require(root, hat, options["root"])
		var refusal *contract.Refusal
		if errors.As(err, &refusal) && refusal.Code == contract.CodeAdminSettingsMissing {
			// A check answers about the file. One that is missing is a failure
			// of the whole file, repaired by the command that creates it.
			data := refusal.Data.(map[string]any)
			command, _ := data["command"].(string)
			err = adminsettings.WithCommand(contract.Refuse(contract.CodeAdminSettingsInvalid).WithData(map[string]any{
				"failures": []adminsettings.Failure{{Reason: adminsettings.ReasonUnreadable, Data: map[string]any{"path": data["path"]}}},
			}), cmp.Or(refusal.Command, command))
		}
		if err != nil {
			return contract.Result{}, err
		}
		known, err := facts(root)
		if err != nil {
			return contract.Result{}, err
		}
		return contract.Result{Code: contract.CodeOK, Data: settings.Check(known)}, nil
	}
}

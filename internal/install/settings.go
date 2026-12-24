package install

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"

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

// commandRoot is the root a printed repair command names: the spelling the
// admin gave, made absolute, unless the migrate and settings commands would
// refuse it. Start and settings init follow a symlink in the path and the
// migrator follows none, so such a spelling is named by the root it resolves to.
func commandRoot(given, resolved string) string {
	if _, err := platform.VerifiedPath(given); err != nil {
		return resolved
	}
	return adminsettings.Absolute(given)
}

// formatUnknown is the refusal when a running controller holds the store and
// does not answer for its format. It names the way out: stop the controller,
// which frees the store, then run the command again, which reads the format
// from the file. then is that command's words after agent-bus. A line too
// long for next_step.command is left out.
func formatUnknown(root, installRoot string, then ...string) *contract.Refusal {
	target := []string{"--root", root}
	if installRoot != "" {
		target = append(target, "--install-root", installRoot)
	}
	stop := adminsettings.CommandLine(append([]string{"agent-bus", "controller", "stop"}, target...)...)
	if then[len(then)-1] != "start" {
		target = target[:2] // Only the service commands take an install root.
	}
	again := adminsettings.CommandLine(append(append([]string{"agent-bus"}, then...), target...)...)
	refusal := installBusy("")
	if line := adminsettings.Sequence(stop, again); utf8.RuneCountInString(line) <= 300 {
		refusal.WithCommand(line)
	}
	return refusal
}

// storeFormat refuses a store that is not at the format this binary runs, or
// is below floor when the caller also accepts older ones. An older one gets
// the exact migrate command; no migration helps a newer one.
// A running controller holds the store, so the format is asked of it over
// the status call the update plan already uses: with the caller's client
// profile when that is this bus's operator, else with the root's own
// credential. A format nobody can establish is busy: nothing is decided on
// a guess, and nothing is stopped.
func storeFormat(ctx context.Context, root, given, installRoot string, floor int, then ...string) error {
	stamp, err := migrate.ReadStamp(root)
	format := stamp.Format
	if errors.Is(err, storage.ErrServerRunning) {
		if format, _, _, err = probeRootStatus(ctx, root); err != nil {
			return formatUnknown(commandRoot(given, root), installRoot, then...)
		}
	}
	if err != nil {
		return err
	}
	if format >= floor && format < storage.CurrentFormat {
		return nil
	}
	return adminsettings.StoreFormat(format, storage.CurrentFormat, commandRoot(given, root))
}

// requireStartSettings refuses a start the controller itself would refuse:
// first a store that needs the migration, then a missing or invalid settings
// file. It runs before any service action, and only when the call would
// start, stop or replace the controller, so a refusal leaves a running
// controller running.
func requireStartSettings(ctx context.Context, root, given, installRoot string) error {
	given = commandRoot(given, root)
	if err := storeFormat(ctx, root, given, installRoot, storage.CurrentFormat, "controller", "start"); err != nil {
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
// replaces a file, and it writes none beside a store below the settings
// format: that store's values are still in its records and its migration
// writes the file. From the settings format on it writes, also below the
// current format, because no later step of the migration writes a file and
// that migration names this command. Beside a running controller it still
// writes, so an admin whose file was lost can put it back without a stop.
func settingsInit(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	root, hat, err := settingsRoot(options["root"])
	if err != nil {
		return contract.Result{}, err
	}
	// An unfinished restore comes before the file and the store's format.
	if err := refusePendingRestore(root, commandRoot(options["root"], root), true); err != nil {
		return contract.Result{}, err
	}
	path := adminsettings.Path(root)
	exists := contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"path": platform.ToContractPath(path)})
	if _, err := os.Lstat(path); err == nil {
		return contract.Result{}, exists
	}
	if err := storeFormat(ctx, root, options["root"], "", migrate.SettingsFormat, "controller", "settings", "init"); err != nil {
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

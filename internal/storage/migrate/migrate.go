package migrate

import (
	"context"
	"errors"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type AppliedStep struct {
	From             int    `json:"from"`
	To               int    `json:"to"`
	Name             string `json:"name"`
	GenerationBefore uint64 `json:"generation_before"`
	GenerationAfter  uint64 `json:"generation_after"`
}

type Result struct {
	FromVersion int           `json:"from_version"`
	ToVersion   int           `json:"to_version"`
	Steps       []AppliedStep `json:"steps"`
	Snapshot    *string       `json:"snapshot"`
	// AdminSettings is set on every run that ends at format 7 or later.
	AdminSettings *AdminSettings `json:"admin_settings,omitempty"`
}

var ErrServerRunning = storage.ErrServerRunning

type StepError struct {
	Step Step
	Err  error
}

func (e *StepError) Error() string { return e.Unwrap().Error() }

func (e *StepError) Unwrap() error {
	return contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{
		"from_version": e.Step.From, "to_version": e.Step.To, "step": e.Step.Name,
	})
}

type migrationFault struct {
	message string
	cause   error
}

func (e *migrationFault) Error() string { return e.message }
func (e *migrationFault) Unwrap() []error {
	return []error{contract.Refuse(contract.CodeInternalError).WithData(map[string]string{"message": e.message}), e.cause}
}

const resume = "Rerunning Migrate is safe and resumes from the committed format."

func canceled(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return &migrationFault{message: "Migration was canceled before starting the next step. " + resume, cause: err}
	}
	return nil
}

// settingsFault passes a catalogued refusal through and explains any other error.
func settingsFault(err error) error {
	var refusal *contract.Refusal
	if errors.As(err, &refusal) {
		return refusal
	}
	return &migrationFault{message: "The admin settings file could not be written from the store. " + resume, cause: err}
}

func offline(root string, shared bool, fn func(*storage.MigrationStore, int) error) error {
	return storage.WithMigrationStore(root, Families(), shared, fn)
}

// ReadFormat probes an existing store without opening it for writes.
func ReadFormat(root string) (format int, err error) {
	err = offline(root, true, func(_ *storage.MigrationStore, version int) error {
		format = version
		return nil
	})
	return format, err
}

// Migrate upgrades an offline store to target. Slice 2 can place a fixture
// store built by a pinned older binary at <root>/store.db and migrate it here.
func Migrate(root string, target int, snapshotDest string) (Result, error) {
	return MigrateContext(context.Background(), root, target, snapshotDest)
}

// MigrateContext stops on cancellation before beginning another step.
func MigrateContext(ctx context.Context, root string, target int, snapshotDest string) (Result, error) {
	return migrate(ctx, root, target, snapshotDest, storage.CurrentFormat, registered(), checkpoints{})
}

// Tests supply checkpoints directly to migrate. Production leaves them empty.
type checkpoints struct {
	afterDatabase, beforeCommit, afterCommit, beforeReopen func() error
	commit                                                 func(func() error) error
	settings                                               func(point string) error // "moved" and "published"
}

func migrate(ctx context.Context, root string, target int, snapshotDest string, current int, r registry, hooks checkpoints) (Result, error) {
	result := Result{Steps: []AppliedStep{}}
	if err := canceled(ctx); err != nil {
		return result, err
	}
	if err := r.validate(current); err != nil {
		return result, err
	}
	err := offline(root, false, func(store *storage.MigrationStore, format int) error {
		result.FromVersion, result.ToVersion = format, format
		if format < 1 || format > target || target > current {
			return storage.FormatRequired(format)
		}
		if format == target {
			if err := store.Validate(target); err != nil || target < SettingsFormat {
				return err
			}
			var err error
			result.AdminSettings, err = servedSettings(store, root)
			return err
		}
		manifest, path, err := snapshot(store, snapshotDest, fileSettings(root), hooks.afterDatabase)
		if err != nil {
			return err
		}
		result.Snapshot = &path
		if err := canceled(ctx); err != nil {
			return err
		}
		if err := store.OpenWritable(format, manifest.Generation); err != nil {
			return err
		}
		for _, step := range r.steps[format-1 : target-1] {
			if err := canceled(ctx); err != nil {
				return err
			}
			options := storage.MigrationStepOptions{Final: step.To == target, BeforeCommit: hooks.beforeCommit, Commit: hooks.commit}
			if step.To == SettingsFormat {
				// The file is in place before anything leaves the store.
				data, err := ExtractSettings(store)
				if err == nil {
					result.AdminSettings, err = publishSettings(root, data, hooks.settings)
				}
				if err != nil {
					return settingsFault(err)
				}
				options.AdminSettingsSHA256 = result.AdminSettings.SHA256
				options.BeforeCommit = func() error {
					if hooks.beforeCommit != nil {
						if err := hooks.beforeCommit(); err != nil {
							return err
						}
					}
					return settingsInPlace(root, data, result.AdminSettings.Path, step)
				}
			}
			row, err := store.Apply(step.From, step.To, path, step.Apply, options)
			if err != nil {
				var rollback *storage.MigrationRollbackError
				if errors.As(err, &rollback) {
					var refusal *contract.Refusal
					if errors.As(rollback.Err, &refusal) && (refusal.Code != contract.CodeStateConflict || refusal.Data != nil) {
						return refusal
					}
					return &StepError{Step: step, Err: rollback.Err}
				}
				var commit *storage.MigrationCommitError
				if errors.As(err, &commit) {
					return &migrationFault{message: "The migration commit outcome could not be verified. " + resume, cause: commit}
				}
				return &migrationFault{message: "The migration step could not be completed. " + resume, cause: err}
			}
			result.ToVersion = step.To
			result.Steps = append(result.Steps, AppliedStep{step.From, step.To, step.Name, row.GenerationBefore, row.GenerationAfter})
			if hooks.afterCommit != nil {
				if err := hooks.afterCommit(); err != nil {
					return err
				}
			}
		}
		if err := store.StrictReopen(target, hooks.beforeReopen); err != nil || result.AdminSettings != nil || target < SettingsFormat {
			return err
		}
		// A run from SettingsFormat or later publishes nothing: it reports the served file.
		result.AdminSettings, err = servedSettings(store, root)
		return err
	})
	return result, err
}

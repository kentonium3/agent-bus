package migrate

import (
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
}

var ErrServerRunning = errors.New("store is locked by another opener")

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

func offline(root string, shared bool, fn func(*storage.MigrationStore, int) error) error {
	err := storage.WithMigrationStore(root, Families(), shared, fn)
	var refusal *contract.Refusal
	if errors.As(err, &refusal) && refusal.Code == contract.CodeBusy {
		return errors.Join(ErrServerRunning, err)
	}
	return err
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
	return migrate(root, target, snapshotDest, storage.CurrentFormat, registered(), checkpoints{})
}

// Tests supply checkpoints directly to migrate. Production leaves them empty.
type checkpoints struct {
	afterDatabase, beforeCommit, afterCommit, beforeReopen func() error
}

func migrate(root string, target int, snapshotDest string, current int, r registry, hooks checkpoints) (Result, error) {
	result := Result{Steps: []AppliedStep{}}
	if err := r.validate(current); err != nil {
		return result, err
	}
	err := offline(root, false, func(store *storage.MigrationStore, format int) error {
		result.FromVersion, result.ToVersion = format, format
		if format < 1 || format > target || target > current {
			return storage.FormatRequired(format)
		}
		if format == target {
			return store.Validate(target)
		}
		if err := store.OpenWritable(format); err != nil {
			return err
		}
		_, path, err := snapshot(store, snapshotDest, format, hooks.afterDatabase)
		if err != nil {
			return err
		}
		result.Snapshot = &path
		for _, step := range r.steps[format-1 : target-1] {
			row, err := store.Apply(step.From, step.To, path, step.Apply, hooks.beforeCommit)
			if err != nil {
				return &StepError{Step: step, Err: err}
			}
			result.ToVersion = step.To
			result.Steps = append(result.Steps, AppliedStep{step.From, step.To, step.Name, row.GenerationBefore, row.GenerationAfter})
			if hooks.afterCommit != nil {
				if err := hooks.afterCommit(); err != nil {
					return err
				}
			}
		}
		return store.StrictReopen(target, hooks.beforeReopen)
	})
	return result, err
}

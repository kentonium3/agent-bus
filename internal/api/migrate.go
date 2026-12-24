package api

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

// Migrate runs the offline store upgrade to the format supported by this binary.
func Migrate(ctx context.Context, root string) (contract.Result, error) {
	if root == "" {
		return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid)
	}
	migration, err := migrate.MigrateContext(ctx, root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	var pending *storage.RestorePending
	if errors.As(err, &pending) {
		// An unfinished restore owns the root. The store was not opened.
		return contract.Result{}, adminsettings.RestorePending(pending.Record, root)
	}
	var refusal *contract.Refusal
	if errors.Is(err, fs.ErrNotExist) && !errors.As(err, &refusal) {
		return contract.Result{}, rootNotFound(root)
	}
	if err != nil {
		return contract.Result{}, err
	}
	code := contract.CodeOK
	if len(migration.Steps) == 0 {
		code = contract.CodeUnchanged
	}
	return contract.Result{Code: code, Data: struct {
		Root string `json:"root"`
		migrate.Result
	}{root, migration}}, nil
}

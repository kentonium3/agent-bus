package install

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

// ControllerMigrate adds read-only reports to the existing migration handler.
func ControllerMigrate(run func(context.Context, string) (contract.Result, error)) cli.Handler {
	return func(ctx context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		plan, journal := opts["plan"] != "", opts["journal"] != ""
		givenRoot := opts["root"]
		if !plan && !journal {
			return run(ctx, givenRoot)
		}
		if givenRoot == "" || (plan && journal) {
			return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid).WithCommand("agent-bus controller migrate --help")
		}
		root, err := filepath.Abs(givenRoot)
		if err != nil {
			return contract.Result{}, err
		}
		result, err := migrationReport(root, plan)
		var refusal *contract.Refusal
		if errors.Is(err, fs.ErrNotExist) && !errors.As(err, &refusal) {
			digest := sha256.Sum256([]byte(givenRoot))
			return contract.Result{}, contract.Refuse(contract.CodeRootNotFound).
				WithScope(&contract.Scope{RootSHA256: hex.EncodeToString(digest[:])})
		}
		return result, err
	}
}

func migrationReport(root string, plan bool) (contract.Result, error) {
	// The shared lock helper can create a missing lock file. A configured
	// store already has its stable lock, so reject an incomplete root first.
	if _, err := os.Lstat(filepath.Join(root, platform.StoreLockFile)); err != nil {
		return contract.Result{}, err
	}
	if !plan {
		return migrationJournal(root)
	}
	format, err := migrate.ReadFormat(root)
	if err != nil {
		return contract.Result{}, err
	}
	pending, err := planSteps(format, storage.CurrentFormat, migrate.Steps())
	if err != nil {
		return contract.Result{}, err
	}
	code := contract.CodeOK
	if len(pending) == 0 {
		code = contract.CodeUnchanged
	}
	return contract.Result{Code: code, Data: struct {
		Root        string        `json:"root"`
		FromVersion int           `json:"from_version"`
		ToVersion   int           `json:"to_version"`
		Pending     []plannedStep `json:"pending"`
	}{root, format, storage.CurrentFormat, pending}}, nil
}

type plannedStep struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	Name string `json:"name"`
}

func planSteps(format, binary int, steps []migrate.Step) ([]plannedStep, error) {
	if format < 1 || format > binary {
		return nil, storage.FormatRequired(format)
	}
	pending := []plannedStep{}
	next := format
	for _, step := range steps {
		if step.From < format || step.To > binary {
			continue
		}
		if step.From != next || step.To != next+1 {
			return nil, contract.Refuse(contract.CodeInternalError)
		}
		pending = append(pending, plannedStep{step.From, step.To, step.Name})
		next = step.To
	}
	if next != binary {
		return nil, contract.Refuse(contract.CodeInternalError)
	}
	return pending, nil
}

func migrationJournal(root string) (contract.Result, error) {
	handle, err := platform.OpenOwnerRoot(root)
	if err != nil {
		return contract.Result{}, err
	}
	defer handle.Close()
	store, err := storage.Open(root, migrate.Families(), storage.Options{
		ReadOnly: true, OpenFile: platform.VerifiedDatabase(handle),
	})
	if err != nil {
		return contract.Result{}, err
	}
	var rows []storage.MigrationView
	err = store.View(func(tx *storage.Tx) error {
		var readErr error
		rows, readErr = tx.Migrations()
		return readErr
	})
	if err := errors.Join(err, store.Close()); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: struct {
		Root string                  `json:"root"`
		Rows []storage.MigrationView `json:"rows"`
	}{root, rows}}, nil
}

package install

import (
	"context"
	"io"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// ControllerConfigure binds the server family registry supplied by cmd/agent-bus.
func ControllerConfigure(families []storage.Family) cli.Handler {
	panic(contract.ErrNotBuilt)
}
func Configure(ctx context.Context, options map[string]string, stdin io.Reader) (contract.Result, error) {
	return contract.Result{}, contract.ErrNotBuilt
}

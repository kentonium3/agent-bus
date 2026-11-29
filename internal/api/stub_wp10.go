package api

import (
	"context"
	"net/http"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func Run(ctx context.Context, cfg Config) error { return contract.ErrNotBuilt }
func newHandler(store *storage.Store, origin string, clock platform.Clock, app *components) http.Handler {
	panic(contract.ErrNotBuilt)
}

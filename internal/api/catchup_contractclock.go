//go:build contractclock

package api

import (
	"net/http"

	"github.com/kentonium3/agent-bus/internal/storage"
)

// catchUpConfig lets the contract harness put its route in front of the
// controller's handler (agent-bus#320). The release program has the empty
// counterpart in catchup_shipped.go.
type catchUpConfig struct {
	// CatchUp returns the handler to serve. It gets the ordinary handler and
	// the store's delayed flush.
	CatchUp func(next http.Handler, deferSync func(run func() error) error) http.Handler
}

func (c catchUpConfig) withCatchUp(next http.Handler, store *storage.Store) http.Handler {
	if c.CatchUp == nil {
		return next
	}
	return c.CatchUp(next, store.DeferSync)
}

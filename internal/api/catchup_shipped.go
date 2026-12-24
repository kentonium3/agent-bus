//go:build !contractclock

package api

import (
	"net/http"

	"github.com/kentonium3/agent-bus/internal/storage"
)

// catchUpConfig is empty: only a contractclock build can change the handler.
type catchUpConfig struct{}

func (catchUpConfig) withCatchUp(next http.Handler, _ *storage.Store) http.Handler { return next }

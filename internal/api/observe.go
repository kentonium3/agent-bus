package api

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (h *handler) observe(name string, code contract.Code, started time.Time) {
	status := contract.Status(code)
	if h.app.Status != nil {
		h.app.Status.Count("requests."+status, 1)
		h.app.Status.Count("codes."+string(code), 1)
	}
	h.app.Logger.Log("info", "api", "request", platform.Fields{
		Operation: name, Status: status, Code: string(code), DurationMS: time.Since(started).Milliseconds(),
	})
}

func (h *handler) beforeWrite(tx *storage.Tx) error {
	tx.OnCommitted(func() {
		for _, rule := range tx.Rules() {
			h.app.Logger.Log("info", "api", "rule_applied", platform.Fields{Rule: rule})
		}
		if tx.Wrote() && h.app.Notifier != nil {
			h.app.Notifier.Broadcast()
		}
	})
	if h.app.Status != nil {
		return h.app.Status.FlushCounters(tx)
	}
	return nil
}

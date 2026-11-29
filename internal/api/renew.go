package api

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (h *handler) writeRenewalTime(call *op.Call, deadline time.Time) func() (time.Time, error) {
	return func() (time.Time, error) {
		at := h.clock.Now()
		if at.Before(deadline) {
			return at, nil
		}
		return at, storage.RollbackThen(func(tx *storage.Tx) error {
			tx.SetNow(at)
			// Apply the lease transition to the original state at its deadline.
			// A subsequent authorization or sweep handles any later retirement.
			_, err := h.app.SessionGate.Authorize(tx, call.Principal.SessionID, deadline)
			return err
		})
	}
}

func (h *handler) renew(call *op.Call, at time.Time) error {
	view, err := h.app.SessionGate.Renew(call.Tx, call.Principal.SessionID, at)
	if err == nil {
		call.Renewed = &view
	}
	return err
}

func (h *handler) renewRead(call *op.Call) error {
	return call.Tx.WithPreservedLastChange(func() error { return h.renew(call, call.Now) })
}

func (h *handler) renewWrite(call *op.Call, rule op.RenewRule) error {
	if call.Principal.Kind != op.Session {
		return nil
	}
	switch rule {
	case op.RenewOnSuccess:
		return h.renewSuccessfulWrite(call)
	case op.RenewIfStillLive:
		state, found, err := h.app.SessionGate.State(call.Tx, call.Principal.SessionID)
		if err == nil && found && (state == "idle" || state == "working") {
			return h.renewSuccessfulWrite(call)
		}
		return err
	default:
		return nil
	}
}

func (h *handler) renewSuccessfulWrite(call *op.Call) error {
	at, err := call.WriteRenewalTime()
	if err != nil {
		return err
	}
	return h.renew(call, at)
}

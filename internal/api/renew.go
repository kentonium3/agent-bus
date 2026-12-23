package api

import (
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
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
			// Apply the lapse to the original state at its deadline. This is an
			// internal recheck: the session goes away and is not returned, and the
			// write is answered session_expired. Its next request returns it.
			_, _, err := h.app.SessionGate.Authorize(tx, call.Principal.SessionID, deadline, membership.Recheck)
			return err
		})
	}
}

func renew(call *op.Call, at time.Time, renewSession func(*storage.Tx, string, time.Time) (core.SessionView, error)) error {
	view, err := renewSession(call.Tx, call.Principal.SessionID, at)
	if err == nil {
		call.Renewed = &view
	}
	return err
}

// readRenewer is implemented by the membership service. It renews a read
// without changing the session's last_change.
type readRenewer interface {
	RenewRead(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error)
}

var _ readRenewer = (*membership.Service)(nil)

func (h *handler) renewRead(call *op.Call) error {
	if gate, ok := h.app.SessionGate.(readRenewer); ok {
		return renew(call, call.Now, gate.RenewRead)
	}
	return errors.New("session gate cannot renew a read")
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
	return renew(call, at, h.app.SessionGate.Renew)
}

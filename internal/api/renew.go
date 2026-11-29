package api

import "github.com/kentonium3/agent-bus/internal/api/op"

func (h *handler) renew(call *op.Call) error {
	view, err := h.app.SessionGate.Renew(call.Tx, call.Principal.SessionID, call.Now)
	if err == nil {
		call.Renewed = &view
	}
	return err
}

func (h *handler) renewRead(call *op.Call) error {
	return call.Tx.WithPreservedLastChange(func() error { return h.renew(call) })
}

func (h *handler) renewWrite(call *op.Call, rule op.RenewRule) error {
	if call.Principal.Kind != op.Session {
		return nil
	}
	switch rule {
	case op.RenewOnSuccess:
		return h.renew(call)
	case op.RenewIfStillLive:
		state, found, err := h.app.SessionGate.State(call.Tx, call.Principal.SessionID)
		if err == nil && found && (state == "idle" || state == "working") {
			return h.renew(call)
		}
		return err
	default:
		return nil
	}
}

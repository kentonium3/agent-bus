package membership

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func (s *Service) cancelOps() []op.Op {
	return []op.Op{{Name: "session.cancel", Method: "POST", Bearers: op.Base, Owner: "membership", OK: 200,
		Shape: cancelShape, Policy: joinPolicy, Scope: s.cancelRetryScope, Handle: s.cancel}}
}

func (s *Service) cancelIntent(c *op.Call) (intentRecord, error) {
	var body struct {
		Intent string `json:"intent"`
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return intentRecord{}, err
	}
	return s.ownedAcknowledgementIntent(c, body.Intent)
}

func (s *Service) cancelRetryScope(c *op.Call) ([]any, error) {
	r, err := s.cancelIntent(c)
	if err != nil {
		return nil, err
	}
	return []any{"base", c.Principal.AgentID, r.ConversationRef}, nil
}

func (s *Service) cancel(c *op.Call) (contract.Result, error) {
	r, err := s.cancelIntent(c)
	if err != nil {
		return contract.Result{}, err
	}
	if !r.pending() {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if err := s.closeIntent(c.Tx, &r, "cancelled"); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"intent": r.view()}}, nil
}

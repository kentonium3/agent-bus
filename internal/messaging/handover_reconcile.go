package messaging

import (
	"encoding/json"
	"errors"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

type reconcileRequest struct {
	Delivery, Facet, Outcome string
	Evidence                 json.RawMessage
}

func (s *Service) reconcileParty(c *op.Call, d deliveryRecord) (bool, error) {
	id := c.Principal.SessionID
	if d.Recipient == id {
		return true, nil
	}
	m, ok, err := s.loadMessage(c.Tx, d.Message.Sequence)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, errors.New("delivery message missing")
	}
	lead, err := s.deps.Members.CurrentLead(c.Tx, id, m.Conversation, c.Now)
	if err == nil && !lead {
		err = contract.Refuse(contract.CodeForbidden)
	}
	return m.Sender.Session == id, err
}

func (s *Service) handoverDecision(request reconcileRequest, effectKey string, epoch uint64) (string, error) {
	var evidence retryEvidenceWire
	if err := json.Unmarshal(request.Evidence, &evidence); err != nil {
		return "", err
	}
	conflict := contract.Refuse(contract.CodeStateConflict)
	if evidence.EffectKey != effectKey || evidence.Reference == "" || s.deps.ProviderProof == nil {
		return "", conflict
	}
	var next string
	switch {
	case request.Outcome == "done" && evidence.Kind == "provider_received":
		next, epoch = "handed", 0
	case request.Outcome == "safe_to_retry" && evidence.Kind == "provider_idempotent":
		next, epoch = "not_handed", 0
	case request.Outcome == "safe_to_retry" && evidence.Kind == "provider_rejected" && epoch > 0:
		next = "not_handed"
	default:
		return "", conflict
	}
	if !s.deps.ProviderProof(evidence.Reference, evidence.Kind, effectKey, epoch) {
		return "", conflict
	}
	return next, nil
}

func (s *Service) reconcileHandover(c *op.Call, request reconcileRequest, d deliveryRecord, party bool) (contract.Result, error) {
	if d.ID != request.Delivery || d.Handover != handoverUncertain || d.HandoverLease != nil {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	next, err := s.handoverDecision(request, d.EffectKey, d.HandoverEpoch)
	if err != nil {
		return contract.Result{}, err
	}
	d.Handover = next
	d.Evidence = append(d.Evidence, request.Evidence)
	if err := s.saveDelivery(c.Tx, &d); err != nil {
		return contract.Result{}, err
	}
	d.UpdatedAt = contract.FormatTime(c.Tx.Now())
	return contract.Result{Code: contract.CodeOK, Data: data{"delivery": deliveryDetail(d, party)}}, nil
}

func (s *Service) replayReconcile(c *op.Call, saved contract.Result) (contract.Result, error) {
	var request reconcileRequest
	if err := json.Unmarshal(c.Body, &request); err != nil || request.Facet != "handover" {
		return saved, err
	}
	d, found, err := s.loadDelivery(c.Tx, request.Delivery)
	if err != nil {
		return contract.Result{}, err
	}
	if !found {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	party, err := s.reconcileParty(c, d)
	if err != nil {
		return contract.Result{}, err
	}
	var receipt struct {
		Delivery struct {
			ID, Message, Recipient string
			EffectKey              string `json:"effect_key"`
			Epoch                  uint64 `json:"handover_epoch"`
		}
	}
	raw, ok := saved.Data.(json.RawMessage)
	if !ok {
		return contract.Result{}, errors.New("unexpected reconcile receipt format")
	}
	if err := json.Unmarshal(raw, &receipt); err != nil {
		return contract.Result{}, err
	}
	old := receipt.Delivery
	if d.ID != request.Delivery || old.ID != d.ID || old.Message != d.Message.ID ||
		old.Recipient != d.Recipient || old.EffectKey != d.EffectKey {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if _, err := s.handoverDecision(request, d.EffectKey, old.Epoch); err != nil {
		return contract.Result{}, err
	}
	if !party {
		var view map[string]map[string]json.RawMessage
		if err := json.Unmarshal(raw, &view); err != nil {
			return contract.Result{}, err
		}
		delete(view["delivery"], "evidence")
		saved.Data = view
	}
	return saved, nil
}

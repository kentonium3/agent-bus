package messaging

import (
	"encoding/json"
	"errors"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

var (
	evidenceShape = object(
		required("kind", enum("provider_received", "provider_rejected", "provider_idempotent",
			"holder_no_effect", "destination_absent", "destination_idempotent", "recovered_result")),
		optional("effect_key", hashShape), optional("note", boundedText(0, 2000)), optional("reference", subjectShape),
	)
	reconcileShape = versioned(required("delivery", deliveryIDShape), required("facet", enum("consumption")),
		required("outcome", enum("done", "safe_to_retry")), required("evidence", evidenceShape))
)

func (s *Service) reconcile(c *op.Call) (contract.Result, error) {
	var request struct {
		Delivery, Outcome string
		Evidence          json.RawMessage
	}
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	d, ok, err := s.loadDelivery(c.Tx, request.Delivery)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	id := c.Principal.SessionID
	party := d.Recipient == id
	if !party {
		m, ok, err := s.loadMessage(c.Tx, d.Message.Sequence)
		if err != nil {
			return contract.Result{}, err
		}
		if !ok {
			return contract.Result{}, errors.New("delivery message missing")
		}
		currentLead, err := s.deps.Members.CurrentLead(c.Tx, id, m.Conversation, c.Now)
		if err != nil {
			return contract.Result{}, err
		}
		if !currentLead {
			return contract.Result{}, contract.Refuse(contract.CodeForbidden)
		}
		party = m.Sender.Session == id
	}
	conflict := contract.Refuse(contract.CodeStateConflict)
	if d.Consumption != "stalled" || request.Outcome != "safe_to_retry" {
		return contract.Result{}, conflict
	}
	obligation, ok, err := loadRecord[obligationRecord](s.owned.In(c.Tx), "obligations", d.Message.ID, d.Recipient)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok || obligation.State != "open" {
		return contract.Result{}, conflict
	}
	var evidence struct {
		Kind      string
		EffectKey string `json:"effect_key"`
		Reference string
	}
	if err := json.Unmarshal(request.Evidence, &evidence); err != nil {
		return contract.Result{}, err
	}
	matchesKey := evidence.EffectKey == d.EffectKey
	safe := false
	switch evidence.Kind {
	case "holder_no_effect":
		safe = d.Claim != nil && d.Claim.Holder == id && (evidence.EffectKey == "" || matchesKey)
	case "destination_absent":
		safe = matchesKey
	case "destination_idempotent":
		safe = matchesKey && evidence.Reference != ""
	}
	if !safe {
		return contract.Result{}, conflict
	}
	d.Consumption, d.Claim = "pending", nil
	d.Evidence = append(d.Evidence, request.Evidence)
	if err := s.saveDelivery(c.Tx, &d); err != nil {
		return contract.Result{}, err
	}
	d.UpdatedAt = contract.FormatTime(c.Tx.Now())
	return contract.Result{Code: contract.CodeOK, Data: data{"delivery": deliveryDetail(d, party)}}, nil
}

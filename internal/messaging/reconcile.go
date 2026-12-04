package messaging

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

var (
	evidenceShape = object(
		contract.RequiredMember("kind", enum("provider_received", "provider_rejected", "provider_idempotent",
			"holder_no_effect", "destination_absent", "destination_idempotent", "recovered_result")),
		optional("effect_key", hashShape), optional("note", boundedText(0, 2000)), optional("reference", subjectShape),
	)
	reconcileShape = versioned(contract.RequiredMember("delivery", deliveryIDShape), contract.RequiredMember("facet", enum("consumption", "handover")),
		contract.RequiredMember("outcome", enum("done", "safe_to_retry")), contract.RequiredMember("evidence", evidenceShape))
)

// Keep the wire type anonymous so reconciliation returns the original decode errors.
type retryEvidenceWire = struct {
	Kind      string
	EffectKey string `json:"effect_key"`
	Reference string
}

type retryEvidence retryEvidenceWire

func (e retryEvidence) supportsRetry(effectKey string) bool {
	matchesKey := e.EffectKey == effectKey
	return (e.Kind == "holder_no_effect" && (e.EffectKey == "" || matchesKey)) ||
		(e.Kind == "destination_absent" && matchesKey) ||
		(e.Kind == "destination_idempotent" && matchesKey && e.Reference != "")
}

func (s *Service) reconcile(c *op.Call) (contract.Result, error) {
	var request reconcileRequest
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
	party, err := s.reconcileParty(c, d)
	if err != nil {
		return contract.Result{}, err
	}
	if request.Facet == "handover" {
		return s.reconcileHandover(c, request, d, party)
	}
	id := c.Principal.SessionID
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
	var evidence retryEvidence
	if err := json.Unmarshal(request.Evidence, (*retryEvidenceWire)(&evidence)); err != nil {
		return contract.Result{}, err
	}
	if (evidence.Kind == "holder_no_effect" && !heldBy(d, id)) || !evidence.supportsRetry(d.EffectKey) {
		return contract.Result{}, conflict
	}
	d.enterPending(c.Tx.Now())
	d.Evidence = append(d.Evidence, request.Evidence)
	if err := s.saveDelivery(c.Tx, &d); err != nil {
		return contract.Result{}, err
	}
	d.UpdatedAt = contract.FormatTime(c.Tx.Now())
	return contract.Result{Code: contract.CodeOK, Data: data{"delivery": deliveryDetail(d, party)}}, nil
}

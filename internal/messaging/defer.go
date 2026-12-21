package messaging

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var deferShape = func() *contract.Shape {
	shape := versioned(contract.RequiredMember("delivery", deliveryIDShape), contract.RequiredMember("no_external_effect", boolShape))
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		if value, _ := obj.Get("no_external_effect"); value != true {
			return contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/no_external_effect", "reason": "format"})
		}
		return nil
	}
	return shape
}()

func (s *Service) deferWork(c *op.Call) (contract.Result, error) {
	var request struct{ Delivery string }
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	if err := s.requireStanding(c); err != nil {
		return contract.Result{}, err
	}
	d, found, err := s.loadDelivery(c.Tx, request.Delivery)
	if err != nil {
		return contract.Result{}, err
	}
	if !found {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	id := c.Principal.SessionID
	conflict := contract.Refuse(contract.CodeStateConflict)
	if d.Recipient != id || d.Consumption != "leased" || !heldBy(d, id) || d.Claim.ClaimEpoch != d.ClaimEpoch {
		return contract.Result{}, conflict
	}
	o, found, err := s.loadObligation(c.Tx, d.Message.ID, id)
	if err != nil {
		return contract.Result{}, err
	}
	if !found || o.State != "open" || o.Delivery != d.ID {
		return contract.Result{}, conflict
	}
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	deadline, err := s.notBegunDeadline(c.Tx, caller.Project, c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	defer c.Tx.Change(c.Tx.CurrentChange())
	c.Tx.Change(storage.Change{By: "command", Name: "work.defer", Actor: &id})
	d.enterPending(c.Now)
	d.LastDefer = &deferRecord{At: contract.FormatTime(c.Now), By: id}
	d.EpisodeSeq = d.episode() + 1
	if err := s.saveDeliveryAndStamp(c.Tx, &d); err != nil {
		return contract.Result{}, err
	}
	if err := s.deleteInactive(c.Tx, d.ID); err != nil {
		return contract.Result{}, err
	}
	if err := s.addNotBegun(c.Tx, d.ID, deadline); err != nil {
		return contract.Result{}, err
	}
	if err := s.workStep(c, o.Request); err != nil {
		return contract.Result{}, err
	}
	presence, err := s.presenceAfterRelease(c, id)
	if err != nil {
		return contract.Result{}, err
	}
	if err := s.workActivity(c, presence); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: data{"delivery": d.ID, "state": "pending"}}, nil
}

// A saved disposition still requires current instructions on replay.
func (s *Service) replayDefer(c *op.Call, saved contract.Result) (contract.Result, error) {
	if err := s.requireStanding(c); err != nil {
		return contract.Result{}, err
	}
	return saved, nil
}

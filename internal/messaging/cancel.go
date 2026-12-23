package messaging

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) cancel(c *op.Call) (contract.Result, error) {
	var request struct {
		Request string
		Force   bool
		Reason  string
	}
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	var o obligationRecord
	if err := s.scanObligations(c.Tx, []any{request.Request}, func(record obligationRecord) error {
		o = record
		return nil
	}); err != nil {
		return contract.Result{}, err
	}
	notFound := contract.Refuse(contract.CodeNotFound)
	if o.ID == "" {
		return contract.Result{}, notFound
	}
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	target, found, err := s.loadMessageByID(c.Tx, request.Request)
	if err != nil {
		return contract.Result{}, err
	}
	if !found || target.Conversation != caller.Project {
		return contract.Result{}, notFound
	}
	id := caller.ID
	if id != o.Requester {
		currentLead, err := s.deps.Members.CurrentLead(c.Tx, id, target.Conversation, c.Now)
		if err != nil {
			return contract.Result{}, err
		}
		if !currentLead {
			return contract.Result{}, contract.Refuse(contract.CodeForbidden).WithData(data{"capability": "lead"})
		}
	}
	conflict := contract.Refuse(contract.CodeStateConflict)
	if o.State != "open" {
		return contract.Result{}, conflict
	}
	d, err := s.obligationDelivery(c.Tx, o)
	if err != nil {
		return contract.Result{}, err
	}
	switch d.Consumption {
	case "pending", "leased", "stalled":
	default:
		return contract.Result{}, conflict
	}
	defer c.Tx.Change(c.Tx.CurrentChange())
	c.Tx.Change(storage.Change{By: "command", Name: "work.cancel", Actor: &id})
	if !request.Force && d.Consumption != "pending" {
		return s.requestCancellation(c, &o, d, caller, request.Reason)
	}
	if request.Force && (d.Consumption != "pending" || d.ClaimEpoch != 0) {
		if d.Consumption != "stalled" {
			// D10 as amended by D109: the holder is judged as it stands now (away,
			// gone, left or retired), never by a stale stored row, and is not changed.
			assignee, found, err := s.deps.Members.EffectiveSession(c.Tx, o.Assignee, c.Now)
			if err != nil {
				return contract.Result{}, err
			}
			if !found || liveSession(assignee) {
				return contract.Result{}, conflict
			}
		}
	}
	o.State = "cancelled"
	d.Consumption = "withdrawn"
	if request.Force && d.ClaimEpoch > 0 {
		externalEffect := "unknown"
		d.ExternalEffect = &externalEffect
	}
	if err := s.workStep(c, o.Request); err != nil { // Before the close, as in finish.
		return contract.Result{}, err
	}
	if err := s.closeWork(c.Tx, &o, &d); err != nil {
		return contract.Result{}, err
	}
	if err := s.deleteNotBegun(c.Tx, d.ID); err != nil {
		return contract.Result{}, err
	}
	detail := deliveryDetail(d, id == o.Requester || id == d.Recipient)
	if _, visible := detail["evidence"]; !visible {
		detail["evidence"] = []json.RawMessage{}
	}
	return contract.Result{Code: contract.CodeOK, Data: data{
		"obligation": obligationView(o, d), "delivery": detail, "effects": []contract.Effect{
			{Kind: "obligation", Target: o.ID, Result: "applied"},
			{Kind: "delivery", Target: d.ID, Result: "applied"},
		},
	}}, nil
}

// requestCancellation records the request and its notice in the caller's transaction.
// The caller has already authorized the canceller; ordinary discussion sender
// resolution would wrongly exclude a current lead while the requester is current.
func (s *Service) requestCancellation(c *op.Call, o *obligationRecord, d deliveryRecord, caller core.SessionView, reason string) (contract.Result, error) {
	code := contract.CodeUnchanged
	effects := []contract.Effect{}
	if !o.CancelRequested {
		assignee, found, err := s.deps.Members.Session(c.Tx, o.Assignee)
		if err != nil {
			return contract.Result{}, err
		}
		if !found || assignee.Project != caller.Project || assignee.State == "left" || assignee.State == "retired" {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
		subject := "Cancellation requested"
		body := "The requester asks you to stop. Use work finish --outcome cancelled if no work happened, or report completed/failed honestly."
		if reason != "" {
			body += " Reason: " + reason
		}
		to := []string{assignee.ID}
		if _, err := s.publishDiscussion(c, "work.cancel", core.NewMessage{
			Project: caller.Project, Kind: "question", Sender: sessionSender(caller),
			To: to, Recipients: to, Subject: &subject, Body: body,
		}, &requestRelation{Request: o.Request}); err != nil {
			return contract.Result{}, err
		}
		o.CancelRequested = true
		o.CancelRequestedBy, o.CancelRequestedAt, o.CancelReason = caller.ID, contract.FormatTime(c.Now), reason
		if err := s.saveObligation(c.Tx, o); err != nil {
			return contract.Result{}, err
		}
		if err := s.workStep(c, o.Request); err != nil {
			return contract.Result{}, err
		}
		code = contract.CodeOK
		effects = append(effects, contract.Effect{Kind: "obligation", Target: o.ID, Result: "applied"})
	}
	detail := deliveryDetail(d, caller.ID == o.Requester || caller.ID == d.Recipient)
	if _, visible := detail["evidence"]; !visible {
		detail["evidence"] = []json.RawMessage{}
	}
	return contract.Result{Code: code, Data: data{
		"cancellation_requested": true, "obligation": obligationView(*o, d), "delivery": detail, "effects": effects,
	}}, nil
}

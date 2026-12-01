package messaging

import (
	"encoding/json"
	"errors"
	"maps"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var (
	assignShape = versioned(required("assignee", sessionIDShape), required("subject", subjectShape),
		required("body", bodyShape), optional("work_ref", boundedText(1, 200)), optional("allow_not_wake_ready", boolShape))
	beginShape  = versioned(required("delivery", deliveryIDShape), optional("evidence", evidenceShape))
	finishShape = versioned(required("request", messageIDShape), required("outcome", enum("completed", "failed")),
		required("body", bodyShape), optional("evidence", evidenceShape))
	cancelShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		required("request", messageIDShape), optional("force", boolShape),
	}, Check: func(obj *contract.Object) *contract.Refusal {
		if value, present := obj.Get("force"); present && value != true {
			return contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/force", "reason": "format"})
		}
		return nil
	}}
	workReadShape = object(required("view", enum("requested", "assigned")))
)

func activityPolicy(body json.RawMessage, principal op.Principal) op.Policy {
	policy := writePolicy(body, principal)
	policy.Renew = op.RenewByHandler
	return policy
}

func (s *Service) workOps() []op.Op {
	return []op.Op{
		{Name: "work.assign", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, Grant: "assign", OK: 201, Shape: assignShape, Handle: s.assign},
		{Name: "work.begin", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: activityPolicy, Grant: "work", OK: 200, Shape: beginShape, Handle: s.begin, Replay: s.replayBegin},
		{Name: "work.finish", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: activityPolicy, Grant: "work", OK: 201, Shape: finishShape, Handle: s.finish},
		{Name: "work.cancel", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, Grant: "assign", OK: 200, Shape: cancelShape, Handle: s.cancel},
		{Name: "work.read", Method: "GET", Bearers: op.Session, Owner: "messaging", Policy: readPolicy, OK: 200, Shape: workReadShape, Handle: s.readWork},
	}
}

func liveSession(session core.SessionView) bool {
	return session.State == "idle" || session.State == "working"
}

func (s *Service) assign(c *op.Call) (contract.Result, error) {
	var request struct {
		Assignee, Subject, Body string
		WorkRef                 *string `json:"work_ref"`
		AllowNotWakeReady       bool    `json:"allow_not_wake_ready"`
	}
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	caller, found, err := s.deps.Members.Session(c.Tx, c.Principal.SessionID)
	if err != nil {
		return contract.Result{}, err
	}
	leadRequired := contract.Refuse(contract.CodeForbidden).WithData(data{"capability": "lead"})
	if !found {
		return contract.Result{}, leadRequired
	}
	currentLead, err := s.deps.Members.CurrentLead(c.Tx, caller.ID, caller.Project, c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	if !currentLead {
		return contract.Result{}, leadRequired
	}
	if err := s.requireStanding(c); err != nil {
		return contract.Result{}, err
	}
	if request.Assignee == caller.ID {
		return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/assignee", "reason": "self_address"})
	}
	assignee, found, err := s.deps.Members.Session(c.Tx, request.Assignee)
	if err != nil {
		return contract.Result{}, err
	}
	if !found || assignee.Project != caller.Project || assignee.State == "left" || assignee.State == "retired" {
		return contract.Result{}, contract.Refuse(contract.CodeRecipientUnknown).WithData(data{"pointer": "/assignee"})
	}
	reasons, err := s.deps.Eligibility.Check(c.Tx, caller.Project, assignee.ID, core.EligibilityOptions{
		Session: assignee, AllowNotWakeReady: request.AllowNotWakeReady,
	})
	if err != nil {
		return contract.Result{}, err
	}
	if len(reasons) != 0 {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(data{"reasons": reasons})
	}
	deadline, err := s.notBegunDeadline(c.Tx, caller.Project, c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	defer c.Tx.Change(c.Tx.CurrentChange())
	c.Tx.Change(storage.Change{By: "command", Name: "work.assign", Actor: &caller.ID})
	to := []string{assignee.ID}
	message, ref, err := s.publishWork(c, "work.assign", core.NewMessage{
		Project: caller.Project, Kind: "request", Sender: sessionSender(caller), To: to, Recipients: to,
		Subject: &request.Subject, Body: request.Body, WorkRef: request.WorkRef,
	})
	if err != nil {
		return contract.Result{}, err
	}
	o := obligationRecord{Request: message.ID, Assignee: assignee.ID, Requester: caller.ID, State: "open", Delivery: ref.ID}
	if err := s.saveObligation(c.Tx, &o); err != nil {
		return contract.Result{}, err
	}
	if err := s.addNotBegun(c.Tx, ref.ID, deadline); err != nil {
		return contract.Result{}, err
	}
	d, err := s.obligationDelivery(c.Tx, o)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: data{
		"message": messageView(message), "delivery": data{"id": ref.ID, "recipient": ref.Recipient},
		"obligation": obligationView(o, d), "effects": []contract.Effect{
			{Kind: "message", Target: message.ID, Result: "applied"},
			{Kind: "delivery", Target: ref.ID, Result: "applied"},
			{Kind: "obligation", Target: o.ID, Result: "applied"},
		},
	}}, nil
}

func (s *Service) publishWork(c *op.Call, operation string, m core.NewMessage) (messageRecord, core.DeliveryRef, error) {
	digest, err := contract.IntentSHA256(operation, c.Body)
	if err != nil {
		return messageRecord{}, core.DeliveryRef{}, err
	}
	m.IntentSHA256 = &digest
	pub, err := s.publish(c.Tx, m)
	if err != nil {
		return messageRecord{}, core.DeliveryRef{}, err
	}
	message, found, err := s.loadMessage(c.Tx, pub.Sequence)
	if err == nil && !found {
		err = errors.New("published work message missing")
	}
	return message, pub.Deliveries[0], err
}

type beginRequest struct {
	Delivery string
	Evidence json.RawMessage
}

func (s *Service) begin(c *op.Call) (contract.Result, error) {
	var request beginRequest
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
	id := c.Principal.SessionID
	if !found || d.Recipient != id {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	o, found, err := s.loadObligation(c.Tx, d.Message.ID, id)
	if err != nil {
		return contract.Result{}, err
	}
	conflict := contract.Refuse(contract.CodeStateConflict)
	// Only work.assign creates an obligation, and it binds the request delivery.
	if !found || o.State != "open" || o.Delivery != d.ID {
		return contract.Result{}, conflict
	}
	code := contract.CodeOK
	switch d.Consumption {
	case "pending":
	case "leased":
		if !heldBy(d, id) {
			return contract.Result{}, conflict
		}
		code = contract.CodeUnchanged
	case "stalled":
		if !heldBy(d, id) || !supportsWorkEvidence(d, request.Evidence, "") {
			return contract.Result{}, conflict
		}
		d.Evidence = append(d.Evidence, request.Evidence)
	default:
		return contract.Result{}, conflict
	}
	defer c.Tx.Change(c.Tx.CurrentChange())
	c.Tx.Change(storage.Change{By: "command", Name: "work.begin", Actor: &id})
	if code == contract.CodeOK {
		d.Consumption = "leased"
		d.ClaimEpoch++
		d.Claim = &claimRecord{Holder: id, ClaimEpoch: d.ClaimEpoch}
		if err := s.saveDelivery(c.Tx, &d); err != nil {
			return contract.Result{}, err
		}
		d.UpdatedAt = contract.FormatTime(c.Tx.Now())
		if err := s.deleteNotBegun(c.Tx, d.ID); err != nil {
			return contract.Result{}, err
		}
	}
	working := "working"
	if err := s.workActivity(c, &working); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: code, Data: data{"delivery": deliveryDetail(d, true), "session": c.Renewed, "current": nil}}, nil
}

func (s *Service) replayBegin(c *op.Call, saved contract.Result) (contract.Result, error) {
	var request beginRequest
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	d, found, err := s.loadDelivery(c.Tx, request.Delivery)
	if err != nil {
		return contract.Result{}, err
	}
	if !found || d.Recipient != c.Principal.SessionID {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	var receipt data
	switch historical := saved.Data.(type) {
	case map[string]any:
		receipt = maps.Clone(historical)
	case json.RawMessage:
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(historical, &fields); err != nil {
			return contract.Result{}, err
		}
		if fields != nil {
			receipt = make(data, len(fields))
			for name, value := range fields {
				receipt[name] = value
			}
		}
	}
	if receipt == nil {
		return contract.Result{}, errors.New("invalid saved work.begin data")
	}
	var holder *string
	if d.Claim != nil {
		holder = &d.Claim.Holder
	}
	receipt["current"] = data{"consumption": d.Consumption, "claim_epoch": d.ClaimEpoch, "holder": holder}
	saved.Data = receipt
	return saved, nil
}

func heldBy(d deliveryRecord, id string) bool { return d.Claim != nil && d.Claim.Holder == id }

func supportsWorkEvidence(d deliveryRecord, raw json.RawMessage, outcome string) bool {
	var evidence struct {
		Kind      string
		EffectKey string `json:"effect_key"`
		Reference string
	}
	if json.Unmarshal(raw, &evidence) != nil {
		return false
	}
	if evidence.EffectKey != "" && evidence.EffectKey != d.EffectKey {
		return false
	}
	switch evidence.Kind {
	case "holder_no_effect":
		return outcome != "completed"
	case "destination_absent":
		return outcome != "completed" && evidence.EffectKey == d.EffectKey
	case "destination_idempotent":
		return outcome == "" && evidence.EffectKey == d.EffectKey && evidence.Reference != ""
	case "recovered_result":
		return outcome == "completed" ||
			outcome == "failed" && evidence.EffectKey == d.EffectKey && evidence.Reference != ""
	default:
		return false
	}
}

func (s *Service) workActivity(c *op.Call, presence *string) error {
	at, err := c.WriteRenewalTime()
	if err != nil {
		return err
	}
	session, err := s.deps.Members.Activity(c.Tx, c.Principal.SessionID, presence, at)
	if err == nil {
		c.Renewed = &session
	}
	return err
}

func (s *Service) obligationDelivery(tx *storage.Tx, o obligationRecord) (deliveryRecord, error) {
	d, found, err := s.loadDelivery(tx, o.Delivery)
	if err == nil && (!found || d.Message.ID != o.Request || d.Recipient != o.Assignee) {
		err = errors.New("work delivery missing or inconsistent")
	}
	return d, err
}

func (s *Service) finish(c *op.Call) (contract.Result, error) {
	var request struct {
		Request, Outcome, Body string
		Evidence               json.RawMessage
	}
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	if err := s.requireStanding(c); err != nil {
		return contract.Result{}, err
	}
	id := c.Principal.SessionID
	o, found, err := s.loadObligation(c.Tx, request.Request, id)
	if err != nil {
		return contract.Result{}, err
	}
	if !found {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	conflict := contract.Refuse(contract.CodeStateConflict)
	if o.State != "open" {
		return contract.Result{}, conflict
	}
	d, err := s.obligationDelivery(c.Tx, o)
	if err != nil {
		return contract.Result{}, err
	}
	if !heldBy(d, id) || (d.Consumption != "leased" &&
		(d.Consumption != "stalled" || !supportsWorkEvidence(d, request.Evidence, request.Outcome))) {
		return contract.Result{}, conflict
	}
	target, found, err := s.loadMessage(c.Tx, d.Message.Sequence)
	if err != nil {
		return contract.Result{}, err
	}
	if !found || target.Kind != "request" || target.ID != request.Request {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	defer c.Tx.Change(c.Tx.CurrentChange())
	c.Tx.Change(storage.Change{By: "command", Name: "work.finish", Actor: &id})
	to := []string{o.Requester}
	reply, _, err := s.publishWork(c, "work.finish", core.NewMessage{
		Project: target.Conversation, Kind: "reply", Sender: sessionSender(caller), To: to, Recipients: to,
		Body: request.Body, ReplyTo: &o.Request, Outcome: &request.Outcome, WorkRef: target.WorkRef,
	})
	if err != nil {
		return contract.Result{}, err
	}
	o.State, o.Reply = request.Outcome, &reply.ID
	d.Consumption = "acknowledged"
	if len(request.Evidence) != 0 {
		d.Evidence = append(d.Evidence, request.Evidence)
	}
	if err := s.closeWork(c.Tx, &o, &d); err != nil {
		return contract.Result{}, err
	}
	idle := "idle"
	presence := &idle
	if err := s.visitHeldClaims(c.Tx, id, func(deliveryRecord) error {
		presence = nil
		return nil
	}); err != nil {
		return contract.Result{}, err
	}
	if err := s.workActivity(c, presence); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: data{
		"reply": messageView(reply), "obligation": obligationView(o, d), "delivery": deliveryView(d),
	}}, nil
}

func (s *Service) cancel(c *op.Call) (contract.Result, error) {
	var request struct {
		Request string
		Force   bool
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
	id := c.Principal.SessionID
	if id != o.Requester {
		target, found, err := s.loadMessageByID(c.Tx, request.Request)
		if err != nil {
			return contract.Result{}, err
		}
		if !found {
			return contract.Result{}, notFound
		}
		currentLead, err := s.deps.Members.CurrentLead(c.Tx, id, target.Conversation, c.Now)
		if err != nil {
			return contract.Result{}, err
		}
		if !currentLead {
			return contract.Result{}, notFound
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
	if d.Consumption != "pending" || d.ClaimEpoch != 0 {
		if !request.Force {
			return contract.Result{}, conflict
		}
		if d.Consumption != "stalled" {
			assignee, found, err := s.deps.Members.Session(c.Tx, o.Assignee)
			if err != nil {
				return contract.Result{}, err
			}
			if !found || (assignee.State != "gone" && assignee.State != "left" && assignee.State != "retired") {
				return contract.Result{}, conflict
			}
		}
	}
	defer c.Tx.Change(c.Tx.CurrentChange())
	c.Tx.Change(storage.Change{By: "command", Name: "work.cancel", Actor: &id})
	o.State = "cancelled"
	d.Consumption = "withdrawn"
	if d.ClaimEpoch > 0 {
		externalEffect := "unknown"
		d.ExternalEffect = &externalEffect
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

func (s *Service) closeWork(tx *storage.Tx, o *obligationRecord, d *deliveryRecord) error {
	if err := s.saveObligation(tx, o); err != nil {
		return err
	}
	if err := s.saveDelivery(tx, d); err != nil {
		return err
	}
	d.UpdatedAt = contract.FormatTime(tx.Now())
	return s.deleteInbox(tx, d)
}

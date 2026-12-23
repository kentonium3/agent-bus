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
	assignShape = versioned(contract.RequiredMember("assignee", sessionIDShape), contract.RequiredMember("subject", subjectShape),
		contract.RequiredMember("body", bodyShape), optional("work_ref", boundedText(1, 200)), optional("allow_not_wake_ready", boolShape))
	beginShape  = versioned(contract.RequiredMember("delivery", deliveryIDShape), optional("evidence", evidenceShape))
	finishShape = versioned(contract.RequiredMember("request", messageIDShape), contract.RequiredMember("outcome", enum("completed", "failed", "cancelled")),
		contract.RequiredMember("body", bodyShape), optional("evidence", evidenceShape))
	cancelShape   = versioned(contract.RequiredMember("request", messageIDShape), optional("force", boolShape), optional("reason", boundedText(1, 2000)))
	workReadShape = object(contract.RequiredMember("view", enum("requested", "assigned")))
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
		{Name: "work.defer", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: activityPolicy, Grant: "work", OK: 200, Shape: deferShape, Handle: s.deferWork},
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
	if request.Assignee == caller.ID {
		return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/assignee", "reason": "self_address"})
	}
	// The target is judged as it stands now and is not changed (D109): an
	// overdue session that is still stored live is refused as away.
	assignee, found, err := s.deps.Members.EffectiveSession(c.Tx, request.Assignee, c.Now)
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
	if err := s.workStep(c, message.ID); err != nil {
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
	d, err := s.recipientDelivery(c, request.Delivery)
	if err != nil {
		return contract.Result{}, err
	}
	id := c.Principal.SessionID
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
		if err := s.onActivity(c, &d); err != nil {
			return contract.Result{}, err
		}
		if err := s.deleteNotBegun(c.Tx, d.ID); err != nil {
			return contract.Result{}, err
		}
		if err := s.workStep(c, d.Message.ID); err != nil {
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
	d, err := s.recipientDelivery(c, request.Delivery)
	if err != nil {
		return contract.Result{}, err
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

// workStep counts a work step on request as progress for every commitment
// tracking its work_ref (F-07). Replays never reach it.
func (s *Service) workStep(c *op.Call, request string) error {
	if s.deps.Commitments == nil {
		return nil
	}
	m, found, err := s.loadMessageByID(c.Tx, request)
	if err != nil || !found || m.WorkRef == nil {
		return err
	}
	return s.deps.Commitments.WorkProgress(c.Tx, m.Conversation, *m.WorkRef, c.Now)
}

func heldBy(d deliveryRecord, id string) bool { return d.Claim != nil && d.Claim.Holder == id }

func supportsWorkEvidence(d deliveryRecord, raw json.RawMessage, outcome string) bool {
	var evidence retryEvidence
	if json.Unmarshal(raw, &evidence) != nil {
		return false
	}
	if evidence.EffectKey != "" && evidence.EffectKey != d.EffectKey {
		return false
	}
	switch evidence.Kind {
	case "holder_no_effect", "destination_absent":
		return outcome != "completed" && evidence.supportsRetry(d.EffectKey)
	case "destination_idempotent":
		return outcome == "" && evidence.supportsRetry(d.EffectKey)
	case "recovered_result":
		return outcome == "completed" ||
			(outcome == "failed" || outcome == "cancelled") && evidence.EffectKey == d.EffectKey && evidence.Reference != ""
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
	if request.Outcome == "cancelled" && !o.CancelRequested {
		return contract.Result{}, conflict.WithData(data{"reason": "cancel_not_requested"})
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
	// Progress first, then the close: a wait that the close fails leaves its
	// commitment quiet, and tracked progress must not reset that stage.
	if err := s.workStep(c, o.Request); err != nil {
		return contract.Result{}, err
	}
	if err := s.closeWork(c.Tx, &o, &d); err != nil {
		return contract.Result{}, err
	}
	presence, err := s.presenceAfterRelease(c, id)
	if err != nil {
		return contract.Result{}, err
	}
	if err := s.workActivity(c, presence); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: data{
		"reply": messageView(reply), "obligation": obligationView(o, d), "delivery": deliveryView(d),
	}}, nil
}

func (s *Service) presenceAfterRelease(c *op.Call, id string) (*string, error) {
	idle := "idle"
	presence := &idle
	err := s.visitHeldClaims(c.Tx, id, func(deliveryRecord) error {
		presence = nil
		return nil
	})
	return presence, err
}

func (s *Service) closeWork(tx *storage.Tx, o *obligationRecord, d *deliveryRecord) error {
	d.Stall = nil
	if err := s.deleteInactive(tx, d.ID); err != nil {
		return err
	}
	if err := s.saveObligation(tx, o); err != nil {
		return err
	}
	if err := s.saveDeliveryAndStamp(tx, d); err != nil {
		return err
	}
	if s.deps.Waits != nil {
		if err := s.deps.Waits.Closed(tx, o.Request, d.ID, o.State); err != nil {
			return err
		}
	}
	return s.deleteInbox(tx, d)
}

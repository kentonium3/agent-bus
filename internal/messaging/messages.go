package messaging

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type data = map[string]any

var (
	textShape       = &contract.Shape{Kind: contract.String}
	boolShape       = &contract.Shape{Kind: contract.Boolean}
	sequenceShape   = &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}
	epochShape      = &contract.Shape{Kind: contract.Integer, HasMin: true}
	timeShape       = contract.PatternedString(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	hashShape       = contract.PatternedString(`^[0-9a-f]{64}$`)
	slugShape       = contract.PatternedString(`^[a-z][a-z0-9-]{0,47}$`)
	agentIDShape    = contract.PatternedString(`^a-[0-9a-z]{26}$`)
	sessionIDShape  = contract.PatternedString(`^s-[0-9a-z]{26}$`)
	messageIDShape  = contract.PatternedString(`^m-[0-9a-z]{26}$`)
	deliveryIDShape = contract.PatternedString(`^d-[0-9a-z]{26}$`)
	addressShape    = contract.PatternedString(`^(s-[0-9a-z]{26}|role:[a-z][a-z0-9-]{0,47})$`)
	bodyShape       = boundedText(1, 65536)
	subjectShape    = boundedText(1, 200)
	kindShape       = enum("request", "question", "progress", "blocker", "reply", "note", "proposal", "decision", "alert", "instruction_changed")

	senderShape = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
		contract.RequiredMember("kind", enum("session", "system")), optional("agent", agentIDShape),
		optional("session", sessionIDShape), optional("role", slugShape), optional("component", enum("manager", "governance")),
	}, Check: func(obj *contract.Object) *contract.Refusal {
		kind, _ := obj.Get("kind")
		sessionFields := obj.Has("agent") && obj.Has("session") && obj.Has("role")
		if kind == "session" && sessionFields && !obj.Has("component") ||
			kind == "system" && obj.Has("component") && !obj.Has("agent") && !obj.Has("session") && !obj.Has("role") {
			return nil
		}
		return contract.Refuse(contract.CodeRequestInvalid)
	}}
	alertShape = object(contract.RequiredMember("rule", enum("not_begun", "delivery_stalled", "handover_uncertain", "inactive", "assignee_gone")),
		contract.RequiredMember("delivery", deliveryIDShape), contract.RequiredMember("request", nullable(messageIDShape)), contract.RequiredMember("episode", sequenceShape))
	messageStoreShape = record(contract.RequiredMember("sequence", sequenceShape), contract.RequiredMember("conversation", slugShape),
		contract.RequiredMember("kind", kindShape), contract.RequiredMember("sender", senderShape), contract.RequiredMember("to", array(addressShape)),
		contract.RequiredMember("recipients", array(sessionIDShape)), contract.RequiredMember("subject", nullable(subjectShape)), contract.RequiredMember("body", bodyShape),
		contract.RequiredMember("reply_to", nullable(messageIDShape)), contract.RequiredMember("outcome", nullable(enum("completed", "failed", "cancelled"))),
		contract.RequiredMember("work_ref", nullable(textShape)), contract.RequiredMember("alert", nullable(alertShape)), contract.RequiredMember("intent_sha256", nullable(hashShape)), optional("relates_to", object(contract.RequiredMember("request", messageIDShape))))
	obligationStoreShape = record(contract.RequiredMember("request", messageIDShape), contract.RequiredMember("assignee", sessionIDShape),
		contract.RequiredMember("requester", sessionIDShape), contract.RequiredMember("state", enum("open", "completed", "failed", "cancelled")),
		contract.RequiredMember("delivery", deliveryIDShape), contract.RequiredMember("cancel_requested", boolShape), contract.RequiredMember("reply", nullable(messageIDShape)), optional("cancel_requested_by", sessionIDShape), optional("cancel_requested_at", timeShape), optional("cancel_reason", boundedText(1, 2000)))

	sendKinds = []string{"question", "progress", "blocker"}
	sendShape = relatedSendShape(versioned(contract.RequiredMember("kind", enum(append(slices.Clone(kindShape.Enum), "blocked", "response")...)),
		optional("to", &contract.Shape{Kind: contract.Array, Items: addressShape, Unique: true, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 32}),
		optional("relates_to", object(contract.RequiredMember("request", messageIDShape))),
		optional("subject", subjectShape), contract.RequiredMember("body", bodyShape), contract.RequiredMember("session", sessionIDShape), contract.RequiredMember("project", slugShape)))
	replyShape = versioned(contract.RequiredMember("reply_to", messageIDShape), contract.RequiredMember("body", bodyShape))
)

func boundedText(min, max int64) *contract.Shape {
	return &contract.Shape{Kind: contract.String, HasMinLen: min > 0, MinLen: min, HasMaxLen: true, MaxLen: max}
}
func enum(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}
func array(items *contract.Shape) *contract.Shape {
	return &contract.Shape{Kind: contract.Array, Items: items}
}
func nullable(shape *contract.Shape) *contract.Shape {
	copy := *shape
	copy.Nullable = true
	return &copy
}
func optional(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape}
}
func object(fields ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Members: fields}
}
func versioned(fields ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: fields}
}
func record(fields ...contract.Member) *contract.Shape { return storage.RecordShape(nil, fields...) }

func messagingFamilies() []storage.Family {
	return []storage.Family{
		{Name: "messaging/messages", Kind: storage.Record, Shape: messageStoreShape},
		{Name: "messaging/message_ids", Kind: storage.Index, Shape: versioned(contract.RequiredMember("target", sequenceShape))},
		{Name: "messaging/deliveries", Kind: storage.Record, Shape: deliveryStoreShape},
		{Name: "messaging/inbox", Kind: storage.Index, Shape: versioned()},
		{Name: "messaging/cursors", Kind: storage.Record, Shape: record(contract.RequiredMember("sequence", epochShape))},
		{Name: "messaging/obligations", Kind: storage.Record, Shape: obligationStoreShape},
		{Name: "messaging/deadlines", Kind: storage.Index, Shape: versioned()},
	}
}

func writePolicy(json.RawMessage, op.Principal) op.Policy {
	return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewOnSuccess}
}
func readPolicy(json.RawMessage, op.Principal) op.Policy {
	return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
}

func (s *Service) messageOps() []op.Op {
	return []op.Op{
		{Name: "message.send", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, Grant: "send", OK: 201, Shape: sendShape, Handle: s.send, Warnings: sendWarnings},
		{Name: "message.reply", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, Grant: "respond", OK: 201, Shape: replyShape, Handle: s.reply},
		{Name: "message.read", Method: "GET", Bearers: op.Session, Owner: "messaging", Policy: readPolicy, OK: 200, Shape: readShape, Handle: s.read, Wait: readWait},
		{Name: "message.ack", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, OK: 200, Shape: ackShape, Handle: s.ack},
		{Name: "message.plan", Method: "GET", Bearers: op.Session, Owner: "messaging", Policy: readPolicy, OK: 200, Shape: planShape, Handle: s.plan},
		{Name: "message.delivery", Method: "GET", Bearers: op.Session | op.Operator, Owner: "messaging", Policy: readPolicy, OK: 200, Shape: deliveryShape, Handle: s.delivery},
		{Name: "message.reconcile", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, Grant: "reconcile", OK: 200, Shape: reconcileShape, Handle: s.reconcile, Replay: s.replayReconcile},
	}
}

func loadRecord[T any](bucket *storage.Bucket, family string, key ...any) (T, bool, error) {
	var record T
	raw, ok, err := bucket.Get(family, key)
	if err == nil && ok {
		err = json.Unmarshal(raw, &record)
	}
	return record, ok, err
}

func (s *Service) loadMessage(tx *storage.Tx, sequence uint64) (messageRecord, bool, error) {
	return loadRecord[messageRecord](s.owned.In(tx), "messages", sequence)
}
func (s *Service) loadMessageByID(tx *storage.Tx, id string) (messageRecord, bool, error) {
	index, ok, err := loadRecord[messageIDRecord](s.owned.In(tx), "message_ids", id)
	if err != nil || !ok {
		return messageRecord{}, false, err
	}
	return s.loadMessage(tx, index.Target)
}
func (s *Service) saveMessage(tx *storage.Tx, m *messageRecord) error {
	return s.owned.In(tx).PutRecord("messages", []any{m.Sequence}, m)
}

func (s *Service) publish(tx *storage.Tx, m core.NewMessage, relation ...*requestRelation) (core.Published, error) {
	bucket := s.owned.In(tx)
	key, err := bucket.LastKey("messages")
	if err != nil {
		return core.Published{}, err
	}
	sequence := uint64(1)
	if key != nil {
		sequence += key[0].(uint64)
	}
	id, err := contract.NewID('m')
	if err != nil {
		return core.Published{}, err
	}
	recipients := make([]string, 0, len(m.Recipients))
	seen := make(map[string]bool, len(m.Recipients))
	for _, recipient := range m.Recipients {
		if !seen[recipient] {
			recipients = append(recipients, recipient)
			seen[recipient] = true
		}
	}
	record := messageRecord{
		RecordMeta: storage.RecordMeta{ID: id}, Sequence: sequence, Conversation: m.Project, Kind: m.Kind,
		Sender: m.Sender, To: append([]string{}, m.To...), Recipients: recipients, Subject: m.Subject, Body: m.Body,
		ReplyTo: m.ReplyTo, Outcome: m.Outcome, WorkRef: m.WorkRef, Alert: m.Alert, IntentSHA256: m.IntentSHA256,
	}
	if len(relation) != 0 {
		record.RelatesTo = relation[0]
	}
	if err := s.saveMessage(tx, &record); err != nil {
		return core.Published{}, err
	}
	if err := bucket.PutIndex("message_ids", []any{id}, sequence); err != nil {
		return core.Published{}, err
	}
	out := core.Published{ID: id, Sequence: sequence, Deliveries: make([]core.DeliveryRef, 0, len(recipients))}
	for _, recipient := range recipients {
		ref, err := s.createDelivery(tx, record, recipient)
		if err != nil {
			return core.Published{}, err
		}
		out.Deliveries = append(out.Deliveries, ref)
	}
	return out, nil
}

func (s *Service) PublishAlert(tx *storage.Tx, project, to string, event core.AlertEvent, _ time.Time) (string, error) {
	var subject, body string
	switch event.Rule {
	case core.RuleNotBegun:
		subject, body = "Work not begun", "Assigned work has not been begun within the stall window."
	case core.RuleInactive:
		subject, body = "Work inactive", "Begun work has had no related activity within the stall window."
	case core.RuleAssigneeGone:
		subject, body = "Assignee gone", "Assigned work has not been begun and its assignee is no longer current."
	case core.RuleHandoverUncertain:
		subject, body = "Handover uncertain", "The delivery handover lease expired. Verify the provider outcome before retrying."
	case core.RuleDeliveryStalled:
		subject, body = "Stalled delivery", "A work delivery stalled because its holder lost live authority. Let the assignee resume or finish it, reconcile it, or cancel the work."
	default:
		return "", fmt.Errorf("unsupported alert rule %q", event.Rule)
	}
	// The manager uses the transition time for lead selection. Record stamps
	// use the time of the enclosing transaction.
	defer tx.Change(tx.CurrentChange())
	tx.Change(storage.Change{By: "rule", Name: event.Rule})
	published, err := s.publish(tx, core.NewMessage{
		Project: project, Kind: "alert", Sender: core.MessageSender{Kind: "system", Component: "manager"},
		To: []string{to}, Recipients: []string{to}, Subject: &subject, Body: body, Alert: &event,
	})
	return published.ID, err
}

func messageView(m messageRecord) messageProjection {
	return messageProjection{
		RelatesTo: m.RelatesTo, ID: m.ID, Sequence: m.Sequence, Conversation: m.Conversation, Kind: m.Kind, Sender: m.Sender, To: m.To,
		Subject: m.Subject, Body: m.Body, ReplyTo: m.ReplyTo, Outcome: m.Outcome, WorkRef: m.WorkRef, Alert: m.Alert, CreatedAt: m.CreatedAt,
	}
}

func messageHeader(m messageRecord) data {
	view := data{
		"id": m.ID, "sequence": m.Sequence, "conversation": m.Conversation, "kind": m.Kind, "sender": m.Sender,
		"to": m.To, "reply_to": m.ReplyTo, "outcome": m.Outcome, "work_ref": m.WorkRef, "alert": m.Alert, "created_at": m.CreatedAt,
	}
	if m.RelatesTo != nil {
		view["relates_to"] = m.RelatesTo
	}
	return view
}

type sendRequest struct {
	RelatesTo                    *requestRelation `json:"relates_to"`
	Kind, Body, Session, Project string
	To                           []string
	Subject                      *string
}

func sendWarnings(body json.RawMessage, _ any) []contract.Code {
	var request sendRequest
	if json.Unmarshal(body, &request) == nil && request.Kind == "blocked" {
		return []contract.Code{contract.WarnKindSynonym}
	}
	return nil
}

func (s *Service) send(c *op.Call) (contract.Result, error) {
	var request sendRequest
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	caller, ok, err := s.deps.Members.Session(c.Tx, c.Principal.SessionID)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok || request.Session != c.Principal.SessionID || request.Project != caller.Project {
		return contract.Result{}, contract.Refuse(contract.CodeNotMember).WithData(data{"reason": "membership_changed"})
	}
	if err := s.requireStanding(c); err != nil {
		return contract.Result{}, err
	}
	if request.RelatesTo != nil {
		return s.sendRelated(c, caller, request)
	}

	kind := request.Kind
	switch {
	case kind == "blocked":
		kind = "blocker"
	case !slices.Contains(sendKinds, kind):
		command := ""
		switch kind {
		case "request":
			command = "agent-bus work assign"
		case "reply", "response":
			command = "agent-bus message reply"
		}
		return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(data{
			"pointer": "/kind", "reason": "kind_not_allowed", "valid_kinds": sendKinds,
		}).WithCommand(command)
	}
	var recipients []string
	for i, address := range request.To {
		resolved, err := s.resolveRecipients(c.Tx, caller, address, fmt.Sprintf("/to/%d", i))
		if err != nil {
			return contract.Result{}, err
		}
		recipients = append(recipients, resolved...)
	}
	result, err := s.publishDiscussion(c, "message.send", core.NewMessage{
		Project: caller.Project, Kind: kind, Sender: sessionSender(caller),
		To: request.To, Recipients: recipients, Subject: request.Subject, Body: request.Body,
	})
	if err == nil {
		result.Warnings = sendWarnings(c.Body, nil)
	}
	return result, err
}

func (s *Service) resolveRecipients(tx *storage.Tx, caller core.SessionView, address, pointer string) ([]string, error) {
	unknown := contract.Refuse(contract.CodeRecipientUnknown).WithData(data{"pointer": pointer})
	if role, isRole := strings.CutPrefix(address, "role:"); isRole {
		if role == "operator" {
			return nil, contract.Refuse(contract.CodeChoiceRequired).WithData(data{
				"pointer": pointer, "choices": []data{{
					"number": 1, "label": "Ask the operator directly; the bus has no verified route to a human in slice 1",
					"command": nil, "approver": "operator",
				}},
			})
		}
		_, ok, err := s.deps.Policy.Role(tx, caller.Project, role)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, unknown
		}
		live, err := s.deps.Members.LiveInRole(tx, caller.Project, role)
		if err != nil {
			return nil, err
		}
		resolved := slices.DeleteFunc(slices.Clone(live), func(id string) bool { return id == caller.ID })
		if len(resolved) == 0 {
			return nil, contract.Refuse(contract.CodeRoleVacant)
		}
		slices.Sort(resolved)
		return resolved, nil
	}
	if address == caller.ID {
		return nil, contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": pointer, "reason": "self_address"})
	}
	recipient, ok, err := s.deps.Members.Session(tx, address)
	if err != nil {
		return nil, err
	}
	if !ok || recipient.Project != caller.Project || recipient.State == "left" || recipient.State == "retired" {
		return nil, unknown
	}
	return []string{address}, nil
}

func (s *Service) reply(c *op.Call) (contract.Result, error) {
	var request struct {
		ReplyTo string `json:"reply_to"`
		Body    string `json:"body"`
	}
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	if err := s.requireStanding(c); err != nil {
		return contract.Result{}, err
	}
	target, ok, err := s.loadMessageByID(c.Tx, request.ReplyTo)
	if err != nil {
		return contract.Result{}, err
	}
	invalid := contract.Refuse(contract.CodeReplyTargetInvalid)
	if !ok || !slices.Contains(target.Recipients, c.Principal.SessionID) || target.Kind == "alert" {
		return contract.Result{}, invalid
	}
	if target.Kind == "request" {
		return contract.Result{}, invalid.WithCommand("agent-bus work finish")
	}
	if target.Sender.Session == "" {
		return contract.Result{}, invalid
	}
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	to := []string{target.Sender.Session}
	return s.publishDiscussion(c, "message.reply", core.NewMessage{
		Project: target.Conversation, Kind: "reply", Sender: sessionSender(caller),
		To: to, Recipients: to, Body: request.Body, ReplyTo: &request.ReplyTo,
	})
}

func (s *Service) caller(c *op.Call) (core.SessionView, error) {
	session, ok, err := s.deps.Members.Session(c.Tx, c.Principal.SessionID)
	if err == nil && !ok {
		err = errors.New("authorized messaging session missing")
	}
	return session, err
}

func sessionSender(session core.SessionView) core.MessageSender {
	return core.MessageSender{Kind: "session", Agent: session.Agent, Session: session.ID, Role: session.Role}
}

func (s *Service) publishDiscussion(c *op.Call, operation string, m core.NewMessage, relation ...*requestRelation) (contract.Result, error) {
	digest, err := contract.IntentSHA256(operation, c.Body)
	if err != nil {
		return contract.Result{}, err
	}
	m.IntentSHA256 = &digest
	published, err := s.publish(c.Tx, m, relation...)
	if err != nil {
		return contract.Result{}, err
	}
	message, ok, err := s.loadMessage(c.Tx, published.Sequence)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok {
		return contract.Result{}, errors.New("published message missing")
	}
	deliveries := make([]map[string]string, 0, len(published.Deliveries))
	for _, d := range published.Deliveries {
		deliveries = append(deliveries, map[string]string{"id": d.ID, "recipient": d.Recipient})
	}
	return contract.Result{Code: contract.CodeOK, Data: data{"message": messageView(message), "deliveries": deliveries}}, nil
}

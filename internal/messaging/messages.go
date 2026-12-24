package messaging

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance/admission"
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

	programIDShape           = contract.PatternedString(`^[a-z0-9][a-z0-9-]{0,63}$`)
	messageToEntryShape      = contract.PatternedString(`^(s-[0-9a-z]{26}|[a-z][a-z0-9-]{0,47}:[a-z][a-z0-9-]{0,47}|program:[a-z0-9][a-z0-9-]{0,63})$`)
	messageConversationShape = contract.PatternedString(`^([a-z][a-z0-9-]{0,47}|program:[a-z0-9][a-z0-9-]{0,63})$`)
	programAddressRoles      = []string{"lead", "worker"}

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
	commitmentIDShape = contract.PatternedString(`^cm-[0-9a-z]{26}$`)
	// The signal object of an external_signal alert, as common.schema.json has it:
	// a deadline at urgent only, an expiry at notice and urgent only, and a lead
	// step at urgent only.
	alertSignalShape = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
		contract.RequiredMember("type", enum("power")),
		contract.RequiredMember("level", enum(core.SignalNotice, core.SignalUrgent, core.SignalClear, core.SignalUnknown)),
		contract.RequiredMember("raised_at", timeShape), optional("deadline", timeShape), optional("expires_at", timeShape), optional("acknowledge_by", timeShape),
	}, Check: func(o *contract.Object) *contract.Refusal {
		level, _ := o.Get("level")
		urgent, timed := level == core.SignalUrgent, level == core.SignalUrgent || level == core.SignalNotice
		if o.Has("deadline") != urgent || o.Has("expires_at") != timed || o.Has("acknowledge_by") && !urgent {
			return contract.Refuse(contract.CodeRequestInvalid)
		}
		return nil
	}}
	alertShape = sessionAwayChecked(contract.RequiredMember("rule", enum("not_begun", "delivery_stalled", "handover_uncertain", "inactive", "assignee_gone",
		core.RuleCommitmentQuiet, core.RuleCommitmentUnresponsive, core.RuleCommitmentAbandoned, core.RuleLeadAbsent, "session_away", core.RuleExternalSignal)),
		optional("delivery", deliveryIDShape), contract.RequiredMember("request", nullable(messageIDShape)), contract.RequiredMember("episode", sequenceShape),
		optional("commitment", commitmentIDShape), optional("project", slugShape), optional("owner_unreachable", boolShape),
		optional("recipient_role", enum("owner", "lead")), optional("command", boundedText(1, 300)), optional("cause", enum("no_progress", "away_limit")),
		// session_away (D109): the session and its detail as captured at the lapse.
		optional("session", sessionIDShape), optional("away", object(contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape),
			contract.RequiredMember("seat", nullable(slugShape)), contract.RequiredMember("since", timeShape), contract.RequiredMember("held_until", timeShape))),
		optional("signal", alertSignalShape))
	relationShape = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
		optional("request", messageIDShape), optional("commitment", commitmentIDShape)}, Check: contract.ExactlyOne("request", "commitment")}
	messageStoreShape = record(contract.RequiredMember("sequence", sequenceShape), contract.RequiredMember("conversation", messageConversationShape),
		contract.RequiredMember("kind", kindShape), contract.RequiredMember("sender", senderShape), contract.RequiredMember("to", array(messageToEntryShape)),
		contract.RequiredMember("recipients", array(sessionIDShape)), contract.RequiredMember("subject", nullable(subjectShape)), contract.RequiredMember("body", bodyShape),
		contract.RequiredMember("reply_to", nullable(messageIDShape)), contract.RequiredMember("outcome", nullable(enum("completed", "failed", "cancelled"))),
		contract.RequiredMember("work_ref", nullable(textShape)), contract.RequiredMember("alert", nullable(alertShape)), contract.RequiredMember("intent_sha256", nullable(hashShape)), optional("relates_to", relationShape))
	obligationStoreShape = record(contract.RequiredMember("request", messageIDShape), contract.RequiredMember("assignee", sessionIDShape),
		contract.RequiredMember("requester", sessionIDShape), contract.RequiredMember("state", enum("open", "completed", "failed", "cancelled")),
		contract.RequiredMember("delivery", deliveryIDShape), contract.RequiredMember("cancel_requested", boolShape), contract.RequiredMember("reply", nullable(messageIDShape)), optional("cancel_requested_by", sessionIDShape), optional("cancel_requested_at", timeShape), optional("cancel_reason", boundedText(1, 2000)))

	sendKinds        = []string{"question", "progress", "blocker"}
	programSendKinds = []string{"question", "blocker", "note", "proposal", "decision"}
	sendShape        = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		contract.RequiredMember("kind", enum(append(slices.Clone(kindShape.Enum), "blocked", "response")...)),
		optional("to", &contract.Shape{Kind: contract.Array, Items: messageToEntryShape, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 32}),
		optional("program", programIDShape), optional("relates_to", relationShape), optional("subject", subjectShape), contract.RequiredMember("body", bodyShape),
		contract.RequiredMember("session", sessionIDShape), contract.RequiredMember("project", slugShape),
	}, Check: checkSendAddresses}
	replyShape = versioned(contract.RequiredMember("reply_to", messageIDShape), contract.RequiredMember("body", bodyShape))
)

func checkSendAddresses(obj *contract.Object) *contract.Refusal {
	program := obj.Has("program")
	raw, present := obj.Get("to")
	if obj.Has("relates_to") {
		if program {
			return contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/relates_to", "reason": "program_address"})
		}
		if !present {
			return nil
		}
	}
	if !present {
		if program {
			return nil
		}
		return contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/to", "reason": "missing"})
	}
	seen := make(map[string]bool)
	for i, entry := range raw.([]any) {
		address := entry.(string)
		project, role, qualified := strings.Cut(address, ":")
		reason := ""
		if program {
			switch {
			case project == "role":
				reason = "qualified_role_required"
			case qualified && (project == "program" || !slices.Contains(programAddressRoles, role)):
				reason = "format"
			}
		} else {
			switch {
			case project == "program":
				reason = "program_address"
			case !addressShape.Pattern.MatchString(address):
				reason = "format"
			case seen[address]:
				reason = "duplicate_item"
			}
			seen[address] = true
		}
		if reason != "" {
			return contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": fmt.Sprintf("/to/%d", i), "reason": reason})
		}
	}
	return nil
}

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
		{Name: "message.send", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, Grant: "send", OK: 201, Shape: sendShape, Handle: s.send, Explain: s.explainSend, Warnings: sendWarnings, Scope: s.sendRetryScope, Replay: s.replayDiscussion},
		{Name: "message.reply", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, Grant: "respond", OK: 201, Shape: replyShape, Handle: s.reply, Scope: s.replyRetryScope, Replay: s.replayDiscussion},
		{Name: "message.read", Method: "GET", Bearers: op.Session, Owner: "messaging", Policy: readPolicy, OK: 200, Shape: readShape, Handle: s.read, Wait: readWait},
		{Name: "message.ack", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, OK: 200, Shape: ackShape, Handle: s.ack, Replay: s.replayAck},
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
	case core.RuleCommitmentQuiet:
		subject, body = "Commitment quiet", "A commitment has had no progress within its window. Its owner should send progress, a question or a blocker tagged to it."
	case core.RuleCommitmentUnresponsive:
		subject, body = "Commitment unresponsive", "A commitment has had no progress since its owner and lead were told it was quiet. An operator step was recorded."
		if event.OwnerUnreachable { // Fixed texts per recorded fact; never prose built from state.
			body = "A commitment has had no progress since its lead was told it was quiet; its owner had no live session to tell. An operator step was recorded."
		}
	case core.RuleCommitmentAbandoned:
		subject, body = "Commitment abandoned", "A commitment has had no progress past its abandonment limit. Proposal: decide whether to reassign or withdraw it; only its owner can keep it. The bus will not reassign it."
		if event.Cause == "away_limit" {
			body = "A commitment has been held by a pause or by waits past its away limit. Proposal: decide whether to reassign or withdraw it; only its owner can keep it. The bus will not reassign it."
		}
	case core.RuleLeadAbsent:
		subject, body = "Lead absent", "The project had no live lead past the lead-absence limit while work was waiting. An operator step was recorded."
	case "session_away":
		// Past tense: the note can be read after the session has returned. The
		// command is rendered for the lead that receives it and sits alone on
		// the last line (D109).
		lead, ok, err := s.deps.Members.Session(tx, to)
		if err != nil || !ok || event.Away == nil {
			return "", errors.Join(err, errors.New("away note lacks its subject or its recipient"))
		}
		seat := "none"
		if event.Away.Seat != nil {
			seat = *event.Away.Seat
		}
		subject = "Session away"
		body = fmt.Sprintf("Session %s (%s, seat %s) went away at %s; its claims are held until %s.\n%s",
			event.Session, event.Away.Role, seat, event.Away.Since, event.Away.HeldUntil, core.AwayStatusCommand(event.Away.Project, lead.ConversationRef, event.Session))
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

// PublishSignal publishes one external_signal alert to several sessions of a
// project and returns the message with each delivery. The wording is fixed by
// the level, by whether the reader is a lead whose lead step is running
// (AcknowledgeBy is set), and by passOn: a lead whose seats the bus did not
// tell must pass the end of the episode on. `to` lists every recipient, in
// role then session-id order, so each is woken. The caller's change stamps
// the message, and a repeat publishes again: the caller prevents repeats.
func (s *Service) PublishSignal(tx *storage.Tx, project string, recipients []string, event core.AlertEvent, passOn bool) (core.Published, error) {
	if event.Rule != core.RuleExternalSignal || event.Signal == nil || len(recipients) == 0 {
		return core.Published{}, errors.New("a signal message needs the external_signal rule, its signal and a recipient")
	}
	var body string
	switch signal := event.Signal; signal.Level {
	case core.SignalNotice:
		body = "Mains power is out on the bus host. Avoid starting long or risky work until this clears."
	case core.SignalUrgent:
		body = "The bus host expects to lose power at " + signal.Deadline + ". Reach a safe stop before then: push your work, record its state and release your claims. If your lead directs you, follow the lead."
		if signal.AcknowledgeBy != "" {
			body = "The bus host expects to lose power at " + signal.Deadline + ". Direct your seats to a safe stop before then: push work, record its state and release claims. Acknowledge this message once you are directing them. If you haven't by " + signal.AcknowledgeBy + ", the bus tells them itself."
		}
	case core.SignalClear:
		body = "Mains power is back on the bus host. Normal work can resume."
	case core.SignalUnknown:
		body = "The last power signal has expired and nothing newer has arrived. The state of the power is unknown."
	default:
		return core.Published{}, fmt.Errorf("unsupported signal level %q", signal.Level)
	}
	if passOn && (event.Signal.Level == core.SignalClear || event.Signal.Level == core.SignalUnknown) {
		body += " Tell any seats you stopped."
	}
	roles := make(map[string]string, len(recipients))
	for _, id := range recipients {
		session, ok, err := s.deps.Members.Session(tx, id)
		if err != nil || !ok {
			return core.Published{}, errors.Join(err, fmt.Errorf("signal recipient %s is not a session", id))
		}
		roles[id] = session.Role
	}
	to := slices.Sorted(maps.Keys(roles))
	slices.SortStableFunc(to, func(a, b string) int { return strings.Compare(roles[a], roles[b]) })
	subject := "Power signal: " + event.Signal.Level
	return s.publish(tx, core.NewMessage{
		Project: project, Kind: "alert", Sender: core.MessageSender{Kind: "system", Component: "manager"},
		To: to, Recipients: to, Subject: &subject, Body: body, Alert: &event,
	})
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
	RelatesTo                             *requestRelation `json:"relates_to"`
	Kind, Body, Session, Project, Program string
	To                                    []string
	Subject                               *string
}

func sendWarnings(body json.RawMessage, _ any) []contract.Warning {
	var request sendRequest
	if json.Unmarshal(body, &request) == nil && (request.Kind == "blocked" || request.Program != "" && request.Kind == "progress") {
		return []contract.Warning{{Code: contract.WarnKindSynonym}}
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
	to, recipients := request.To, []string(nil)
	if request.RelatesTo != nil {
		if !slices.Contains(sendKinds, request.Kind) {
			return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/relates_to", "reason": "kind"})
		}
		if request.RelatesTo.Request != "" {
			return s.sendRelated(c, caller, request)
		}
		if to, recipients, err = s.tagCommitment(c, caller, request); err != nil {
			return contract.Result{}, err
		}
	}

	conversation, validKinds, kind := caller.Project, sendKinds, request.Kind
	var program ProgramPolicy
	if request.Program != "" {
		program, err = s.access(c, request.Program)
		if err != nil {
			return contract.Result{}, err
		}
		conversation, validKinds = "program:"+request.Program, programSendKinds
		if kind == "progress" {
			kind = "note"
		}
	}
	if kind == "blocked" {
		kind = "blocker"
	}
	if !slices.Contains(validKinds, kind) {
		assignee := ""
		if kind == "request" && request.Program == "" && len(request.To) == 1 {
			assignee = s.visibleAssignee(c.Tx, caller, request.To[0])
		}
		return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(data{
			"pointer": "/kind", "reason": "kind_not_allowed", "valid_kinds": validKinds,
		}).WithCommand(wrongKindCommand(kind, caller.ConversationRef, assignee))
	}
	if request.Program != "" && request.To == nil {
		recipients, err = s.programSnapshot(c, program)
		if err != nil {
			return contract.Result{}, err
		}
	} else {
		for i, address := range request.To {
			pointer := fmt.Sprintf("/to/%d", i)
			var resolved []string
			if request.Program != "" {
				resolved, err = s.resolveProgramRecipients(c, program, address, pointer)
			} else {
				resolved, err = s.resolveRecipients(c.Tx, caller, address, pointer)
			}
			if err != nil {
				return contract.Result{}, err
			}
			recipients = append(recipients, resolved...)
		}
	}
	result, err := s.publishDiscussion(c, "message.send", core.NewMessage{
		Project: conversation, Kind: kind, Sender: sessionSender(caller),
		To: to, Recipients: recipients, Subject: request.Subject, Body: request.Body,
	}, request.RelatesTo)
	if err == nil {
		result.Warnings = sendWarnings(c.Body, nil)
		if request.RelatesTo != nil { // Only a commitment tag reaches here, and tagCommitment recorded its progress.
			result.Data.(data)["progress_recorded_for"] = data{"commitment": request.RelatesTo.Commitment}
		}
	}
	return result, err
}

// wrongKindCommand is the command for a kind that message send never carries.
func wrongKindCommand(kind, conversation, assignee string) string {
	switch kind {
	case "request":
		return contract.AssignWorkCommand(conversation, assignee)
	case "reply", "response":
		return contract.ReplyCommand(conversation)
	}
	return ""
}

// visibleAssignee returns address when it is a session that work assign would
// accept from this caller, and "" otherwise, so that an unknown session looks
// the same as a hidden one. A failed read also gives "": the lookup only
// improves a hint, and an error here would tell a hidden session whose record
// can't be read from an unknown one.
func (s *Service) visibleAssignee(tx *storage.Tx, caller core.SessionView, address string) string {
	if address == caller.ID || !sessionIDShape.Pattern.MatchString(address) {
		return ""
	}
	assignee, found, err := s.deps.Members.Session(tx, address)
	if err != nil || !found || assignee.Project != caller.Project || !liveSession(assignee) {
		return ""
	}
	return address
}

// explainSend names the command for a project send that addressed a program
// (D111). The decoder raises that refusal before the caller is known. It only
// reads. With relates_to there is no command: a program send would show the
// related message to the whole program.
func (s *Service) explainSend(c *op.Call, refusal *contract.Refusal) error {
	refused, _ := refusal.Data.(data)
	pointer, _ := refused["pointer"].(string)
	if refused["reason"] != "program_address" || !strings.HasPrefix(pointer, "/to/") {
		return nil
	}
	var request sendRequest
	if err := json.Unmarshal(c.Body, &request); err != nil || request.RelatesTo != nil {
		return err
	}
	caller, err := s.caller(c)
	if err != nil {
		return err
	}
	if !slices.Contains(append([]string{"progress", "blocked"}, programSendKinds...), request.Kind) {
		refusal.Command = wrongKindCommand(request.Kind, caller.ConversationRef, "")
		return nil
	}
	// The refused entry is the first program address; an earlier fault would have been refused instead.
	for _, address := range request.To {
		if program, found := strings.CutPrefix(address, "program:"); found {
			refusal.Command = contract.ProgramSendCommand(caller.ConversationRef, program, request.Kind)
			break
		}
	}
	return nil
}

func (s *Service) resolveProgramRecipients(c *op.Call, p ProgramPolicy, address, pointer string) ([]string, error) {
	unknown := contract.Refuse(contract.CodeRecipientUnknown).WithData(data{"pointer": pointer})
	project, role, qualified := strings.Cut(address, ":")
	if !qualified {
		if address == c.Principal.SessionID {
			return nil, contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": pointer, "reason": "self_address"})
		}
		ok, err := s.admitted(c.Tx, address, p, c.Now)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, unknown
		}
		return []string{address}, nil
	}
	if !admission.Admits(p.Projects, p.RoleFilter, project, role) {
		return nil, unknown
	}
	_, known, err := s.deps.Policy.Role(c.Tx, project, role)
	if err != nil {
		return nil, err
	}
	if !known {
		return nil, unknown
	}
	live, err := s.deps.Members.LiveInRole(c.Tx, project, role)
	if err != nil {
		return nil, err
	}
	resolved, err := s.admittedProgramRecipients(c, p, live)
	if err == nil && len(resolved) == 0 {
		err = contract.Refuse(contract.CodeRoleVacant).WithData(data{"pointer": pointer})
	}
	return resolved, err
}

func (s *Service) programSnapshot(c *op.Call, p ProgramPolicy) ([]string, error) {
	var candidates []string
	for _, project := range p.Projects {
		live, err := s.deps.Members.LiveInProject(c.Tx, project)
		if err != nil {
			return nil, err
		}
		candidates = append(candidates, live...)
	}
	return s.admittedProgramRecipients(c, p, candidates)
}

func (s *Service) admittedProgramRecipients(c *op.Call, p ProgramPolicy, candidates []string) ([]string, error) {
	var recipients []string
	for _, id := range candidates {
		if id == c.Principal.SessionID {
			continue
		}
		ok, err := s.admitted(c.Tx, id, p, c.Now)
		if err != nil {
			return nil, err
		}
		if ok {
			recipients = append(recipients, id)
		}
	}
	slices.Sort(recipients)
	return recipients, nil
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
	target, ok, err := s.loadMessageByID(c.Tx, request.ReplyTo)
	if err != nil {
		return contract.Result{}, err
	}
	invalid := contract.Refuse(contract.CodeReplyTargetInvalid)
	if !ok {
		return contract.Result{}, invalid
	}
	if program, isProgram := programOf(target.Conversation); isProgram {
		if err := s.checkProgramReplyTarget(c, program, target); err != nil {
			return contract.Result{}, err
		}
	} else {
		if !slices.Contains(target.Recipients, c.Principal.SessionID) || target.Kind == "alert" {
			return contract.Result{}, invalid
		}
		if target.Kind == "request" {
			caller, err := s.caller(c)
			if err != nil {
				return contract.Result{}, err
			}
			return contract.Result{}, invalid.WithCommand(contract.FinishWorkCommand(caller.ConversationRef, target.ID))
		}
		if target.Sender.Session == "" {
			return contract.Result{}, invalid
		}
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

func (s *Service) checkProgramReplyTarget(c *op.Call, program string, target messageRecord) error {
	invalid := contract.Refuse(contract.CodeReplyTargetInvalid)
	p, caller, err := s.admittedCaller(c, program)
	if err != nil {
		var refusal *contract.Refusal
		if errors.As(err, &refusal) {
			return invalid
		}
		return err
	}
	author := target.Sender.Session
	if target.Kind == "alert" || target.Kind == "instruction_changed" || author == "" || author == c.Principal.SessionID {
		return invalid
	}
	ok, err := s.admitted(c.Tx, author, p, c.Now)
	if err != nil {
		return err
	}
	if !ok {
		return invalid
	}
	// Only a valid target exposes the caller's own stale acknowledgement (AD-5).
	return s.requireProgramAcknowledgement(c, p, caller)
}

func (s *Service) sendRetryScope(c *op.Call) ([]any, error) {
	var request sendRequest
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return nil, err
	}
	return discussionRetryScope(c, request.Program), nil
}

func (s *Service) replyRetryScope(c *op.Call) ([]any, error) {
	var request struct {
		ReplyTo string `json:"reply_to"`
	}
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return nil, err
	}
	parent, _, err := s.loadMessageByID(c.Tx, request.ReplyTo)
	if program, isProgram := programOf(parent.Conversation); isProgram {
		return discussionRetryScope(c, program), err
	}
	return discussionRetryScope(c, ""), err
}

func discussionRetryScope(c *op.Call, program string) []any {
	if program != "" {
		return []any{"session", c.Principal.SessionID, "program", program}
	}
	return []any{"session", c.Principal.SessionID}
}

func (s *Service) replayDiscussion(c *op.Call, saved contract.Result) (contract.Result, error) {
	var receipt struct {
		Message struct{ Conversation string }
	}
	raw, err := json.Marshal(saved.Data)
	if err != nil {
		return contract.Result{}, err
	}
	if err := json.Unmarshal(raw, &receipt); err != nil {
		return contract.Result{}, err
	}
	if program, isProgram := programOf(receipt.Message.Conversation); isProgram {
		if _, err := s.access(c, program); err != nil {
			return contract.Result{}, err
		}
	}
	return saved, nil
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

// sessionAwayChecked builds the alert event with the session_away and
// external_signal branches of events/alert.schema.json. session_away carries
// session and away, and external_signal carries signal; each has a null
// request and no delivery, commitment, project or owner_unreachable. No other
// rule carries session, away or signal, and the delivery rules require delivery.
var deliveryRules = []any{core.RuleDeliveryStalled, core.RuleHandoverUncertain, core.RuleNotBegun, core.RuleInactive, core.RuleAssigneeGone}

func sessionAwayChecked(members ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Members: members, Check: func(o *contract.Object) *contract.Refusal {
		rule, _ := o.Get("rule")
		request, _ := o.Get("request")
		away, signal := o.Has("session") && o.Has("away"), o.Has("signal")
		alone := request == nil && !(o.Has("delivery") || o.Has("commitment") || o.Has("project") || o.Has("owner_unreachable") ||
			o.Has("recipient_role") || o.Has("command") || o.Has("cause"))
		if rule == "session_away" && away && !signal && alone || rule == core.RuleExternalSignal && signal && !o.Has("session") && !o.Has("away") && alone ||
			rule != "session_away" && rule != core.RuleExternalSignal && !o.Has("session") && !o.Has("away") && !signal && (o.Has("delivery") || !slices.Contains(deliveryRules, rule)) {
			return nil
		}
		return contract.Refuse(contract.CodeRequestInvalid)
	}}
}

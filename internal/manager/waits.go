package manager

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Wait caps (FR-010). These are admin settings, kept as code defaults until
// the agent-bus#252 admin config file exists; nothing in this mission sets them.
const (
	waitMaxSeconds         = 86400
	waitOperatorMaxSeconds = 259200 // A wait on an operator decision.
	waitRenewals           = 1      // Per subject and awaited event.
)

const waitsFamily = "waits"

type waitSubject struct {
	Commitment string `json:"commitment,omitempty"`
	Request    string `json:"request,omitempty"`
	Delivery   string `json:"delivery,omitempty"`
}

type declareRequest struct {
	Project  string           `json:"project"`
	Subject  waitSubject      `json:"subject"`
	Awaited  core.WaitAwaited `json:"awaited"`
	Reason   string           `json:"reason"`
	Deadline string           `json:"deadline"`
}

type waitChangeRequest struct {
	Project     string `json:"project"`
	ID          string `json:"id"`
	Deadline    string `json:"deadline"`
	DecisionRef string `json:"decision_ref"`
	Reason      string `json:"reason"`
}

type waitEnd struct {
	At          string `json:"at"`
	By          string `json:"by"`
	EventRef    string `json:"event_ref,omitempty"`
	DecisionRef string `json:"decision_ref,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// PutRecord adds the storage envelope. The public view contains only these fields.
type waitRecord struct {
	declareRequest
	ID         string   `json:"id"`
	DeclaredBy any      `json:"declared_by"`
	DeclaredAt string   `json:"declared_at"`
	SpellStart string   `json:"spell_start"`
	Renewals   int      `json:"renewals"`
	State      string   `json:"state"`
	End        *waitEnd `json:"end"`
}

// Shape length bounds count Unicode characters. Wait text also has a byte limit.
func waitTextBytes(names ...string) func(*contract.Object) *contract.Refusal {
	return func(obj *contract.Object) *contract.Refusal {
		for _, name := range names {
			value, _ := obj.Get(name)
			if s, ok := value.(string); ok && len(s) > 512 {
				return refuseMember(obj.Pointer(name), "format")
			}
		}
		return nil
	}
}

var (
	waitID           = contract.PatternedString(`^wt-[0-9a-z]{26}$`)
	waitKind         = enum("operator", "commitment", "obligation", "external")
	waitText         = text(1, 512)
	waitSubjectShape = object(optional("commitment", commitmentID), optional("request", messageID),
		optional("delivery", contract.PatternedString(`^d-[0-9a-z]{26}$`)))
	waitAwaitedShape = object(contract.RequiredMember("kind", waitKind), contract.RequiredMember("ref", waitText))
	waitSessionShape = object(contract.RequiredMember("role", slug), optional("seat", slug))
	declareShape     = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		contract.RequiredMember("project", slug), contract.RequiredMember("subject", waitSubjectShape),
		contract.RequiredMember("awaited", waitAwaitedShape), contract.RequiredMember("reason", waitText),
		contract.RequiredMember("deadline", &contract.Shape{Kind: contract.String})}, Check: waitTextBytes("reason")}
)

func init() {
	waitSubjectShape.Check = func(obj *contract.Object) *contract.Refusal {
		if refusal := contract.ExactlyOne("commitment", "request")(obj); refusal != nil {
			return refusal
		}
		if obj.Has("commitment") && obj.Has("delivery") {
			return refuseMember(obj.Pointer("delivery"), "not_allowed")
		}
		return nil
	}
	waitAwaitedShape.Check = waitTextBytes("ref")
}

func waitFamilies() []storage.Family {
	req := contract.RequiredMember
	end := nullable(object(req("at", alertTime), req("by", slug), optional("event_ref", waitText),
		optional("decision_ref", waitText), optional("reason", waitText)))
	end.Check = waitTextBytes("event_ref", "decision_ref", "reason")
	storedSubject := *waitSubjectShape
	storedSubject.Check = func(obj *contract.Object) *contract.Refusal {
		if obj.Has("request") && !obj.Has("delivery") {
			return refuseMember(obj.Pointer("delivery"), "missing")
		}
		return waitSubjectShape.Check(obj)
	}
	shape := storage.RecordShape(waitID,
		req("project", slug), req("subject", &storedSubject), req("awaited", waitAwaitedShape), req("reason", waitText),
		req("declared_by", &contract.Shape{}), req("declared_at", alertTime), req("deadline", alertTime),
		req("renewals", zeroOrMore), req("spell_start", alertTime), req("state", enum("open", "met", "cleared", "expired", "failed")), req("end", end))
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		by, _ := obj.Get("declared_by")
		if by != operatorActor {
			raw, _ := contract.Canonical(by)
			if _, refusal := contract.Decode(raw, waitSessionShape); refusal != nil {
				return refuseMember(obj.Pointer("declared_by"), "format")
			}
		}
		return waitTextBytes("reason")(obj)
	}
	return []storage.Family{{Name: "manager/" + waitsFamily, Kind: storage.Record, Additive: true, Shape: shape}}
}

func (s *Service) waitOps() []op.Op {
	req := contract.RequiredMember
	change := func(fields ...contract.Member) *contract.Shape {
		return &contract.Shape{Kind: contract.ObjectKind, Version: true,
			Members: append([]contract.Member{req("project", slug)}, fields...)}
	}
	clearShape := change(req("id", waitID), optional("reason", waitText), optional("decision_ref", waitText))
	clearShape.Check = waitTextBytes("reason", "decision_ref")
	reportShape := change(req("ref", waitText))
	reportShape.Check = waitTextBytes("ref")
	return []op.Op{
		{Name: "wait.declare", Method: "POST", Bearers: op.Session | op.Operator, Owner: "manager", Policy: writePolicy, OK: 201,
			Shape: declareShape, Handle: s.declareWait, Replay: s.replayDeclare, Project: s.staleWarning},
		{Name: "wait.renew", Method: "POST", Bearers: op.Session | op.Operator, Owner: "manager", Policy: writePolicy, OK: 200,
			Shape: change(req("id", waitID), req("deadline", &contract.Shape{Kind: contract.String})), Handle: s.renewWait, Replay: s.replayWaitChange, Project: s.staleWarning},
		{Name: "wait.clear", Method: "POST", Bearers: op.Session | op.Operator, Owner: "manager", Policy: writePolicy, OK: 200,
			Shape: clearShape, Handle: s.clearWait, Replay: s.replayWaitChange, Project: s.staleWarning},
		{Name: "event.report", Method: "POST", Bearers: op.Session, Owner: "manager", Policy: writePolicy, OK: 200,
			Shape: reportShape, Handle: s.reportEvent, Replay: s.replayReport, Project: s.staleWarning},
		{Name: "wait.list", Method: "GET", Bearers: op.Session | op.Operator, Owner: "manager", Policy: readPolicy, OK: 200,
			PureRead: true, Shape: object(optional("project", slug), optional("state", enum("open", "all")), optional("kind", waitKind)), Handle: s.listWaits},
	}
}

// The pipeline checks live membership before dispatch. Only the operator may
// omit project on a list; its empty scope means all projects.
func (s *Service) waitCaller(c *op.Call, project string) (core.SessionView, error) {
	if c.Principal.Kind == op.Operator {
		if project != "" {
			_, err := s.operatorProject(c, project)
			return core.SessionView{Project: project}, err
		}
		return core.SessionView{}, nil
	}
	caller, found, err := s.deps.Members.Session(c.Tx, c.Principal.SessionID)
	if err == nil && !found {
		err = contract.Refuse(contract.CodeNotMember)
	}
	if err == nil && project != "" && project != caller.Project {
		err = contract.Refuse(contract.CodeNotFound)
	}
	return caller, err
}

// waitScope is the caller's own scope in a returned command (D111): a
// session's conversation, since a bare command selects the operator's credential.
func waitScope(caller core.SessionView) string {
	if caller.ID == "" {
		return " --project " + caller.Project
	}
	return " --conversation " + caller.ConversationRef
}

// Use only the authorized scope when directing a caller to their work.
func waitReadStep(caller core.SessionView, err error, commitment bool) error {
	refusal, ok := errors.AsType[*contract.Refusal](err)
	if !ok {
		return err
	}
	switch {
	case commitment:
		return refusal.WithCommand("agent-bus commitment read" + waitScope(caller))
	case caller.ID != "":
		return refusal.WithCommand("agent-bus work read" + waitScope(caller) + " --view assigned")
	}
	return err
}

func (s *Service) requestInProject(tx *storage.Tx, project, request string) error {
	found, err := s.deps.Work.RequestInProject(tx, project, request)
	if err == nil && !found {
		err = contract.Refuse(contract.CodeNotFound)
	}
	return err
}

// Returns the pause start, when present, for a new wait joining a hold. A
// replay rechecks authority, which includes the lease on a request subject but
// not a commitment's state (D108 point 11).
func (s *Service) authorizeWaitSubject(c *op.Call, caller core.SessionView, subject *waitSubject, replay bool) (string, error) {
	if subject.Request != "" {
		if err := s.requestInProject(c.Tx, caller.Project, subject.Request); err != nil {
			return "", waitReadStep(caller, err, false)
		}
		delivery, leased, err := s.deps.Requests.Holder(c.Tx, subject.Request, caller.ID)
		if err == nil && !leased {
			err = contract.Refuse(contract.CodeStateConflict)
		}
		if err == nil && subject.Delivery != "" && delivery != subject.Delivery {
			err = contract.Refuse(contract.CodeNotFound)
		}
		subject.Delivery = delivery
		return "", waitReadStep(caller, err, false)
	}
	r, err := findCommitment(s.owned.In(c.Tx), caller.Project, subject.Commitment)
	if err == nil && !replay && r.State != "active" {
		err = contract.Refuse(contract.CodeStateConflict)
	}
	if err == nil && caller.ID != "" {
		err = s.waitOwnerOrLead(c, caller, r)
	}
	if err != nil {
		return "", waitReadStep(caller, err, true)
	}
	if r.Pause != nil {
		return r.Pause.Since, nil
	}
	return "", nil
}

func (s *Service) waitOwnerOrLead(c *op.Call, caller core.SessionView, r commitmentRecord) error {
	if ownedBy(r, caller.Role, caller.Seat) {
		return nil
	}
	lead, err := s.deps.Members.CurrentLead(c.Tx, caller.ID, caller.Project, c.Now)
	if err == nil && !lead {
		return contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "owner"})
	}
	return err
}

// authorizeDeclare also returns, as ended, the refusal for an awaited
// commitment or request that has already ended: the wait could only expire and
// report a stall that is not one. Only a fresh declaration comes here: a replay
// never looks at the awaited event. Its command reads the ended record where
// the caller can see it, or else the subject the caller holds.
func (s *Service) authorizeDeclare(c *op.Call, request *declareRequest) (caller core.SessionView, pause string, ended, err error) {
	if caller, err = s.waitCaller(c, request.Project); err != nil {
		return caller, "", nil, err
	}
	if pause, err = s.authorizeWaitSubject(c, caller, &request.Subject, false); err != nil {
		return caller, "", nil, err
	}
	read := func(commitment string) error {
		return contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus commitment read" + waitScope(caller) + " --commitment " + commitment)
	}
	switch request.Awaited.Kind {
	case "commitment":
		var awaited commitmentRecord
		if !commitmentID.Pattern.MatchString(request.Awaited.Ref) {
			err = contract.Refuse(contract.CodeNotFound)
		} else {
			awaited, err = findCommitment(s.owned.In(c.Tx), caller.Project, request.Awaited.Ref)
		}
		if err = waitReadStep(caller, err, true); err == nil && awaited.State != "active" {
			ended = read(awaited.ID)
		}
	case "obligation":
		if err = waitReadStep(caller, s.requestInProject(c.Tx, caller.Project, request.Awaited.Ref), false); err != nil {
			break
		}
		done, view, err := s.deps.Work.RequestEnded(c.Tx, request.Awaited.Ref, caller.ID)
		switch {
		case err != nil || !done:
			return caller, pause, nil, err
		case view != "":
			ended = contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus work read" + waitScope(caller) + " --view " + view)
		case request.Subject.Commitment != "":
			ended = read(request.Subject.Commitment)
		default:
			ended = waitReadStep(caller, contract.Refuse(contract.CodeStateConflict), false)
		}
	}
	return caller, pause, ended, err
}

// capped applies the session cap; the operator, and a handoff to it, have none.
func waitDeadline(c *op.Call, kind, requested string, capped bool) (string, error) {
	deadline, err := time.Parse(time.RFC3339Nano, requested)
	if err != nil {
		return "", refuseMember("/deadline", "format")
	}
	seconds := waitMaxSeconds
	if kind == "operator" {
		seconds = waitOperatorMaxSeconds
	}
	latest := c.Now.Add(time.Duration(seconds) * time.Second)
	if !deadline.Truncate(time.Millisecond).After(c.Now) || capped && deadline.After(latest) {
		return "", contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]string{
			"pointer": "/deadline", "reason": "deadline_too_far", "latest_deadline": contract.FormatTime(latest),
		})
	}
	return contract.FormatTime(deadline), nil
}

// waitBudget reads the session renewal budget shared by every wait, open or
// ended, with w's project, subject and awaited event: whether it is spent, the
// latest deadline given to any of them, and the open one with the latest.
func (s *Service) waitBudget(tx *storage.Tx, w waitRecord) (spent bool, latest, open string, err error) {
	sum, held := 0, ""
	err = s.scanWaits(tx, w.Project, func(other waitRecord) {
		if other.Subject != w.Subject || other.Awaited != w.Awaited {
			return
		}
		sum, latest = sum+other.Renewals, max(latest, other.Deadline)
		if other.State == "open" && other.Deadline > held {
			open, held = other.ID, other.Deadline
		}
	})
	return sum >= waitRenewals, latest, open, err
}

// renewalLimit hands an extension to the operator, so its command names the
// operator's credential by design. Without an open wait there is none to renew.
func renewalLimit(project, wait, deadline string) *contract.Refusal {
	refusal := contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"reason": "renewal_limit", "capability": "operator"})
	if wait != "" {
		refusal.WithCommand("agent-bus wait renew --project " + project + " --wait " + wait + " --deadline " + deadline)
	}
	return refusal
}

func (s *Service) declareWait(c *op.Call) (contract.Result, error) {
	var request declareRequest
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	caller, pause, ended, err := s.authorizeDeclare(c, &request)
	if err == nil {
		err = ended
	}
	if err != nil {
		return contract.Result{}, err
	}
	// Format and future first: a spent budget hands the deadline asked for to
	// the operator before the session cap can refuse it.
	member := c.Principal.Kind != op.Operator
	if request.Deadline, err = waitDeadline(c, request.Awaited.Kind, request.Deadline, false); err != nil {
		return contract.Result{}, err
	}
	now := contract.FormatTime(c.Now)
	r := waitRecord{declareRequest: request, DeclaredAt: now, SpellStart: now, State: "open", DeclaredBy: operatorActor}
	// The renewal budget binds a session's declaration too: one that holds the
	// subject past the latest deadline already given for this event is a renewal.
	if member {
		spent, latest, open, err := s.waitBudget(c.Tx, r)
		if later := latest != "" && request.Deadline > latest; err == nil && later {
			if r.Renewals = 1; spent {
				err = renewalLimit(request.Project, open, request.Deadline)
			}
		}
		if err == nil {
			_, err = waitDeadline(c, request.Awaited.Kind, request.Deadline, true)
		}
		if err != nil {
			return contract.Result{}, err
		}
	}
	if caller.ID != "" {
		r.DeclaredBy = struct {
			Role string  `json:"role"`
			Seat *string `json:"seat,omitempty"`
		}{caller.Role, caller.Seat}
	}
	if pause != "" {
		r.SpellStart = pause
	}
	if r.Subject.Commitment != "" {
		err := s.scanWaits(c.Tx, r.Project, func(other waitRecord) {
			if other.State == "open" && other.Subject.Commitment == r.Subject.Commitment {
				r.SpellStart = min(r.SpellStart, other.SpellStart)
			}
		})
		if err != nil {
			return contract.Result{}, err
		}
	}
	id, err := contract.NewID('m')
	if err != nil {
		return contract.Result{}, err
	}
	r.ID = "wt-" + id[2:]
	err = s.asOperator(c, func() error { return s.saveWait(c.Tx, &r) })
	if err == nil && r.Subject.Request != "" {
		err = s.deps.Requests.Suspend(c.Tx, r.Subject.Delivery)
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"wait": r}}, err
}

func (s *Service) replayDeclare(c *op.Call, saved contract.Result) (contract.Result, error) {
	var request declareRequest
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	caller, err := s.waitCaller(c, request.Project)
	if err == nil {
		_, err = s.authorizeWaitSubject(c, caller, &request.Subject, true)
	}
	return saved, err
}

// staleWarning adds the D99 reminder to a stale session's wait or commitment write, fresh or replayed (D97).
func (s *Service) staleWarning(c *op.Call, result contract.Result) (contract.Result, error) {
	if c.Principal.Kind == op.Operator {
		return result, nil
	}
	stale, err := s.deps.AcknowledgementStale(c.Tx, c.Principal.SessionID)
	for _, command := range stale {
		result.Warnings = append(result.Warnings, contract.Warning{Code: contract.WarnAcknowledgementStale, Command: command})
	}
	return result, err
}

func (s *Service) scanWaits(tx *storage.Tx, project string, visit func(waitRecord)) error {
	var prefix []any
	if project != "" {
		prefix = []any{project}
	}
	return s.owned.In(tx).Scan(waitsFamily, prefix, func(_ []any, raw []byte) error {
		var r waitRecord
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		visit(r)
		return nil
	})
}

func (s *Service) listWaits(c *op.Call) (contract.Result, error) {
	caller, err := s.waitCaller(c, c.Query["project"])
	if err != nil {
		return contract.Result{}, err
	}
	items, err := s.matchingWaits(c.Tx, caller.Project, func(r waitRecord) bool {
		return (c.Query["state"] == "all" || r.State == "open") && (c.Query["kind"] == "" || c.Query["kind"] == r.Awaited.Kind)
	})
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"items": items}, Scope: &contract.Scope{Project: caller.Project, Session: caller.ID}}, err
}

func (s *Service) matchingWaits(tx *storage.Tx, project string, matches func(waitRecord) bool) ([]waitRecord, error) {
	items := []waitRecord{}
	err := s.scanWaits(tx, project, func(r waitRecord) {
		if matches(r) {
			items = append(items, r)
		}
	})
	slices.SortFunc(items, func(a, b waitRecord) int {
		return cmp.Or(cmp.Compare(a.DeclaredAt, b.DeclaredAt), cmp.Compare(a.ID, b.ID))
	})
	return items, err
}

// OpenWaits scans one project only: work.read calls it for each open row.
func (s *Service) OpenWaits(tx *storage.Tx, project, delivery string) ([]core.WaitSummary, error) {
	waits, err := s.matchingWaits(tx, project, func(r waitRecord) bool { return r.State == "open" && r.Subject.Delivery == delivery })
	items := make([]core.WaitSummary, 0, len(waits))
	for _, r := range waits {
		items = append(items, core.WaitSummary{ID: r.ID, Awaited: r.Awaited, Deadline: r.Deadline, Renewals: r.Renewals})
	}
	return items, err
}

func (s *Service) Held(tx *storage.Tx, project, delivery string) (bool, error) {
	waits, err := s.OpenWaits(tx, project, delivery)
	return len(waits) != 0, err
}

func (s *Service) saveWait(tx *storage.Tx, w *waitRecord) error {
	return s.owned.In(tx).PutRecord(waitsFamily, []any{w.Project, w.ID}, w)
}

// endWait is the one place a wait leaves open. A commitment subject then
// follows the ladder's hold-end table, a request subject requestHoldEnded.
func (s *Service) endWait(tx *storage.Tx, w *waitRecord, state string, end waitEnd) error {
	end.At = contract.FormatTime(tx.Now())
	w.State, w.End = state, &end
	if err := s.saveWait(tx, w); err != nil {
		return err
	}
	if w.Subject.Commitment != "" {
		return s.holdEnded(tx, *w)
	}
	return s.requestHoldEnded(tx, *w)
}

// requestHoldEnded applies a request wait's end to the delivery's inactive
// rule, only while the request is open and leased to the declarer (to anyone,
// for an operator's wait). Met is progress whatever else holds. Any other end
// acts only when no other open wait holds the delivery: cleared restarts the
// window, expired or failed raises the alert, at the deadline for an expiry:
// the instant the sweep publishes. C-002: no work changes.
func (s *Service) requestHoldEnded(tx *storage.Tx, w waitRecord) error {
	delivery := w.Subject.Delivery
	seat, role, leased, err := s.deps.Requests.Leased(tx, delivery)
	if err != nil || !leased {
		return err
	}
	if by, session := w.DeclaredBy.(map[string]any); session { // The operator is stored as a string.
		if declared, seated := by["seat"]; seated && declared != seat || !seated && by["role"] != role {
			return nil
		}
	}
	at := tx.Now()
	if w.State == "met" {
		return s.deps.Requests.Resume(tx, delivery, at, true)
	}
	if held, err := s.Held(tx, w.Project, delivery); err != nil || held {
		return err
	}
	switch w.State {
	case "cleared":
		return s.deps.Requests.Resume(tx, delivery, at, false)
	case "expired":
		if at, err = contract.ParseTime(w.Deadline); err != nil {
			return err
		}
	}
	return s.deps.Requests.Raise(tx, delivery, at)
}

func waitActor(caller core.SessionView) string {
	if caller.ID == "" {
		return operatorActor
	}
	if caller.Seat != nil {
		return *caller.Seat
	}
	return caller.Role
}

func (s *Service) authorizeWaitChange(c *op.Call, request *waitChangeRequest) (waitRecord, core.SessionView, error) {
	var w waitRecord
	if err := json.Unmarshal(c.Body, request); err != nil {
		return w, core.SessionView{}, err
	}
	caller, err := s.waitCaller(c, request.Project)
	if err != nil {
		return w, caller, err
	}
	raw, found, err := s.owned.In(c.Tx).Get(waitsFamily, []any{caller.Project, request.ID})
	if err == nil && !found {
		err = contract.Refuse(contract.CodeNotFound)
	}
	if err == nil {
		err = json.Unmarshal(raw, &w)
	}
	if err != nil || c.Principal.Kind == op.Operator {
		return w, caller, err
	}
	if request.DecisionRef != "" {
		return w, caller, contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "operator"})
	}
	declarer, _ := w.DeclaredBy.(map[string]any)
	if caller.Seat != nil && declarer["seat"] == *caller.Seat {
		// A join seat is the agent's name and adds no authority (D135).
		if named, err := s.deps.Members.JoinSeat(c.Tx, *caller.Seat); err != nil || !named {
			return w, caller, err
		}
	}
	if w.Subject.Request != "" {
		delivery, leased, err := s.deps.Requests.Holder(c.Tx, w.Subject.Request, caller.ID)
		if err == nil && (!leased || delivery != w.Subject.Delivery) {
			err = contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "owner"})
		}
		return w, caller, err
	}
	commitment, err := findCommitment(s.owned.In(c.Tx), caller.Project, w.Subject.Commitment)
	if err == nil {
		err = s.waitOwnerOrLead(c, caller, commitment)
	}
	return w, caller, err
}

// Recheck authority, not the mutation preconditions that the original call consumed.
func (s *Service) replayWaitChange(c *op.Call, saved contract.Result) (contract.Result, error) {
	_, _, err := s.authorizeWaitChange(c, &waitChangeRequest{})
	return saved, err
}

// An ended wait cannot change; its history is in the caller's own list.
func (s *Service) openWaitForChange(c *op.Call, request *waitChangeRequest) (waitRecord, core.SessionView, error) {
	w, caller, err := s.authorizeWaitChange(c, request)
	if err == nil && w.State != "open" {
		err = contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus wait list" + waitScope(caller) + " --state all")
	}
	return w, caller, err
}

func (s *Service) renewWait(c *op.Call) (contract.Result, error) {
	var request waitChangeRequest
	w, caller, err := s.openWaitForChange(c, &request)
	if err != nil {
		return contract.Result{}, err
	}
	member, spent := c.Principal.Kind != op.Operator, false
	if member {
		// A malformed or past deadline is refused with no command. A session
		// renewal that does not extend then returns the wait as it is: nothing
		// is charged and the stored wait is unchanged (D108 point 10).
		asked, err := waitDeadline(c, w.Awaited.Kind, request.Deadline, false)
		if err != nil || asked <= w.Deadline {
			return contract.Result{Code: contract.CodeOK, Data: map[string]any{"wait": w}}, err
		}
		if spent, _, _, err = s.waitBudget(c.Tx, w); err != nil {
			return contract.Result{}, err
		}
	}
	// A spent budget goes to the operator with the deadline asked for, which no
	// cap limits. With budget left, a deadline past the cap names the exact
	// renewal the caller may still make (D111).
	w.Deadline, err = waitDeadline(c, w.Awaited.Kind, request.Deadline, member && !spent)
	if refusal, ok := errors.AsType[*contract.Refusal](err); ok && member && !spent {
		if data, _ := refusal.Data.(map[string]string); data["reason"] == "deadline_too_far" {
			refusal.WithCommand("agent-bus wait renew" + waitScope(caller) + " --wait " + w.ID + " --deadline " + data["latest_deadline"])
		}
	}
	if err == nil && spent {
		err = renewalLimit(w.Project, w.ID, w.Deadline)
	}
	if err != nil {
		return contract.Result{}, err
	}
	if member {
		w.Renewals++
	}
	err = s.asOperator(c, func() error { return s.saveWait(c.Tx, &w) })
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"wait": w}}, err
}

func (s *Service) clearWait(c *op.Call) (contract.Result, error) {
	var request waitChangeRequest
	w, caller, err := s.openWaitForChange(c, &request)
	if err != nil {
		return contract.Result{}, err
	}
	state := "cleared"
	if request.DecisionRef != "" {
		if w.Awaited.Kind != "operator" {
			return contract.Result{}, refuseMember("/decision_ref", "not_allowed")
		}
		state = "met"
	}
	end := waitEnd{By: waitActor(caller), Reason: request.Reason, DecisionRef: request.DecisionRef}
	err = s.asOperator(c, func() error { return s.endWait(c.Tx, &w, state, end) })
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"wait": w}}, err
}

func (s *Service) authorizeReport(c *op.Call) (core.SessionView, string, error) {
	var request struct{ Project, Ref string }
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return core.SessionView{}, "", err
	}
	caller, err := s.waitCaller(c, request.Project)
	return caller, request.Ref, err
}

func (s *Service) replayReport(c *op.Call, saved contract.Result) (contract.Result, error) {
	_, _, err := s.authorizeReport(c)
	return saved, err
}

func (s *Service) reportEvent(c *op.Call) (contract.Result, error) {
	caller, ref, err := s.authorizeReport(c)
	if err != nil {
		return contract.Result{}, err
	}
	waits, err := s.matchingWaits(c.Tx, caller.Project, func(w waitRecord) bool {
		return w.State == "open" && w.Awaited.Kind == "external" && w.Awaited.Ref == ref
	})
	if err != nil {
		return contract.Result{}, err
	}
	met := make([]string, 0, len(waits))
	for _, w := range waits {
		if err := s.endWait(c.Tx, &w, "met", waitEnd{By: waitActor(caller), EventRef: ref}); err != nil {
			return contract.Result{}, err
		}
		met = append(met, w.ID)
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"ref": ref, "met": met}}, nil
}

// A subject's own wait clears even when it was awaiting the very same subject.
func (s *Service) endRelatedWaits(tx *storage.Tx, project string, subject waitSubject, event core.WaitAwaited, met bool) error {
	waits, err := s.matchingWaits(tx, project, func(w waitRecord) bool {
		return w.State == "open" && (w.Subject == subject || w.Awaited == event)
	})
	if err != nil {
		return err
	}
	for _, w := range waits {
		if project == "" {
			// Closed supplies a globally unique request id. Verify the matching wait's project.
			found, err := s.deps.Work.RequestInProject(tx, w.Project, subject.Request)
			if err != nil {
				return err
			}
			if !found {
				continue
			}
		}
		state := "failed"
		if w.Subject == subject {
			state = "cleared"
		} else if met {
			state = "met"
		}
		if err := s.endWait(tx, &w, state, waitEnd{By: "rule"}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Closed(tx *storage.Tx, request, delivery, outcome string) error {
	return s.endRelatedWaits(tx, "", waitSubject{Request: request, Delivery: delivery},
		core.WaitAwaited{Kind: "obligation", Ref: request}, outcome == "completed")
}

// Released clears a delivery's waits. It is no longer leased, so nothing else changes.
func (s *Service) Released(tx *storage.Tx, delivery string) error {
	waits, err := s.matchingWaits(tx, "", func(w waitRecord) bool { return w.State == "open" && w.Subject.Delivery == delivery })
	for _, w := range waits {
		if err == nil {
			err = s.endWait(tx, &w, "cleared", waitEnd{By: "rule"})
		}
	}
	return err
}

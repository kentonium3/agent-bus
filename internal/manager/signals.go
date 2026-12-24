package manager

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// External signals: a producer reports the level of a signal type and the bus
// tells sessions in fixed wording. A signal is data: it changes no work,
// lease, stall, wait or commitment. Every change to a signal goes through
// applySignal, and every rule about levels and recipients is in
// reconcileSignal, so reports and timed rules cannot disagree.
const (
	signalSettle     = 120 * time.Second // a drop is sent once it has held this long
	signalSeatTime   = 300 * time.Second // the seats are told at least this long before the deadline
	signalPromised   = 600               // seconds of warning an urgent report should leave
	signalMaterial   = 60 * time.Second  // an urgent deadline this much earlier is sent again
	signalNoticeLife = 4 * time.Hour     // notice expires this long after the newest report
	signalUrgentLife = 15 * time.Minute  // urgent expires this long after its deadline
	signalMaxAge     = 120 * time.Second // a report observed longer ago is out of date
	signalMaxAhead   = 60 * time.Second  // and so is one observed further ahead
)

// A level is up from another when it ranks higher. unknown is the bus's own:
// a report rises from it to notice or urgent and drops from it to clear.
var signalRank = map[string]int{core.SignalClear: 0, core.SignalUnknown: 1, core.SignalNotice: 2, core.SignalUrgent: 3}

// signalEvent is what happened to a signal: a report when rule is empty, with
// its level, observed time and (urgent only) deadline; else the timed rule
// that fell due, with the time it was due at, or signalArrived with the lead
// that arrived and its project.
type signalEvent struct {
	rule, level      string
	observed, at     time.Time
	deadline         *time.Time
	project, session string
}

// signalMembers is a project as a decision sees it: its live lead (empty with
// none), its live and away sessions, and its gone ones, which the policy
// never adds and which still hear what they were told of. acked is whether
// the delivery last sent to its lead is acknowledged, read for a lead step.
type signalMembers struct {
	project, lead  string
	sessions, gone []string
	acked          bool
}

// signalWorld is everything a decision reads besides the record and the time.
type signalWorld struct {
	notice, urgent core.SignalPolicy
	projects       []signalMembers // by project
}

// signalSend is the messages of one project: one to its lead, with ackBy when
// its lead step is running and passOn when it must pass the end on, and one
// to its other sessions. Either may be absent.
type signalSend struct {
	project, lead, ackBy string
	seats                []string
	passOn               bool
}

// The shape guarantees the format of every stored time.
func signalTime(value string) time.Time { at, _ := contract.ParseTime(value); return at }

// reconcileSignal decides what an event at now does to a signal: it returns
// the record to save and the messages to send with the record's level. It
// reads no store, so each rule of "Applying a report" and "Sending a level"
// is here once. The caller records each delivery with tell.
func reconcileSignal(r signalRecord, now time.Time, event signalEvent, world signalWorld) (signalRecord, []signalSend) {
	r.Projects = append([]signalProject{}, r.Projects...)
	rise, send, again := signalRank[event.level]-signalRank[r.Level], "", false
	settle := func(level, due string) { r.Settling = &signalSettling{Level: level, DueAt: due} }
	switch {
	case event.rule == core.RuleSignalSettled && r.Settling != nil:
		send, r.Settling = r.Settling.Level, nil
		if signalRank[r.Reported] < signalRank[send] { // lower still: one level at a time
			settle(r.Reported, contract.FormatTime(now.Add(signalSettle)))
		}
	case event.rule == core.RuleSignalExpired && r.ExpiresAt != nil:
		send = core.SignalUnknown
	case event.rule == core.RuleSignalLeadStep:
		return r, r.endLeadSteps(now, event.at, world)
	case event.rule == signalArrived:
		return r, r.leadArrived(now, event, world)
	case event.rule != "":
		return r, nil
	default:
		r.Reported, r.ObservedAt = event.level, contract.FormatTime(event.observed)
		switch {
		case rise > 0: // up: at once, and a new episode from clear or unknown
			send, r.Settling = event.level, nil
			if signalRank[r.Level] < signalRank[core.SignalNotice] {
				r.Episode, r.RaisedAt, r.ShortWarning = r.Episode+1, contract.FormatTime(now), false
			}
			r.ShortWarning = r.ShortWarning || event.deadline != nil && event.deadline.Sub(event.observed) < signalPromised*time.Second
		case rise == 0: // the same level: sent again only for a materially earlier deadline
			r.Settling = nil
			if again = r.SentDeadline != nil && !event.deadline.After(signalTime(*r.SentDeadline).Add(-signalMaterial)); again {
				send = event.level
			}
		case r.Settling == nil: // down: it has to hold before it is sent
			settle(event.level, contract.FormatTime(now.Add(signalSettle)))
		case signalRank[event.level] > signalRank[r.Settling.Level]:
			settle(event.level, r.Settling.DueAt)
		}
		if send == "" && rise != 0 {
			return r, nil
		}
	}
	if send != "" {
		r.Level = send
	}
	// The deadline and expiry of the level now in force.
	r.Deadline, r.ExpiresAt = nil, nil
	switch r.Level {
	case core.SignalUrgent:
		r.Deadline, r.ExpiresAt = new(contract.FormatTime(*event.deadline)), new(contract.FormatTime(event.deadline.Add(signalUrgentLife)))
	case core.SignalNotice:
		r.ExpiresAt = new(contract.FormatTime(signalTime(r.ObservedAt).Add(signalNoticeLife)))
	}
	if send == "" { // not sent: an earlier deadline still shortens a running lead step
		for i, p := range r.Projects {
			if limit := event.deadline; limit != nil && p.LeadStepEnds != nil && limit.Add(-signalSeatTime).Before(signalTime(*p.LeadStepEnds)) {
				r.Projects[i].LeadStepEnds = new(contract.FormatTime(limit.Add(-signalSeatTime)))
			}
		}
		return r, nil
	}
	r.SentDeadline = r.Deadline
	for i := range r.Projects { // a lower level and unknown leave no lead step pending
		if send != core.SignalUrgent {
			r.Projects[i].LeadStepEnds = nil
		}
	}
	raised, policy := send == core.SignalNotice || send == core.SignalUrgent, world.urgent
	if send == core.SignalNotice {
		policy = world.notice
	}
	var sends []signalSend
	for _, m := range world.projects {
		i, found := r.project(m.project)
		if !found {
			if !raised {
				continue
			}
			r.Projects = slices.Insert(r.Projects, i, signalProject{Project: m.project, Stage: stageWaitingLead, Told: []signalTold{}})
		}
		p, out := &r.Projects[i], signalSend{project: m.project}
		var to []string // everyone already told who has not left or retired
		for _, told := range p.Told {
			if slices.Contains(m.sessions, told.Session) || slices.Contains(m.gone, told.Session) {
				to = append(to, told.Session)
			}
		}
		if raised { // and whoever the policy adds
			var adds []string
			if out.lead = m.lead; p.place(policy, m.lead, now, event.deadline, again) {
				adds = m.sessions
			} else if p.Stage == stageLeadTold {
				adds = []string{m.lead}
			}
			for _, session := range adds {
				if !slices.Contains(to, session) {
					to = append(to, session)
				}
			}
			if p.Stage == stageLeadTold && p.LeadStepEnds != nil {
				out.ackBy = *p.LeadStepEnds
			}
		} else if p.Lead != nil { // the end goes to the lead last told as one
			out.lead, out.passOn = p.Lead.Session, p.Stage != stageSeatsTold
		}
		if at := slices.Index(to, out.lead); at >= 0 {
			to = slices.Delete(to, at, at+1)
		} else {
			out.lead, out.ackBy, out.passOn = "", "", false
		}
		if out.seats = to; out.lead != "" || len(to) > 0 {
			sends = append(sends, out)
		}
	}
	if send == core.SignalClear {
		r.Projects = []signalProject{}
	}
	return r, sends
}

// place applies a level's policy to the project for a send at now and reports
// whether every session is told. A project at seats_told stays there. A
// repeat of urgent keeps the directing lead while that lead is live and never moves a
// running lead step later; any other send restarts the stage from the policy.
func (p *signalProject) place(policy core.SignalPolicy, lead string, now time.Time, deadline *time.Time, again bool) bool {
	stepped, ends := policy.Deliver == core.DeliverLeadsThenSeats, now.Add(time.Duration(policy.LeadStepSeconds)*time.Second)
	if deadline != nil && deadline.Add(-signalSeatTime).Before(ends) {
		ends = deadline.Add(-signalSeatTime)
	}
	if again && p.LeadStepEnds != nil && signalTime(*p.LeadStepEnds).Before(ends) {
		ends = signalTime(*p.LeadStepEnds)
	}
	switch {
	case again && p.Stage == stageLeadDirecting && p.Lead != nil && lead == p.Lead.Session:
	case p.Stage == stageSeatsTold || policy.Deliver == core.DeliverAll || stepped && (lead == "" || !ends.After(now)):
		p.Stage, p.LeadStepEnds = stageSeatsTold, nil
	case lead == "":
		p.Stage, p.LeadStepEnds = stageWaitingLead, nil
	case stepped:
		p.Stage, p.LeadStepEnds = stageLeadTold, new(contract.FormatTime(ends))
	default:
		p.Stage, p.LeadStepEnds = stageLeadTold, nil
	}
	return p.Stage == stageSeatsTold
}

func (r *signalRecord) project(name string) (int, bool) {
	return slices.BinarySearchFunc(r.Projects, name, func(p signalProject, name string) int { return strings.Compare(p.Project, name) })
}

// tell records a session's latest delivery of the episode, and the lead's
// when it was sent as the lead. A project emptied by clear records nothing.
func (r *signalRecord) tell(project, session, delivery string, lead bool) {
	i, found := r.project(project)
	if !found {
		return
	}
	p, entry := &r.Projects[i], signalTold{Session: session, Delivery: delivery}
	if at := slices.IndexFunc(p.Told, func(told signalTold) bool { return told.Session == session }); at >= 0 {
		p.Told[at] = entry
	} else {
		p.Told = append(p.Told, entry)
	}
	if lead {
		p.Lead = &entry
	}
}

// signalView is the signal in an emit answer.
type signalView struct {
	Type      string          `json:"type"`
	Level     string          `json:"level"`
	Reported  string          `json:"reported"`
	Episode   uint64          `json:"episode"`
	Deadline  *string         `json:"deadline"`
	ExpiresAt *string         `json:"expires_at"`
	Settling  *signalSettling `json:"settling"`
}

func (r signalRecord) view() signalView {
	return signalView{r.Type, r.Level, r.Reported, r.Episode, r.Deadline, r.ExpiresAt, r.Settling}
}

func signalRefusal(code contract.Code, reason string) *contract.Refusal {
	return contract.Refuse(code).WithData(map[string]string{"reason": reason})
}

// signalWorld reads who is in each project now and the type's policy.
func (s *Service) signalWorld(tx *storage.Tx, signalType string, now time.Time) (signalWorld, error) {
	var world signalWorld
	world.notice, _ = s.deps.Policy.SignalPolicy(signalType, core.SignalNotice)
	world.urgent, _ = s.deps.Policy.SignalPolicy(signalType, core.SignalUrgent)
	sessions, err := s.deps.Members.Present(tx, now)
	slices.SortStableFunc(sessions, func(a, b core.SessionView) int { return strings.Compare(a.Project, b.Project) })
	for _, session := range sessions {
		n := len(world.projects)
		if n == 0 || world.projects[n-1].project != session.Project {
			lead, live, leadErr := s.deps.Leads.LiveLeadAt(tx, session.Project, now)
			if err = leadErr; err != nil {
				break
			}
			if !live {
				lead = ""
			}
			world.projects, n = append(world.projects, signalMembers{project: session.Project, lead: lead}), n+1
		}
		if m := &world.projects[n-1]; session.State == "gone" {
			m.gone = append(m.gone, session.ID)
		} else {
			m.sessions = append(m.sessions, session.ID)
		}
	}
	return world, err
}

// applySignal is the one way a signal changes. In the caller's transaction it
// reads the type's record (never reported: clear at episode 0), decides at
// now, publishes what the decision asks for and saves the record with each
// new delivery. A report out of order is refused. A type with no record and
// no episode writes nothing. sent reports whether a message went out.
func (s *Service) applySignal(tx *storage.Tx, signalType string, now time.Time, event signalEvent) (before, after signalRecord, sent bool, err error) {
	bucket := s.owned.In(tx)
	before = signalRecord{Level: core.SignalClear, Reported: core.SignalClear}
	raw, found, err := bucket.Get(signalsFamily, []any{signalType})
	if err == nil && found {
		err = json.Unmarshal(raw, &before)
	}
	before.ID, before.Type = signalType, signalType
	// A stored time later than the clock is ignored: a clock set back after a
	// reboot must not block a clear.
	if stored := signalTime(before.ObservedAt); err == nil && event.rule == "" && (event.observed.Before(now.Add(-signalMaxAge)) ||
		event.observed.After(now.Add(signalMaxAhead)) || found && !stored.After(now) && event.observed.Before(stored)) {
		err = signalRefusal(contract.CodeStateConflict, "out_of_date")
	}
	if err != nil || !found && event.rule != "" { // only a report opens a record
		return before, before, false, err
	}
	seen := now // a timed rule sees who was there when it fell due
	if !event.at.IsZero() {
		seen = event.at
	}
	world, err := s.signalWorld(tx, signalType, seen)
	if err == nil && event.rule == core.RuleSignalLeadStep {
		err = s.leadAcks(tx, before, &world)
	}
	if err != nil {
		return before, before, false, err
	}
	after, sends := reconcileSignal(before, now, event, world)
	signal := core.AlertSignal{Type: after.Type, Level: after.Level, RaisedAt: after.RaisedAt}
	if after.Deadline != nil {
		signal.Deadline = *after.Deadline
	}
	if after.ExpiresAt != nil {
		signal.ExpiresAt = *after.ExpiresAt
	}
	for _, send := range sends {
		for part, to := range [][]string{{send.lead}, send.seats} { // the lead's message, then the other sessions'
			if len(to) == 0 || to[0] == "" {
				continue
			}
			message := signal
			if part == 0 {
				message.AcknowledgeBy = send.ackBy
			}
			published, err := s.deps.Publisher.PublishSignal(tx, send.project, to,
				core.AlertEvent{Rule: core.RuleExternalSignal, Episode: after.Episode, Signal: &message}, part == 0 && send.passOn)
			if err != nil {
				return before, after, sent, err
			}
			for _, delivery := range published.Deliveries {
				after.tell(send.project, delivery.Recipient, delivery.ID, part == 0)
			}
			sent = true
		}
	}
	if after.Episode != 0 && (event.rule != signalArrived || sent) {
		err = bucket.PutRecord(signalsFamily, []any{signalType}, after)
	}
	return before, after, sent, err
}

var emitShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
	contract.RequiredMember("type", signalType), contract.RequiredMember("level", enum(core.SignalNotice, core.SignalUrgent, core.SignalClear)),
	contract.RequiredMember("observed_at", alertTime),
	optional("deadline_seconds", &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1, HasMax: true, Max: 3600}),
}, Check: func(o *contract.Object) *contract.Refusal { // a deadline with urgent, and only with urgent
	switch level, _ := o.Get("level"); {
	case level == core.SignalUrgent && !o.Has("deadline_seconds"):
		return refuseMember(o.Pointer("deadline_seconds"), "missing")
	case level != core.SignalUrgent && o.Has("deadline_seconds"):
		return refuseMember(o.Pointer("deadline_seconds"), "not_allowed")
	}
	return nil
}}

// signal.emit takes a producer credential from the controller's own host and
// no retry key: a repeat is the same type, level and observed time.
func (s *Service) signalOps() []op.Op {
	return []op.Op{{Name: "signal.emit", Method: "POST", Bearers: op.Producer, LocalOnly: true, Owner: "manager", Policy: readPolicy, OK: 200,
		Shape: emitShape, Handle: s.emitSignal}, s.signalStatusOp()}
}

// emitSignal applies a producer's report. It checks, in this order, that the
// type is on, that the credential was issued for it and (in applySignal) the
// report's order. The deadline counts from the observed time, so a retry
// cannot move it.
func (s *Service) emitSignal(c *op.Call) (contract.Result, error) {
	var request struct {
		Type, Level string
		ObservedAt  string `json:"observed_at"`
		Seconds     *int   `json:"deadline_seconds"`
	}
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	if _, on := s.deps.Policy.SignalPolicy(request.Type, request.Level); !on {
		return contract.Result{}, signalRefusal(contract.CodeNotFound, "type_not_configured")
	}
	if !c.Principal.MayReport(request.Type) {
		return contract.Result{}, signalRefusal(contract.CodeForbidden, "type_not_issued")
	}
	observed, err := contract.ParseTime(request.ObservedAt)
	if err != nil {
		return contract.Result{}, refuseMember("/observed_at", "format")
	}
	event := signalEvent{level: request.Level, observed: observed}
	if request.Seconds != nil {
		event.deadline = new(observed.Add(time.Duration(*request.Seconds) * time.Second))
	}
	before, after, sent, err := s.applySignal(c.Tx, request.Type, c.Now, event)
	if err != nil {
		return contract.Result{}, err
	}
	result := contract.Result{Code: contract.CodeOK, Data: map[string]any{"signal": after.view(), "effect": "none",
		"short_warning": request.Seconds != nil && *request.Seconds < signalPromised}}
	if reflect.DeepEqual(before.view(), after.view()) {
		result.Code = contract.CodeUnchanged
	}
	if data := result.Data.(map[string]any); sent {
		data["effect"] = "sent"
	} else if after.Settling != nil && before.Settling == nil {
		data["effect"] = "settling"
	}
	return result, nil
}

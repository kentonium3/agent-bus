package manager

import (
	"encoding/json"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// The timed rules of a signal, and a lead's arrival. The sweep finds what is
// due here and applies it through applySignal; the two decisions below are
// called by reconcileSignal alone.

// signalArrived is the event of a lead's arrival. It is not a sweep rule.
const signalArrived = "lead_arrived"

func (p signalProject) told(session string) bool {
	return slices.ContainsFunc(p.Told, func(told signalTold) bool { return told.Session == session })
}

// members is the project as the decision sees it: nobody, when every session
// of the project has left.
func (w signalWorld) members(project string) signalMembers {
	if i := slices.IndexFunc(w.projects, func(m signalMembers) bool { return m.project == project }); i >= 0 {
		return w.projects[i]
	}
	return signalMembers{}
}

// endLeadSteps ends each lead step due by at. A lead whose delivery is
// acknowledged and who was live then is directing its seats. Otherwise the
// project's live and away sessions that were not told are told now, unless
// the deadline has passed by now: then the step ends and nobody is told.
func (r *signalRecord) endLeadSteps(now, at time.Time, world signalWorld) []signalSend {
	var sends []signalSend
	for i := range r.Projects {
		p := &r.Projects[i]
		if p.LeadStepEnds == nil || signalTime(*p.LeadStepEnds).After(at) {
			continue
		}
		p.LeadStepEnds = nil
		m := world.members(p.Project)
		switch {
		case p.Lead != nil && m.acked && m.lead == p.Lead.Session:
			p.Stage = stageLeadDirecting
		case r.Deadline != nil && signalTime(*r.Deadline).After(now):
			p.Stage = stageSeatsTold
			if seats := slices.DeleteFunc(slices.Clone(m.sessions), p.told); len(seats) > 0 {
				sends = append(sends, signalSend{project: p.Project, seats: seats})
			}
		}
	}
	return sends
}

// leadArrived tells a lead that arrives during an episode the current level,
// once: it joins those told, so it hears the end as they do. waiting_lead
// and lead_directing become lead_told: a new lead has acknowledged nothing,
// so it does not inherit the old lead's direction. A running lead step keeps
// its end time and from now on reads this lead's delivery. With none running,
// an urgent whose deadline is ahead is placed by the current policy as any send
// is: under leads_then_seats the lead gets a step of its own, or with no time
// to spare the sessions not yet told are told with it. A step that starts
// while a drop is settling is held as any other.
func (r *signalRecord) leadArrived(now time.Time, event signalEvent, world signalWorld) []signalSend {
	i, found := r.project(event.project)
	if r.Level == core.SignalClear || found && r.Projects[i].told(event.session) {
		return nil
	}
	if !found {
		r.Projects = slices.Insert(r.Projects, i, signalProject{Project: event.project, Stage: stageWaitingLead, Told: []signalTold{}})
	}
	p, out := &r.Projects[i], signalSend{project: event.project, lead: event.session}
	stepped := r.Level == core.SignalUrgent && r.Deadline != nil && world.urgent.Deliver == core.DeliverLeadsThenSeats && p.LeadStepEnds == nil
	switch {
	case p.Stage == stageSeatsTold:
	case !stepped || !signalTime(*r.Deadline).After(now):
		p.Stage = stageLeadTold
	case p.place(world.urgent, event.session, now, new(signalTime(*r.Deadline)), false):
		told := func(session string) bool { return session == event.session || p.told(session) }
		out.seats = slices.DeleteFunc(slices.Clone(world.members(p.Project).sessions), told)
	}
	if out.passOn = r.Level == core.SignalUnknown && p.Stage != stageSeatsTold; p.LeadStepEnds != nil {
		out.ackBy = *p.LeadStepEnds
	}
	return []signalSend{out}
}

// leadAcks reads whether the delivery last sent to the lead of each project
// with a running lead step is acknowledged. Nothing hooks into the
// acknowledgement: the step reads it once, when it ends.
func (s *Service) leadAcks(tx *storage.Tx, r signalRecord, world *signalWorld) error {
	for i := range world.projects {
		m := &world.projects[i]
		if j, found := r.project(m.project); found && r.Projects[j].Lead != nil && r.Projects[j].LeadStepEnds != nil {
			state, err := s.deps.Publisher.DeliveryState(tx, r.Projects[j].Lead.Delivery)
			if err != nil {
				return err
			}
			m.acked = state.Consumption == "acknowledged"
		}
	}
	return nil
}

// dueSignals adds each signal's timed rules due by upTo. A lead step is not
// due while a drop is settling: the drop ends it, or it resumes with its old
// end time when the level comes back.
func (s *Service) dueSignals(tx *storage.Tx, upTo time.Time, due []core.Due) ([]core.Due, error) {
	err := s.owned.In(tx).Scan(signalsFamily, nil, func(_ []any, raw []byte) error {
		var r signalRecord
		err := json.Unmarshal(raw, &r)
		add := func(rule string, at *string) {
			if at == nil || signalTime(*at).After(upTo) {
				return
			}
			due = append(due, core.Due{Deadline: signalTime(*at), Rule: rule, Subject: r.Type, Owner: "manager"})
		}
		if add(core.RuleSignalExpired, r.ExpiresAt); r.Settling != nil {
			add(core.RuleSignalSettled, &r.Settling.DueAt)
			return err
		}
		for _, p := range r.Projects {
			add(core.RuleSignalLeadStep, p.LeadStepEnds)
		}
		return err
	})
	return due, err
}

// applySignalRule applies a timed rule that fell due. The decision takes the
// transaction's time as the current time, which after a stop is later than
// the rule's own. Each rule clears the time that made it due, so it always
// writes and never comes due twice.
func (s *Service) applySignalRule(tx *storage.Tx, due core.Due) error {
	return asRule(tx, due.Rule, func() error {
		_, _, _, err := s.applySignal(tx, due.Subject, tx.Now(), signalEvent{rule: due.Rule, at: due.Deadline})
		return err
	})
}

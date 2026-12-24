package manager

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func sid(n int) string { return fmt.Sprintf("s-%026d", n) }

// One project with a live lead (20) and two seats (23 and 26).
func oneProject() signalMembers {
	return signalMembers{project: "example", lead: sid(20), sessions: []string{sid(20), sid(23), sid(26)}}
}

// signalRig drives the decision with an injected time and keeps what each
// session was sent: the level, "+ack" for a lead whose lead step is running
// and "+pass" for a lead asked to pass the end on.
type signalRig struct {
	t     *testing.T
	r     signalRecord
	now   time.Time
	world signalWorld
	heard map[string][]string
	sent  int
}

func newSignalRig(t *testing.T, projects ...signalMembers) *signalRig {
	return &signalRig{t: t, now: testTime, heard: map[string][]string{},
		r: signalRecord{Level: core.SignalClear, Reported: core.SignalClear},
		world: signalWorld{notice: core.SignalPolicy{Deliver: core.DeliverLeads},
			urgent: core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 120}, projects: projects}}
}

// apply runs one event, records each delivery as the sender does and returns
// the number of messages.
func (g *signalRig) apply(event signalEvent) int {
	g.t.Helper()
	r, sends := reconcileSignal(g.r, g.now, event, g.world)
	messages := 0
	for _, send := range sends {
		if send.lead == "" && len(send.seats) == 0 {
			g.t.Fatalf("an empty send for %s", send.project)
		}
		if send.lead != "" {
			word := r.Level
			if send.ackBy != "" {
				word += "+ack"
			}
			if send.passOn {
				word += "+pass"
			}
			g.hear(&r, send.project, send.lead, word, true)
			messages++
		}
		for _, seat := range send.seats {
			g.hear(&r, send.project, seat, r.Level, false)
		}
		if len(send.seats) > 0 {
			messages++
		}
	}
	g.r, g.sent = r, g.sent+messages
	return messages
}

func (g *signalRig) hear(r *signalRecord, project, session, word string, lead bool) {
	g.heard[session] = append(g.heard[session], word)
	r.tell(project, session, fmt.Sprintf("d-%026d", len(g.heard[session])), lead)
}

// report sends a level observed now; an urgent report has its deadline that
// many seconds ahead.
func (g *signalRig) report(level string, seconds int) int {
	g.t.Helper()
	event := signalEvent{level: level, observed: g.now}
	if level == core.SignalUrgent {
		deadline := g.now.Add(time.Duration(seconds) * time.Second)
		event.deadline = &deadline
	}
	return g.apply(event)
}

func (g *signalRig) wait(seconds int) { g.now = g.now.Add(time.Duration(seconds) * time.Second) }

// settle moves the time to the settling due time and applies the timed rule.
func (g *signalRig) settle() int {
	g.t.Helper()
	if g.r.Settling == nil {
		g.t.Fatal("nothing is settling")
	}
	g.now = signalTime(g.r.Settling.DueAt)
	return g.apply(signalEvent{rule: core.RuleSignalSettled})
}

// heardBy states what every session was sent, in order. A session with an
// empty value, and every session not named, must have been sent nothing.
func (g *signalRig) heardBy(want map[string]string) {
	g.t.Helper()
	for session, words := range g.heard {
		if _, named := want[session]; !named {
			g.t.Errorf("%s was sent %v and is not expected to hear anything", session, words)
		}
	}
	for session, words := range want {
		if got := strings.Join(g.heard[session], " "); got != words {
			g.t.Errorf("%s was sent %q, want %q", session, got, words)
		}
	}
}

func (g *signalRig) project(name string) signalProject {
	g.t.Helper()
	for _, p := range g.r.Projects {
		if p.Project == name {
			return p
		}
	}
	g.t.Fatalf("no progress for project %s", name)
	return signalProject{}
}

func at(seconds int) string {
	return contract.FormatTime(testTime.Add(time.Duration(seconds) * time.Second))
}

func orNull(value *string) string {
	if value == nil {
		return "null"
	}
	return *value
}

// Risk (FR-005, FR-011, FR-012): a level is applied by the wrong rule, so a
// drop is sent at once, a rise waits, a repeat sends a second message, or
// settling forgets the highest level reported or moves its due time.
func TestSignalReportRules(t *testing.T) {
	g := newSignalRig(t, oneProject())
	for _, step := range []struct {
		name            string
		wait            int
		level           string
		seconds         int
		settle          bool
		level2, report  string
		settling        string
		episode         uint64
		messages        int
		deadline, sentD string
	}{
		{"clear with nothing open", 0, core.SignalClear, 0, false, "clear", "clear", "", 0, 0, "null", "null"},
		{"up from clear opens an episode", 0, core.SignalNotice, 0, false, "notice", "notice", "", 1, 1, "null", "null"},
		{"down starts settling", 10, core.SignalClear, 0, false, "notice", "clear", "clear " + at(130), 1, 0, "null", "null"},
		{"up cancels settling and is sent at once", 20, core.SignalUrgent, 900, false, "urgent", "urgent", "", 1, 1, at(930), at(930)},
		{"down from urgent", 10, core.SignalNotice, 0, false, "urgent", "notice", "notice " + at(160), 1, 0, at(930), at(930)},
		{"a lower report keeps the higher settling level and the due time", 10, core.SignalClear, 0, false, "urgent", "clear", "notice " + at(160), 1, 0, at(930), at(930)},
		{"the same level cancels settling; a later deadline is recorded, not sent", 10, core.SignalUrgent, 900, false, "urgent", "urgent", "", 1, 0, at(960), at(930)},
		{"down again", 10, core.SignalClear, 0, false, "urgent", "clear", "clear " + at(190), 1, 0, at(960), at(930)},
		{"a higher report raises the settling level and keeps the due time", 10, core.SignalNotice, 0, false, "urgent", "notice", "notice " + at(190), 1, 0, at(960), at(930)},
		{"the settling level is sent when due", 0, "", 0, true, "notice", "notice", "", 1, 1, "null", "null"},
		{"down to clear", 10, core.SignalClear, 0, false, "notice", "clear", "clear " + at(320), 1, 0, "null", "null"},
		{"clear is sent when due", 0, "", 0, true, "clear", "clear", "", 1, 1, "null", "null"},
		{"clear with nothing open, the record kept", 10, core.SignalClear, 0, false, "clear", "clear", "", 1, 0, "null", "null"},
		{"the next episode", 10, core.SignalNotice, 0, false, "notice", "notice", "", 2, 1, "null", "null"},
	} {
		g.wait(step.wait)
		var messages int
		if step.settle {
			messages = g.settle()
		} else {
			messages = g.report(step.level, step.seconds)
		}
		settling := ""
		if g.r.Settling != nil {
			settling = g.r.Settling.Level + " " + g.r.Settling.DueAt
		}
		if g.r.Level != step.level2 || g.r.Reported != step.report || settling != step.settling || g.r.Episode != step.episode ||
			messages != step.messages || orNull(g.r.Deadline) != step.deadline || orNull(g.r.SentDeadline) != step.sentD {
			t.Fatalf("%s: level %s, reported %s, settling %q, episode %d, %d messages, deadline %s, sent deadline %s", step.name,
				g.r.Level, g.r.Reported, settling, g.r.Episode, messages, orNull(g.r.Deadline), orNull(g.r.SentDeadline))
		}
		if !step.settle && g.r.ObservedAt != contract.FormatTime(g.now) {
			t.Fatalf("%s: observed_at = %s, want the report's time", step.name, g.r.ObservedAt)
		}
	}
	// The lead hears each level once per rise or settled drop, and is asked to
	// pass the clear on because the bus told no seat. The seats hear nothing:
	// no lead step ended in this sequence.
	g.heardBy(map[string]string{sid(20): "notice urgent+ack notice clear+pass notice", sid(23): "", sid(26): ""})
	if len(g.r.Projects) != 1 || g.r.RaisedAt != at(340) {
		t.Fatalf("the new episode: projects %+v, raised at %s", g.r.Projects, g.r.RaisedAt)
	}
}

// Risk (FR-012): a drop of two levels is sent as one step, or the lower level
// is lost once the first drop is sent.
func TestSignalSettlesOneLevelAtATime(t *testing.T) {
	g := newSignalRig(t, oneProject())
	g.world.urgent = core.SignalPolicy{Deliver: core.DeliverAll}
	g.report(core.SignalUrgent, 900)
	g.wait(5)
	g.report(core.SignalNotice, 0)
	g.wait(5)
	g.report(core.SignalClear, 0)
	if g.settle(); g.r.Level != core.SignalNotice || g.r.Settling == nil || *g.r.Settling != (signalSettling{core.SignalClear, at(245)}) ||
		g.r.Deadline != nil || g.r.SentDeadline != nil || orNull(g.r.ExpiresAt) != contract.FormatTime(testTime.Add(10*time.Second+4*time.Hour)) {
		t.Fatalf("after the first settling: %+v, settling %+v", g.r, g.r.Settling)
	}
	if g.settle(); g.r.Level != core.SignalClear || g.r.Settling != nil || g.r.ExpiresAt != nil || len(g.r.Projects) != 0 {
		t.Fatalf("after the second settling: %+v", g.r)
	}
	// Everyone was told urgent, so everyone hears both drops; the lead is not
	// asked to pass anything on because the bus told its seats.
	g.heardBy(map[string]string{sid(20): "urgent notice clear", sid(23): "urgent notice clear", sid(26): "urgent notice clear"})
}

// Risk (FR-014): a clear after the signal expired is sent at once or lost, or
// a new episode after expiry forgets who was told, so they never hear its end.
func TestSignalFromUnknown(t *testing.T) {
	expired := func() *signalRig {
		g := newSignalRig(t, oneProject())
		g.r = signalRecord{Episode: 3, Level: core.SignalUnknown, Reported: core.SignalUrgent, ObservedAt: at(-3600), RaisedAt: at(-4000),
			Projects: []signalProject{{Project: "example", Stage: stageLeadTold, Lead: &signalTold{sid(20), delivery}, Told: []signalTold{{sid(20), delivery}}}}}
		return g
	}
	g := expired()
	if g.report(core.SignalClear, 0) != 0 || g.r.Level != core.SignalUnknown || g.r.Settling == nil || *g.r.Settling != (signalSettling{core.SignalClear, at(120)}) {
		t.Fatalf("clear from unknown did not settle: %+v", g.r)
	}
	if g.settle() != 1 || g.r.Level != core.SignalClear || g.r.Episode != 3 {
		t.Fatalf("the clear was not sent: %+v", g.r)
	}
	g.heardBy(map[string]string{sid(20): "clear+pass", sid(23): "", sid(26): ""})

	g = expired()
	g.world.projects[0].lead = "" // the lead told in the old episode is away now
	if g.report(core.SignalNotice, 0) != 1 || g.r.Level != core.SignalNotice || g.r.Episode != 4 || g.r.RaisedAt != at(0) {
		t.Fatalf("a new episode from unknown: %+v", g.r)
	}
	// The policy adds nobody, with no live lead; the away lead was told in the
	// episode this one takes over, so it hears. The seats do not.
	g.heardBy(map[string]string{sid(20): "notice", sid(23): "", sid(26): ""})
}

// Risk (FR-011): a producer that reports every minute with a deadline that
// drifts by a few seconds sends a message each time, or a deadline that got
// materially worse is never sent.
func TestSignalDeadlineDrift(t *testing.T) {
	for _, tc := range []struct {
		name   string
		worse  int // seconds the deadline moves earlier at the fourth report
		urgent string
	}{
		{"a few seconds of drift", 0, "urgent"},
		{"59 seconds earlier", 59, "urgent"},
		{"60 seconds earlier", 60, "urgent urgent"},
	} {
		g := newSignalRig(t, oneProject())
		g.world.urgent = core.SignalPolicy{Deliver: core.DeliverAll}
		for minute, drift := range []int{0, 3, -2, 1, -3, 2} {
			if minute == 3 {
				drift = -tc.worse
			}
			// The deadline stays near 1800 s after the first report.
			g.report(core.SignalUrgent, 1800+drift-60*minute)
			g.wait(60)
		}
		// Every session was told the first urgent, so every session hears the
		// worse deadline, and nobody hears a drifting one.
		g.heardBy(map[string]string{sid(20): tc.urgent, sid(23): tc.urgent, sid(26): tc.urgent})
		want := at(1800 - tc.worse)
		if tc.worse < 60 {
			want = at(1800)
		}
		if orNull(g.r.SentDeadline) != want || orNull(g.r.Deadline) != at(1800+2) || orNull(g.r.ExpiresAt) != at(1800+2+900) {
			t.Errorf("%s: sent deadline %s, deadline %s, expires %s", tc.name, orNull(g.r.SentDeadline), orNull(g.r.Deadline), orNull(g.r.ExpiresAt))
		}
	}
}

// Risk (invariant 2): after a lower level was sent, the same higher level is
// held back as a repeat, so sessions never learn the power is failing again.
func TestSignalUrgentAgainAfterSettledNotice(t *testing.T) {
	g := newSignalRig(t, oneProject())
	g.report(core.SignalUrgent, 900)
	g.wait(10)
	g.report(core.SignalNotice, 0)
	g.settle()
	if p := g.project("example"); p.Stage != stageLeadTold || p.LeadStepEnds != nil {
		t.Fatalf("the sent drop did not end the lead step: %+v", p)
	}
	g.wait(10)
	if g.report(core.SignalUrgent, 900) != 1 {
		t.Fatal("the second urgent was not sent")
	}
	// The lead hears both urgent messages, each with a lead step. The seats
	// hear nothing: no lead step ended in this sequence.
	g.heardBy(map[string]string{sid(20): "urgent+ack notice urgent+ack", sid(23): "", sid(26): ""})
	if p := g.project("example"); p.Stage != stageLeadTold || orNull(p.LeadStepEnds) != at(260) {
		t.Fatalf("the rise did not restart the stage from the urgent policy: %+v", p)
	}
}

// Risk (FR-012, NFR-002): a producer that flips between two levels inside the
// settling time sends a message per flip.
func TestSignalFlipsSendEachLevelAtMostOnce(t *testing.T) {
	levels := []string{core.SignalClear, core.SignalNotice, core.SignalUrgent}
	for _, first := range levels {
		for _, second := range levels {
			if first == second {
				continue
			}
			g := newSignalRig(t, oneProject())
			all := core.SignalPolicy{Deliver: core.DeliverAll}
			g.world.notice, g.world.urgent = all, all
			for flip := range 20 {
				level := []string{first, second}[flip%2]
				g.report(level, 900-5*flip) // one fixed deadline
				g.wait(5)
			}
			// Under the policy all, every session hears each raised level once
			// and nobody hears a drop: none held for the settling time.
			want := "notice"
			switch {
			case first == core.SignalUrgent || first == core.SignalClear && second == core.SignalUrgent:
				want = "urgent"
			case second == core.SignalUrgent:
				want = "notice urgent"
			}
			g.heardBy(map[string]string{sid(20): want, sid(23): want, sid(26): want})
			if g.sent > 4 {
				t.Errorf("%s and %s: %d messages", first, second, g.sent)
			}
		}
	}
}

// Risk (FR-006, FR-009, FR-010, FR-013): a project is told by another
// project's state: a project whose lead is away or missing waits for a lead
// step nobody can end, or its seats are told while a live lead has the step.
func TestSignalThreeProjects(t *testing.T) {
	g := newSignalRig(t,
		signalMembers{project: "alpha", lead: sid(10), sessions: []string{sid(10), sid(11), sid(12)}},
		signalMembers{project: "bravo", sessions: []string{sid(20), sid(21)}}, // its lead, 20, is away
		signalMembers{project: "charlie", sessions: []string{sid(31), sid(32)}, gone: []string{sid(33)}},
	)
	if g.report(core.SignalNotice, 0) != 1 {
		t.Fatal("notice: want one message, to the one live lead")
	}
	stages := func() (got []string) {
		for _, p := range g.r.Projects {
			lead := "none"
			if p.Lead != nil {
				lead = p.Lead.Session
			}
			got = append(got, fmt.Sprintf("%s %s ends %s lead %s told %d", p.Project, p.Stage, orNull(p.LeadStepEnds), lead, len(p.Told)))
		}
		return got
	}
	if got, want := stages(), []string{"alpha lead_told ends null lead " + sid(10) + " told 1", "bravo waiting_lead ends null lead none told 0",
		"charlie waiting_lead ends null lead none told 0"}; !slices.Equal(got, want) {
		t.Fatalf("after notice: %v", got)
	}
	g.heardBy(map[string]string{sid(10): "notice"})
	g.wait(30)
	if g.report(core.SignalUrgent, 600) != 3 {
		t.Fatal("urgent: want the lead's message and one message for each project without a live lead")
	}
	if got, want := stages(), []string{"alpha lead_told ends " + at(150) + " lead " + sid(10) + " told 1", "bravo seats_told ends null lead none told 2",
		"charlie seats_told ends null lead none told 2"}; !slices.Equal(got, want) {
		t.Fatalf("after urgent: %v", got)
	}
	g.wait(30)
	g.report(core.SignalClear, 0)
	if g.settle() != 3 || len(g.r.Projects) != 0 {
		t.Fatalf("clear: %d projects left", len(g.r.Projects))
	}
	g.heardBy(map[string]string{
		// alpha: the live lead has the lead step, its seats hear nothing, and
		// the lead is asked to pass the clear on.
		sid(10): "notice urgent+ack clear+pass", sid(11): "", sid(12): "",
		// bravo: no live lead, so the away lead and the seat are told at once
		// and both hear the clear.
		sid(20): "urgent clear", sid(21): "urgent clear",
		// charlie: no lead at all, so the seats are told at once. The gone
		// session is not added.
		sid(31): "urgent clear", sid(32): "urgent clear", sid(33): "",
	})
}

// Risk (FR-006, FR-010): the policy table is applied wrongly: the wrong
// sessions are added, the lead step leaves the seats under 300 s, or a lead
// without a lead step is told to acknowledge.
func TestSignalPolicyTable(t *testing.T) {
	lead, seats := sid(20), sid(23)+" "+sid(26)
	for _, tc := range []struct {
		name          string
		policy        core.SignalPolicy
		noLead        bool
		seconds       int
		stage, ends   string
		toLead, ackBy string
		toSeats       string
	}{
		{"leads, a live lead", core.SignalPolicy{Deliver: core.DeliverLeads}, false, 600, stageLeadTold, "null", lead, "", ""},
		{"leads, no lead", core.SignalPolicy{Deliver: core.DeliverLeads}, true, 600, stageWaitingLead, "null", "", "", ""},
		{"all", core.SignalPolicy{Deliver: core.DeliverAll}, false, 600, stageSeatsTold, "null", lead, "", seats},
		{"all, no lead", core.SignalPolicy{Deliver: core.DeliverAll}, true, 600, stageSeatsTold, "null", "", "", sid(20) + " " + seats},
		{"lead step, time to spare", core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 120}, false, 600, stageLeadTold, at(120), lead, at(120), ""},
		{"lead step cut to leave the seats 300 s", core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 120}, false, 400, stageLeadTold, at(100), lead, at(100), ""},
		{"lead step of 1 s", core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 120}, false, 301, stageLeadTold, at(1), lead, at(1), ""},
		{"no time to spare", core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 120}, false, 300, stageSeatsTold, "null", lead, "", seats},
		{"lead step, no lead", core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 120}, true, 600, stageSeatsTold, "null", "", "", sid(20) + " " + seats},
	} {
		members := oneProject()
		if tc.noLead {
			members.lead = ""
		}
		g := newSignalRig(t, members)
		g.world.urgent = tc.policy
		r, sends := reconcileSignal(g.r, g.now, signalEvent{level: core.SignalUrgent, observed: g.now, deadline: new(g.now.Add(time.Duration(tc.seconds) * time.Second))}, g.world)
		var send signalSend
		if len(sends) > 1 {
			t.Fatalf("%s: %d sends for one project", tc.name, len(sends))
		} else if len(sends) == 1 {
			send = sends[0]
		}
		if p := r.Projects[0]; p.Stage != tc.stage || orNull(p.LeadStepEnds) != tc.ends || send.lead != tc.toLead || send.ackBy != tc.ackBy ||
			strings.Join(send.seats, " ") != tc.toSeats || send.passOn {
			t.Errorf("%s: stage %s, ends %s, send %+v", tc.name, p.Stage, orNull(p.LeadStepEnds), send)
		}
	}
}

// Risk (invariant 1, FR-013): a session told in the episode misses a later
// message, a session that left or retired is sent one, or a session that
// joined a project the bus already told is left out.
func TestSignalToldSessionsHearLaterMessages(t *testing.T) {
	g := newSignalRig(t, oneProject())
	g.world.urgent = core.SignalPolicy{Deliver: core.DeliverAll}
	g.report(core.SignalUrgent, 1800)
	// 23 leaves, 26 is gone but has not retired, and 29 joins.
	g.world.projects[0].sessions, g.world.projects[0].gone = []string{sid(20), sid(29)}, []string{sid(26)}
	g.wait(60)
	g.report(core.SignalUrgent, 1000) // materially earlier: sent again
	g.wait(60)
	g.report(core.SignalClear, 0)
	g.settle()
	g.heardBy(map[string]string{sid(20): "urgent urgent clear", sid(23): "urgent", sid(26): "urgent urgent clear", sid(29): "urgent clear"})

	// Under the lead step only the lead was told; once it has left, nobody
	// hears the clear.
	g = newSignalRig(t, oneProject())
	g.report(core.SignalUrgent, 900)
	g.world.projects[0].lead, g.world.projects[0].sessions = "", []string{sid(23), sid(26)}
	g.wait(10)
	g.report(core.SignalClear, 0)
	if g.settle() != 0 {
		t.Fatal("a clear was sent to a session that left")
	}
	g.heardBy(map[string]string{sid(20): "urgent+ack", sid(23): "", sid(26): ""})
}

// Risk (FR-010): an earlier deadline leaves the lead step where it was, so the
// seats get less than 300 s, or a later one moves the step later.
func TestSignalEarlierDeadlineShortensTheLeadStep(t *testing.T) {
	g := newSignalRig(t, oneProject())
	g.report(core.SignalUrgent, 2000) // the lead step ends at 120
	step := func() string { return orNull(g.project("example").LeadStepEnds) }
	g.wait(30)
	if g.report(core.SignalUrgent, 3000) != 0 || step() != at(120) {
		t.Fatalf("a later deadline moved the lead step to %s", step())
	}
	// 500 s earlier: sent again. A step counted from now would end at 150.
	if g.report(core.SignalUrgent, 1500-30) != 1 || step() != at(120) {
		t.Fatalf("a repeat moved the lead step later, to %s", step())
	}
	if g.report(core.SignalUrgent, 380-30) != 1 || step() != at(80) { // sent again, the step ends at 380 - 300
		t.Fatalf("a materially earlier deadline: lead step ends %s", step())
	}
	g.wait(10)
	if g.report(core.SignalUrgent, 350-40) != 0 || step() != at(50) { // 30 s earlier: recorded, and the step still moves
		t.Fatalf("an earlier deadline that is not sent: lead step ends %s", step())
	}
	g.heardBy(map[string]string{sid(20): "urgent+ack urgent+ack urgent+ack", sid(23): "", sid(26): ""})
	g.wait(10)
	// 250 s earlier with the step already over: the seats are told at once.
	if g.report(core.SignalUrgent, 100-50) != 2 || g.project("example").Stage != stageSeatsTold || step() != "null" {
		t.Fatalf("no time to spare: %+v", g.project("example"))
	}
	g.heardBy(map[string]string{sid(20): "urgent+ack urgent+ack urgent+ack urgent", sid(23): "urgent", sid(26): "urgent"})
}

// Risk (FR-003): the flag of a short warning is lost when a later urgent of
// the same episode leaves more time, or it leaks into the next episode.
func TestSignalShortWarningIsKeptForTheEpisode(t *testing.T) {
	g := newSignalRig(t, oneProject())
	g.report(core.SignalUrgent, 599)
	g.wait(5)
	g.report(core.SignalNotice, 0)
	g.settle()
	if g.report(core.SignalUrgent, 900); !g.r.ShortWarning {
		t.Fatal("a later urgent of the episode cleared the flag")
	}
	g.report(core.SignalClear, 0)
	g.settle()
	if g.report(core.SignalUrgent, 600); g.r.ShortWarning || g.r.Episode != 2 {
		t.Fatalf("600 s in episode %d is flagged short: %v", g.r.Episode, g.r.ShortWarning)
	}
	// 599 s leaves a lead step; the bus tells no seat in this sequence.
	g.heardBy(map[string]string{sid(20): "urgent+ack notice urgent+ack clear+pass urgent+ack", sid(23): "", sid(26): ""})
}

// signalDeps stands in for the other components behind signal.emit.
type signalDeps struct {
	Publisher
	Members
	Policy
	off       bool
	present   []core.SessionView
	leads     map[string]string
	published []signalPublished
	fail      error
}

type signalPublished struct {
	project string
	to      []string
	event   core.AlertEvent
	signal  core.AlertSignal
	passOn  bool
	change  storage.Change
}

func (d *signalDeps) Present(*storage.Tx, time.Time) ([]core.SessionView, error) {
	return d.present, nil
}
func (d *signalDeps) LiveLeadAt(_ *storage.Tx, project string, _ time.Time) (string, bool, error) {
	return d.leads[project], d.leads[project] != "", nil
}
func (d *signalDeps) SignalPolicy(signalType, level string) (core.SignalPolicy, bool) {
	if d.off || signalType != signalPower {
		return core.SignalPolicy{}, false
	}
	if level == core.SignalUrgent {
		return core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 120}, true
	}
	return core.SignalPolicy{Deliver: core.DeliverLeads}, true
}
func (d *signalDeps) PublishSignal(tx *storage.Tx, project string, to []string, event core.AlertEvent, passOn bool) (core.Published, error) {
	if d.fail != nil {
		return core.Published{}, d.fail
	}
	d.published = append(d.published, signalPublished{project, to, event, *event.Signal, passOn, tx.CurrentChange()})
	out := core.Published{ID: message}
	for _, session := range to {
		out.Deliveries = append(out.Deliveries, core.DeliveryRef{ID: fmt.Sprintf("d-%024d%02d", len(d.published), len(out.Deliveries)), Recipient: session, Project: project})
	}
	return out, nil
}

type signalFixture struct {
	t       *testing.T
	store   *storage.Store
	service *Service
	deps    *signalDeps
}

func newSignalFixture(t *testing.T) *signalFixture {
	t.Helper()
	deps := &signalDeps{leads: map[string]string{"alpha": sid(10)}, present: []core.SessionView{
		{ID: sid(31), Project: "bravo", Role: "worker", State: "idle"}, {ID: sid(10), Project: "alpha", Role: "lead", State: "working"},
		{ID: sid(11), Project: "alpha", Role: "worker", State: "away"}, {ID: sid(12), Project: "alpha", Role: "worker", State: "gone"},
	}}
	store := storagetest.TempStore(t, Families(), nil)
	return &signalFixture{t, store, New(store.Owner("manager"), fixedClock{testTime}, Deps{Publisher: deps, Leads: deps, Members: deps, Policy: deps}), deps}
}

type emitAnswer struct {
	Code   contract.Code
	Signal signalView
	Effect string
	Short  bool
}

// emit reports as a producer issued for the given types, in a transaction of
// its own at the given second.
func (f *signalFixture) emit(second int, body string, types ...string) (emitAnswer, error) {
	f.t.Helper()
	var answer emitAnswer
	now := testTime.Add(time.Duration(second) * time.Second)
	err := f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(now)
		tx.Change(storage.Change{By: "command", Name: "signal.emit"})
		result, err := f.service.emitSignal(&op.Call{Tx: tx, Now: now, Principal: op.Principal{Kind: op.Producer, SignalTypes: types}, Body: json.RawMessage(body)})
		if err == nil {
			data := result.Data.(map[string]any)
			answer = emitAnswer{result.Code, data["signal"].(signalView), data["effect"].(string), data["short_warning"].(bool)}
		}
		return err
	})
	return answer, err
}

// report emits level observed at a second, with a deadline for urgent, as the
// producer issued for power.
func (f *signalFixture) report(second int, level string, observed, seconds int) (emitAnswer, error) {
	f.t.Helper()
	deadline := ""
	if seconds != 0 {
		deadline = fmt.Sprintf(`,"deadline_seconds":%d`, seconds)
	}
	return f.emit(second, fmt.Sprintf(`{"schema_version":1,"type":"power","level":%q,"observed_at":%q%s}`, level, at(observed), deadline), signalPower)
}

func (f *signalFixture) must(answer emitAnswer, err error) emitAnswer {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
	return answer
}

func (f *signalFixture) record() (r signalRecord, found bool) {
	f.t.Helper()
	if err := f.store.View(func(tx *storage.Tx) error {
		raw, ok, err := f.service.owned.In(tx).Get(signalsFamily, []any{signalPower})
		if found = ok; err != nil || !ok {
			return err
		}
		return json.Unmarshal(raw, &r)
	}); err != nil {
		f.t.Fatal(err)
	}
	return r, found
}

func refusedFor(err error, code contract.Code, reason string) bool {
	refusal, ok := errors.AsType[*contract.Refusal](err)
	return ok && refusal.Code == code && reflect.DeepEqual(refusal.Data, map[string]string{"reason": reason})
}

// Risk (FR-019, C-001): signal.emit is declared so that another credential,
// another host or a retry key reaches it, or its request accepts a deadline
// with the wrong level.
func TestSignalEmitDeclaration(t *testing.T) {
	f := newSignalFixture(t)
	index := slices.IndexFunc(f.service.Ops(), func(o op.Op) bool { return o.Name == "signal.emit" })
	if index < 0 {
		t.Fatal("manager declares no signal.emit")
	}
	emit := f.service.Ops()[index]
	if emit.Bearers != op.Producer || !emit.LocalOnly || emit.Method != "POST" || emit.Owner != "manager" || emit.OK != 200 ||
		emit.Policy(nil, op.Principal{}) != (op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}) {
		t.Fatalf("signal.emit = %+v", emit)
	}
	for _, tc := range []struct{ members, pointer, reason string }{
		{`"level":"urgent","deadline_seconds":600`, "", ""},
		{`"level":"notice"`, "", ""},
		{`"level":"clear"`, "", ""},
		{`"level":"urgent"`, "/deadline_seconds", "missing"},
		{`"level":"notice","deadline_seconds":600`, "/deadline_seconds", "not_allowed"},
		{`"level":"clear","deadline_seconds":600`, "/deadline_seconds", "not_allowed"},
		{`"level":"urgent","deadline_seconds":0`, "/deadline_seconds", "format"},
		{`"level":"urgent","deadline_seconds":3601`, "/deadline_seconds", "format"},
		{`"level":"unknown"`, "/level", "format"},
		{`"level":"notice","text":"Example"`, "", "unknown_member"},
	} {
		_, refusal := contract.Decode([]byte(`{"schema_version":1,"type":"power","observed_at":"`+at(0)+`",`+tc.members+`}`), emit.Shape)
		var got any
		if refusal != nil {
			got = refusal.Data
		}
		if want := map[string]any{"pointer": tc.pointer, "reason": tc.reason}; (tc.reason == "") != (refusal == nil) || tc.reason != "" && !reflect.DeepEqual(got, want) {
			t.Errorf("%s: refusal data %v", tc.members, got)
		}
	}
}

// Risk (FR-019, FR-023): the checks run in another order, so a producer is
// told about a credential when its type is off, a credential issued for
// another type reports, or a refused report leaves a record or a message.
func TestSignalEmitChecksInOrder(t *testing.T) {
	f := newSignalFixture(t)
	old := fmt.Sprintf(`{"schema_version":1,"type":"power","level":"notice","observed_at":%q}`, at(-500))
	f.deps.off = true
	if _, err := f.emit(0, old); !refusedFor(err, contract.CodeNotFound, "type_not_configured") {
		t.Errorf("type off, not issued and out of date: %v", err)
	}
	f.deps.off = false
	if _, err := f.emit(0, old); !refusedFor(err, contract.CodeForbidden, "type_not_issued") {
		t.Errorf("not issued and out of date: %v", err)
	}
	if _, err := f.emit(0, old, "network"); !refusedFor(err, contract.CodeForbidden, "type_not_issued") {
		t.Errorf("issued for another type: %v", err)
	}
	if _, err := f.emit(0, old, signalPower); !refusedFor(err, contract.CodeStateConflict, "out_of_date") {
		t.Errorf("out of date: %v", err)
	}
	if _, found := f.record(); found || len(f.deps.published) != 0 {
		t.Fatalf("refused reports left a record (%v) or %d messages", found, len(f.deps.published))
	}
}

// Risk (FR-005): a late or early report is applied, a report older than the
// newest applied reverses the level, or a stored time ahead of a clock that
// was set back blocks every later report.
func TestSignalEmitReportOrder(t *testing.T) {
	f := newSignalFixture(t)
	for _, tc := range []struct {
		name          string
		now, observed int
		refused       bool
	}{
		{"121 s old", 0, -121, true},
		{"61 s ahead", 0, 61, true},
		{"120 s old", 0, -120, false},
		{"60 s ahead", 10, 70, false},
		{"older than the newest applied, inside the age limit", 75, 69, true},
		{"the same time as the newest applied", 75, 70, false},
		// The clock was set back: the stored time, 70, is later than it.
		{"a stored time later than the clock is ignored", -500, -510, false},
		{"and the report it let through is the newest applied", -500, -511, true},
	} {
		_, err := f.report(tc.now, core.SignalNotice, tc.observed, 0)
		if tc.refused != refusedFor(err, contract.CodeStateConflict, "out_of_date") || !tc.refused && err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
	}
	if r, _ := f.record(); r.ObservedAt != at(-510) || len(f.deps.published) != 1 {
		t.Fatalf("observed_at = %s with %d messages", r.ObservedAt, len(f.deps.published))
	}
}

// Risk (FR-002, FR-003, FR-005): a retry moves the deadline, a short warning
// is refused or not flagged, or the answer says ok when nothing changed.
func TestSignalEmitDeadlineAndAnswer(t *testing.T) {
	f := newSignalFixture(t)
	if got := f.must(f.report(0, core.SignalClear, 0, 0)); got != (emitAnswer{contract.CodeUnchanged, signalView{Type: signalPower, Level: "clear", Reported: "clear"}, "none", false}) {
		t.Fatalf("clear for a type never reported: %+v", got)
	}
	if _, found := f.record(); found {
		t.Fatal("a clear for a type with no record wrote one")
	}
	// Observed 30 s before the server handled it: the deadline counts from
	// the observed time.
	first := f.must(f.report(30, core.SignalUrgent, 0, 240))
	want := signalView{Type: signalPower, Level: "urgent", Reported: "urgent", Episode: 1, Deadline: new(at(240)), ExpiresAt: new(at(240 + 900))}
	if !reflect.DeepEqual(first, emitAnswer{contract.CodeOK, want, "sent", true}) {
		t.Fatalf("a short warning: %+v", first)
	}
	if retry := f.must(f.report(40, core.SignalUrgent, 0, 240)); !reflect.DeepEqual(retry, emitAnswer{contract.CodeUnchanged, want, "none", true}) {
		t.Fatalf("the retry: %+v", retry)
	}
	// A later report with a longer warning is not short; the record keeps the
	// flag of the episode's first urgent.
	want.Deadline, want.ExpiresAt = new(at(50+900)), new(at(50+900+900))
	if later := f.must(f.report(50, core.SignalUrgent, 50, 900)); !reflect.DeepEqual(later, emitAnswer{contract.CodeOK, want, "none", false}) {
		t.Fatalf("a later deadline: %+v", later)
	}
	if r, _ := f.record(); !r.ShortWarning || orNull(r.SentDeadline) != at(240) || r.RaisedAt != at(30) {
		t.Fatalf("record: short %v, sent deadline %s, raised at %s", r.ShortWarning, orNull(r.SentDeadline), r.RaisedAt)
	}
	want.Reported, want.Settling = "clear", &signalSettling{"clear", at(60 + 120)}
	if down := f.must(f.report(60, core.SignalClear, 60, 0)); !reflect.DeepEqual(down, emitAnswer{contract.CodeOK, want, "settling", false}) {
		t.Fatalf("a drop: %+v", down)
	}
	if again := f.must(f.report(70, core.SignalClear, 60, 0)); !reflect.DeepEqual(again, emitAnswer{contract.CodeUnchanged, want, "none", false}) {
		t.Fatalf("the drop repeated: %+v", again)
	}
	// The one urgent, with no time for a lead step: alpha's lead, alpha's away
	// seat and bravo's session.
	if len(f.deps.published) != 3 {
		t.Fatalf("%d messages, want the three of the one urgent", len(f.deps.published))
	}
}

// Risk ("What is saved and answered"): an accepted report that changes
// nothing else does not save its observed time, so an older report is
// accepted afterwards.
func TestSignalEmitSavesEveryObservedTime(t *testing.T) {
	f := newSignalFixture(t)
	f.must(f.report(0, core.SignalNotice, 0, 0))
	f.must(f.report(10, core.SignalClear, 10, 0))
	// A lower report while settling changes nothing in the answer.
	if got := f.must(f.report(30, core.SignalClear, 30, 0)); got.Code != contract.CodeUnchanged || got.Effect != "none" {
		t.Fatalf("a second clear while settling: %+v", got)
	}
	if r, _ := f.record(); r.ObservedAt != at(30) || r.Revision != 3 {
		t.Fatalf("observed_at = %s at revision %d", r.ObservedAt, r.Revision)
	}
	if _, err := f.report(35, core.SignalNotice, 20, 0); !refusedFor(err, contract.CodeStateConflict, "out_of_date") {
		t.Fatalf("a report older than one that changed nothing: %v", err)
	}
	// The same holds once the episode has ended.
	if err := f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime.Add(130 * time.Second))
		tx.Change(storage.Change{By: "rule", Name: core.RuleSignalSettled})
		_, after, sent, err := f.service.applySignal(tx, signalPower, tx.Now(), signalEvent{rule: core.RuleSignalSettled})
		if err == nil && (!sent || after.Level != core.SignalClear) {
			t.Fatalf("the clear was not sent: %+v", after)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if got := f.must(f.report(150, core.SignalClear, 150, 0)); got.Code != contract.CodeUnchanged || got.Effect != "none" || got.Signal.Episode != 1 {
		t.Fatalf("clear with nothing open: %+v", got)
	}
	if r, _ := f.record(); r.ObservedAt != at(150) || len(r.Projects) != 0 {
		t.Fatalf("after the episode: observed_at %s, projects %+v", r.ObservedAt, r.Projects)
	}
	if _, err := f.report(155, core.SignalNotice, 140, 0); !refusedFor(err, contract.CodeStateConflict, "out_of_date") {
		t.Fatalf("a report older than a clear with nothing open: %v", err)
	}
}

// Risk (FR-001, FR-006, FR-008, invariants 3 to 5): a message goes to a
// session of another project, lacks its signal, or is written without the
// record; or a signal changes another manager record.
func TestSignalEmitPublishesAndRecords(t *testing.T) {
	f := newSignalFixture(t)
	stats := func() (got []storage.FamilyStat) {
		if err := f.store.View(func(tx *storage.Tx) (err error) {
			got, err = tx.FamilyStats()
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return slices.DeleteFunc(got, func(stat storage.FamilyStat) bool {
			return stat.Owner != "manager" || stat.Name == "manager/"+signalsFamily
		})
	}
	before := stats()
	f.deps.fail = errors.New("example publish failure")
	if _, err := f.report(0, core.SignalUrgent, 0, 900); !errors.Is(err, f.deps.fail) {
		t.Fatalf("a failed publish: %v", err)
	}
	if _, found := f.record(); found {
		t.Fatal("the record was saved without its messages")
	}
	f.deps.fail = nil
	f.must(f.report(0, core.SignalUrgent, 0, 900))
	signal := core.AlertSignal{Type: signalPower, Level: "urgent", RaisedAt: at(0), Deadline: at(900), ExpiresAt: at(1800)}
	stepped := signal
	stepped.AcknowledgeBy = at(120)
	event := func(signal core.AlertSignal) core.AlertEvent {
		return core.AlertEvent{Rule: core.RuleExternalSignal, Episode: 1, Signal: &signal}
	}
	change := storage.Change{By: "command", Name: "signal.emit"}
	// alpha has a live lead with time to spare: the lead alone, with the lead
	// step. Its away seat (11) and gone seat (12) hear nothing. bravo has no
	// lead: its one session is told at once, and no session of alpha is.
	want := []signalPublished{{"alpha", []string{sid(10)}, event(stepped), stepped, false, change}, {"bravo", []string{sid(31)}, event(signal), signal, false, change}}
	if !reflect.DeepEqual(f.deps.published, want) {
		t.Fatalf("published %+v", f.deps.published)
	}
	leadTold, seatTold := signalTold{sid(10), "d-00000000000000000000000100"}, signalTold{sid(31), "d-00000000000000000000000200"}
	r, _ := f.record()
	if wantProjects := []signalProject{
		{Project: "alpha", Stage: stageLeadTold, LeadStepEnds: new(at(120)), Lead: &leadTold, Told: []signalTold{leadTold}},
		{Project: "bravo", Stage: stageSeatsTold, Told: []signalTold{seatTold}},
	}; !reflect.DeepEqual(r.Projects, wantProjects) || r.ID != signalPower || r.Type != signalPower || r.LastChange != change {
		t.Fatalf("record %+v", r)
	}
	// The end of the episode: the lead is asked to pass it on, the session
	// the bus told itself is not, and the signal carries no deadline or expiry.
	f.must(f.report(10, core.SignalClear, 10, 0))
	if err := f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime.Add(130 * time.Second))
		tx.Change(storage.Change{By: "rule", Name: core.RuleSignalSettled})
		_, _, _, err := f.service.applySignal(tx, signalPower, tx.Now(), signalEvent{rule: core.RuleSignalSettled})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	ended := core.AlertSignal{Type: signalPower, Level: "clear", RaisedAt: at(0)}
	if got := f.deps.published[2:]; len(got) != 2 || got[0].signal != ended || !got[0].passOn || !slices.Equal(got[0].to, []string{sid(10)}) ||
		got[1].signal != ended || got[1].passOn || !slices.Equal(got[1].to, []string{sid(31)}) {
		t.Fatalf("the clear: %+v", got)
	}
	if after := stats(); !reflect.DeepEqual(after, before) {
		t.Fatalf("a signal changed another family:\nbefore %+v\nafter  %+v", before, after)
	}
}

// Risk (FR-010): a re-sent urgent reaches only a lead who is no longer live,
// so the seats keep the old, later deadline; or a directing lead who is
// still live loses the project to the bus.
func TestSignalResentUrgentAtLeadDirecting(t *testing.T) {
	for _, tc := range []struct {
		name, lead, stage string
		heard             map[string]string
	}{
		// The live lead hears the earlier deadline with no step to
		// acknowledge. Neither seat hears: the lead is directing them.
		{"a live lead keeps directing", sid(20), stageLeadDirecting,
			map[string]string{sid(20): "urgent+ack urgent", sid(23): "", sid(26): ""}},
		// No live lead: the former lead, now away, hears as a session, and
		// both seats hear. Nobody in the project is left out.
		{"no live lead: the seats are told", "", stageSeatsTold,
			map[string]string{sid(20): "urgent+ack urgent", sid(23): "urgent", sid(26): "urgent"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newSignalRig(t, oneProject())
			g.report(core.SignalUrgent, 2000)
			g.r.Projects[0].Stage, g.r.Projects[0].LeadStepEnds = stageLeadDirecting, nil // the lead acknowledged
			g.world.projects[0].lead = tc.lead
			g.wait(30)
			g.report(core.SignalUrgent, 1500-30) // 500 s earlier: sent again
			if p := g.project("example"); p.Stage != tc.stage || p.LeadStepEnds != nil {
				t.Fatalf("stage %s, lead step ends %s", p.Stage, orNull(p.LeadStepEnds))
			}
			g.heardBy(tc.heard)
		})
	}
}

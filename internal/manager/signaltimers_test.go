package manager

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// rule applies a timed rule that fell due at a second, at the rig's time. The
// two differ after downtime: the rig's time is the current time.
func (g *signalRig) rule(rule string, due int) int {
	g.t.Helper()
	return g.apply(signalEvent{rule: rule, at: testTime.Add(time.Duration(due) * time.Second)})
}

func (g *signalRig) arrive(session string) int {
	g.t.Helper()
	return g.apply(signalEvent{rule: signalArrived, project: "example", session: session})
}

// Risk (FR-009, R-07, post-plan finding 1): at the end of the lead step the
// seats are left untold by a lead who never took charge, are told although
// the lead is directing them, or are told of a deadline that has passed.
func TestSignalLeadStepEnds(t *testing.T) {
	replaced := oneProject()
	replaced.lead, replaced.sessions = sid(29), append(replaced.sessions, sid(29))
	away := oneProject()
	away.lead = ""
	for _, tc := range []struct {
		name     string
		members  signalMembers
		acked    bool
		now      int // the current time when the step, due at 120 s, is applied
		stage    string
		messages int
		heard    map[string]string
	}{
		// The lead acknowledged and is live: it is directing. Neither seat hears.
		{"acknowledged by the live lead", oneProject(), true, 120, stageLeadDirecting, 0,
			map[string]string{sid(20): "urgent+ack", sid(23): "", sid(26): ""}},
		// A silent lead: both seats hear, in one message. The lead is not sent
		// the level a second time.
		{"a silent lead", oneProject(), false, 120, stageSeatsTold, 1,
			map[string]string{sid(20): "urgent+ack", sid(23): "urgent", sid(26): "urgent"}},
		// The lead acknowledged and then went away: nobody live is directing,
		// so both seats hear. The away lead was told already and hears nothing.
		{"acknowledged by a lead that is away", away, true, 120, stageSeatsTold, 1,
			map[string]string{sid(20): "urgent+ack", sid(23): "urgent", sid(26): "urgent"}},
		// Another session is the live lead now: the old lead's acknowledgement
		// does not count. The seats and the new lead hear; the old lead does not.
		{"acknowledged by a lead since replaced", replaced, true, 120, stageSeatsTold, 1,
			map[string]string{sid(20): "urgent+ack", sid(23): "urgent", sid(26): "urgent", sid(29): "urgent"}},
		// One second before the deadline the seats still hear.
		{"applied late, before the deadline", oneProject(), false, 899, stageSeatsTold, 1,
			map[string]string{sid(20): "urgent+ack", sid(23): "urgent", sid(26): "urgent"}},
		// At the deadline and after a long stop nobody is newly told: neither
		// seat hears, and the lead hears nothing more.
		{"applied at the deadline", oneProject(), false, 900, stageLeadTold, 0,
			map[string]string{sid(20): "urgent+ack", sid(23): "", sid(26): ""}},
		{"applied an hour late", oneProject(), false, 3600, stageLeadTold, 0,
			map[string]string{sid(20): "urgent+ack", sid(23): "", sid(26): ""}},
		// A live lead that acknowledged is directing whenever the rule runs.
		{"acknowledged, applied an hour late", oneProject(), true, 3600, stageLeadDirecting, 0,
			map[string]string{sid(20): "urgent+ack", sid(23): "", sid(26): ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newSignalRig(t, oneProject())
			g.report(core.SignalUrgent, 900)
			if p := g.project("example"); orNull(p.LeadStepEnds) != at(120) || g.r.RaisedAt != at(0) {
				t.Fatalf("lead step ends %s, raised at %s", orNull(p.LeadStepEnds), g.r.RaisedAt)
			}
			tc.members.acked = tc.acked
			g.world.projects, g.now = []signalMembers{tc.members}, testTime.Add(time.Duration(tc.now)*time.Second)
			if got := g.rule(core.RuleSignalLeadStep, 120); got != tc.messages {
				t.Errorf("%d messages, want %d", got, tc.messages)
			}
			if p := g.project("example"); p.Stage != tc.stage || p.LeadStepEnds != nil {
				t.Errorf("stage %s, lead step ends %s", p.Stage, orNull(p.LeadStepEnds))
			}
			if g.r.Level != core.SignalUrgent || orNull(g.r.Deadline) != at(900) || g.r.RaisedAt != at(0) {
				t.Errorf("the end of the step changed the signal: %+v", g.r)
			}
			g.heardBy(tc.heard)
		})
	}
}

// Risk (FR-009): a lead step that is not due yet is ended with another
// project's, so its seats are told before their lead's time is up.
func TestSignalLeadStepEndsOnlyWhenDue(t *testing.T) {
	g := newSignalRig(t, oneProject())
	g.report(core.SignalUrgent, 900)
	later := g.r.Projects[0]
	later.Project, later.LeadStepEnds = "later", new(at(180))
	g.r.Projects = append(g.r.Projects, later)
	g.wait(120)
	g.rule(core.RuleSignalLeadStep, 120)
	if p := g.project("later"); p.Stage != stageLeadTold || orNull(p.LeadStepEnds) != at(180) {
		t.Fatalf("the later step: stage %s, ends %s", p.Stage, orNull(p.LeadStepEnds))
	}
	// The due project's seats hear; no session of the later project does.
	g.heardBy(map[string]string{sid(20): "urgent+ack", sid(23): "urgent", sid(26): "urgent"})
}

// A project whose sessions have all left: it is in the record and not in the
// world, with its lead step still set.
func emptied(r *signalRecord) {
	r.Projects = append(r.Projects, signalProject{Project: "left", Stage: stageLeadTold, LeadStepEnds: new(at(120)), Told: []signalTold{}})
}

// Risk (FR-012, the author's finding in the post-plan review): the lead step
// ends while a drop is settling, so the seats are told of a level that is
// about to end; or a step that was held is lost when the level comes back.
func TestSignalSettlingHoldsTheLeadStep(t *testing.T) {
	t.Run("the drop is sent: the step ends", func(t *testing.T) {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalUrgent, 900)
		emptied(&g.r)
		g.wait(60)
		g.report(core.SignalNotice, 0)
		if g.settle() != 1 || g.now != testTime.Add(180*time.Second) {
			t.Fatalf("the drop was not sent at 180 s: %+v", g.r)
		}
		for _, p := range g.r.Projects {
			if p.LeadStepEnds != nil {
				t.Errorf("project %s still has a lead step after the drop was sent", p.Project)
			}
		}
		// The lead hears the drop. Neither seat was ever told, and neither is now.
		g.heardBy(map[string]string{sid(20): "urgent+ack notice", sid(23): "", sid(26): ""})
	})
	t.Run("the level comes back: the step resumes with its old end", func(t *testing.T) {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalUrgent, 900)
		g.wait(60)
		g.report(core.SignalNotice, 0)
		g.wait(90)
		if g.report(core.SignalUrgent, 750) != 0 || g.r.Settling != nil || orNull(g.project("example").LeadStepEnds) != at(120) {
			t.Fatalf("after urgent came back: %+v", g.r)
		}
		// Its time has passed, so it ends at once: both seats hear, and the
		// lead is not sent the level again.
		if g.rule(core.RuleSignalLeadStep, 120) != 1 || g.project("example").Stage != stageSeatsTold {
			t.Fatalf("the resumed step: %+v", g.r.Projects)
		}
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(23): "urgent", sid(26): "urgent"})
	})
}

// Risk (FR-014, invariant 1): a signal whose producer went silent is believed
// for ever; the expiry is sent twice; or it drops the told list, so a later
// clear reaches nobody.
func TestSignalExpires(t *testing.T) {
	t.Run("notice, four hours after the newest report", func(t *testing.T) {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalNotice, 0)
		g.wait(3600)
		g.report(core.SignalNotice, 0)
		due := 3600 + 4*3600
		if orNull(g.r.ExpiresAt) != at(due) {
			t.Fatalf("expires at %s, want %s", orNull(g.r.ExpiresAt), at(due))
		}
		g.wait(4 * 3600)
		if g.rule(core.RuleSignalExpired, due) != 1 || g.r.Level != core.SignalUnknown || g.r.ExpiresAt != nil || g.r.Episode != 1 || g.r.RaisedAt != at(0) {
			t.Fatalf("after the expiry: %+v", g.r)
		}
		// The bus told only the lead, so the lead is asked to pass it on.
		// Neither seat was told of the notice, and neither hears the expiry.
		g.heardBy(map[string]string{sid(20): "notice unknown+pass", sid(23): "", sid(26): ""})
	})
	t.Run("urgent, fifteen minutes after its deadline; then a new lead and the clear", func(t *testing.T) {
		g := newSignalRig(t, oneProject())
		g.world.urgent = core.SignalPolicy{Deliver: core.DeliverAll}
		g.report(core.SignalUrgent, 600)
		emptied(&g.r)
		if orNull(g.r.ExpiresAt) != at(1500) {
			t.Fatalf("expires at %s, want %s", orNull(g.r.ExpiresAt), at(1500))
		}
		g.wait(1500)
		if g.rule(core.RuleSignalExpired, 1500) != 2 || g.r.Level != core.SignalUnknown || g.r.Deadline != nil || g.r.SentDeadline != nil || g.r.ExpiresAt != nil {
			t.Fatalf("after the expiry: %+v", g.r)
		}
		for _, p := range g.r.Projects {
			if p.LeadStepEnds != nil {
				t.Errorf("project %s still has a lead step after the expiry", p.Project)
			}
		}
		if told := g.project("example").Told; len(told) != 3 {
			t.Fatalf("the expiry dropped the told list: %+v", told)
		}
		// A rule that came due twice sends nothing the second time.
		if g.rule(core.RuleSignalExpired, 1500) != 0 {
			t.Fatal("unknown was sent twice")
		}
		// The lead is replaced. The new lead hears unknown once, with no
		// request to pass it on, because the bus told the seats itself.
		g.world.projects[0].lead, g.world.projects[0].sessions = sid(29), append(g.world.projects[0].sessions, sid(29))
		if g.arrive(sid(29)) != 1 || g.arrive(sid(29)) != 0 {
			t.Fatal("the new lead was not told exactly once")
		}
		g.wait(60)
		g.report(core.SignalClear, 0)
		if g.settle() != 2 || len(g.r.Projects) != 0 {
			t.Fatalf("the clear: %+v", g.r)
		}
		// Everyone told hears the end, the new lead included.
		g.heardBy(map[string]string{sid(20): "urgent unknown clear", sid(23): "urgent unknown clear", sid(26): "urgent unknown clear", sid(29): "unknown clear"})
	})
}

// Risk (FR-016): a lead that arrives during an episode is told nothing, is
// told twice, or takes the lead step over with a new end time; or a lead that
// arrives when nothing is open is sent a message.
func TestSignalLeadArrives(t *testing.T) {
	arriving := func(g *signalRig) {
		g.world.projects[0].lead, g.world.projects[0].sessions = sid(29), append(g.world.projects[0].sessions, sid(29))
	}
	t.Run("notice with no lead yet", func(t *testing.T) {
		members := oneProject()
		members.lead = ""
		g := newSignalRig(t, members)
		if g.report(core.SignalNotice, 0) != 0 || g.project("example").Stage != stageWaitingLead {
			t.Fatalf("with no lead: %+v", g.r)
		}
		arriving(g)
		if g.arrive(sid(29)) != 1 || g.arrive(sid(29)) != 0 {
			t.Fatal("the arriving lead was not told exactly once")
		}
		if p := g.project("example"); p.Stage != stageLeadTold || p.Lead == nil || p.Lead.Session != sid(29) || len(p.Told) != 1 {
			t.Fatalf("after the arrival: %+v", p)
		}
		g.wait(10)
		g.report(core.SignalClear, 0)
		g.settle()
		// The arriving lead hears the level and its end. The session that was
		// not a live lead when the notice came, and both seats, hear nothing.
		g.heardBy(map[string]string{sid(29): "notice clear+pass", sid(20): "", sid(23): "", sid(26): ""})
	})
	t.Run("urgent, during the lead step", func(t *testing.T) {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalUrgent, 900)
		g.wait(30)
		arriving(g)
		if g.arrive(sid(29)) != 1 {
			t.Fatal("the arriving lead was not told")
		}
		// The step keeps its end time and now watches the new lead's delivery.
		if p := g.project("example"); p.Stage != stageLeadTold || orNull(p.LeadStepEnds) != at(120) || p.Lead.Session != sid(29) {
			t.Fatalf("after the arrival: %+v", p)
		}
		g.world.projects[0].acked = true
		g.wait(90)
		if g.rule(core.RuleSignalLeadStep, 120) != 0 || g.project("example").Stage != stageLeadDirecting {
			t.Fatalf("the new lead's acknowledgement did not count: %+v", g.r.Projects)
		}
		// Both leads were told as leads, with the same time to acknowledge by.
		// Neither seat hears: the new lead is directing them.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack", sid(23): "", sid(26): ""})
	})
	t.Run("unknown, in a project whose seats the bus did not tell", func(t *testing.T) {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalNotice, 0)
		g.wait(4 * 3600)
		g.rule(core.RuleSignalExpired, 4*3600)
		arriving(g)
		g.arrive(sid(29))
		// The old lead heard the expiry as the lead. The new one hears it
		// once, and is asked to pass it on. Neither seat hears.
		g.heardBy(map[string]string{sid(20): "notice unknown+pass", sid(29): "unknown+pass", sid(23): "", sid(26): ""})
	})
	t.Run("a lead that was told returns", func(t *testing.T) {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalNotice, 0)
		before := g.r
		if g.arrive(sid(20)) != 0 || !reflect.DeepEqual(g.r, before) {
			t.Fatalf("a returning lead changed the record: %+v", g.r)
		}
		g.heardBy(map[string]string{sid(20): "notice", sid(23): "", sid(26): ""})
	})
	t.Run("a project that joined after the level was sent", func(t *testing.T) {
		g := newSignalRig(t)
		g.report(core.SignalNotice, 0)
		g.world.projects = []signalMembers{oneProject()}
		if g.arrive(sid(20)) != 1 || g.project("example").Stage != stageLeadTold {
			t.Fatalf("the new project's lead: %+v", g.r.Projects)
		}
		g.heardBy(map[string]string{sid(20): "notice", sid(23): "", sid(26): ""})
	})
	t.Run("nothing open", func(t *testing.T) {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalNotice, 0)
		g.wait(10)
		g.report(core.SignalClear, 0)
		g.settle()
		before := g.r
		arriving(g)
		if g.arrive(sid(29)) != 0 || !reflect.DeepEqual(g.r, before) {
			t.Fatalf("an arrival at clear changed the record: %+v", g.r)
		}
		// The arriving lead hears nothing: there is nothing to catch up on.
		g.heardBy(map[string]string{sid(20): "notice clear+pass", sid(29): "", sid(23): "", sid(26): ""})
	})
}

// timerFixture is a store with the manager, its sweeper and a clock the test
// moves. Sessions 10 (lead), 11 and 12 are in alpha; who is live is the
// fixture's to change. acked holds the deliveries a test acknowledged.
type timerFixture struct {
	*signalFixture
	clock   *movedClock
	sweeper *Sweeper
	acked   map[string]bool
	updates int
	applied []string
}

type movedClock struct{ at time.Time }

func (c *movedClock) Now() time.Time { return c.at }

type timerDeps struct {
	*signalDeps
	acked map[string]bool
	asked []string
}

func (d *timerDeps) DeliveryState(_ *storage.Tx, id string) (core.DeliveryState, error) {
	d.asked = append(d.asked, id)
	state := core.DeliveryState{Consumption: "pending"}
	if d.acked[id] {
		state.Consumption = "acknowledged"
	}
	return state, nil
}

func newTimerFixture(t *testing.T) (*timerFixture, *timerDeps) {
	t.Helper()
	deps := &timerDeps{signalDeps: &signalDeps{leads: map[string]string{"alpha": sid(10)}, present: []core.SessionView{
		{ID: sid(10), Project: "alpha", Role: "lead", State: "working"},
		{ID: sid(11), Project: "alpha", Role: "worker", State: "idle"}, {ID: sid(12), Project: "alpha", Role: "reviewer", State: "away"},
	}}, acked: map[string]bool{}}
	store, clock := storagetest.TempStore(t, Families(), nil), &movedClock{testTime}
	service := New(store.Owner("manager"), clock, Deps{Publisher: deps, Leads: deps, Members: deps, Policy: deps})
	none := &fakeRuleSource{DueFunc: func(*storage.Tx, time.Time) ([]core.Due, error) { return nil, nil }}
	f := &timerFixture{signalFixture: &signalFixture{t, store, service, deps.signalDeps}, clock: clock, acked: deps.acked}
	f.sweeper = NewSweeper(store, service, none, none, nil, &fakeBroadcaster{BroadcastFunc: func() {}})
	// A rule whose apply wrote nothing comes due again at once. The sweep
	// would never return, so it is stopped after a few transactions.
	f.sweeper.BeforeWrite = func(*storage.Tx) error {
		if f.updates++; f.updates > 4 {
			return errors.New("the sweep repeats a rule")
		}
		return nil
	}
	f.sweeper.Observe = func(_ time.Time, rules []string, _ error) { f.applied = rules }
	return f, deps
}

// sweep moves the clock to a second and sweeps, and returns the rules that
// wrote. It fails when a signal rule is still due afterwards.
func (f *timerFixture) sweep(second int) []string {
	f.t.Helper()
	f.clock.at, f.updates, f.applied = testTime.Add(time.Duration(second)*time.Second), 0, nil
	if err := f.sweeper.Sweep(f.clock.at); err != nil {
		f.t.Fatalf("sweep at %d s: %v", second, err)
	}
	if due := f.due(second); len(due) != 0 {
		f.t.Fatalf("still due after the sweep at %d s: %+v", second, due)
	}
	return f.applied
}

func (f *timerFixture) due(second int) (due []core.Due) {
	f.t.Helper()
	if err := f.store.View(func(tx *storage.Tx) (err error) {
		due, err = f.service.Due(tx, testTime.Add(time.Duration(second)*time.Second))
		return err
	}); err != nil {
		f.t.Fatal(err)
	}
	return due
}

// sentTo lists the recipients of each message published since the mark, as
// "level: sessions".
func (f *timerFixture) sentTo(mark int) (sent []string) {
	for _, p := range f.deps.published[mark:] {
		sent = append(sent, fmt.Sprintf("%s: %v", p.signal.Level, p.to))
	}
	return sent
}

// arrive records a lead's arrival in alpha through the hook, in a transaction
// of its own at a second.
func (f *timerFixture) arrive(second int, session string) {
	f.t.Helper()
	if err := f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime.Add(time.Duration(second) * time.Second))
		tx.Change(storage.Change{By: "command", Name: "governance.acknowledge"})
		return f.service.LeadArrived(tx, "alpha", session, tx.Now())
	}); err != nil {
		f.t.Fatal(err)
	}
}

// Risk (NFR-001, review guidance 2): a timed rule is due and its apply writes
// nothing, so the sweep applies it again at once and never returns; or a rule
// is applied before its time, or with the wrong name on the record.
func TestSignalTimedRulesAreDueOnceAndAlwaysWrite(t *testing.T) {
	change := func(f *timerFixture) storage.Change { r, _ := f.record(); return r.LastChange }
	t.Run("signal_settled", func(t *testing.T) {
		f, _ := newTimerFixture(t)
		f.must(f.report(0, core.SignalNotice, 0, 0))
		f.must(f.report(10, core.SignalClear, 10, 0))
		if rules := f.sweep(129); len(rules) != 0 {
			t.Fatalf("applied %v before the settling was due", rules)
		}
		if want := []core.Due{{Deadline: testTime.Add(130 * time.Second), Rule: core.RuleSignalSettled, Subject: signalPower, Owner: "manager"}}; !reflect.DeepEqual(f.due(130), want) {
			t.Fatalf("due %+v", f.due(130))
		}
		rules := f.sweep(130)
		if r, _ := f.record(); !slices.Equal(rules, []string{core.RuleSignalSettled}) || r.Level != core.SignalClear || r.Settling != nil ||
			change(f) != (storage.Change{By: "rule", Name: core.RuleSignalSettled}) {
			t.Fatalf("rules %v, record %+v", rules, r)
		}
		// The lead told of the notice hears the clear. Neither seat hears.
		if got := f.sentTo(1); !slices.Equal(got, []string{"clear: [" + sid(10) + "]"}) {
			t.Fatalf("sent %v", got)
		}
	})
	t.Run("signal_lead_step, the seats are told", func(t *testing.T) {
		f, deps := newTimerFixture(t)
		f.must(f.report(0, core.SignalUrgent, 0, 900))
		if rules := f.sweep(119); len(rules) != 0 {
			t.Fatalf("applied %v before the lead step ended", rules)
		}
		rules := f.sweep(120)
		r, _ := f.record()
		if !slices.Equal(rules, []string{core.RuleSignalLeadStep}) || r.Projects[0].Stage != stageSeatsTold || r.Projects[0].LeadStepEnds != nil ||
			change(f) != (storage.Change{By: "rule", Name: core.RuleSignalLeadStep}) {
			t.Fatalf("rules %v, record %+v", rules, r)
		}
		// The live seat and the away seat hear, in one message with the
		// deadline. The lead, told already, is not sent it again. The rule
		// read the lead's delivery, and no other.
		if got := f.sentTo(1); !slices.Equal(got, []string{fmt.Sprintf("urgent: [%s %s]", sid(11), sid(12))}) ||
			f.deps.published[1].signal != (core.AlertSignal{Type: signalPower, Level: "urgent", RaisedAt: at(0), Deadline: at(900), ExpiresAt: at(1800)}) {
			t.Fatalf("sent %v: %+v", got, f.deps.published[1].signal)
		}
		if lead := r.Projects[0].Lead; !slices.Equal(deps.asked, []string{lead.Delivery}) || len(r.Projects[0].Told) != 3 {
			t.Fatalf("read deliveries %v, lead %+v, told %+v", deps.asked, lead, r.Projects[0].Told)
		}
	})
	t.Run("signal_lead_step, the lead acknowledged", func(t *testing.T) {
		f, _ := newTimerFixture(t)
		f.must(f.report(0, core.SignalUrgent, 0, 900))
		r, _ := f.record()
		f.acked[r.Projects[0].Lead.Delivery] = true
		rules := f.sweep(120)
		// Nobody is sent anything: the lead is directing its seats.
		if r, _ := f.record(); !slices.Equal(rules, []string{core.RuleSignalLeadStep}) || r.Projects[0].Stage != stageLeadDirecting ||
			r.Projects[0].LeadStepEnds != nil || len(f.deps.published) != 1 {
			t.Fatalf("rules %v, record %+v, published %d", rules, r, len(f.deps.published))
		}
	})
	t.Run("signal_lead_step after the deadline, then signal_expired", func(t *testing.T) {
		f, _ := newTimerFixture(t)
		f.must(f.report(0, core.SignalUrgent, 0, 900))
		// One sweep an hour later applies both, in time order.
		rules := f.sweep(3600)
		r, _ := f.record()
		if !slices.Equal(rules, []string{core.RuleSignalExpired, core.RuleSignalLeadStep}) || r.Level != core.SignalUnknown || r.ExpiresAt != nil ||
			r.Projects[0].Stage != stageLeadTold || r.Projects[0].LeadStepEnds != nil || change(f) != (storage.Change{By: "rule", Name: core.RuleSignalExpired}) {
			t.Fatalf("rules %v, record %+v", rules, r)
		}
		// Nobody is sent an urgent whose deadline has passed. The lead, the
		// only session told, hears unknown once and is asked to pass it on.
		// Neither seat hears anything.
		if got := f.sentTo(1); !slices.Equal(got, []string{"unknown: [" + sid(10) + "]"}) || !f.deps.published[1].passOn {
			t.Fatalf("sent %v", got)
		}
	})
	t.Run("signal_expired", func(t *testing.T) {
		f, _ := newTimerFixture(t)
		f.must(f.report(0, core.SignalNotice, 0, 0))
		if rules := f.sweep(4*3600 - 1); len(rules) != 0 {
			t.Fatalf("applied %v before the expiry", rules)
		}
		if rules := f.sweep(4 * 3600); !slices.Equal(rules, []string{core.RuleSignalExpired}) {
			t.Fatalf("rules %v", rules)
		}
		if rules := f.sweep(5 * 3600); len(rules) != 0 || len(f.deps.published) != 2 {
			t.Fatalf("the expiry ran again: %v, %d messages", rules, len(f.deps.published))
		}
	})
	t.Run("at one instant the settling level is sent, not unknown", func(t *testing.T) {
		f, _ := newTimerFixture(t)
		f.must(f.report(0, core.SignalNotice, 0, 0))
		f.must(f.report(4*3600-120, core.SignalClear, 4*3600-120, 0)) // due at the instant the notice expires
		rules := f.sweep(4 * 3600)
		// The lead hears the clear and is never told the state is unknown.
		// Neither seat hears anything.
		if got := f.sentTo(1); !slices.Equal(rules, []string{core.RuleSignalSettled}) || !slices.Equal(got, []string{"clear: [" + sid(10) + "]"}) {
			t.Fatalf("rules %v, sent %v", rules, got)
		}
	})
	t.Run("settling holds the lead step", func(t *testing.T) {
		f, _ := newTimerFixture(t)
		f.must(f.report(0, core.SignalUrgent, 0, 900))
		f.must(f.report(60, core.SignalClear, 60, 0))
		// The step's time passes while the clear settles: it is not due.
		if due := f.due(150); len(due) != 0 {
			t.Fatalf("due while settling: %+v", due)
		}
		if rules := f.sweep(150); len(rules) != 0 || len(f.deps.published) != 1 {
			t.Fatalf("applied %v while settling", rules)
		}
		rules := f.sweep(180)
		// The clear is sent to the lead, and no seat ever hears the urgent.
		if got := f.sentTo(1); !slices.Equal(rules, []string{core.RuleSignalSettled}) || !slices.Equal(got, []string{"clear: [" + sid(10) + "]"}) {
			t.Fatalf("rules %v, sent %v", rules, got)
		}
	})
}

// Risk (R-07, the risk named in the work package): after a stop the rule's
// own time and the current time are confused. The lead's liveness and the
// membership must be read at the time the step ended, and the deadline
// compared with the current time.
func TestSignalLeadStepReadsTheWorldAtItsOwnTime(t *testing.T) {
	f, deps := newTimerFixture(t)
	f.must(f.report(0, core.SignalUrgent, 0, 900))
	var asked []time.Time
	f.service.deps.Leads = &fakeLeads{LiveLeadAtFunc: func(_ *storage.Tx, project string, at time.Time) (string, bool, error) {
		asked = append(asked, at)
		return deps.leads[project], true, nil
	}}
	if err := f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime.Add(500 * time.Second)) // a short stop: the deadline is still ahead
		return f.service.Apply(tx, core.Due{Deadline: testTime.Add(120 * time.Second), Rule: core.RuleSignalLeadStep, Subject: signalPower, Owner: "manager"})
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(asked, []time.Time{testTime.Add(120 * time.Second)}) {
		t.Fatalf("the lead was looked up at %v, want the end of the step", asked)
	}
	// Both seats hear: 400 s remain before the deadline.
	if got := f.sentTo(1); !slices.Equal(got, []string{fmt.Sprintf("urgent: [%s %s]", sid(11), sid(12))}) {
		t.Fatalf("sent %v", got)
	}
}

// Risk (FR-016, invariant 3): the arrival hook tells a lead outside the
// record's transaction, watches the wrong delivery afterwards, or writes the
// record when it told nobody.
func TestSignalLeadArrivalThroughTheHook(t *testing.T) {
	f, deps := newTimerFixture(t)
	arrive := f.arrive
	arrive(0, sid(10))
	if _, found := f.record(); found || len(f.deps.published) != 0 {
		t.Fatal("an arrival with no signal wrote a record or sent a message")
	}
	f.must(f.report(0, core.SignalUrgent, 0, 900))
	before, _ := f.record()
	arrive(10, sid(10))
	if after, _ := f.record(); after.Revision != before.Revision || len(f.deps.published) != 1 {
		t.Fatalf("a lead already told: revision %d -> %d, %d messages", before.Revision, after.Revision, len(f.deps.published))
	}
	deps.leads["alpha"] = sid(13)
	deps.present = append(deps.present, core.SessionView{ID: sid(13), Project: "alpha", Role: "lead", State: "idle"})
	arrive(30, sid(13))
	r, _ := f.record()
	stepped := core.AlertSignal{Type: signalPower, Level: "urgent", RaisedAt: at(0), Deadline: at(900), ExpiresAt: at(1800), AcknowledgeBy: at(120)}
	// The new lead alone is sent the level, as a lead, with the step's
	// original end. The old lead and both seats are sent nothing.
	if got := f.sentTo(1); !slices.Equal(got, []string{"urgent: [" + sid(13) + "]"}) || f.deps.published[1].signal != stepped ||
		r.Projects[0].Lead.Session != sid(13) || orNull(r.Projects[0].LeadStepEnds) != at(120) || len(r.Projects[0].Told) != 2 {
		t.Fatalf("sent %v %+v, record %+v", got, f.deps.published[1].signal, r.Projects)
	}
	// The step now reads the new lead's delivery.
	f.acked[r.Projects[0].Lead.Delivery] = true
	f.sweep(120)
	if r, _ := f.record(); r.Projects[0].Stage != stageLeadDirecting || !slices.Equal(deps.asked, []string{r.Projects[0].Lead.Delivery}) {
		t.Fatalf("stage %s, read %v", r.Projects[0].Stage, deps.asked)
	}
}

// Risk (FR-010, FR-016, WP06 review): the stage or the lead on record
// outlives the session it describes. Lead 20 acknowledged and left; lead 29
// has acknowledged nothing, so an earlier deadline must not treat the project
// as directed and leave the seats unheard.
func TestSignalDirectionEndsWithTheLeadThatGaveIt(t *testing.T) {
	directed := func(t *testing.T) *signalRig {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalUrgent, 2000)
		g.world.projects[0].acked = true
		g.wait(120)
		if g.rule(core.RuleSignalLeadStep, 120); g.project("example").Stage != stageLeadDirecting {
			t.Fatalf("lead 20 is not directing: %+v", g.r.Projects)
		}
		g.wait(80)
		return g
	}
	replace := func(g *signalRig) { // lead 20 has left and lead 29 is the live lead
		g.world.projects[0] = signalMembers{project: "example", lead: sid(29), sessions: []string{sid(23), sid(26), sid(29)}}
	}
	t.Run("300 s or less left: the seats are told at once", func(t *testing.T) {
		g := directed(t)
		replace(g)
		if g.arrive(sid(29)) != 1 || g.project("example").Stage != stageLeadTold {
			t.Fatalf("after lead 29 arrived: %+v", g.r.Projects)
		}
		g.wait(100)
		if g.report(core.SignalUrgent, 300) != 2 || g.project("example").Stage != stageSeatsTold {
			t.Fatalf("the earlier deadline: %+v", g.r.Projects)
		}
		// Lead 29 was given until 320 s on arrival. Both seats hear the earlier
		// deadline at once, and lead 29 hears it with nothing to acknowledge.
		// Lead 20 has left and hears nothing more.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack urgent", sid(23): "urgent", sid(26): "urgent"})
	})
	t.Run("more left: the new lead gets a lead step, and its silence tells the seats", func(t *testing.T) {
		g := directed(t)
		replace(g)
		g.arrive(sid(29))
		g.wait(100)
		if p := g.project("example"); g.report(core.SignalUrgent, 1000) != 1 || g.project("example").Stage != stageLeadTold ||
			orNull(g.project("example").LeadStepEnds) != at(320) || p.Lead.Session != sid(29) {
			t.Fatalf("the earlier deadline: %+v", g.r.Projects)
		}
		// Lead 29 alone hears it, with the time it was given on arrival, which
		// a repeat never moves later. Neither seat hears yet.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack urgent+ack", sid(23): "", sid(26): ""})
		g.world.projects[0].acked = false
		g.wait(20)
		if g.rule(core.RuleSignalLeadStep, 320) != 1 || g.project("example").Stage != stageSeatsTold {
			t.Fatalf("the end of lead 29's step: %+v", g.r.Projects)
		}
		// Lead 29 stayed silent: both seats hear. Lead 29 is not sent it again.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack urgent+ack", sid(23): "urgent", sid(26): "urgent"})
	})
	t.Run("the directing lead itself comes back: it keeps directing", func(t *testing.T) {
		g := directed(t)
		if g.arrive(sid(20)) != 0 || g.project("example").Stage != stageLeadDirecting {
			t.Fatalf("after lead 20 came back: %+v", g.r.Projects)
		}
		g.wait(100)
		g.report(core.SignalUrgent, 1000)
		// Lead 20 hears the earlier deadline with nothing to acknowledge and
		// still directs. Neither seat hears.
		if g.project("example").Stage != stageLeadDirecting {
			t.Fatalf("stage %s", g.project("example").Stage)
		}
		g.heardBy(map[string]string{sid(20): "urgent+ack urgent", sid(23): "", sid(26): ""})
	})
	t.Run("another lead is live with no arrival recorded: it is not taken for the directing one", func(t *testing.T) {
		g := directed(t)
		replace(g)
		g.wait(100)
		g.report(core.SignalUrgent, 1000)
		// Lead 29 hears as a lead with a step to acknowledge. Neither seat
		// hears yet, and lead 20, who left, hears nothing more.
		if p := g.project("example"); p.Stage != stageLeadTold || orNull(p.LeadStepEnds) != at(420) {
			t.Fatalf("the earlier deadline: %+v", p)
		}
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack", sid(23): "", sid(26): ""})
	})
}

// Risk (FR-009, FR-016, final review): lead 20 acknowledged, directed and
// left. Lead 29 takes over and is told with no time to acknowledge by, so no
// step ever ends: if lead 29 stays silent the seats never hear from the bus.
func TestSignalLeadWhoTakesOverGetsATimeLimit(t *testing.T) {
	// Lead 20 was told an urgent with its deadline at 2000 s, acknowledged it
	// and was directing from 120 s. It has left, lead 29 is the live lead, and
	// the time is the given second.
	takenOver := func(t *testing.T, second int) *signalRig {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalUrgent, 2000)
		g.world.projects[0].acked = true
		g.wait(120)
		if g.rule(core.RuleSignalLeadStep, 120); g.project("example").Stage != stageLeadDirecting {
			t.Fatalf("lead 20 is not directing: %+v", g.r.Projects)
		}
		g.world.projects[0] = signalMembers{project: "example", lead: sid(29), sessions: []string{sid(23), sid(26), sid(29)}}
		g.wait(second - 120)
		return g
	}
	// stepped is lead 29 told at 200 s with a step of its own, ending at 320 s.
	stepped := func(t *testing.T) *signalRig {
		g := takenOver(t, 200)
		if p := g.project("example"); g.arrive(sid(29)) != 1 || g.project("example").Stage != stageLeadTold ||
			orNull(g.project("example").LeadStepEnds) != at(320) || p.Lead.Session != sid(20) || g.project("example").Lead.Session != sid(29) {
			t.Fatalf("after lead 29 arrived: %+v", g.r.Projects)
		}
		// Lead 29 alone hears, with a time to acknowledge by. Neither seat
		// hears yet, and lead 20, who left, hears nothing more.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack", sid(23): "", sid(26): ""})
		return g
	}
	t.Run("the new lead stays silent: the seats are told when its step ends", func(t *testing.T) {
		g := stepped(t)
		g.world.projects[0].acked = false
		g.wait(120)
		if g.rule(core.RuleSignalLeadStep, 320) != 1 || g.project("example").Stage != stageSeatsTold {
			t.Fatalf("the end of lead 29's step: %+v", g.r.Projects)
		}
		// Both seats hear. Lead 29 is not sent it again, and lead 20 hears nothing.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack", sid(23): "urgent", sid(26): "urgent"})
	})
	t.Run("the new lead acknowledges: it directs, and the seats are not told", func(t *testing.T) {
		g := stepped(t)
		g.world.projects[0].acked = true
		g.wait(120)
		if g.rule(core.RuleSignalLeadStep, 320) != 0 || g.project("example").Stage != stageLeadDirecting {
			t.Fatalf("the end of lead 29's step: %+v", g.r.Projects)
		}
		// Neither seat hears: lead 29 directs them. Nobody is sent anything more.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack", sid(23): "", sid(26): ""})
	})
	t.Run("the arrival is recorded twice: one message and one step", func(t *testing.T) {
		g := stepped(t)
		g.wait(60)
		before := g.r
		if g.arrive(sid(29)) != 0 || !reflect.DeepEqual(g.r, before) {
			t.Fatalf("the second arrival changed the record: %+v", g.r.Projects)
		}
		// Lead 29 is not told twice and its step keeps its end. Neither seat hears.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack", sid(23): "", sid(26): ""})
	})
	for _, second := range []int{1700, 1999} {
		t.Run(fmt.Sprintf("at %d s, 300 s or less before the deadline: the seats are told on arrival", second), func(t *testing.T) {
			g := takenOver(t, second)
			if p := g.project("example"); g.arrive(sid(29)) != 2 || g.project("example").Stage != stageSeatsTold || g.project("example").LeadStepEnds != nil || p.Stage != stageLeadDirecting {
				t.Fatalf("after lead 29 arrived: %+v", g.r.Projects)
			}
			// Lead 29 hears with nothing to acknowledge by, and both seats hear
			// at once. Lead 20, who left, hears nothing more.
			g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent", sid(23): "urgent", sid(26): "urgent"})
			if g.arrive(sid(29)) != 0 {
				t.Fatal("a second arrival sent a message")
			}
		})
	}
	for _, second := range []int{2000, 2100} {
		t.Run(fmt.Sprintf("at %d s, the deadline has passed: the new lead alone is told, with no step", second), func(t *testing.T) {
			g := takenOver(t, second)
			if p := g.project("example"); g.arrive(sid(29)) != 1 || g.project("example").Stage != stageLeadTold || g.project("example").LeadStepEnds != nil || p.Stage != stageLeadDirecting {
				t.Fatalf("after lead 29 arrived: %+v", g.r.Projects)
			}
			// Lead 29 is sent the urgent with nothing to acknowledge by.
			// Neither seat is newly told of a deadline that has passed, and
			// lead 20 hears nothing more.
			g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent", sid(23): "", sid(26): ""})
		})
	}
	t.Run("a drop is settling: the new step is held, and ends when the drop is sent", func(t *testing.T) {
		g := takenOver(t, 190)
		g.report(core.SignalNotice, 0)
		g.wait(10)
		if g.arrive(sid(29)) != 1 || orNull(g.project("example").LeadStepEnds) != at(320) || g.r.Settling == nil {
			t.Fatalf("after lead 29 arrived: %+v", g.r)
		}
		if g.settle() != 1 || g.project("example").LeadStepEnds != nil || g.project("example").Stage != stageLeadTold {
			t.Fatalf("after the drop was sent: %+v", g.r)
		}
		// Lead 29 hears the urgent and the drop. Neither seat was told, and
		// neither is now. Lead 20, who left, hears nothing more.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack notice", sid(23): "", sid(26): ""})
	})
	t.Run("a drop is settling and the level comes back: the new step resumes with its end", func(t *testing.T) {
		g := takenOver(t, 190)
		g.report(core.SignalNotice, 0)
		g.wait(10)
		g.arrive(sid(29))
		g.wait(50)
		if g.report(core.SignalUrgent, 1750) != 0 || g.r.Settling != nil || orNull(g.project("example").LeadStepEnds) != at(320) {
			t.Fatalf("after urgent came back: %+v", g.r)
		}
		g.world.projects[0].acked = false
		g.wait(70)
		if g.rule(core.RuleSignalLeadStep, 320) != 1 || g.project("example").Stage != stageSeatsTold {
			t.Fatalf("the resumed step: %+v", g.r.Projects)
		}
		// Lead 29 stayed silent: both seats hear. Lead 29 is not sent it again.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent+ack", sid(23): "urgent", sid(26): "urgent"})
	})
	t.Run("the project is first recorded by the arrival", func(t *testing.T) {
		g := newSignalRig(t)
		if g.report(core.SignalUrgent, 900) != 0 || len(g.r.Projects) != 0 {
			t.Fatalf("with no project: %+v", g.r)
		}
		g.world.projects = []signalMembers{oneProject()}
		g.wait(30)
		if g.arrive(sid(20)) != 1 || g.project("example").Stage != stageLeadTold || orNull(g.project("example").LeadStepEnds) != at(150) {
			t.Fatalf("the new project's lead: %+v", g.r.Projects)
		}
		// The lead alone hears, with a time to acknowledge by. Neither seat hears yet.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(23): "", sid(26): ""})
		g.wait(120)
		if g.rule(core.RuleSignalLeadStep, 150) != 1 || g.project("example").Stage != stageSeatsTold {
			t.Fatalf("the end of the step: %+v", g.r.Projects)
		}
		// The lead stayed silent: both seats hear, and the lead is not sent it again.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(23): "urgent", sid(26): "urgent"})
	})
	t.Run("the policy is read from the current settings", func(t *testing.T) {
		// The urgent was sent under leads, which gives no step. The setting is
		// leads_then_seats when lead 29 arrives, so lead 29 has one.
		g := newSignalRig(t, oneProject())
		g.world.urgent = core.SignalPolicy{Deliver: core.DeliverLeads}
		g.report(core.SignalUrgent, 2000)
		if p := g.project("example"); p.Stage != stageLeadTold || p.LeadStepEnds != nil {
			t.Fatalf("under leads: %+v", p)
		}
		g.world.urgent = core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 60}
		g.world.projects[0] = signalMembers{project: "example", lead: sid(29), sessions: []string{sid(23), sid(26), sid(29)}}
		g.wait(200)
		if g.arrive(sid(29)) != 1 || orNull(g.project("example").LeadStepEnds) != at(260) {
			t.Fatalf("after lead 29 arrived: %+v", g.r.Projects)
		}
		// Lead 20 was told under leads, with nothing to acknowledge by. Lead 29
		// has a time. Neither seat hears yet.
		g.heardBy(map[string]string{sid(20): "urgent", sid(29): "urgent+ack", sid(23): "", sid(26): ""})
	})
	// What the rule leaves alone: no step starts, and nobody but the new lead hears.
	for _, tc := range []struct {
		name   string
		policy core.SignalPolicy // the urgent policy in force at the arrival
		open   func(g *signalRig)
		stage  string
		heard  map[string]string
	}{
		{"the policy is leads now", core.SignalPolicy{Deliver: core.DeliverLeads}, nil, stageLeadTold,
			map[string]string{sid(20): "urgent+ack", sid(29): "urgent", sid(23): "", sid(26): ""}},
		{"the policy is all now", core.SignalPolicy{Deliver: core.DeliverAll}, nil, stageLeadTold,
			map[string]string{sid(20): "urgent+ack", sid(29): "urgent", sid(23): "", sid(26): ""}},
		{"the level has settled to notice", core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 120},
			func(g *signalRig) { // the drop is sent while the project has no live lead
				g.world.projects[0].lead = ""
				g.report(core.SignalNotice, 0)
				g.settle()
				g.world.projects[0].lead = sid(29)
			}, stageLeadTold,
			map[string]string{sid(20): "urgent+ack", sid(29): "notice", sid(23): "", sid(26): ""}},
		{"the level is unknown", core.SignalPolicy{Deliver: core.DeliverLeadsThenSeats, LeadStepSeconds: 120},
			func(g *signalRig) { g.wait(2700); g.rule(core.RuleSignalExpired, 2900) }, stageLeadTold,
			map[string]string{sid(20): "urgent+ack", sid(29): "unknown+pass", sid(23): "", sid(26): ""}},
	} {
		t.Run(tc.name+": as before", func(t *testing.T) {
			g := takenOver(t, 200)
			if g.world.urgent = tc.policy; tc.open != nil {
				tc.open(g)
			}
			if g.arrive(sid(29)) != 1 || g.project("example").Stage != tc.stage || g.project("example").LeadStepEnds != nil {
				t.Fatalf("after lead 29 arrived: %+v", g.r.Projects)
			}
			g.heardBy(tc.heard)
		})
	}
	t.Run("the seats were told already: as before", func(t *testing.T) {
		g := newSignalRig(t, oneProject())
		g.report(core.SignalUrgent, 2000)
		g.wait(120)
		g.rule(core.RuleSignalLeadStep, 120)
		g.world.projects[0] = signalMembers{project: "example", lead: sid(29), sessions: []string{sid(23), sid(26), sid(29)}}
		g.wait(80)
		if g.arrive(sid(29)) != 1 || g.project("example").Stage != stageSeatsTold || g.project("example").LeadStepEnds != nil {
			t.Fatalf("after lead 29 arrived: %+v", g.r.Projects)
		}
		// Lead 29 hears once, with nothing to acknowledge by. The seats, told
		// when lead 20's step ended, are not sent it a second time.
		g.heardBy(map[string]string{sid(20): "urgent+ack", sid(29): "urgent", sid(23): "urgent", sid(26): "urgent"})
	})
}

// Risk (FR-009, FR-016, invariant 3): the takeover step exists in the
// decision and is lost on the way to the store, the message or the sweep: the
// new lead's message carries no time, the held step comes due while a drop
// settles, or its end tells nobody.
func TestSignalTakeoverStepThroughTheHook(t *testing.T) {
	f, deps := newTimerFixture(t)
	f.must(f.report(0, core.SignalUrgent, 0, 560))
	r, _ := f.record()
	f.acked[r.Projects[0].Lead.Delivery] = true
	if f.sweep(120); func() string { r, _ := f.record(); return r.Projects[0].Stage }() != stageLeadDirecting {
		t.Fatal("lead 10 is not directing")
	}
	// Lead 10 leaves and lead 13 takes over while a drop is settling.
	deps.leads["alpha"], deps.present[0] = sid(13), core.SessionView{ID: sid(13), Project: "alpha", Role: "lead", State: "idle"}
	f.must(f.report(150, core.SignalNotice, 150, 0))
	f.arrive(160, sid(13))
	r, _ = f.record()
	// Lead 13 alone is sent the urgent, with the earlier of 160 + 120 s and
	// 560 - 300 s to acknowledge by. Neither seat is sent anything.
	told := core.AlertSignal{Type: signalPower, Level: "urgent", RaisedAt: at(0), Deadline: at(560), ExpiresAt: at(1460), AcknowledgeBy: at(260)}
	if got := f.sentTo(1); !slices.Equal(got, []string{"urgent: [" + sid(13) + "]"}) || f.deps.published[1].signal != told ||
		r.Projects[0].Stage != stageLeadTold || orNull(r.Projects[0].LeadStepEnds) != at(260) || r.Projects[0].Lead.Session != sid(13) {
		t.Fatalf("sent %v %+v, record %+v", got, f.deps.published[1].signal, r.Projects)
	}
	// The step's time passes while the drop settles: it is held.
	if due := f.due(265); len(due) != 0 {
		t.Fatalf("due while settling: %+v", due)
	}
	// The level comes back with the same deadline. Nothing is sent again, and
	// the held step ends at once: lead 13 stayed silent, so both seats hear.
	// Lead 13 is not sent it again, and lead 10, who left, hears nothing.
	if answer := f.must(f.report(265, core.SignalUrgent, 265, 295)); answer.Effect != "none" {
		t.Fatalf("urgent came back: %+v", answer)
	}
	rules := f.sweep(266)
	r, _ = f.record()
	if got := f.sentTo(2); !slices.Equal(rules, []string{core.RuleSignalLeadStep}) || !slices.Equal(got, []string{fmt.Sprintf("urgent: [%s %s]", sid(11), sid(12))}) ||
		r.Projects[0].Stage != stageSeatsTold || !slices.Equal(deps.asked[len(deps.asked)-1:], []string{r.Projects[0].Lead.Delivery}) {
		t.Fatalf("rules %v, sent %v, record %+v", rules, got, r.Projects)
	}
}

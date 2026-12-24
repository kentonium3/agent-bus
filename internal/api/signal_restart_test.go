package api

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

// signalRestart is one project with a live lead and a live worker on a real
// store that the test stops and reopens. Leases last an hour, so a session
// stays live through a lead step.
type signalRestart struct {
	handoverFixture
	clock    *adjustableClock
	settings *adminsettings.Settings
	start    time.Time
}

func newSignalRestart(t *testing.T) *signalRestart {
	t.Helper()
	clock := &adjustableClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	f := &signalRestart{handoverFixture: newHandoverFixture(t, clock, false), clock: clock, start: clock.at}
	f.settings = settingsWith(t, func(file *adminsettings.File) {
		file.Defaults["session_lease_seconds"] = 3600
		file.SignalDelivery = map[string]map[string]adminsettings.SignalLevel{"power": {}}
	})
	f.restart()
	f.ok(f.post("signal/issue", wiringOperator, "signal-producer", map[string]any{
		"name": "ups", "types": []string{"power"}, "bearer_sha256": wiringHash(signalProducer),
	}), http.StatusCreated, nil)
	f.heard(hoLead) // a read renews each lease under the hour-long setting
	f.heard(hoWorker)
	return f
}

// at moves the clock to a second of the test.
func (f *signalRestart) at(second int) { f.clock.at = f.start.Add(time.Duration(second) * time.Second) }

func (f *signalRestart) time(second int) string {
	return contract.FormatTime(f.start.Add(time.Duration(second) * time.Second))
}

// restart stops the controller and starts it at the clock's time: the store
// is closed and reopened, and the start-up rules run before anything else.
func (f *signalRestart) restart() {
	f.t.Helper()
	attachMust(f.t, f.store.Close())
	f.store = openRestoreStore(f.t, f.root)
	app := wire(f.store, f.store.Owner("membership"), f.clock, testOrigin, "example", nil, f.root, Config{settings: f.settings})
	attachMust(f.t, app.start(f.store, f.clock))
	f.h = newHandler(f.store, testOrigin, f.clock, app).(*handler)
}

func (f *signalRestart) sweep() {
	f.t.Helper()
	attachMust(f.t, f.h.app.Sweeper.Sweep(f.clock.at))
}

func (f *signalRestart) emit(level string, deadlineSeconds int) {
	f.t.Helper()
	f.ok(emitSignal(f.handoverFixture, level, deadlineSeconds), http.StatusOK, nil)
}

// heard is every signal message a session holds, in order: the level, "+ack"
// for a lead asked to acknowledge and "+pass" for one asked to pass it on.
func (f *signalRestart) heard(bearer string) []string {
	f.t.Helper()
	heard := []string{}
	bodies, acknowledgeBy := signalInbox(f.handoverFixture, bearer)
	for i, body := range bodies {
		word := "?"
		for text, level := range map[string]string{"Mains power is out": core.SignalNotice, "expects to lose power": core.SignalUrgent,
			"Mains power is back": core.SignalClear, "The state of the power is unknown": core.SignalUnknown} {
			if strings.Contains(body, text) {
				word = level
			}
		}
		if acknowledgeBy[i] != "" {
			word += "+ack"
		}
		if strings.HasSuffix(body, "Tell any seats you stopped.") {
			word += "+pass"
		}
		heard = append(heard, word)
	}
	return heard
}

// hears fails unless the lead and the worker hold exactly these messages.
func (f *signalRestart) hears(when string, lead, worker []string) {
	f.t.Helper()
	if got := f.heard(hoLead); !slices.Equal(got, lead) {
		f.t.Fatalf("%s: the lead holds %v, want %v", when, got, lead)
	}
	if got := f.heard(hoWorker); !slices.Equal(got, worker) {
		f.t.Fatalf("%s: the worker holds %v, want %v", when, got, worker)
	}
}

type signalStatusRead struct {
	Signals []struct {
		Level, Reported string
		RaisedAt        string  `json:"raised_at"`
		ExpiresAt       *string `json:"expires_at"`
		Projects        []struct {
			Stage        string
			LeadStepEnds *string `json:"lead_step_ends"`
			Told         []struct {
				Session      string
				Acknowledged bool
			}
		}
	}
	Producers []struct {
		ID, Name string
		Valid    bool
	}
}

func (f *signalRestart) status() (read signalStatusRead, raw string) {
	f.t.Helper()
	w := respond(f.h, request(http.MethodGet, "/v1/signal/status", "", wiringOperator))
	f.ok(w, http.StatusOK, &read)
	if len(read.Signals) != 1 {
		f.t.Fatalf("signals %s", w.Body)
	}
	return read, w.Body.String()
}

// Risk (FR-015, post-plan finding 1): after a long stop the start-up sends an
// urgent whose deadline has passed, sends unknown more than once, or tells a
// session that was never told of the danger.
func TestSignalStartAfterALongStop(t *testing.T) {
	f := newSignalRestart(t)
	f.emit(core.SignalUrgent, 600)
	f.hears("before the stop", []string{"urgent+ack"}, []string{})
	f.at(60) // stopped before the lead step ends, and started an hour later
	f.at(60 + 3600)
	f.restart()
	// The lead, the only session told, hears unknown once and is asked to
	// pass it on. The worker is sent nothing: no urgent whose deadline has
	// passed, and no unknown about a danger it never heard of.
	f.hears("after the start", []string{"urgent+ack", "unknown+pass"}, []string{})
	status, _ := f.status()
	if s := status.Signals[0]; s.Level != core.SignalUnknown || s.ExpiresAt != nil || s.RaisedAt != f.time(0) ||
		s.Projects[0].Stage != "lead_told" || s.Projects[0].LeadStepEnds != nil || len(s.Projects[0].Told) != 1 {
		t.Fatalf("status %+v", s)
	}
	// Nothing is due again: a sweep and a second start send nothing more.
	f.sweep()
	f.at(60 + 3600 + 60)
	f.restart()
	f.hears("after a second start", []string{"urgent+ack", "unknown+pass"}, []string{})
}

// Risk (FR-015): a clear that was settling when the controller stopped is
// lost, or replaced by unknown because the old level expired during the stop.
func TestSignalClearSettlingThroughAStop(t *testing.T) {
	f := newSignalRestart(t)
	f.emit(core.SignalUrgent, 600)
	f.at(120)
	f.sweep() // the lead was silent: the worker is told
	f.hears("after the lead step", []string{"urgent+ack"}, []string{"urgent"})
	f.at(130)
	f.emit(core.SignalClear, 0)
	f.at(130 + 2*3600) // stopped while settling; the urgent level expired at 1500 s
	f.restart()
	// Both sessions told hear the clear, once. Neither hears unknown. The
	// lead is not asked to pass it on: the bus told its seat itself.
	f.hears("after the start", []string{"urgent+ack", "clear"}, []string{"urgent", "clear"})
	if status, _ := f.status(); status.Signals[0].Level != core.SignalClear || len(status.Signals[0].Projects) != 0 {
		t.Fatalf("status %+v", status.Signals[0])
	}
}

// Risk (FR-009, FR-015, R-07): a restart moves the end of a running lead
// step, loses it, or judges the lead's acknowledgement at the wrong time.
func TestSignalLeadStepThroughARestart(t *testing.T) {
	t.Run("restarted during the step: it ends at its original time", func(t *testing.T) {
		f := newSignalRestart(t)
		f.emit(core.SignalUrgent, 900)
		f.at(60)
		f.restart()
		status, _ := f.status()
		if p := status.Signals[0].Projects[0]; p.LeadStepEnds == nil || *p.LeadStepEnds != f.time(120) || status.Signals[0].RaisedAt != f.time(0) {
			t.Fatalf("after the restart: %+v", status.Signals[0])
		}
		f.at(119)
		f.sweep()
		f.hears("one second before the end", []string{"urgent+ack"}, []string{})
		f.at(120)
		f.sweep()
		f.hears("at the end", []string{"urgent+ack"}, []string{"urgent"})
	})
	t.Run("stopped over the end of the step, the deadline still ahead: the worker is told at the start", func(t *testing.T) {
		f := newSignalRestart(t)
		f.emit(core.SignalUrgent, 900)
		f.at(60)
		f.at(300)
		f.restart()
		// The worker is told once, with 600 s left. The lead is not sent the
		// level a second time.
		f.hears("after the start", []string{"urgent+ack"}, []string{"urgent"})
		f.sweep()
		f.hears("after a sweep", []string{"urgent+ack"}, []string{"urgent"})
	})
	t.Run("the lead acknowledged before the stop: it is directing", func(t *testing.T) {
		f := newSignalRestart(t)
		f.emit(core.SignalUrgent, 900)
		var read struct {
			Items []struct{ Delivery struct{ ID string } }
		}
		f.ok(respond(f.h, request(http.MethodGet, "/v1/message/read?kind=alert", "", hoLead)), http.StatusOK, &read)
		f.at(30)
		f.ok(f.post("message/ack", hoLead, "signal-ack", map[string]any{"deliveries": []string{read.Items[0].Delivery.ID}}), http.StatusOK, nil)
		f.at(300)
		f.restart()
		status, _ := f.status()
		if p := status.Signals[0].Projects[0]; p.Stage != "lead_directing" || p.LeadStepEnds != nil || len(p.Told) != 1 || !p.Told[0].Acknowledged {
			t.Fatalf("after the start: %+v", p)
		}
		// The worker is sent nothing: its lead is directing it.
		if got := f.heard(hoWorker); len(got) != 0 {
			t.Fatalf("the worker holds %v", got)
		}
	})
}

// Risk (NFR-001, invariant 3): a stop between two commits of an episode loses
// a message or sends one twice. The episode is run with a stop and a start
// around every commit, and must leave what an unbroken run leaves.
func TestSignalEpisodeWithAStopAroundEveryCommit(t *testing.T) {
	for _, stops := range []bool{false, true} {
		f := newSignalRestart(t)
		stop := func() {
			if stops {
				f.restart()
			}
		}
		stop()
		f.emit(core.SignalUrgent, 900) // commit 1: the lead is told
		stop()
		f.at(120)
		f.sweep() // commit 2: the lead step ends and the worker is told
		stop()
		f.at(200)
		f.emit(core.SignalClear, 0) // commit 3: the clear starts settling
		stop()
		f.at(320)
		f.sweep() // commit 4: the clear is sent
		stop()
		f.at(400)
		f.sweep()
		stop()
		// Each session told hears the urgent level once and the clear once.
		f.hears("with stops: "+map[bool]string{true: "yes", false: "no"}[stops], []string{"urgent+ack", "clear"}, []string{"urgent", "clear"})
	}
}

// Risk (FR-022, C-001): signal.status answers a producer or a session, or
// shows a credential's secret or hash.
func TestSignalStatusIsForTheOperatorOnly(t *testing.T) {
	f := newSignalRestart(t)
	f.emit(core.SignalUrgent, 900)
	for _, bearer := range []string{signalProducer, hoLead, wiringBase} {
		w := respond(f.h, onConnection(request(http.MethodGet, "/v1/signal/status", "", bearer), hostPeer, controllerAddr))
		if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), `"code":"forbidden"`) || strings.Contains(w.Body.String(), `"signals"`) {
			t.Fatalf("%s: HTTP %d %s", bearer, w.Code, w.Body)
		}
	}
	status, raw := f.status()
	if len(status.Producers) != 1 || status.Producers[0].Name != "ups" || !status.Producers[0].Valid || !strings.HasPrefix(status.Producers[0].ID, "c-") {
		t.Fatalf("producers %s", raw)
	}
	for _, secret := range []string{signalProducer, wiringHash(signalProducer), "sha256", "hash"} {
		if strings.Contains(raw, secret) {
			t.Fatalf("the status carries %q: %s", secret, raw)
		}
	}
	if !strings.Contains(raw, `"scope":{"origin":"`+testOrigin+`"}`) {
		t.Fatalf("the status names no origin: %s", raw)
	}
}

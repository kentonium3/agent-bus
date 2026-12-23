package api

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Risk: a worker whose lease has lapsed, but whom no sweep has yet made away,
// is still treated as live by a reader of the stored state (D109, review r1).
// A stall fires for the worker while the project has no lead; the worker then
// lapses, and the next lead arrives before any sweep.
func TestUnsweptLapsedWorkerIsNotLive(t *testing.T) {
	for _, rule := range []string{core.RuleNotBegun, core.RuleInactive} {
		t.Run(rule, func(t *testing.T) {
			f, clock, _ := newSweepFixture(t, nil)
			delivery := assignStallWork(f, rule)
			var instructions struct{ Digest string }
			f.ok(respond(f.h, request("GET", "/v1/governance/inspect", "", hoLead)), 200, &instructions)
			f.ok(f.post("session/leave", hoLead, "lead-leaves", map[string]any{}), 200, nil)

			stallAt := stallDeadline(f, rule, delivery)
			// The worker stays live until the stall has fired.
			deadline := keepLive(f, clock, stallAt, map[string]string{f.worker: hoWorker}, f.worker)
			clock.at = stallAt
			attachMust(t, f.h.app.Sweeper.Sweep(clock.at))
			if stall := f.delivery(delivery)["stall"]; stall == nil || stall.(map[string]any)["rule"] != rule {
				t.Fatalf("stall after the %s deadline = %v", rule, stall)
			}

			// The lease lapses and nothing sweeps.
			clock.at = deadline.Add(status.PendingStall)
			const successor = "example-unswept-successor"
			var joined struct{ Intent core.IntentView }
			f.ok(f.post("session/join", wiringBase, successor, map[string]any{
				"role": "lead", "project": wiringProject, "workspace_ref": "example-workspace",
				"conversation_ref": successor, "bearer_sha256": wiringHash(successor),
			}), 200, &joined)
			f.digest = instructions.Digest
			lead := f.mint(joined.Intent, successor)

			alerts := func() []core.AlertEvent { return ruleAlerts(f, successor, rule) }
			if got := alerts(); len(got) != 0 {
				t.Errorf("the arriving lead was sent the %s alert of a worker that had lapsed: %+v", rule, got)
			}

			// Role mail finds no live worker; mail addressed to the session is kept for its return.
			send := func(key, to string) (int, string) {
				w := f.post("message/send", successor, key, map[string]any{
					"kind": "question", "body": "Example.", "project": wiringProject, "session": lead, "to": []string{to},
				})
				var envelope struct{ Code string }
				attachMust(t, json.Unmarshal(w.Body.Bytes(), &envelope))
				return w.Code, envelope.Code
			}
			if status, code := send("role-send", "role:worker"); status != 409 || code != string(contract.CodeRoleVacant) {
				t.Errorf("role send to a sole lapsed worker = %d %s, want 409 role_vacant", status, code)
			}
			if status, code := send("direct-send", f.worker); status != 201 {
				t.Errorf("direct send to the lapsed worker = %d %s, want 201", status, code)
			}

			var view status.StatusData
			f.ok(respond(f.h, request("GET", "/v1/controller/status", "", wiringOperator)), 200, &view)
			if len(view.StalledPending) != 0 {
				t.Errorf("status lists the lapsed worker under stalled pending: %+v", view.StalledPending)
			}

			// None of these reads applied the lapse; the sweep does, and still publishes nothing.
			attachMust(t, f.store.View(func(tx *storage.Tx) error {
				state, _, err := f.h.app.Membership.State(tx, f.worker)
				if err == nil && state == "away" {
					t.Error("a read stored the lapse")
				}
				return err
			}))
			attachMust(t, f.h.app.Sweeper.Sweep(clock.at))
			if got := alerts(); len(got) != 0 {
				t.Errorf("after the sweep the lead holds the ended %s alert: %+v", rule, got)
			}
		})
	}
}

// stallDeadline returns the deadline of rule for the delivery.
func stallDeadline(f handoverFixture, rule, delivery string) time.Time {
	f.t.Helper()
	var at time.Time
	attachMust(f.t, f.store.View(func(tx *storage.Tx) error {
		due, err := f.h.app.Messaging.Due(tx, f.h.clock.Now().Add(24*time.Hour))
		for _, entry := range due {
			if entry.Rule == rule && entry.Subject == delivery {
				at = entry.Deadline
			}
		}
		return err
	}))
	if at.IsZero() {
		f.t.Fatalf("no %s deadline for the assignment", rule)
	}
	return at
}

// keepLive refreshes the sessions, each just before its lease ends, until
// every lease outlasts until. It never sweeps. It returns the first session's
// lease deadline.
func keepLive(f handoverFixture, clock *adjustableClock, until time.Time, sessions map[string]string, first string) time.Time {
	f.t.Helper()
	lease := func(id string) (at time.Time) {
		attachMust(f.t, f.store.View(func(tx *storage.Tx) error {
			view, _, err := f.h.app.Membership.Session(tx, id)
			if err == nil {
				at, err = contract.ParseTime(view.LeaseDeadline)
			}
			return err
		}))
		return at
	}
	for i := 0; i < 1000; i++ {
		next := ""
		for id := range sessions {
			if at := lease(id); !at.After(until) && (next == "" || at.Before(lease(next))) {
				next = id
			}
		}
		if next == "" {
			return lease(first)
		}
		clock.at = lease(next).Add(-time.Second)
		f.ok(f.post("session/refresh", sessions[next], fmt.Sprintf("keep-live-%d", i), map[string]any{}), 200, nil)
	}
	f.t.Fatal("leases never outlasted the deadline")
	return time.Time{}
}

func ruleAlerts(f handoverFixture, bearer, rule string) (found []core.AlertEvent) {
	f.t.Helper()
	var inbox struct {
		Items []struct {
			Message struct{ Alert *core.AlertEvent }
		}
	}
	f.ok(respond(f.h, request("GET", "/v1/message/read?kind=alert", "", bearer)), 200, &inbox)
	for _, item := range inbox.Items {
		if alert := item.Message.Alert; alert != nil && alert.Rule == rule {
			found = append(found, *alert)
		}
	}
	return found
}

func assignStallWork(f handoverFixture, rule string) string {
	f.t.Helper()
	var work struct{ Delivery struct{ ID string } }
	f.ok(f.post("work/assign", hoLead, "assign", map[string]any{
		"assignee": f.worker, "subject": "Example", "body": "Example work.", "allow_not_wake_ready": true,
	}), 201, &work)
	if rule == core.RuleInactive {
		f.ok(f.post("work/begin", hoWorker, "begin", map[string]any{"delivery": work.Delivery.ID}), 200, nil)
	}
	return work.Delivery.ID
}

// Risk: judging the holder at the sweep's own time ends a stall that came
// before the lapse. A held sweep applies deadlines in order: the stall fires
// while the worker is still live and its alert is published, then the lapse
// ends it and the message stays as history.
func TestHeldSweepPublishesAStallBeforeTheLapse(t *testing.T) {
	for _, rule := range []string{core.RuleNotBegun, core.RuleInactive} {
		t.Run(rule, func(t *testing.T) {
			f, clock, _ := newSweepFixture(t, nil)
			delivery := assignStallWork(f, rule)
			stallAt := stallDeadline(f, rule, delivery)
			deadline := keepLive(f, clock, stallAt, map[string]string{f.worker: hoWorker, f.lead: hoLead}, f.worker)
			keepLive(f, clock, deadline.Add(time.Second), map[string]string{f.lead: hoLead}, f.lead)
			clock.at = deadline.Add(time.Second)
			attachMust(t, f.h.app.Sweeper.Sweep(clock.at))
			// The alert carries the episode the stall fired in, not the one the lapse opens.
			episode := map[string]uint64{core.RuleNotBegun: 1, core.RuleInactive: 2}[rule]
			if got := ruleAlerts(f, hoLead, rule); len(got) != 1 || got[0].Delivery != delivery || got[0].Episode != episode {
				t.Fatalf("%s alerts after a held sweep = %+v, want the one that preceded the lapse, episode %d", rule, got, episode)
			}
			if got := f.delivery(delivery); got["stall"] != nil {
				t.Fatalf("the lapse left the stall recorded: %+v", got["stall"])
			}
		})
	}
}

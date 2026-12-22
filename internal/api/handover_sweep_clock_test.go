package api

import (
	"bytes"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func newSweepFixture(t *testing.T, proof func(string, string, string, uint64) bool) (handoverFixture, *adjustableClock, *bytes.Buffer) {
	clock := &adjustableClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	f := newHandoverFixture(t, clock, false)
	logs := new(bytes.Buffer)
	attachMust(t, f.store.Close())
	f.store = openRestoreStore(t, f.root)
	logger := serverLogger(logs, clock)
	f.members = f.store.Owner("membership")
	app := wire(f.store, f.members, clock, testOrigin, "example", logger, f.root, Config{ProviderProof: proof, settings: settingsWith(t, nil)})
	logger.SetOperations(logOperations(app.Ops))
	f.h = newHandler(f.store, testOrigin, clock, app).(*handler)
	return f, clock, logs
}

func TestSweepHandoverAtDeadline(t *testing.T) {
	f, clock, logs := newSweepFixture(t, nil)
	active, confirmed := f.send("active", f.worker), f.send("confirmed", f.worker)
	original := f.delivery(active)
	clock.at = clock.at.Add(time.Second)
	claim := f.checkClaim(active, f.claim(active, hoWorker, "active-claim"))
	early := f.checkClaim(confirmed, f.claim(confirmed, hoWorker, "confirmed-claim"))
	deadline, err := contract.ParseTime(claim.Lease.Deadline)
	attachMust(t, err)
	clock.at = deadline.Add(-time.Millisecond)
	before := f.delivery(active)
	attachMust(t, f.h.app.Sweeper.Sweep(clock.at))
	if !reflect.DeepEqual(f.delivery(active), before) {
		t.Fatal("pre-deadline sweep changed active lease")
	}
	f.ok(f.confirm(confirmed, hoWorker, "early-confirm", early.Lease.Epoch), 200, nil)
	clock.at = deadline
	attachMust(t, f.store.View(func(tx *storage.Tx) error {
		due, err := f.h.app.Messaging.Due(tx, deadline)
		if err == nil && (len(due) != 1 || due[0].Subject != active || !due[0].Deadline.Equal(deadline)) {
			t.Fatalf("confirm did not remove its deadline, or active deadline was lost: %+v", due)
		}
		return err
	}))
	f.refused(f.confirm(active, hoWorker, "at-deadline", claim.Lease.Epoch), 409, "lease_not_held", "null")
	if !reflect.DeepEqual(f.delivery(active), before) {
		t.Fatal("refused confirm wrote the delivery")
	}
	attachMust(t, f.h.app.Sweeper.Sweep(clock.at))
	got := f.delivery(active)
	if got["handover"] != "handover_uncertain" || got["handover_lease"] != nil ||
		got["last_change"].(map[string]any)["name"] != "handover_uncertain" || got["pending_since"] != original["updated_at"] {
		t.Fatalf("expiry did not clear the lease and preserve pending age: %+v", got)
	}
	for _, key := range []string{"consumption", "claim", "claim_epoch", "handover_epoch", "effect_key", "recipient"} {
		if !reflect.DeepEqual(got[key], before[key]) {
			t.Errorf("expiry changed %s", key)
		}
	}
	if f.delivery(confirmed)["handover"] != "handed" || !bytes.Contains(logs.Bytes(), []byte(`"rule":"handover_uncertain"`)) {
		t.Fatalf("confirmed control or production rule log missing: %s", logs)
	}
	for _, line := range bytes.Split(bytes.TrimSpace(logs.Bytes()), []byte("\n")) {
		checkControllerSchema(t, "local.log-line:1", line)
	}
	var view status.StatusData
	w := respond(f.h, request("GET", "/v1/controller/status?family=messaging/deliveries", "", wiringOperator))
	f.ok(w, 200, &view)
	checkControllerSchema(t, "op.controller.status.response:1", w.Body.Bytes())
	if view.Records == nil || !slices.ContainsFunc(view.Records.Items, func(record status.StatusRecord) bool {
		return record.ID == active && record.LastChange.Name == "handover_uncertain"
	}) {
		t.Fatalf("status omitted H3 last change: %s", w.Body)
	}
	if view.Counters["codes.lease_not_held"] != 1 {
		t.Fatalf("lease refusal counter: %+v", view.Counters)
	}
}

func TestHandoverExpiryAlertsCurrentLead(t *testing.T) {
	f, clock, _ := newSweepFixture(t, nil)
	first, second := f.send("alert-first", f.worker), f.send("alert-second", f.worker)
	if first > second {
		first, second = second, first
	}
	f.checkClaim(second, f.claim(second, hoWorker, "larger-first"))
	claim := f.checkClaim(first, f.claim(first, hoWorker, "smaller-second"))
	read := func(bearer string) []*core.AlertEvent {
		var inbox struct {
			Items []struct {
				Message struct{ Alert *core.AlertEvent }
			}
		}
		f.ok(respond(f.h, request("GET", "/v1/message/read?kind=alert", "", bearer)), 200, &inbox)
		var alerts []*core.AlertEvent
		for _, item := range inbox.Items {
			alerts = append(alerts, item.Message.Alert)
		}
		return alerts
	}
	attachMust(t, f.h.app.Sweeper.Sweep(clock.at))
	if got := read(hoLead); len(got) != 0 {
		t.Fatalf("alert before expiry: %+v", got)
	}
	clock.at = clock.at.Add(10 * time.Second)
	var work struct{ Delivery struct{ ID string } }
	f.ok(f.post("work/assign", hoLead, "tied-not-begun", map[string]any{
		"assignee": f.worker, "subject": "Example", "body": "Tied assignment.", "allow_not_wake_ready": true,
	}), 201, &work)
	var instructions struct{ Digest string }
	f.ok(respond(f.h, request("GET", "/v1/governance/inspect", "", hoLead)), 200, &instructions)
	f.ok(f.post("session/leave", hoLead, "old-lead-leaves", map[string]any{}), 200, nil)
	const successor = "example-handover-successor"
	var joined struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, successor, map[string]any{
		"role": "lead", "project": wiringProject, "workspace_ref": "example-workspace",
		"conversation_ref": successor, "bearer_sha256": wiringHash(successor),
	}), 200, &joined)
	f.digest = instructions.Digest
	f.mint(joined.Intent, successor)
	next, err := contract.ParseTime(claim.Lease.Deadline)
	attachMust(t, err)
	clock.at = next
	var rules []string
	f.h.app.Sweeper.BeforeWrite = func(tx *storage.Tx) error {
		tx.OnCommitted(func() { rules = tx.Rules() })
		return nil
	}
	attachMust(t, f.h.app.Sweeper.Sweep(clock.at))
	if !slices.Equal(rules, []string{core.RuleNotBegun, "handover_uncertain"}) {
		t.Fatalf("tied write order = %v", rules)
	}
	got := read(successor)
	if len(got) != 3 || got[2] == nil || got[2].Rule != core.RuleNotBegun || got[2].Delivery != work.Delivery.ID {
		t.Fatalf("successor lead inbox missing tied not_begun alert: %+v", got)
	}
	for i, id := range []string{first, second} {
		if got[i] == nil || got[i].Delivery != id || got[i].Rule != "handover_uncertain" || got[i].Episode != claim.Lease.Epoch {
			t.Fatalf("current lead inbox is missing ordered correlated alert %s: %+v", id, got[i])
		}
	}
}

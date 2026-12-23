package api

import (
	"github.com/kentonium3/agent-bus/internal/governance"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func reconcilePolicy(f handoverFixture, revision int, workerGrant bool) {
	body, _ := f.publication(revision)
	export := body["export"].(map[string]any)
	roles := export["roles"].([]governance.PolicyRole)
	roles[0].Grants = []string{"send", "wake", "work"}
	if workerGrant {
		roles[0].Grants = append(roles[0].Grants, "reconcile")
	}
	lead := governance.PolicyRole{Role: "lead", Instructions: "Assign work.", Grants: []string{"send", "assign", "reconcile", "roster"}}
	formerLead := lead
	formerLead.Role = "former-lead"
	export["roles"] = append(roles, lead, formerLead)
	var plan struct {
		Digest string `json:"project_digest"`
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	body["approved_digest"] = plan.Digest
	f.ok(f.post("governance/publish", wiringOperator, plan.Digest, body), 200, nil)
}

func handoverReconcile(f handoverFixture, body map[string]any, bearer, key string) *httptest.ResponseRecorder {
	return f.post("message/reconcile", bearer, key, body)
}

func TestHandoverReconcileHTTPAndReplay(t *testing.T) {
	var effectKey, receiptKey string
	available := true
	f, clock, _ := newSweepFixture(t, func(ref, kind, key string, epoch uint64) bool {
		return available && (key == effectKey && ref == "rejection-1" && kind == "provider_rejected" && epoch == 1 ||
			key == receiptKey && ref == "receipt" && kind == "provider_received" && epoch == 0 ||
			key == effectKey && ref == "dedup" && kind == "provider_idempotent" && epoch == 0)
	})
	var work struct{ Delivery struct{ ID string } }
	f.ok(f.post("work/assign", hoLead, "reconcile-work", map[string]any{
		"assignee": f.worker, "subject": "Example", "body": "Work to preserve.", "allow_not_wake_ready": true,
	}), 201, &work)
	id := work.Delivery.ID
	f.ok(f.post("work/begin", hoWorker, "reconcile-begin", map[string]any{"delivery": id}), 200, nil)
	claim := f.checkClaim(id, f.claim(id, hoWorker, "reconcile-claim"))
	effectKey = claim.EffectKey
	const sender = "example-party-sender"
	senderID := f.mint(f.join(sender, "example-workspace"), sender)
	var sent struct{ Deliveries []struct{ ID string } }
	f.ok(f.post("message/send", sender, "nonparty", map[string]any{
		"kind": "question", "body": "Example", "project": wiringProject, "session": senderID, "to": []string{f.worker},
	}), 201, &sent)
	second := sent.Deliveries[0].ID
	receiptKey = f.checkClaim(second, f.claim(second, hoWorker, "receipt-claim")).EffectKey
	reconcilePolicy(f, 2, true)
	deadline, err := contract.ParseTime(claim.Lease.Deadline)
	attachMust(t, err)
	clock.at = deadline
	readSession := func() (session core.SessionView) {
		t.Helper()
		attachMust(t, f.store.View(func(tx *storage.Tx) error {
			view, found, err := f.h.app.Membership.Session(tx, f.worker)
			if err == nil && !found {
				t.Fatal("missing worker session")
			}
			session = view
			return err
		}))
		return session
	}
	beforeSweep, sessionBeforeSweep := f.delivery(id), readSession()
	workClaim, ok := beforeSweep["claim"].(map[string]any)
	if !ok || workClaim["holder"] != f.worker || beforeSweep["consumption"] != "leased" {
		t.Fatalf("expected an active work claim before expiry: %+v", beforeSweep)
	}
	attachMust(t, f.h.app.Sweeper.Sweep(clock.at))
	before := f.delivery(id)
	if before["handover"] != "handover_uncertain" || before["handover_lease"] != nil ||
		before["consumption"] != beforeSweep["consumption"] || !reflect.DeepEqual(before["claim"], workClaim) ||
		before["claim_epoch"] != beforeSweep["claim_epoch"] || !reflect.DeepEqual(readSession(), sessionBeforeSweep) {
		t.Fatalf("H3 did not expire the handover while preserving the work claim, consumption and session: %+v", before)
	}
	body := map[string]any{"delivery": id, "facet": "handover", "outcome": "safe_to_retry"}
	missing := handoverReconcile(f, body, hoWorker, "missing")
	f.ok(missing, 400, nil)
	if !strings.Contains(missing.Body.String(), `"code":"request_invalid"`) || !strings.Contains(missing.Body.String(), "/evidence") {
		t.Fatalf("missing evidence: %s", missing.Body)
	}
	for _, evidence := range []map[string]any{
		{"kind": "provider_rejected"},
		{"kind": "provider_rejected", "effect_key": claim.EffectKey, "reference": "untrusted"},
		{"kind": "provider_rejected", "effect_key": strings.Repeat("0", 64), "reference": "rejection-1"},
		{"kind": "provider_received", "effect_key": claim.EffectKey, "reference": "receipt"},
		{"kind": "holder_no_effect", "effect_key": claim.EffectKey, "reference": "untrusted"},
	} {
		body["evidence"] = evidence
		f.refused(handoverReconcile(f, body, hoWorker, "refused"), 409, "state_conflict", "null")
		if !reflect.DeepEqual(f.delivery(id), before) {
			t.Fatal("unverified proof changed the delivery")
		}
	}

	body["evidence"] = map[string]any{"kind": "provider_rejected", "effect_key": effectKey, "reference": "rejection-1", "note": "provider terminal rejection"}
	write := func(key string) *httptest.ResponseRecorder { return handoverReconcile(f, body, hoWorker, key) }
	clock.at = clock.at.Add(time.Second)
	first := write("accepted")
	var mutation handoverClaimResult
	f.ok(first, 200, &mutation)
	saved := f.delivery(id)
	if mutation.Delivery.UpdatedAt != contract.FormatTime(clock.at) || saved["updated_at"] != mutation.Delivery.UpdatedAt ||
		saved["handover"] != "not_handed" || !strings.Contains(first.Body.String(), "provider terminal rejection") ||
		len(saved["evidence"].([]any)) != 1 || saved["consumption"] != before["consumption"] || !reflect.DeepEqual(saved["claim"], before["claim"]) {
		t.Fatalf("H5 did not preserve work or retain evidence: %+v", saved)
	}
	available = false
	f.refused(write("accepted"), 409, "state_conflict", "null")
	if !reflect.DeepEqual(f.delivery(id), saved) {
		t.Fatal("unavailable proof changed the decision")
	}
	available = true
	assertHandoverReplay(t, first, write("accepted"))
	f.ok(f.claim(id, hoWorker, "second-epoch"), 200, nil)
	newer := f.delivery(id)
	assertHandoverReplay(t, first, write("accepted"))
	if !reflect.DeepEqual(f.delivery(id), newer) || newer["handover_epoch"] != float64(2) {
		t.Fatal("old replay changed the new lease, work or evidence")
	}
	for _, bearer := range []string{hoLead, sender} {
		f.ok(f.post("session/refresh", bearer, "keep-live", map[string]any{}), 200, nil)
	}
	clock.at = clock.at.Add(30 * time.Second)
	attachMust(t, f.h.app.Sweeper.Sweep(clock.at))
	later := f.delivery(id)
	f.refused(write("stale-proof"), 409, "state_conflict", "null")
	if !reflect.DeepEqual(f.delivery(id), later) {
		t.Fatal("stale rejection changed the newer dispute")
	}
	body["evidence"] = map[string]any{"kind": "provider_idempotent", "effect_key": effectKey, "reference": "dedup"}
	f.ok(write("dedup"), 200, nil)
	if got := f.delivery(id); got["handover"] != "not_handed" || len(got["evidence"].([]any)) != 2 {
		t.Fatalf("dedup did not resolve the new dispute: %+v", got)
	}
	body = map[string]any{"delivery": second, "facet": "handover", "outcome": "done", "evidence": map[string]any{
		"kind": "provider_received", "effect_key": receiptKey, "reference": "receipt", "note": "private provider receipt",
	}}
	f.refused(handoverReconcile(f, body, sender, "sender"), 403, "forbidden", "null")
	f.ok(handoverReconcile(f, body, wiringOperator, "operator"), 403, nil)
	lead := handoverReconcile(f, body, hoLead, "lead-done")
	f.ok(lead, 200, nil)
	assertHandoverReplay(t, lead, handoverReconcile(f, body, hoLead, "lead-done"))
	row := f.delivery(second)
	message := row["message"].(map[string]any)["id"].(string)
	for _, bearer := range []string{hoLead, hoWorker, sender} {
		view := respond(f.h, request("GET", "/v1/message/delivery?message="+message, "", bearer))
		f.ok(view, 200, nil)
		if strings.Contains(view.Body.String(), "private provider receipt") != (bearer != hoLead) {
			t.Fatalf("incorrect evidence disclosure to %s: %s", bearer, view.Body)
		}
	}
	if row["handover"] != "handed" || strings.Contains(lead.Body.String(), "evidence") {
		t.Fatalf("H4 decision or R-36 redaction failed: %s", lead.Body)
	}
	// Preserve the same live session and grants while removing lead standing.
	attachMust(t, f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(clock.Now())
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		bucket := f.members.In(tx)
		session := handoverRow(t, bucket, "sessions", f.lead)
		session["role"] = "former-lead"
		return bucket.PutRecord("sessions", []any{f.lead}, session)
	}))
	f.refused(handoverReconcile(f, body, hoLead, "lead-done"), 403, "forbidden", "null")
	body = map[string]any{"delivery": id, "facet": "handover", "outcome": "safe_to_retry",
		"evidence": map[string]any{"kind": "provider_rejected", "effect_key": effectKey, "reference": "rejection-1", "note": "provider terminal rejection"}}
	reconcilePolicy(f, 3, false)
	f.refused(write("accepted"), 403, "forbidden", `{"capability":"reconcile"}`)
}

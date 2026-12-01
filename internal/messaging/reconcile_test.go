package messaging

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestReconcileShape(t *testing.T) {
	assertRequestShape(t, "reconcile", reconcileShape)
}

func stalledWork(f *messagingTest, obligation string) (core.DeliveryRef, string) {
	f.t.Helper()
	delivery := f.publish("request", workerID).Deliveries[0]
	var effectKey string
	f.update(func(tx *storage.Tx) error {
		d, ok, err := f.service.loadDelivery(tx, delivery.ID)
		if err != nil || !ok {
			f.t.Fatalf("load delivery: %v, %v", ok, err)
		}
		effectKey = d.EffectKey
		d.Consumption, d.ClaimEpoch = "stalled", 1
		d.Claim = &claimRecord{Holder: workerID, ClaimEpoch: 1}
		if err := f.service.saveDelivery(tx, &d); err != nil || obligation == "" {
			return err
		}
		o := obligationRecord{
			RecordMeta: storage.RecordMeta{ID: "example-obligation"}, Request: delivery.MessageID,
			Assignee: workerID, Requester: leadID, State: obligation, Delivery: delivery.ID,
		}
		return f.service.owned.In(tx).PutRecord("obligations", []any{o.Request, o.Assignee}, o)
	})
	return delivery, effectKey
}

func reconcileBody(id, outcome string, evidence data) data {
	return data{"delivery": id, "facet": "consumption", "outcome": outcome, "evidence": evidence}
}

func TestReconcileRefusals(t *testing.T) {
	f := newMessagingTest(t)
	stalled, effectKey := stalledWork(f, "open")
	missingObligation, _ := stalledWork(f, "")
	closed, _ := stalledWork(f, "completed")
	pending := f.publish("question", workerID).Deliveries[0]
	missing := exampleID('d', 99)
	holder := data{"kind": "holder_no_effect"}
	for _, tc := range []struct {
		name, caller, id, outcome string
		grant                     bool
		evidence                  data
		code                      contract.Code
		data                      any
	}{
		{"grant-before-existence", workerID, missing, "done", false, holder, contract.CodeForbidden, data{"capability": "reconcile"}},
		{"existence-before-authority", otherID, missing, "done", true, holder, contract.CodeNotFound, nil},
		{"authority-before-state", otherID, pending.ID, "done", true, holder, contract.CodeForbidden, nil},
		{"other-project-lead", foreignID, stalled.ID, "safe_to_retry", true, holder, contract.CodeForbidden, nil},
		{"pending", workerID, pending.ID, "safe_to_retry", true, holder, contract.CodeStateConflict, nil},
		{"outcome", workerID, stalled.ID, "done", true, holder, contract.CodeStateConflict, nil},
		{"closed-obligation", workerID, closed.ID, "safe_to_retry", true, holder, contract.CodeStateConflict, nil},
		{"missing-obligation", workerID, missingObligation.ID, "safe_to_retry", true, holder, contract.CodeStateConflict, nil},
		{"lead-is-not-holder", leadID, stalled.ID, "safe_to_retry", true, holder, contract.CodeStateConflict, nil},
		{"holder-wrong-key", workerID, stalled.ID, "safe_to_retry", true, data{"kind": "holder_no_effect", "effect_key": strings.Repeat("0", 64)}, contract.CodeStateConflict, nil},
		{"wrong-evidence-kind", workerID, stalled.ID, "safe_to_retry", true, data{"kind": "provider_received"}, contract.CodeStateConflict, nil},
		{"absent-no-key", workerID, stalled.ID, "safe_to_retry", true, data{"kind": "destination_absent"}, contract.CodeStateConflict, nil},
		{"idempotent-no-key", workerID, stalled.ID, "safe_to_retry", true, data{"kind": "destination_idempotent"}, contract.CodeStateConflict, nil},
		{"idempotent-key-only", workerID, stalled.ID, "safe_to_retry", true, data{"kind": "destination_idempotent", "effect_key": effectKey}, contract.CodeStateConflict, nil},
		{"idempotent-wrong-key", workerID, stalled.ID, "safe_to_retry", true, data{"kind": "destination_idempotent", "effect_key": strings.Repeat("0", 64), "reference": "example"}, contract.CodeStateConflict, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := principal(tc.caller)
			if tc.grant {
				p.Grants = []string{"reconcile"}
			}
			f.refused("message.reconcile", p, reconcileBody(tc.id, tc.outcome, tc.evidence), nil, tc.code, tc.data, "")
		})
	}
}

func TestReconcileRequeuesWithEvidence(t *testing.T) {
	for _, tc := range []struct{ kind, caller string }{
		{"holder_no_effect", workerID}, {"destination_absent", leadID}, {"destination_idempotent", workerID},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			f := newMessagingTest(t)
			stalled, effectKey := stalledWork(f, "open")
			evidence := data{"kind": tc.kind, "note": "Example evidence."}
			if tc.kind != "holder_no_effect" {
				evidence["effect_key"] = effectKey
			}
			if tc.kind == "destination_idempotent" {
				evidence["reference"] = "example-bound-reference"
			}
			read := f.ok("message.read", principal(workerID), nil, nil).Data.(data)["items"].([]inboxItem)
			if len(read) != 1 || read[0].Delivery.Consumption != "stalled" {
				t.Fatalf("read before reconcile = %+v", read)
			}
			result := f.ok("message.reconcile", principal(tc.caller, "reconcile"), reconcileBody(stalled.ID, "safe_to_retry", evidence), nil)
			detail := result.Data.(data)["delivery"].(data)
			check := func(raw []json.RawMessage) {
				t.Helper()
				var recorded data
				if len(raw) != 1 || json.Unmarshal(raw[0], &recorded) != nil || !reflect.DeepEqual(recorded, evidence) {
					t.Fatalf("evidence = %s, want %+v", raw, evidence)
				}
			}
			check(detail["evidence"].([]json.RawMessage))
			if detail["id"] != stalled.ID || detail["consumption"] != "pending" || detail["claim_epoch"] != uint64(1) ||
				detail["effect_key"] != effectKey || detail["updated_at"] != contract.FormatTime(exampleTime) {
				t.Fatalf("reconciled delivery = %v", detail)
			}
			f.view(func(tx *storage.Tx) error {
				d, ok, err := f.service.loadDelivery(tx, stalled.ID)
				if err != nil || !ok || d.Claim != nil || d.ClaimEpoch != 1 || d.Consumption != "pending" {
					t.Fatalf("stored delivery = %+v, %v", d, err)
				}
				check(d.Evidence)
				_, ok, err = f.service.owned.In(tx).Get("inbox", inboxKey(&d))
				if err != nil || !ok {
					t.Fatalf("reconciled inbox entry = %v, %v", ok, err)
				}
				return nil
			})
		})
	}
}

func TestSuccessorLeadMutationRedactsEvidence(t *testing.T) {
	for _, name := range []string{"work.cancel", "message.reconcile"} {
		t.Run(name, func(t *testing.T) {
			f := newWorkTest(t)
			delivery, effectKey := stalledWork(f.messagingTest, "open")
			f.update(func(tx *storage.Tx) error {
				d, _, err := f.service.loadDelivery(tx, delivery.ID)
				if err != nil {
					return err
				}
				d.Evidence = []json.RawMessage{json.RawMessage(`{"kind":"holder_no_effect","note":"Previous holder note"}`)}
				return f.service.saveDelivery(tx, &d)
			})
			successor := f.sessions[otherID]
			successor.Role = "lead"
			f.sessions[otherID] = successor
			current := false
			f.service.deps.Members.(*fakeMembers).CurrentLeadFunc = func(_ *storage.Tx, id, project string, at time.Time) (bool, error) {
				if id != otherID || project != exampleProject || !at.Equal(exampleTime) {
					t.Fatalf("current lead checked for %s / %s at %v", id, project, at)
				}
				return current, nil
			}
			var result contract.Result
			switch name {
			case "work.cancel":
				body := data{"request": delivery.MessageID, "force": true}
				f.refuse(name, otherID, body, contract.CodeNotFound, nil)
				current = true
				result = f.ok(name, otherID, body)
			case "message.reconcile":
				caller := principal(otherID, "reconcile")
				body := reconcileBody(delivery.ID, "safe_to_retry",
					data{"kind": "destination_idempotent", "effect_key": effectKey, "reference": "example-reference"})
				f.refused(name, caller, body, nil, contract.CodeForbidden, nil, "")
				current = true
				result = f.messagingTest.ok(name, caller, body, nil)
			}
			evidence, exists := result.Data.(data)["delivery"].(data)["evidence"]
			if name == "work.cancel" {
				if raw, ok := evidence.([]json.RawMessage); !ok || raw == nil || len(raw) != 0 {
					t.Fatalf("non-party cancellation evidence = %#v, want an empty JSON array", evidence)
				}
			} else if exists {
				t.Fatal("mutation exposed delivery evidence to a non-party lead")
			}
		})
	}
}

package messaging

import (
	"bytes"
	"encoding/json"
	"errors"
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

const (
	priorRetryEvidence = `{"kind":"provider_received","note":"Previous evidence."}`
	retryTestKey       = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	retryTestWrongKey  = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func retryTestEvidence(kind, key, reference string) json.RawMessage {
	if kind == "" {
		return nil
	}
	if kind == "malformed" {
		return json.RawMessage(`{"kind":7}`)
	}
	raw := `{"kind":"` + kind + `","note":"Example evidence."`
	if key != "" {
		raw += `,"effect_key":"` + key + `"`
	}
	if reference != "" {
		raw += `,"reference":"` + reference + `"`
	}
	return json.RawMessage(raw + "}")
}

func seedRetryEvidence(f *messagingTest, delivery, key string) {
	f.t.Helper()
	f.update(func(tx *storage.Tx) error {
		d, found, err := f.service.loadDelivery(tx, delivery)
		if err != nil || !found {
			f.t.Fatalf("delivery lookup = %t, %v", found, err)
		}
		d.EffectKey = key
		d.Evidence = []json.RawMessage{json.RawMessage(priorRetryEvidence)}
		return f.service.saveDelivery(tx, &d)
	})
}

func useLegacyEffectKeyFixture(f *messagingTest) {
	f.t.Helper()
	// The live storage shape requires a hash. Allow an empty key only in
	// this isolated store so the handlers can reach their legacy branches.
	families := Families()
	for i, family := range families {
		if family.Name == "messaging/deliveries" {
			shape := *family.Shape
			shape.Members = slices.Clone(shape.Members)
			for j, field := range shape.Members {
				if field.Name == "effect_key" {
					shape.Members[j].Shape = &contract.Shape{Kind: contract.String}
				}
			}
			families[i].Shape = &shape
		}
	}
	f.store = storagetest.TempStore(f.t, families, nil)
	f.service.owned = f.store.Owner("messaging")
}

func callRetryEvidence(f *messagingTest, operation op.Op, caller op.Principal, body data, malformed bool) (contract.Result, error) {
	f.t.Helper()
	body["schema_version"] = 1
	raw, err := json.Marshal(body)
	if err != nil {
		f.t.Fatal(err)
	}
	_, refusal := contract.Decode(raw, operation.Shape)
	if malformed {
		if refusal == nil || refusal.Code != contract.CodeRequestInvalid {
			f.t.Fatalf("malformed evidence at request boundary = %v", refusal)
		}
		// Deliberately call the handler directly as well to pin its decode behavior.
	} else if refusal != nil {
		f.t.Fatalf("valid case failed request shape: %+v", refusal)
	}
	var result contract.Result
	err = f.store.Update(func(tx *storage.Tx) error {
		stamp(tx)
		before := tx.Generation()
		var err error
		result, err = operation.Handle(&op.Call{Tx: tx, Now: tx.Now(), Principal: caller, Body: raw})
		if err != nil && tx.Generation() != before {
			f.t.Fatalf("%s wrote before refusing", operation.Name)
		}
		return err
	})
	return result, err
}

func requireRetryResult(t *testing.T, result contract.Result, err error, code contract.Code) {
	t.Helper()
	switch code {
	case contract.CodeOK, contract.CodeUnchanged:
		if err != nil || result.Code != code {
			t.Fatalf("result = %+v, %v, want %s", result, err, code)
		}
	default:
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != code || refusal.Data != nil || refusal.Commit {
			t.Fatalf("refusal = %#v, want %s", err, code)
		}
	}
}

func checkStoredRetryEvidence(t *testing.T, got []json.RawMessage, appended json.RawMessage) {
	t.Helper()
	want := []json.RawMessage{json.RawMessage(priorRetryEvidence)}
	if appended != nil {
		canonical, err := contract.Canonical(appended)
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, canonical)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("stored evidence = %s, want %s", got, want)
	}
}

func TestReconcileRetryEvidenceDecisions(t *testing.T) {
	const key, wrong = retryTestKey, retryTestWrongKey
	for _, tc := range []struct {
		name, caller, kind, supplied, reference string
		legacy                                  bool
		code                                    contract.Code
	}{
		{"holder omitted", workerID, "holder_no_effect", "", "", false, contract.CodeOK},
		{"holder matching", workerID, "holder_no_effect", key, "", false, contract.CodeOK},
		{"holder differing", workerID, "holder_no_effect", wrong, "", false, contract.CodeStateConflict},
		{"successor cannot attest as holder", otherID, "holder_no_effect", key, "", false, contract.CodeStateConflict},
		{"successor can attest destination", otherID, "destination_absent", key, "", false, contract.CodeOK},
		{"absent omitted", workerID, "destination_absent", "", "", false, contract.CodeStateConflict},
		{"absent differing", workerID, "destination_absent", wrong, "", false, contract.CodeStateConflict},
		{"idempotence with reference", workerID, "destination_idempotent", key, "example-reference", false, contract.CodeOK},
		{"idempotence without reference", workerID, "destination_idempotent", key, "", false, contract.CodeStateConflict},
		{"legacy absence", workerID, "destination_absent", "", "", true, contract.CodeOK},
		{"legacy idempotence", workerID, "destination_idempotent", "", "example-reference", true, contract.CodeOK},
		{"recovered result", workerID, "recovered_result", key, "example-reference", false, contract.CodeStateConflict},
		{"wrong kind", workerID, "provider_received", key, "", false, contract.CodeStateConflict},
		{"malformed", workerID, "malformed", "", "", false, contract.CodeRequestInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMessagingTest(t)
			storedKey := key
			if tc.legacy {
				useLegacyEffectKeyFixture(f)
				storedKey = ""
			}
			if tc.caller == otherID {
				successor := f.sessions[otherID]
				successor.Role = "lead"
				f.sessions[otherID] = successor
			}
			delivery, _ := stalledWork(f, "open")
			seedRetryEvidence(f, delivery.ID, storedKey)
			rows := f.storedRows()
			raw := retryTestEvidence(tc.kind, tc.supplied, tc.reference)
			body := data{"delivery": delivery.ID, "facet": "consumption", "outcome": "safe_to_retry", "evidence": raw}
			result, err := callRetryEvidence(f, f.operation("message.reconcile"), principal(tc.caller, "reconcile"), body, tc.kind == "malformed")
			if tc.kind == "malformed" {
				var decode *json.UnmarshalTypeError
				if !errors.As(err, &decode) || decode.Value != "number" || decode.Struct != "" || decode.Field != "kind" {
					t.Fatalf("reconcile decode error = %#v", err)
				}
			} else {
				requireRetryResult(t, result, err, tc.code)
			}
			wantState := "stalled"
			var appended json.RawMessage
			if tc.code == contract.CodeOK {
				wantState, appended = "pending", raw
				detail := result.Data.(data)["delivery"].(data)
				if detail["consumption"] != wantState {
					t.Errorf("reconcile response delivery = %+v", detail)
				}
				if evidence, visible := detail["evidence"]; tc.caller == otherID {
					if visible {
						t.Error("successor lead saw evidence")
					}
				} else if !reflect.DeepEqual(evidence, []json.RawMessage{json.RawMessage(priorRetryEvidence), raw}) {
					t.Errorf("response evidence = %v", evidence)
				}
			} else {
				f.assertRowsUnchanged(rows)
			}
			f.view(func(tx *storage.Tx) error {
				d, found, err := f.service.loadDelivery(tx, delivery.ID)
				if err != nil || !found || d.Consumption != wantState || d.ClaimEpoch != 1 ||
					(wantState == "pending" && d.Claim != nil) || (wantState == "stalled" && !heldBy(d, workerID)) {
					t.Fatalf("delivery after reconcile = %+v, %t, %v", d, found, err)
				}
				checkStoredRetryEvidence(t, d.Evidence, appended)
				return nil
			})
		})
	}
}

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
	f.checkRequiredMessage(pending.Sequence, false, func() error {
		_, err := f.call("message.reconcile", principal(otherID, "reconcile"), reconcileBody(pending.ID, "done", holder), nil)
		return err
	})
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
				tx.SetNow(exampleTime.Add(-time.Second))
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
				f.refuse(name, otherID, body, contract.CodeForbidden, data{"capability": "lead"})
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
			detail := result.Data.(data)["delivery"].(data)
			if detail["updated_at"] != contract.FormatTime(exampleTime) {
				t.Fatalf("response timestamp = %v", detail["updated_at"])
			}
			f.view(func(tx *storage.Tx) error {
				d := mustLoadWP10Delivery(t, f, tx, delivery.ID)
				if d.UpdatedAt != detail["updated_at"] || len(d.Evidence) == 0 || !bytes.Contains(d.Evidence[0], []byte("Previous holder note")) {
					t.Fatalf("durable stamp/evidence: %+v", d)
				}
				return nil
			})
			evidence, exists := detail["evidence"]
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

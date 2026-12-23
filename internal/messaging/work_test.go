package messaging

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type workTest struct {
	*messagingTest
	activities []*string
}

func newWorkTest(t *testing.T) *workTest {
	f := &workTest{messagingTest: newMessagingTest(t)}
	f.service.deps.Eligibility = &fakeEligibility{CheckFunc: func(_ *storage.Tx, _ string, _ string, _ core.EligibilityOptions) ([]string, error) {
		return nil, nil
	}}
	// Governance serves every timer; with no settings file, the built-ins.
	f.service.deps.Policy.(*fakePolicy).ExpiryFunc = func(_ *storage.Tx, _ string) (core.Expiry, bool, error) {
		return settingstest.BuiltIn(), true, nil
	}
	f.service.deps.Members.(*fakeMembers).ActivityFunc = func(_ *storage.Tx, id string, presence *string, at time.Time) (core.SessionView, error) {
		f.activities = append(f.activities, presence)
		sess := f.sessions[id]
		if presence != nil {
			sess.State, sess.Presence = *presence, *presence
		}
		sess.ConversationRef = "example-conversation"
		sess.LeaseDeadline = contract.FormatTime(at.Add(time.Minute))
		sess.Incarnation = 1
		f.sessions[id] = sess
		return sess, nil
	}
	f.service.deps.StallHook = &fakeStallHook{StalledFunc: func(_ *storage.Tx, _ core.DeliveryRef, _ string, _ time.Time) error {
		return nil
	}}
	return f
}

func (f *workTest) call(name, actor string, body data, query map[string]string) (contract.Result, error) {
	f.t.Helper()
	for _, definition := range f.service.workOps() {
		if definition.Name != name {
			continue
		}
		var raw json.RawMessage
		run := f.store.View
		if definition.Method == "POST" {
			run = f.store.Update
			body["schema_version"] = 1
			var err error
			raw, err = json.Marshal(body)
			if err != nil {
				f.t.Fatal(err)
			}
			if _, refusal := contract.Decode(raw, definition.Shape); refusal != nil {
				f.t.Fatalf("unexpected decoder refusal: %#v", refusal)
			}
		}
		var result contract.Result
		err := run(func(tx *storage.Tx) error {
			stamp(tx)
			c := &op.Call{Tx: tx, Now: exampleTime, Principal: principal(actor, definition.Grant), Body: raw, Query: query}
			var err error
			before := len(f.activities)
			generation := tx.Generation()
			result, err = definition.Handle(c)
			if definition.Policy(raw, c.Principal).Renew == op.RenewByHandler && err == nil {
				if len(f.activities) != before+1 || c.Renewed == nil || c.Renewed.ID != actor {
					f.t.Fatalf("%s failed to renew exactly once with full session", name)
				}
			} else if len(f.activities) != before || c.Renewed != nil {
				f.t.Fatalf("%s unexpectedly renewed a session", name)
			}
			if err != nil && tx.Generation() != generation {
				f.t.Fatalf("%s wrote before refusing", name)
			}
			return err
		})
		return result, err
	}
	f.t.Fatalf("missing operation %s", name)
	return contract.Result{}, nil
}

func (f *workTest) ok(name, actor string, body data) contract.Result {
	f.t.Helper()
	result, err := f.call(name, actor, body, nil)
	if err != nil || result.Code != contract.CodeOK {
		f.t.Fatalf("%s = %+v, %v", name, result, err)
	}
	return result
}

func (f *workTest) refuse(name, actor string, body data, code contract.Code, want any) {
	f.t.Helper()
	generation := f.generation()
	_, err := f.call(name, actor, body, nil)
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code || refusal.Commit || !reflect.DeepEqual(refusal.Data, want) {
		f.t.Fatalf("%s refusal = %#v, want %s with %#v", name, err, code, want)
	}
	if f.generation() != generation {
		f.t.Fatal("refusal advanced the store generation")
	}
}

func (f *workTest) assignResult(workRef *string) contract.Result {
	f.t.Helper()
	body := data{"assignee": workerID, "subject": "Example task", "body": "Example request."}
	if workRef != nil {
		body["work_ref"] = *workRef
	}
	return f.ok("work.assign", leadID, body)
}

func (f *workTest) assign(workRef *string) (messageProjection, string) {
	f.t.Helper()
	result := f.assignResult(workRef).Data.(data)
	return result["message"].(messageProjection), result["delivery"].(data)["id"].(string)
}

func (f *workTest) begin(delivery string) contract.Result {
	f.t.Helper()
	return f.ok("work.begin", workerID, data{"delivery": delivery})
}

func (f *workTest) finish(request string) contract.Result {
	f.t.Helper()
	return f.ok("work.finish", workerID, data{"request": request, "outcome": "completed", "body": "Example result."})
}

func TestWorkRefOpaqueRoundTrip(t *testing.T) {
	values := []string{"x", "  MiXeD e\u0301 📨  ", `{"a":1}`, "https://bus.example.test/work",
		"examples/work/item", "WP08:in_progress", strings.Repeat("é", 200)}
	for i := range len(values) + 1 {
		var want *string
		if i < len(values) {
			want = &values[i]
		}
		f := newWorkTest(t)
		request, delivery := f.assign(want)
		f.begin(delivery)
		reply := f.finish(request.ID).Data.(data)["reply"].(messageProjection)
		for _, view := range []messageProjection{request, reply} {
			if !reflect.DeepEqual(view.WorkRef, want) {
				t.Fatalf("receipt work_ref differs at case %d", i)
			}
			f.view(func(tx *storage.Tx) error {
				record, found, err := f.service.loadMessageByID(tx, view.ID)
				if err != nil || !found || !reflect.DeepEqual(record.WorkRef, want) {
					t.Fatalf("stored work_ref differs at case %d (found %t, error %v)", i, found, err)
				}
				return nil
			})
		}
	}
}

func TestAssignGuards(t *testing.T) {
	reasons := []string{"wake_unknown", "no_capacity", "requirement_unmet"}
	for _, tc := range []struct {
		name, caller, assignee string
		code                   contract.Code
		detail                 data
	}{
		{"lead before assignee", workerID, workerID, contract.CodeForbidden, data{"capability": "lead"}},
		{"self", leadID, leadID, contract.CodeRequestInvalid, data{"pointer": "/assignee", "reason": "self_address"}},
		{"unknown", leadID, exampleID('s', 5), contract.CodeRecipientUnknown, data{"pointer": "/assignee"}},
		{"foreign", leadID, foreignID, contract.CodeRecipientUnknown, data{"pointer": "/assignee"}},
		{"departed", leadID, otherID, contract.CodeRecipientUnknown, data{"pointer": "/assignee"}},
		{"ineligible", leadID, workerID, contract.CodeStateConflict, data{"reasons": reasons}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newWorkTest(t)
			departed := f.sessions[otherID]
			departed.State = "left"
			f.sessions[otherID] = departed
			f.service.deps.Eligibility = &fakeEligibility{CheckFunc: func(_ *storage.Tx, project, id string, opts core.EligibilityOptions) ([]string, error) {
				if tc.name != "ineligible" || project != exampleProject || id != workerID || opts.Session.ID != workerID || !opts.AllowNotWakeReady {
					t.Fatalf("unexpected eligibility check: %s %s %+v", project, id, opts)
				}
				return reasons, nil
			}}
			f.refuse("work.assign", tc.caller, data{"assignee": tc.assignee, "subject": "Example", "body": "Example.", "allow_not_wake_ready": true}, tc.code, tc.detail)
		})
	}
}

func TestAssignRequiresCurrentLead(t *testing.T) {
	f := newWorkTest(t)
	current := false
	f.service.deps.Members.(*fakeMembers).CurrentLeadFunc = func(_ *storage.Tx, id, project string, at time.Time) (bool, error) {
		if id != leadID || project != exampleProject || !at.Equal(exampleTime) {
			t.Fatalf("current lead checked for %s / %s at %v", id, project, at)
		}
		return current, nil
	}
	body := data{"assignee": workerID, "subject": "Example task", "body": "Example request."}
	f.refuse("work.assign", leadID, body, contract.CodeForbidden, data{"capability": "lead"})
	current = true
	f.ok("work.assign", leadID, body)
}

func TestAssignRecordsAndReceipt(t *testing.T) {
	f := newWorkTest(t)
	f.service.deps.Policy.(*fakePolicy).ExpiryFunc = func(_ *storage.Tx, project string) (core.Expiry, bool, error) {
		if project != exampleProject {
			t.Fatalf("expiry project %s", project)
		}
		return core.Expiry{StallNotBegunSeconds: 42}, true, nil
	}
	result := f.assignResult(nil)
	payload := result.Data.(data)
	request := payload["message"].(messageProjection)
	delivery := payload["delivery"].(data)["id"].(string)
	assertWorkResponse(t, "work.assign", result)
	f.view(func(tx *storage.Tx) error {
		bucket := f.service.owned.In(tx)
		d, found, err := f.service.loadDelivery(tx, delivery)
		if err != nil || !found || d.Message.ID != request.ID || d.Recipient != workerID || d.LastChange.Name != "work.assign" {
			t.Fatalf("assignment delivery = %+v, %t, %v", d, found, err)
		}
		o, found, err := f.service.loadObligation(tx, request.ID, workerID)
		if err != nil || !found || o.State != "open" || o.Delivery != delivery || o.Requester != leadID || o.LastChange.Name != "work.assign" {
			t.Fatalf("assignment obligation = %+v, %t, %v", o, found, err)
		}
		raw, found, err := bucket.Get("deadlines", deadlineKey(exampleTime.Add(42*time.Second), core.RuleNotBegun, delivery))
		if err != nil || !found || string(raw) != `{"schema_version":1}` {
			t.Fatalf("assignment deadline = %s, %t, %v", raw, found, err)
		}
		want := []contract.Effect{
			{Kind: "message", Target: request.ID, Result: "applied"},
			{Kind: "delivery", Target: delivery, Result: "applied"},
			{Kind: "obligation", Target: o.ID, Result: "applied"},
		}
		if !reflect.DeepEqual(payload["effects"], want) {
			t.Fatalf("assignment effects = %+v", payload["effects"])
		}
		return nil
	})
}

func TestWorkTransitionsAndReplay(t *testing.T) {
	f := newWorkTest(t)
	request, delivery := f.assign(nil)
	f.refuse("work.begin", leadID, data{"delivery": delivery}, contract.CodeNotFound, nil)
	f.refuse("work.finish", otherID, data{"request": request.ID, "outcome": "completed", "body": "Example."}, contract.CodeNotFound, nil)
	f.refuse("work.finish", workerID, data{"request": request.ID, "outcome": "completed", "body": "Example."}, contract.CodeStateConflict, nil)
	var corrupt []byte
	f.update(func(tx *storage.Tx) (err error) {
		d := mustLoadWP10Delivery(t, f, tx, delivery)
		tx.SetNow(exampleTime.Add(-time.Second))
		d.Revision = 0 // The Go decoder accepts this row, but its next PutRecord fails.
		corrupt, err = json.Marshal(d)
		if err != nil {
			return err
		}
		return f.service.saveDelivery(tx, &d)
	})
	key, beginBody := []any{delivery}, data{"delivery": delivery}
	restore := f.replaceRow("deliveries", key, []byte("{"))
	var syntax *json.SyntaxError
	if _, err := f.call("work.begin", workerID, beginBody, nil); !errors.As(err, &syntax) {
		t.Fatalf("begin storage error = %v", err)
	}
	restore()
	restore = f.replaceRow("deliveries", key, corrupt)
	f.refuse("work.begin", workerID, beginBody, contract.CodeRecordCorrupt, data{"bucket": "messaging", "family": "deliveries"})
	err := f.store.Update(func(tx *storage.Tx) error {
		stamp(tx)
		result, err := f.service.cancel(&op.Call{Tx: tx, Now: tx.Now(), Principal: principal(leadID), Body: []byte(`{"request":"` + request.ID + `"}`)})
		o, _, readErr := f.service.loadObligation(tx, request.ID, workerID)
		_, inbox, inboxErr := f.service.owned.In(tx).Get("inbox", []any{workerID, request.Sequence, delivery})
		if err == nil || result.Data != nil || readErr != nil || inboxErr != nil || o.State != "cancelled" || !inbox {
			t.Fatalf("cancel save failure order: result=%+v error=%v obligation=%+v inbox=%v", result, err, o, inbox)
		}
		return err
	})
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeRecordCorrupt {
		t.Fatalf("cancel save = %v", err)
	}
	restore()
	members := f.service.deps.Members.(*fakeMembers)
	activity := members.ActivityFunc
	members.ActivityFunc = func(tx *storage.Tx, id string, presence *string, at time.Time) (core.SessionView, error) {
		d := mustLoadWP10Delivery(t, f, tx, delivery)
		due, err := f.service.Due(tx, exampleTime.Add(15*time.Minute))
		if err != nil || d.UpdatedAt != contract.FormatTime(exampleTime) || len(due) != 0 {
			t.Fatalf("activity ran before save or deadline cleanup: %+v, %+v, %v", d, due, err)
		}
		return activity(tx, id, presence, at)
	}
	first := f.begin(delivery)
	members.ActivityFunc = activity
	view := first.Data.(data)
	if stamp := view["delivery"].(data)["updated_at"]; stamp != contract.FormatTime(exampleTime) {
		t.Fatalf("begin response timestamp = %v", stamp)
	}
	if sess := view["session"].(*core.SessionView); sess.State != "working" || sess.Incarnation != 1 || *f.activities[0] != "working" {
		t.Fatalf("begin session = %+v", sess)
	}
	second, err := f.call("work.begin", workerID, data{"delivery": delivery}, nil)
	if err != nil || second.Code != contract.CodeUnchanged || *f.activities[1] != "working" {
		t.Fatalf("repeat begin = %+v, %v", second, err)
	}
	f.finish(request.ID)
	if *f.activities[2] != "idle" {
		t.Fatal("finishing the last claim did not set idle")
	}
	f.refuse("work.begin", workerID, data{"delivery": delivery}, contract.CodeStateConflict, nil)
	f.refuse("work.finish", workerID, data{"request": request.ID, "outcome": "completed", "body": "Example."}, contract.CodeStateConflict, nil)

	body, err := json.Marshal(data{"schema_version": 1, "delivery": delivery})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := json.Marshal(first.Data)
	if err != nil {
		t.Fatal(err)
	}
	f.view(func(tx *storage.Tx) error {
		result, err := f.service.replayBegin(&op.Call{Tx: tx, Body: body, Principal: principal(workerID)},
			contract.Result{Data: json.RawMessage(saved), Code: first.Code, Replayed: true})
		if err != nil {
			return err
		}
		replayed := result.Data.(data)
		current := replayed["current"].(data)
		if current["consumption"] != "acknowledged" || current["claim_epoch"] != uint64(1) ||
			*current["holder"].(*string) != workerID || view["current"] != nil ||
			!bytes.Contains(replayed["delivery"].(json.RawMessage), []byte(`"consumption":"leased"`)) || len(f.activities) != 3 {
			t.Fatalf("begin replay = %+v", result)
		}
		return nil
	})
}

func (f *workTest) stall() {
	f.t.Helper()
	f.update(func(tx *storage.Tx) error {
		_, err := f.service.StallHeldBy(tx, workerID, exampleTime)
		return err
	})
}

func TestWorkStalledEvidence(t *testing.T) {
	f := newWorkTest(t)
	request, delivery := f.assign(nil)
	initial := f.begin(delivery).Data.(data)["delivery"].(data)
	key := initial["effect_key"].(string)
	f.stall()
	f.refuse("work.begin", workerID, data{"delivery": delivery}, contract.CodeStateConflict, nil)
	resume := data{"delivery": delivery, "evidence": data{"kind": "destination_idempotent", "effect_key": key}}
	f.refuse("work.begin", workerID, resume, contract.CodeStateConflict, nil)
	resume["evidence"].(data)["reference"] = "example-receipt"
	resumed := f.ok("work.begin", workerID, resume).Data.(data)["delivery"].(data)
	if resumed["claim_epoch"] != uint64(2) || len(resumed["evidence"].([]json.RawMessage)) != 1 {
		t.Fatalf("resumed delivery = %+v", resumed)
	}
	f.stall()
	finish := data{"request": request.ID, "outcome": "failed", "body": "Example failure."}
	f.refuse("work.finish", workerID, finish, contract.CodeStateConflict, nil)
	finish["evidence"] = data{"kind": "recovered_result", "effect_key": strings.Repeat("0", 64), "reference": "example-receipt"}
	f.refuse("work.finish", workerID, finish, contract.CodeStateConflict, nil)
	finish["evidence"].(data)["effect_key"] = key
	result := f.ok("work.finish", workerID, finish)
	if result.Data.(data)["obligation"].(data)["state"] != "failed" || *f.activities[2] != "idle" {
		t.Fatalf("recovered finish = %+v", result)
	}
}

func TestWorkRetryEvidenceDecisions(t *testing.T) {
	const key, wrong, reference = retryTestKey, retryTestWrongKey, "example-reference"
	for _, tc := range []struct {
		name, state, outcome, kind, supplied, reference string
		legacy, successor                               bool
		code                                            contract.Code
	}{
		{"pending begin ignores wrong key", "pending", "", "holder_no_effect", wrong, "", false, false, contract.CodeOK},
		{"leased begin ignores wrong key", "leased", "", "holder_no_effect", wrong, "", false, false, contract.CodeUnchanged},
		{"leased finish appends wrong key", "leased", "completed", "holder_no_effect", wrong, "", false, false, contract.CodeOK},
		{"stalled begin rejects wrong key", "stalled", "", "holder_no_effect", wrong, "", false, false, contract.CodeStateConflict},
		{"stalled finish rejects wrong key", "stalled", "completed", "holder_no_effect", wrong, "", false, false, contract.CodeStateConflict},
		{"stalled failed finish rejects wrong key", "stalled", "failed", "holder_no_effect", wrong, "", false, false, contract.CodeStateConflict},
		{"stalled begin lacks evidence", "stalled", "", "", "", "", false, false, contract.CodeStateConflict},
		{"stalled finish lacks evidence", "stalled", "failed", "", "", "", false, false, contract.CodeStateConflict},
		{"holder omitted key", "stalled", "", "holder_no_effect", "", "", false, false, contract.CodeOK},
		{"holder matching key", "stalled", "", "holder_no_effect", key, "", false, false, contract.CodeOK},
		{"holder can fail", "stalled", "failed", "holder_no_effect", "", "", false, false, contract.CodeOK},
		{"holder cannot complete with no effect", "stalled", "completed", "holder_no_effect", key, "", false, false, contract.CodeStateConflict},
		{"successor cannot begin as holder", "stalled", "", "holder_no_effect", key, "", false, true, contract.CodeNotFound},
		{"successor cannot finish as holder", "stalled", "failed", "holder_no_effect", key, "", false, true, contract.CodeNotFound},
		{"absence with matching key", "stalled", "", "destination_absent", key, "", false, false, contract.CodeOK},
		{"absence without key", "stalled", "", "destination_absent", "", "", false, false, contract.CodeStateConflict},
		{"absence fails with key", "stalled", "failed", "destination_absent", key, "", false, false, contract.CodeOK},
		{"legacy absence", "stalled", "", "destination_absent", "", "", true, false, contract.CodeOK},
		{"legacy idempotence", "stalled", "", "destination_idempotent", "", reference, true, false, contract.CodeOK},
		{"idempotence with reference", "stalled", "", "destination_idempotent", key, reference, false, false, contract.CodeOK},
		{"idempotence without reference", "stalled", "", "destination_idempotent", key, "", false, false, contract.CodeStateConflict},
		{"idempotence cannot finish", "stalled", "failed", "destination_idempotent", key, reference, false, false, contract.CodeStateConflict},
		{"recovered result cannot begin", "stalled", "", "recovered_result", key, reference, false, false, contract.CodeStateConflict},
		{"recovered result completes without binding", "stalled", "completed", "recovered_result", "", "", false, false, contract.CodeOK},
		{"recovered result completes with matching key", "stalled", "completed", "recovered_result", key, "", false, false, contract.CodeOK},
		{"recovered result rejects wrong key", "stalled", "completed", "recovered_result", wrong, reference, false, false, contract.CodeStateConflict},
		{"recovered result fails with binding", "stalled", "failed", "recovered_result", key, reference, false, false, contract.CodeOK},
		{"recovered result cannot fail without reference", "stalled", "failed", "recovered_result", key, "", false, false, contract.CodeStateConflict},
		{"recovered result cannot fail without key", "stalled", "failed", "recovered_result", "", reference, false, false, contract.CodeStateConflict},
		{"wrong kind at begin", "stalled", "", "provider_received", key, "", false, false, contract.CodeStateConflict},
		{"wrong kind at finish", "stalled", "failed", "provider_received", key, "", false, false, contract.CodeStateConflict},
		{"malformed begin", "stalled", "", "malformed", "", "", false, false, contract.CodeStateConflict},
		{"malformed finish", "stalled", "failed", "malformed", "", "", false, false, contract.CodeStateConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newWorkTest(t)
			storedKey := key
			if tc.legacy {
				useLegacyEffectKeyFixture(f.messagingTest)
				storedKey = ""
			}
			request, delivery := f.assign(nil)
			var epoch uint64
			if tc.state != "pending" {
				f.begin(delivery)
				epoch = 1
			}
			if tc.state == "stalled" {
				f.stall()
			}
			seedRetryEvidence(f.messagingTest, delivery, storedKey)
			rows := f.storedRows()
			caller := workerID
			if tc.successor {
				caller = otherID
			}
			name, body := "work.begin", data{"delivery": delivery}
			if tc.outcome != "" {
				name, body = "work.finish", data{"request": request.ID, "outcome": tc.outcome, "body": "Example result."}
			}
			raw := retryTestEvidence(tc.kind, tc.supplied, tc.reference)
			if raw != nil {
				body["evidence"] = raw
			}
			var operation op.Op
			for _, definition := range f.service.workOps() {
				if definition.Name == name {
					operation = definition
					break
				}
			}
			result, err := callRetryEvidence(f.messagingTest, operation, principal(caller, "work"), body, tc.kind == "malformed")
			requireRetryResult(t, result, err, tc.code)

			wantState, wantObligation := tc.state, "open"
			var appended json.RawMessage
			switch {
			case tc.code == contract.CodeOK && tc.outcome != "":
				wantState, wantObligation, appended = "acknowledged", tc.outcome, raw
				detail := result.Data.(data)
				if detail["delivery"].(deliveryProjection).Consumption != wantState ||
					detail["obligation"].(data)["state"] != wantObligation {
					t.Errorf("finish response = %+v", detail)
				}
			case tc.code == contract.CodeOK || tc.code == contract.CodeUnchanged:
				wantState = "leased"
				if tc.code == contract.CodeOK {
					epoch++
				}
				wantEvidence := []json.RawMessage{json.RawMessage(priorRetryEvidence)}
				if tc.state == "stalled" {
					appended = raw
					wantEvidence = append(wantEvidence, raw)
				}
				detail := result.Data.(data)["delivery"].(data)
				if detail["consumption"] != wantState || detail["claim_epoch"] != epoch ||
					!reflect.DeepEqual(detail["evidence"], wantEvidence) {
					t.Errorf("begin response = %+v", detail)
				}
			}
			if tc.code != contract.CodeOK {
				f.assertRowsUnchanged(rows)
			}
			f.view(func(tx *storage.Tx) error {
				d, found, err := f.service.loadDelivery(tx, delivery)
				if err != nil || !found || d.Consumption != wantState || d.ClaimEpoch != epoch ||
					(epoch == 0 && d.Claim != nil) || (epoch != 0 && !heldBy(d, workerID)) {
					t.Fatalf("stored delivery = %+v, %t, %v", d, found, err)
				}
				o, found, err := f.service.loadObligation(tx, request.ID, workerID)
				if err != nil || !found || o.State != wantObligation {
					t.Fatalf("stored obligation = %+v, %t, %v", o, found, err)
				}
				checkStoredRetryEvidence(t, d.Evidence, appended)
				return nil
			})
		})
	}
}

func TestWorkCancel(t *testing.T) {
	f := newWorkTest(t)
	pending, _ := f.assign(nil)
	begun, delivery := f.assign(nil)
	f.begin(delivery)
	f.refuse("work.cancel", otherID, data{"request": begun.ID}, contract.CodeForbidden, data{"capability": "lead"})
	f.ok("work.cancel", leadID, data{"request": begun.ID})
	f.refuse("work.cancel", leadID, data{"request": begun.ID, "force": true}, contract.CodeStateConflict, nil)
	f.stall()
	successor := f.sessions[otherID]
	successor.Role = "lead"
	f.sessions[otherID] = successor
	predecessor := f.sessions[leadID]
	predecessor.State = "gone"
	f.sessions[leadID] = predecessor
	result := f.ok("work.cancel", otherID, data{"request": begun.ID, "force": true}).Data.(data)
	if detail := result["delivery"].(data); detail["consumption"] != "withdrawn" || *detail["external_effect"].(*string) != "unknown" {
		t.Fatalf("forced cancellation delivery = %+v", detail)
	}
	if o := result["obligation"].(data); o["requester"] != leadID || o["state"] != "cancelled" {
		t.Fatalf("forced cancellation obligation = %+v", o)
	}
	f.refuse("work.cancel", otherID, data{"request": begun.ID, "force": true}, contract.CodeStateConflict, nil)
	f.refuse("work.begin", workerID, data{"delivery": delivery}, contract.CodeStateConflict, nil)
	f.refuse("work.finish", workerID, data{"request": begun.ID, "outcome": "failed", "body": "Example."}, contract.CodeStateConflict, nil)
	result = f.ok("work.cancel", otherID, data{"request": pending.ID}).Data.(data)
	if result["delivery"].(data)["external_effect"].(*string) != nil {
		t.Fatal("pending cancellation set external_effect")
	}
}

func TestWorkRequestShapes(t *testing.T) {
	for _, definition := range (&Service{}).workOps() {
		t.Run(definition.Name, func(t *testing.T) {
			shapetest.AssertMatches(t, definition.Shape, schemaPrefix+"op."+definition.Name+".request:1")
		})
	}
}

// Risk: the wake-readiness override waives a genuine exclusion. A stale
// acknowledgement is no longer a reason (AD-4); seat_paused still is.
func TestAssignRefusesIneligibleAssigneeWithWakeOverride(t *testing.T) {
	f := newWorkTest(t)
	reasons := []string{"seat_paused"}
	f.service.SetEligibility(&fakeEligibility{CheckFunc: func(_ *storage.Tx, project, session string, opts core.EligibilityOptions) ([]string, error) {
		if project != exampleProject || session != workerID || opts.Session.ID != workerID || !opts.AllowNotWakeReady {
			t.Fatalf("eligibility recheck for %q, %q with %+v", project, session, opts)
		}
		return reasons, nil
	}})
	before := f.storedRows()
	f.refuse("work.assign", leadID, data{
		"assignee": workerID, "subject": "Example task", "body": "Example request.", "allow_not_wake_ready": true,
	}, contract.CodeStateConflict, data{"reasons": reasons})
	f.assertRowsUnchanged(before)
}

// Risk: a lead's request judges a target by its stored row. An overdue,
// unswept assignee is stored live but effectively away (D109, D10): a forced
// cancel of its leased claim succeeds at once, and a direct assignment is
// refused as an excluded candidate. Neither request touches the target.
func TestLeadRequestsJudgeTheEffectiveTarget(t *testing.T) {
	f := newWorkTest(t)
	request, delivery := f.assign(nil)
	f.begin(delivery)
	f.refuse("work.cancel", leadID, data{"request": request.ID, "force": true}, contract.CodeStateConflict, nil)
	effective := "away"
	f.service.deps.Members.(*fakeMembers).EffectiveFunc = func(_ *storage.Tx, id string, now time.Time) (core.SessionView, bool, error) {
		session, ok := f.sessions[id]
		if id == workerID && now.Equal(exampleTime) {
			session.State = effective
		}
		return session, ok, nil
	}
	reasons := []string{"lease_expired"}
	f.service.SetEligibility(&fakeEligibility{CheckFunc: func(_ *storage.Tx, _, _ string, opts core.EligibilityOptions) ([]string, error) {
		if opts.Session.State != "away" {
			t.Fatalf("eligibility judged the stored session: %+v", opts.Session)
		}
		return reasons, nil
	}})
	assign := data{"assignee": workerID, "subject": "Example task", "body": "Example request."}
	f.refuse("work.assign", leadID, assign, contract.CodeStateConflict, data{"reasons": reasons})
	stored := f.sessions[workerID]
	result := f.ok("work.cancel", leadID, data{"request": request.ID, "force": true}).Data.(data)
	if detail := result["delivery"].(data); detail["consumption"] != "withdrawn" || *detail["external_effect"].(*string) != "unknown" {
		t.Fatalf("forced cancellation of an away holder = %+v", detail)
	}
	if f.sessions[workerID] != stored {
		t.Fatalf("the lead's request changed the target session: %+v", f.sessions[workerID])
	}
	effective = "retired"
	f.refuse("work.assign", leadID, assign, contract.CodeRecipientUnknown, data{"pointer": "/assignee"})
}

package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var _ func(*storage.Store, ResetInput) (ResetResult, error) = Reset

func TestResetRetiresAuthorityAndStallsOpenWork(t *testing.T) {
	clock := fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	root := physicalTempDir(t)
	var sessions []string
	var deliveries []restoreDelivery
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), func(store *storage.Store, tx *storage.Tx) error {
		sessions, deliveries = seedRestoreCandidate(t, store, tx, clock, store.Owner("messaging").In(tx))
		return nil
	})
	requireStageB(t, err)
	requireStageB(t, store.Close())
	store, err = storage.Open(root, Families(), storage.Options{})
	requireStageB(t, err)
	before := generation(t, store)
	result, err := Reset(store, ResetInput{Origin: testOrigin, Hat: "example", Clock: clock})
	requireStageB(t, err)
	want := ResetResult{Credentials: 4, RegistrationKeys: 1, Sessions: 2, StalledWork: 2, Alerts: 2,
		OperatorID: result.OperatorID, OperatorSecret: result.OperatorSecret}
	if result != want || result.OperatorID == "" || result.OperatorSecret == "" || generation(t, store) != before+1 {
		t.Fatal("restore counts, minted operator, or committed generation differ")
	}
	requireStageB(t, store.Close())
	store, err = storage.Open(root, Families(), storage.Options{})
	requireStageB(t, err)
	defer store.Close()

	members := membership.New(store.Owner("membership"), clock, membership.Deps{})
	ident := wireIdentity(store, clock, members)
	messages, alerts := store.Owner("messaging"), store.Owner("manager")
	requireStageB(t, store.View(func(tx *storage.Tx) error {
		tx.SetNow(clock.Now())
		for _, bearer := range []string{exampleOperator, "example-base", "example-lead", "example-worker", "example-registration"} {
			_, err := ident.Issuer().Lookup(tx, op.Operator, bearer)
			var refusal *contract.Refusal
			if !errors.As(err, &refusal) || refusal.Code != contract.CodeUnauthenticated {
				t.Fatal("old bearer did not receive the opaque authentication refusal")
			}
		}
		p, err := ident.Issuer().Lookup(tx, op.Operator, result.OperatorSecret)
		requireStageB(t, err)
		if p.Kind != op.Operator || p.CredentialID != result.OperatorID {
			t.Fatal("new operator bearer resolves to the wrong principal")
		}
		for _, id := range sessions {
			state, found, err := members.State(tx, id)
			requireStageB(t, err)
			if !found || state != "retired" {
				t.Fatal("session was not retired")
			}
		}
		for _, d := range deliveries {
			msg := messages.In(tx)
			raw, found, err := msg.Get("deliveries", []any{d.id})
			requireStageB(t, err)
			var delivery struct {
				storage.RecordMeta
				Consumption string
				EffectKey   string `json:"effect_key"`
				Claim       struct{ Holder string }
			}
			requireStageB(t, json.Unmarshal(raw, &delivery))
			if !found || delivery.ID != d.id || delivery.Consumption != "stalled" || delivery.EffectKey != d.effect ||
				delivery.Claim.Holder != sessions[1] || delivery.Generation != before+1 ||
				delivery.LastChange != (storage.Change{By: "rule", Name: "restore"}) {
				t.Fatal("delivery was not stalled with its original identity and effect key under restore")
			}
			raw, _, err = msg.Get("obligations", []any{d.request, sessions[1]})
			requireStageB(t, err)
			if !bytes.Equal(raw, d.obligation) {
				t.Fatal("the original obligation changed")
			}
			raw, found, err = alerts.In(tx).Get("alerts", []any{core.RuleDeliveryStalled, d.id, uint64(1)})
			requireStageB(t, err)
			if !found || !bytes.Contains(raw, []byte(`"message":null`)) {
				t.Fatal("missing undelivered restore alert")
			}
		}
		return nil
	}))
	h := newHandler(store, testOrigin, clock, &components{Ops: ident.Ops(), Authenticator: ident.Issuer()})
	issue := request("POST", "/v1/identity/issue", issueRestoreKey("example-new-registration"), result.OperatorSecret)
	issue.Header.Set("Idempotency-Key", "example-fresh-issue")
	if w := respond(h, issue); w.Code != http.StatusCreated {
		t.Fatalf("new operator could not issue a key: HTTP %d", w.Code)
	}
	register := request("POST", "/v1/identity/register", "{}", "example-registration")
	assertRefusal(t, respond(h, register), "identity.register", contract.Refuse(contract.CodeUnauthenticated))
}

func TestResetRejectsMismatchedHeldDeliveryID(t *testing.T) {
	clock := fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	root := physicalTempDir(t)
	var targetKey []any
	var targetBefore []byte
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), func(store *storage.Store, tx *storage.Tx) error {
		bucket := store.Owner("messaging").In(tx)
		sessions, deliveries := seedRestoreCandidate(t, store, tx, clock, bucket)
		other, leased := deliveries[0], deliveries[1]
		// Leave this claim for retirement, outside the open-obligation pass.
		requireStageB(t, bucket.Delete("obligations", []any{leased.request, sessions[1]}))
		key := []any{leased.id}
		raw, _, err := bucket.Get("deliveries", key)
		requireStageB(t, err)
		var row map[string]json.RawMessage
		requireStageB(t, json.Unmarshal(raw, &row))
		row["id"], err = json.Marshal(other.id)
		requireStageB(t, err)
		requireStageB(t, bucket.PutRecord("deliveries", key, row))

		targetKey = []any{other.id}
		raw, _, err = bucket.Get("deliveries", targetKey)
		targetBefore = bytes.Clone(raw)
		return err
	})
	requireStageB(t, err)
	requireStageB(t, store.Close())
	store, err = storage.Open(root, Families(), storage.Options{})
	requireStageB(t, err)

	before := generation(t, store)
	result, err := Reset(store, ResetInput{Origin: testOrigin, Hat: "example", Clock: clock})
	if err == nil || !strings.Contains(err.Error(), "inbox delivery record ID does not match storage key") ||
		result != (ResetResult{}) || generation(t, store) != before {
		t.Fatal("reset did not abort and roll back on the mismatched inbox delivery")
	}
	requireStageB(t, store.Close())
	store, err = storage.Open(root, Families(), storage.Options{})
	requireStageB(t, err)
	defer store.Close()
	requireStageB(t, store.View(func(tx *storage.Tx) error {
		raw, found, err := store.Owner("messaging").In(tx).Get("deliveries", targetKey)
		requireStageB(t, err)
		if !found || !bytes.Equal(raw, targetBefore) {
			t.Fatal("reset changed the delivery named by the mismatched ID")
		}
		return nil
	}))
}

type restoreDelivery struct {
	id, request, effect string
	obligation          []byte
}

func seedRestoreCandidate(t *testing.T, store *storage.Store, tx *storage.Tx, clock fixedClock, bucket *storage.Bucket) ([]string, []restoreDelivery) {
	t.Helper()
	now := clock.Now()
	tx.SetNow(now)
	memberOwner := store.Owner("membership")
	members := membership.New(memberOwner, clock, membership.Deps{})
	ident := wireIdentity(store, clock, members)
	_, err := ident.CreateOperator(tx, restoreHash(exampleOperator), "")
	requireStageB(t, err)

	call := &op.Call{Tx: tx, Now: now, Body: []byte(issueRestoreKey("example-registration"))}
	ops := ident.Ops()
	_, err = ops[0].Handle(call)
	requireStageB(t, err)
	call.Principal, err = ident.Issuer().Lookup(tx, op.Registration, "example-registration")
	requireStageB(t, err)
	call.Body = fmt.Appendf(nil, `{"schema_version":1,"bearer_sha256":%q,"machine":"example-workstation","provider":"codex","model":"example-model","capabilities_declared":[]}`, restoreHash("example-base"))
	registered, err := ops[1].Handle(call)
	requireStageB(t, err)
	agent := registered.Data.(map[string]any)["agent"].(core.AgentView).ID

	var sessions []string
	for _, role := range []string{"lead", "worker"} {
		id, err := contract.NewID('s')
		requireStageB(t, err)
		deadline := now.Add(time.Hour)
		bucket := memberOwner.In(tx)
		tx.Change(storage.Change{By: "command", Name: "session.join"})
		requireStageB(t, bucket.PutRecord("sessions", []any{id}, map[string]any{
			"id": id, "agent": agent, "conversation_ref": "example-" + role, "project": "example-project",
			"role": role, "state": "idle", "presence": "idle", "restriction": "none", "incarnation": 1,
			"lease_deadline": contract.FormatTime(deadline), "away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil, "retire_deadline": nil, "seat": nil,
		}))
		requireStageB(t, bucket.PutIndex("deadlines", []any{uint64(deadline.UnixMilli()), core.RuleSessionLease, id}, nil))
		_, err = ident.CreateSession(tx, restoreHash("example-"+role), agent, id)
		requireStageB(t, err)
		sessions = append(sessions, id)
	}

	tx.Change(storage.Change{By: "command", Name: "work.assign"})
	var deliveries []restoreDelivery
	for i, state := range []string{"pending", "leased"} {
		message, err := contract.NewID('m')
		requireStageB(t, err)
		id, err := contract.NewID('d')
		requireStageB(t, err)
		seq := uint64(i + 1)
		requireStageB(t, bucket.PutRecord("messages", []any{seq}, map[string]any{
			"id": message, "sequence": seq, "conversation": "example-project", "kind": "request",
			"sender": core.MessageSender{Kind: "session", Agent: agent, Session: sessions[0], Role: "lead"},
			"to":     []string{sessions[1]}, "recipients": []string{sessions[1]}, "subject": nil, "body": "Example work.",
			"reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil, "intent_sha256": nil,
		}))
		effect := strings.Repeat(fmt.Sprint(i), 64)
		var claim any
		if state == "leased" {
			claim = map[string]any{"holder": sessions[1], "claim_epoch": i}
		}
		requireStageB(t, bucket.PutRecord("deliveries", []any{id}, map[string]any{
			"id": id, "message": map[string]any{"id": message, "sequence": seq}, "recipient": sessions[1],
			"consumption": state, "handover": "not_handed", "effect_key": effect, "claim": claim,
			"claim_epoch": i, "handover_lease": nil, "handover_epoch": 0, "evidence": []any{}, "external_effect": nil,
		}))
		key := []any{message, sessions[1]}
		requireStageB(t, bucket.PutRecord("obligations", key, map[string]any{
			"id": fmt.Sprintf("example-obligation-%d", i), "request": message, "assignee": sessions[1],
			"requester": sessions[0], "state": "open", "delivery": id, "cancel_requested": false, "reply": nil,
		}))
		requireStageB(t, bucket.PutIndex("inbox", []any{sessions[1], seq, id}, nil))
		raw, _, err := bucket.Get("obligations", key)
		requireStageB(t, err)
		deliveries = append(deliveries, restoreDelivery{id, message, effect, bytes.Clone(raw)})
	}
	return sessions, deliveries
}

func issueRestoreKey(bearer string) string {
	return fmt.Sprintf(`{"schema_version":1,"bearer_sha256":%q,"max_registrations":2,"expires_in_seconds":600}`, restoreHash(bearer))
}

func restoreHash(value string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(value))) }

func requireStageB(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

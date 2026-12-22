package api

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"github.com/kentonium3/agent-bus/internal/governance"
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/handoverkey"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	hoWorker  = "example-handover-worker"
	hoLead    = "example-handover-lead"
	hoSeat    = "example-handover-seat"
	hoClaim   = "wake/handover-claim"
	hoConfirm = "wake/handover-confirm"
)

type handoverFixture struct {
	wiringFixture
	root, worker, lead string
	members            *storage.Owned
}

func newHandoverFixture(t *testing.T, clock platform.Clock, seated bool) handoverFixture {
	t.Helper()
	root := t.TempDir()
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), nil)
	attachMust(t, err)
	t.Cleanup(func() { _ = store.Close() })
	f := newWiringFixtureWithConfig(t, store, Config{Root: root, Clock: clock})
	policy, _ := f.publication(1)
	export := policy["export"].(map[string]any)
	roles := export["roles"].([]governance.PolicyRole)
	roles[0].Grants = []string{"send", "wake", "work"}
	export["roles"] = append(roles, governance.PolicyRole{Role: "lead", Instructions: "Assign work.", Grants: []string{"send", "assign"}})
	var plan struct {
		ProjectDigest string `json:"project_digest"`
		Roles         []struct{ Role, Digest string }
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	policy["approved_digest"] = plan.ProjectDigest
	f.ok(f.post("governance/publish", wiringOperator, "handover-policy", policy), 200, nil)
	digests := make(map[string]string)
	for _, role := range plan.Roles {
		digests[role.Role] = role.Digest
	}
	var joined struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, hoLead, map[string]any{
		"role": "lead", "project": wiringProject, "workspace_ref": "example-workspace",
		"conversation_ref": hoLead, "bearer_sha256": wiringHash(hoLead),
	}), 200, &joined)
	f.digest = digests["lead"]
	lead := f.mint(joined.Intent, hoLead)
	f.digest = digests["worker"]
	if !seated {
		joined.Intent = f.join(hoWorker, "example-workspace")
	} else {
		proof := strings.Repeat("p", 43)
		f.ok(f.post("seat/configure", wiringOperator, "handover-seat", map[string]any{
			"seat": hoSeat, "project": wiringProject, "role": "worker", "machine": "example-workstation",
			"backend": "terminal", "provider": "claude_code", "workspace": "/example/handover",
		}), 200, nil)
		var seat testSeatResult
		f.ok(f.post("seat/start", wiringOperator, "handover-start", map[string]any{
			"seat": hoSeat, "mode": "new", "launch_proof_sha256": wiringHash(proof),
		}), 200, &seat)
		f.ok(f.post("session/join", wiringBase, hoWorker, map[string]any{
			"launch_id": seat.Launch.ID, "launch_proof": proof, "conversation_ref": seat.Launch.Conversation,
			"bearer_sha256": wiringHash(hoWorker),
		}), 200, &joined)
	}
	return handoverFixture{wiringFixture: f, root: root, worker: f.mint(joined.Intent, hoWorker), lead: lead}
}

func (f handoverFixture) send(key, recipient string) string {
	var sent struct{ Deliveries []struct{ ID string } }
	bearer, sender := hoLead, f.lead
	if recipient == f.lead {
		bearer, sender = hoWorker, f.worker
	}
	f.ok(f.post("message/send", bearer, key, map[string]any{
		"kind": "question", "body": "Example handover.", "project": wiringProject, "session": sender, "to": []string{recipient},
	}), 201, &sent)
	return sent.Deliveries[0].ID
}

// sendWithFixedIDs controls the message and delivery ID draws during send.
func (f handoverFixture) sendWithFixedIDs(key, recipient string) string {
	original := rand.Reader
	defer func() { rand.Reader = original }()
	draws := make([]byte, 64)
	for i := range 26 {
		draws[32+i] = byte(10 + i)
	}
	rand.Reader = io.MultiReader(bytes.NewReader(draws), original)
	return f.send(key, recipient)
}

func handoverRow(t *testing.T, bucket *storage.Bucket, family, id string) map[string]any {
	t.Helper()
	raw, found, err := bucket.Get(family, []any{id})
	attachMust(t, err)
	if !found {
		t.Fatal("missing stored record", family, id)
	}
	var row map[string]any
	attachMust(t, json.Unmarshal(raw, &row))
	return row
}

func (f handoverFixture) delivery(id string) (row map[string]any) {
	f.t.Helper()
	root := f.t.TempDir()
	attachMust(f.t, f.store.WithSnapshot(func(_ storage.Meta, _ uint64, write func(io.Writer) error) error {
		file, err := platform.CreateOwnerOnly(filepath.Join(root, "store.db"))
		if err != nil {
			return err
		}
		defer file.Close()
		return write(file)
	}))
	store := openRestoreStore(f.t, root)
	bucket := store.Owner("messaging")
	attachMust(f.t, store.View(func(tx *storage.Tx) error { row = handoverRow(f.t, bucket.In(tx), "deliveries", id); return nil }))
	return row
}

func (f *handoverFixture) changeDelivery(id string, edit func(map[string]any)) {
	f.t.Helper()
	attachMust(f.t, f.store.Close())
	f.store = openRestoreStore(f.t, f.root)
	owner := f.store.Owner("messaging")
	attachMust(f.t, f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(f.h.clock.Now())
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		bucket := owner.In(tx)
		row := handoverRow(f.t, bucket, "deliveries", id)
		edit(row)
		return bucket.PutRecord("deliveries", []any{id}, row)
	}))
	f.wiringFixture = reopenNoticeFixture(f.wiringFixture, f.root)
}

func (f handoverFixture) claim(id, bearer, key string) *httptest.ResponseRecorder {
	return f.post(hoClaim, bearer, key, map[string]any{"delivery": id})
}

func (f handoverFixture) confirm(id, bearer, key string, epoch uint64) *httptest.ResponseRecorder {
	return f.post(hoConfirm, bearer, key, map[string]any{"delivery": id, "handover_epoch": epoch})
}

func (f handoverFixture) refused(w *httptest.ResponseRecorder, httpStatus int, code, data string) {
	f.t.Helper()
	var envelope struct {
		Code, Operation string
		Data            json.RawMessage
	}
	f.ok(w, httpStatus, nil)
	attachMust(f.t, json.Unmarshal(w.Body.Bytes(), &envelope))
	if envelope.Operation == "http.unresolved" || envelope.Code != code || string(envelope.Data) != data {
		f.t.Fatalf("expected %s with data %s: %s", code, data, w.Body)
	}
}

type handoverClaimResult struct {
	Delivery struct {
		UpdatedAt string `json:"updated_at"`
	}
	EffectKey string `json:"effect_key"`
	Lease     struct {
		Epoch    uint64
		Deadline string
	} `json:"handover_lease"`
}

func (f handoverFixture) checkClaim(id string, w *httptest.ResponseRecorder) handoverClaimResult {
	f.t.Helper()
	var got handoverClaimResult
	f.ok(w, 200, &got)
	row := f.delivery(id)
	if row["handover"] != "handing" || row["handover_epoch"] != float64(got.Lease.Epoch) ||
		got.Lease.Epoch != 1 || got.Lease.Deadline != contract.FormatTime(f.h.clock.Now().Add(30*time.Second)) ||
		got.EffectKey == "" || row["effect_key"] != got.EffectKey ||
		got.Delivery.UpdatedAt != contract.FormatTime(f.h.clock.Now()) || row["updated_at"] != got.Delivery.UpdatedAt {
		f.t.Fatalf("claim and persisted delivery differ: %s, %+v", w.Body, row)
	}
	lease, _ := row["handover_lease"].(map[string]any)
	if row["last_change"].(map[string]any)["name"] != "wake.handover_claim" || lease["holder"] != f.worker || lease["handover_epoch"] != row["handover_epoch"] || lease["deadline"] != got.Lease.Deadline {
		f.t.Fatalf("persisted lease: %+v", lease)
	}
	return got
}

func TestHandoverClaimHTTP(t *testing.T) {
	clock := &adjustableClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	f := newHandoverFixture(t, clock, true)
	id := f.sendWithFixedIDs("claim-message", f.worker)
	if row := f.delivery(id); id != handoverkey.DeliveryID || row["effect_key"] != handoverkey.EffectKey || row["updated_at"] != contract.FormatTime(clock.at) {
		t.Fatalf("unexpected minted delivery: %+v", row)
	}
	clock.at = clock.at.Add(time.Second)
	t.Run("transactional_hold", func(t *testing.T) {
		f.t = t
		// Apply the uncommitted hold inside the claim's write transaction.
		path := "/v1/" + hoClaim
		original := f.h.routes[path]
		claim := original
		claim.Handle = func(c *op.Call) (contract.Result, error) {
			_, err := f.h.routes["/v1/seat/pause"].Handle(&op.Call{Tx: c.Tx, Now: c.Now, Body: []byte(`{"seat":"` + hoSeat + `"}`), Principal: op.Principal{Kind: op.Operator}})
			if err != nil {
				return contract.Result{}, err
			}
			return original.Handle(c)
		}
		f.h.routes[path] = claim
		held := f.claim(id, hoWorker, "held")
		f.h.routes[path] = original
		f.refused(held, 409, "operator_stopped", `{"seat":"`+hoSeat+`"}`)
		if got := f.checkClaim(id, f.claim(id, hoWorker, "after-rollback")); got.EffectKey != handoverkey.EffectKey {
			t.Fatalf("claim effect key = %q", got.EffectKey)
		}
	})
	for _, tc := range []struct {
		name, delivery, bearer, code, data string
		httpStatus                         int
	}{
		{"invalid-id", "d-invalid", hoWorker, "request_invalid", `{"pointer":"/delivery","reason":"format"}`, 400},
		{"missing", "d-" + id26(99), hoLead, "not_found", "null", 404},
		{"nonrecipient", id, hoLead, "not_found", "null", 404},
		{"no_wake", f.send("no-wake-message", f.lead), hoLead, "forbidden", `{"capability":"wake"}`, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := f
			f.t = t
			f.refused(f.claim(tc.delivery, tc.bearer, tc.name), tc.httpStatus, tc.code, tc.data)
		})
	}
	t.Run("lockout", func(t *testing.T) {
		f := f
		f.t = t
		locked := func(path, bearer, key string) *httptest.ResponseRecorder {
			post := request("POST", "/v1/"+path, fmt.Sprintf(`{"schema_version":1,"delivery":%q}`, id), bearer)
			post.RemoteAddr = "192.0.2.20:1234"
			post.Header.Set("Idempotency-Key", "example-lockout-"+key)
			return respond(f.h, post)
		}
		for i := range 5 {
			f.refused(locked(hoClaim, "example-invalid", fmt.Sprint(i)), 401, "unauthenticated", "null")
		}
		f.refused(locked(hoClaim, hoWorker, "claim"), 409, "busy", "null")
		f.refused(locked(hoConfirm, hoWorker, "confirm"), 409, "busy", "null")
	})
	t.Run("states", func(t *testing.T) {
		f := f
		f.t = t
		active := f.claim(id, hoWorker, "active")
		f.refused(active, 409, "busy", "null")
		if active.Header().Get("Retry-After") != "30" {
			t.Fatal("active lease omitted remaining seconds")
		}
		for i, state := range []struct{ consumption, handover string }{
			{"acknowledged", "handing"}, {"withdrawn", "handing"},
			{"acknowledged", "not_handed"}, {"withdrawn", "not_handed"},
			{"pending", "handed"}, {"pending", "handover_uncertain"},
		} {
			f.changeDelivery(id, func(row map[string]any) {
				row["consumption"], row["handover"] = state.consumption, state.handover
				if state.handover != "handing" {
					row["handover_lease"] = nil
				}
			})
			f.refused(f.claim(id, hoWorker, fmt.Sprintf("state-%d", i)), 409, "state_conflict", "null")
		}
		f.changeDelivery(id, func(row map[string]any) { row["id"], row["handover"] = "d-"+id26(99), "not_handed" })
		f.ok(f.claim(id, hoWorker, "wrong-stored-id"), 500, nil)
	})
}

func TestHandoverKeyedHTTPReopen(t *testing.T) {
	clock := &adjustableClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	f := newHandoverFixture(t, clock, false)
	id := f.send("replay-message", f.worker)
	legacy := f.delivery(id)
	if _, populated := legacy["pending_since"]; populated {
		t.Fatal("expected a legacy pending delivery")
	}
	clock.at = clock.at.Add(time.Second)
	first := f.claim(id, hoWorker, "claim")
	claim := f.checkClaim(id, first)
	closed := f.delivery(id)
	assertHandoverReplay(t, first, f.claim(id, hoWorker, "claim"))
	if f.delivery(id)["revision"] != closed["revision"] {
		t.Fatal("claim replay wrote the delivery")
	}
	f.refused(f.claim("d-"+id26(99), hoWorker, "claim"), 422, "retry_key_reused", "null")
	f.refused(f.confirm(id, hoWorker, "claim", claim.Lease.Epoch), 422, "retry_key_reused", "null")
	clock.at = clock.at.Add(time.Second)
	// Keep the committed reply at the transport boundary and recover it with a new controller.
	lost := f.confirm(id, hoWorker, "confirm", claim.Lease.Epoch)
	var result handoverClaimResult
	f.ok(lost, 200, &result)
	confirmed := f.delivery(id)
	wantStamp := contract.FormatTime(clock.at)
	clock.at = clock.at.Add(31 * time.Second)
	f.wiringFixture = reopenNoticeFixture(f.wiringFixture, f.root)
	assertHandoverReplay(t, lost, f.confirm(id, hoWorker, "confirm", claim.Lease.Epoch))
	assertHandoverReplay(t, first, f.claim(id, hoWorker, "claim"))
	if got := f.delivery(id); got["handover"] != "handed" || got["handover_lease"] != nil ||
		got["handover_epoch"] != closed["handover_epoch"] || got["revision"] != confirmed["revision"] ||
		got["consumption"] != "pending" || got["updated_at"] == legacy["updated_at"] || got["updated_at"] != wantStamp ||
		confirmed["updated_at"] != wantStamp || result.Delivery.UpdatedAt != wantStamp ||
		got["last_change"].(map[string]any)["name"] != "wake.handover_confirm" {
		t.Fatalf("confirmation timestamp or replay fields: response updated_at %q, stored %+v", result.Delivery.UpdatedAt, got)
	}
	attachMust(t, f.store.View(func(tx *storage.Tx) error {
		groups, err := f.h.app.Messaging.PendingBefore(tx, clock.Now())
		if err == nil && (len(groups) != 1 || contract.FormatTime(groups[0].Oldest) != legacy["updated_at"]) {
			t.Errorf("legacy pending age after H1/H2 and reopen: %+v", groups)
		}
		return err
	}))
}

func assertHandoverReplay(t *testing.T, first, replay *httptest.ResponseRecorder) {
	t.Helper()
	marker := []byte(`,"replayed":true`)
	if replay.Code != first.Code || !bytes.Contains(replay.Body.Bytes(), marker) ||
		!bytes.Equal(bytes.Replace(replay.Body.Bytes(), marker, nil, 1), first.Body.Bytes()) {
		t.Fatalf("replay differs: %s / %s", first.Body, replay.Body)
	}
}

func AssertHandoverConfirmFence(t *testing.T, clock platform.Clock, advance func(time.Time) error) {
	t.Helper()
	f := newHandoverFixture(t, clock, false)
	var work struct{ Delivery, Message struct{ ID string } }
	f.ok(f.post("work/assign", hoLead, "handover-work", map[string]any{
		"assignee": f.worker, "subject": "Example", "body": "Example work.", "allow_not_wake_ready": true,
	}), 201, &work)
	early := f.checkClaim(work.Delivery.ID, f.claim(work.Delivery.ID, hoWorker, "early-claim"))
	f.ok(f.confirm(work.Delivery.ID, hoWorker, "early-confirm", early.Lease.Epoch), 200, nil)
	f.refused(f.confirm(work.Delivery.ID, hoWorker, "cleared-confirm", early.Lease.Epoch), 409, "lease_not_held", "null")
	f.ok(f.post("work/begin", hoWorker, "handover-begin", map[string]any{"delivery": work.Delivery.ID}), 200, nil)
	f.ok(f.post("work/finish", hoWorker, "handover-finish", map[string]any{"request": work.Message.ID, "outcome": "completed", "body": "Done."}), 201, nil)

	id := f.send("fence-message", f.worker)
	claim := f.checkClaim(id, f.claim(id, hoWorker, "fence-claim"))
	deadline, err := contract.ParseTime(claim.Lease.Deadline)
	attachMust(t, err)
	f.changeDelivery(id, func(row map[string]any) { row["handover_lease"].(map[string]any)["holder"] = f.lead })
	f.refused(f.confirm(id, hoWorker, "wrong-holder", claim.Lease.Epoch), 409, "lease_not_held", "null")
	f.changeDelivery(id, func(row map[string]any) { row["handover_lease"].(map[string]any)["holder"] = f.worker })
	f.refused(f.confirm(id, hoWorker, "wrong-epoch", claim.Lease.Epoch+1), 409, "lease_not_held", "null")
	f.refused(f.confirm(id, hoLead, "foreign-confirm", claim.Lease.Epoch), 404, "not_found", "null")
	f.refused(f.confirm("d-"+id26(99), hoWorker, "missing-confirm", claim.Lease.Epoch), 404, "not_found", "null")
	var logs bytes.Buffer
	f.h.app.Logger = serverLogger(&logs, clock)
	f.h.app.Logger.SetOperations(logOperations(f.h.app.Ops))
	attachMust(t, advance(deadline))
	before := f.delivery(id)
	if before["handover"] != "handing" || before["handover_lease"].(map[string]any)["deadline"] != claim.Lease.Deadline {
		t.Fatalf("lease changed before sweep: %+v", before)
	}
	equality := f.confirm(id, hoWorker, "equality-confirm", claim.Lease.Epoch)
	f.refused(equality, 409, "lease_not_held", "null")
	checkControllerSchema(t, "local.log-line:1", logs.Bytes())
	if !bytes.Contains(logs.Bytes(), []byte(`"code":"lease_not_held"`)) {
		t.Fatalf("confirm refusal absent from production logs: %s", &logs)
	}
	var view status.StatusData
	w := respond(f.h, request("GET", "/v1/controller/status", "", wiringOperator))
	f.ok(w, 200, &view)
	checkControllerSchema(t, "op.controller.status.response:1", w.Body.Bytes())
	if view.Counters["codes.lease_not_held"] != 3 {
		t.Fatalf("lease refusal counter: %+v", view.Counters)
	}
	attachMust(t, advance(deadline.Add(time.Millisecond)))
	f.refused(f.confirm(id, hoWorker, "late-confirm", claim.Lease.Epoch), 409, "lease_not_held", "null")
	f.refused(f.claim(id, hoWorker, "expired-claim"), 409, "state_conflict", "null")
	if after := f.delivery(id); after["revision"] != before["revision"] || after["handover"] != "handing" {
		t.Fatalf("refused H2 modified the delivery: %+v", after)
	}
}

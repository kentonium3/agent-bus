package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func keyedPolicy(renew op.RenewRule) func(json.RawMessage, op.Principal) op.Policy {
	return func(json.RawMessage, op.Principal) op.Policy {
		return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: renew}
	}
}

func TestRetryInOneTransaction(t *testing.T) {
	operation := testOp("example.send", "POST", op.Session)
	operation.Grant, operation.OK, operation.Policy = "send", http.StatusCreated, keyedPolicy(op.RenewOnSuccess)
	operation.Shape = &contract.Shape{Kind: contract.ObjectKind, Open: true}
	var handled, renewed, replayed int
	operation.Handle = func(*op.Call) (contract.Result, error) {
		handled++
		data := struct{ Z, A string }{Z: "example", A: "<example>"}
		return contract.Result{Code: contract.CodeOK, Data: data, Warnings: []contract.Code{contract.WarnKindSynonym}}, nil
	}
	operation.Replay = func(call *op.Call, saved contract.Result) (contract.Result, error) {
		replayed++
		reservation, found, err := call.Tx.Reservation([]any{"session", call.Principal.SessionID}, exampleKey)
		if err != nil || !found || reservation.Replays != 0 {
			t.Errorf("replay callback did not see the saved receipt before the count write")
		}
		return saved, nil
	}
	operation.Warnings = func(json.RawMessage, any) []contract.Code { return []contract.Code{contract.WarnKindSynonym} }
	other := operation
	other.Name = "example.reply"
	store, app := fixture(t, operation, other)
	gate := app.SessionGate.(*fakeSessionGate)
	gate.RenewFunc = func(*storage.Tx, string, time.Time) (core.SessionView, error) {
		renewed++
		return core.SessionView{}, nil
	}
	h := testHandler(store, app)
	post := func(path, body string) *http.Request {
		req := request("POST", path, body, "example-session")
		req.Header.Set("Idempotency-Key", exampleKey)
		return req
	}
	first := respond(h, post("/v1/example/send", "{}"))
	before := generation(t, store)
	second := respond(h, post("/v1/example/send", "{}"))
	if first.Code != 201 || second.Code != 201 ||
		!bytes.Contains(second.Body.Bytes(), []byte(`,"replayed":true`)) ||
		!bytes.Equal(first.Body.Bytes(), bytes.Replace(second.Body.Bytes(), []byte(`,"replayed":true`), nil, 1)) {
		t.Fatalf("original: %d %s\nreplay: %d %s", first.Code, first.Body, second.Code, second.Body)
	}
	if generation(t, store) != before+1 || handled != 1 || renewed != 1 || replayed != 1 {
		t.Fatalf("handler=%d renewals=%d replay callbacks=%d", handled, renewed, replayed)
	}
	assertRefusal(t, respond(h, post("/v1/example/send", `{"changed":true}`)), operation.Name, contract.Refuse(contract.CodeRetryKeyReused))
	assertRefusal(t, respond(h, post("/v1/example/reply", "{}")), other.Name, contract.Refuse(contract.CodeRetryKeyReused))
	gate.GrantsFunc = func(*storage.Tx, string) ([]string, error) { return nil, nil }
	assertRefusal(t, respond(h, post("/v1/example/send", "{}")), operation.Name, forbidden("send"))
	if generation(t, store) != before+1 || replayed != 1 {
		t.Fatal("refused retries mutated the registry or exposed the result")
	}
}

func TestMembershipRetryScope(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	clock := fixedClock(time.Now())
	owner := store.Owner("membership")
	members := membership.New(owner, clock, membership.Deps{
		Origin: testOrigin, Hat: "example", Policies: governance.New(store.Owner("governance"), clock, governance.Deps{}),
	})
	members.SetCredentials(wireIdentity(store, clock, members))
	app := &components{Ops: members.Ops(), SessionGate: members}
	base := op.Principal{Kind: op.Base, AgentID: "a-00000000000000000000000001", CredentialID: "c-" + id26(1)}
	gone := op.Principal{Kind: op.Session, AgentID: base.AgentID, CredentialID: "c-" + id26(2)}
	other := op.Principal{Kind: op.Base, AgentID: "a-00000000000000000000000002", CredentialID: "c-" + id26(3)}
	app.Authenticator = &fakeAuthenticator{LookupFunc: func(_ *storage.Tx, _ op.BearerKind, bearer string) (op.Principal, error) {
		switch bearer {
		case base.CredentialID:
			return base, nil
		case gone.CredentialID:
			return gone, nil
		case other.CredentialID:
			return other, nil
		default:
			return op.Principal{}, contract.Refuse(contract.CodeUnauthenticated)
		}
	}}
	h := newHandler(store, testOrigin, clock, app)
	post := func(path, body, bearer string) *http.Request {
		req := request("POST", path, body, bearer)
		req.Header.Set("Idempotency-Key", exampleKey)
		return req
	}
	const joinPath = "/v1/session/join"
	const ackPath = "/v1/governance/acknowledge"
	const digest = "0000000000000000000000000000000000000000000000000000000000000001"
	joinBody := `{"schema_version":1,"conversation_ref":"example-conversation","project":"example-project","role":"lead","bearer_sha256":"` + digest + `"}`
	first := respond(h, post(joinPath, joinBody, base.CredentialID))
	var joined struct {
		Data struct{ Intent core.IntentView }
	}
	if err := json.Unmarshal(first.Body.Bytes(), &joined); err != nil || first.Code != 200 || joined.Data.Intent.ID == "" {
		t.Fatalf("initial join: %d %s (%v)", first.Code, first.Body, err)
	}
	if err := store.Update(func(tx *storage.Tx) error {
		gone.SessionID = seedGateSession(t, tx, owner, clock.Now().Add(time.Hour),
			base.AgentID, "example-conversation", "gone", core.RuleRetirement)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		body, bearer string
		replayed     bool
	}{
		{joinBody, base.CredentialID, true},
		{joinBody, gone.CredentialID, true},
		{joinBody, other.CredentialID, false},
		{strings.Replace(joinBody, "example-conversation", "other-conversation", 1), base.CredentialID, false},
	} {
		w := respond(h, post(joinPath, tc.body, tc.bearer))
		if w.Code != 200 || bytes.Contains(w.Body.Bytes(), []byte(`"replayed":true`)) != tc.replayed {
			t.Errorf("join with %s (want replay %t): %d %s", tc.bearer, tc.replayed, w.Code, w.Body)
		}
	}
	ackBody := `{"schema_version":1,"intent":"` + joined.Data.Intent.ID + `","digest":"` + digest + `"}`
	assertRefusal(t, respond(h, post(ackPath, ackBody, base.CredentialID)), "governance.acknowledge", contract.Refuse(contract.CodeRetryKeyReused))
	assertRefusal(t, respond(h, post(ackPath, ackBody, other.CredentialID)), "governance.acknowledge", contract.Refuse(contract.CodeNotFound))
	unknown := strings.Replace(ackBody, joined.Data.Intent.ID, "j-00000000000000000000000000", 1)
	assertRefusal(t, respond(h, post(ackPath, unknown, base.CredentialID)), "governance.acknowledge", contract.Refuse(contract.CodeNotFound))
}

func TestPerRequestRetryPolicy(t *testing.T) {
	operation := testOp("observation.report", "POST", op.Session)
	operation.Shape = &contract.Shape{Kind: contract.ObjectKind, Open: true}
	operation.Scope = func(c *op.Call) ([]any, error) {
		return []any{"session", c.Principal.SessionID}, nil
	}
	operation.Policy = func(body json.RawMessage, _ op.Principal) op.Policy {
		if bytes.Equal(body, []byte("{}")) {
			return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone}
		}
		return op.Policy{Header: op.HeaderForbidden, Key: op.KeyFromObservationID}
	}
	store, app := fixture(t, operation)
	h := testHandler(store, app)
	before := generation(t, store)
	for i := range 3 {
		body := `{"observation_id":"example-observation"}`
		if i == 0 {
			body = "{}"
		}
		req := request("POST", "/v1/observation/report", body, "example-session")
		w := respond(h, req)
		if w.Code != 200 || bytes.Contains(w.Body.Bytes(), []byte(`"replayed":true`)) != (i == 2) {
			t.Fatalf("request %d: %d %s", i, w.Code, w.Body)
		}
		if got := generation(t, store); got != before+uint64(i) {
			t.Fatalf("request %d: generation %d", i, got)
		}
	}
	req := request("POST", "/v1/observation/report", "{}", "example-session")
	req.Header.Set("Idempotency-Key", "")
	assertRefusal(t, respond(h, req), operation.Name, invalid("header", "Idempotency-Key", "not_allowed"))
}

func TestRetryHeaderFormat(t *testing.T) {
	for _, values := range [][]string{{""}, {"too-short"}, {"invalid key characters"}, {exampleKey, exampleKey}} {
		if _, err := checkRetryHeader(op.HeaderRequired, values); err == nil {
			t.Errorf("invalid key values accepted: %q", values)
		}
	}
}

func id26(n int) string { return fmt.Sprintf("%026d", n) }

func TestSavedReceiptReplayCannotBypassAcknowledgementGate(t *testing.T) {
	f := newWiringFixture(t)
	const senderBearer = "example-wiring-sender"
	intent := f.join(senderBearer, "example-workspace")
	sender := f.mint(intent, senderBearer)
	const recipientBearer = "example-wiring-recipient"
	recipient := f.mint(f.join(recipientBearer, "example-workspace"), recipientBearer)

	const key = "saved-message"
	body := map[string]any{"kind": "question", "body": "Original question", "to": []string{recipient},
		"session": sender, "project": wiringProject}
	send := func() *httptest.ResponseRecorder { return f.post("message/send", senderBearer, key, body) }
	read := func() *httptest.ResponseRecorder {
		return respond(f.h, request("GET", "/v1/message/read", "", senderBearer))
	}
	reservation := func() storage.Reservation {
		t.Helper()
		var saved *storage.Reservation
		if err := f.store.View(func(tx *storage.Tx) error {
			var err error
			saved, _, err = tx.Reservation([]any{"session", sender}, "example-wiring-"+key)
			return err
		}); err != nil || saved == nil {
			t.Fatalf("saved receipt missing: %v", err)
		}
		return *saved
	}

	original := send()
	f.ok(original, 201, nil)
	saved := reservation()
	f.ok(read(), 200, nil)

	digest := f.publish(1)
	before := generation(t, f.store)
	assertRefusal(t, send(), "message.send", contract.Refuse(contract.CodeAcknowledgementRequired))
	body["body"] = "Different question"
	assertRefusal(t, send(), "message.send", contract.Refuse(contract.CodeRetryKeyReused))
	body["body"] = "Original question"
	if generation(t, f.store) != before || !reflect.DeepEqual(reservation(), saved) {
		t.Fatal("a refused replay changed the store or its reservation")
	}
	f.ok(read(), 200, nil)

	f.ok(f.post("governance/acknowledge", senderBearer, "re-acknowledge", map[string]any{"digest": digest}), 200, nil)
	replayed := send()
	f.ok(replayed, 201, nil)
	const marker = `,"replayed":true`
	if !bytes.Contains(replayed.Body.Bytes(), []byte(marker)) ||
		!bytes.Equal(original.Body.Bytes(), bytes.Replace(replayed.Body.Bytes(), []byte(marker), nil, 1)) ||
		reservation().Replays != saved.Replays+1 {
		t.Fatalf("re-acknowledged request did not replay the original receipt: %s", replayed.Body)
	}
}

func TestSavedSendReplayAfterAllowExceptionExpires(t *testing.T) {
	f := newWiringFixture(t)
	expires := f.h.clock.Now().Add(10 * time.Second)
	publication, _ := f.publication(1)
	export := publication["export"].(map[string]any)
	export["schema_version"] = 2
	export["roles"].([]core.RoleEntry)[0].Grants = []string{}
	export["exceptions"] = []map[string]any{{
		"name": "example-send", "scope": "project", "valid_until": contract.FormatTime(expires),
		"rule": map[string]string{"grant": "send", "effect": "allow"},
	}}
	var plan struct {
		ProjectDigest string `json:"project_digest"`
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	publication["approved_digest"] = plan.ProjectDigest
	f.ok(f.post("governance/publish", wiringOperator, "publish-allow", publication), 200, nil)

	const bearer = "example-wiring-sender"
	var join struct {
		Intent core.IntentView
		Policy struct{ Digest string }
	}
	f.ok(f.post("session/join", wiringBase, bearer, map[string]any{
		"conversation_ref": bearer, "project": wiringProject, "role": "worker",
		"workspace_ref": "example-workspace", "bearer_sha256": wiringHash(bearer),
	}), 200, &join)
	f.digest = join.Policy.Digest
	sender := f.mint(join.Intent, bearer)
	const peerBearer = "example-wiring-peer"
	peer := f.mint(f.join(peerBearer, "example-workspace"), peerBearer)

	send := func(key string) *httptest.ResponseRecorder {
		return f.post("message/send", bearer, key, map[string]any{
			"kind": "question", "body": "Example question", "session": sender,
			"project": wiringProject, "to": []string{peer},
		})
	}
	f.ok(send("saved-send"), http.StatusCreated, nil)

	f.h.clock = fixedClock(expires)
	assertRefusal(t, send("saved-send"), "message.send", forbidden("send"))
	var policy struct{ Digest string }
	f.ok(respond(f.h, request("GET", "/v1/governance/inspect", "", bearer)), http.StatusOK, &policy)
	f.ok(f.post("governance/acknowledge", bearer, "ack-expired", map[string]any{"digest": policy.Digest}), http.StatusOK, nil)
	assertRefusal(t, send("fresh-send"), "message.send", forbidden("send"))
	assertRefusal(t, send("saved-send"), "message.send", forbidden("send"))
}

package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func keyedPolicy(renew op.RenewRule) func(json.RawMessage, op.Principal) op.Policy {
	return func(json.RawMessage, op.Principal) op.Policy {
		return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: renew}
	}
}

func TestRetryInOneTransaction(t *testing.T) {
	operation := testOp("message.send", "POST", op.Session)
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
	other.Name = "message.reply"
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
	first := respond(h, post("/v1/message/send", "{}"))
	before := generation(t, store)
	second := respond(h, post("/v1/message/send", "{}"))
	if first.Code != 201 || second.Code != 201 ||
		!bytes.Contains(second.Body.Bytes(), []byte(`,"replayed":true`)) ||
		!bytes.Equal(first.Body.Bytes(), bytes.Replace(second.Body.Bytes(), []byte(`,"replayed":true`), nil, 1)) {
		t.Fatalf("original: %d %s\nreplay: %d %s", first.Code, first.Body, second.Code, second.Body)
	}
	if generation(t, store) != before+1 || handled != 1 || renewed != 1 || replayed != 1 {
		t.Fatalf("handler=%d renewals=%d replay callbacks=%d", handled, renewed, replayed)
	}
	assertRefusal(t, respond(h, post("/v1/message/send", `{"changed":true}`)), operation.Name, contract.Refuse(contract.CodeRetryKeyReused))
	assertRefusal(t, respond(h, post("/v1/message/reply", "{}")), other.Name, contract.Refuse(contract.CodeRetryKeyReused))
	gate.GrantsFunc = func(*storage.Tx, string) ([]string, error) { return nil, nil }
	assertRefusal(t, respond(h, post("/v1/message/send", "{}")), operation.Name, forbidden("send"))
	if generation(t, store) != before+1 || replayed != 1 {
		t.Fatal("refused retries mutated the registry or exposed the result")
	}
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

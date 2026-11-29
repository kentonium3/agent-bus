package api

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestHealth(t *testing.T) {
	store, app := fixture(t)
	app.Authenticator = nil
	h := testHandler(store, app)
	before := generation(t, store)
	for _, tt := range []struct {
		verb, data string
	}{
		{"live", `{"process":"live"}`},
		{"ready", `{"store":"ready","generation":1}`},
	} {
		req := request("GET", "/v1/health/"+tt.verb, "", "example-unknown")
		req.Header.Set("Content-Type", "text/plain")
		w := respond(h, req)
		want := contract.Envelope("health."+tt.verb, contract.Result{
			Code: contract.CodeOK, Data: json.RawMessage(tt.data), Scope: &contract.Scope{Origin: testOrigin},
		})
		if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) {
			t.Fatalf("HTTP %d: %s", w.Code, w.Body)
		}
	}
	assertRefusal(t, respond(h, request("GET", "/v1/health/live?extra=1", "", "")),
		"health.live", contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]string{"pointer": "", "reason": "unknown_member"}))
	if generation(t, store) != before {
		t.Fatal("health changed the store")
	}
}

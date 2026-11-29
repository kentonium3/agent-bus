package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestWriteRenewalRules(t *testing.T) {
	for _, tt := range []struct {
		name          string
		rule          op.RenewRule
		state, bearer string
		want          int
	}{
		{"never", op.RenewNever, "working", "example-session", 0},
		{"success", op.RenewOnSuccess, "idle", "example-session", 1},
		{"handler", op.RenewByHandler, "idle", "example-session", 0},
		{"still live", op.RenewIfStillLive, "working", "example-session", 1},
		{"left", op.RenewIfStillLive, "left", "example-session", 0},
		{"operator", op.RenewOnSuccess, "idle", "example-operator", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			operation := testOp("session.remove", "POST", op.Session|op.Operator)
			operation.Policy = func(json.RawMessage, op.Principal) op.Policy {
				return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: tt.rule}
			}
			state := "idle"
			operation.Handle = func(*op.Call) (contract.Result, error) {
				state = tt.state
				return contract.Result{Code: contract.CodeOK}, nil
			}
			store, app := fixture(t, operation)
			gate := app.SessionGate.(*fakeSessionGate)
			gate.StateFunc = func(*storage.Tx, string) (string, bool, error) { return state, true, nil }
			var calls int
			gate.RenewFunc = func(tx *storage.Tx, _ string, now time.Time) (core.SessionView, error) {
				calls++
				if !now.Equal(tx.Now()) || now.IsZero() {
					t.Error("renewal used the wrong transaction time")
				}
				return core.SessionView{}, nil
			}
			req := request("POST", "/v1/session/remove", "{}", tt.bearer)
			if w := respond(testHandler(store, app), req); w.Code != http.StatusOK || calls != tt.want {
				t.Fatalf("HTTP %d, renewals %d, want %d", w.Code, calls, tt.want)
			}
		})
	}
}

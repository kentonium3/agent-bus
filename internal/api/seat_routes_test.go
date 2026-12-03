package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/validate"
	"github.com/kentonium3/agent-bus/internal/membership"
)

func TestSeatRoutes(t *testing.T) {
	table := routes(membership.New(nil, nil, membership.Deps{}).Ops())
	for _, path := range []string{"/v1/seat/configure", "/v1/seat/start", "/v1/seat/report", "/v1/seat/pause", "/v1/session/stop"} {
		operation := table[path]
		if operation.Method != http.MethodPost || operation.Bearers != op.Operator ||
			operation.Policy == nil || operation.Policy(nil, op.Principal{Kind: op.Operator}).Header != op.HeaderRequired {
			t.Errorf("%s must be a keyed operator POST", path)
		}
	}
	if operation := table["/v1/seat/status"]; operation.Method != http.MethodGet || operation.Bearers != op.Operator|op.Session || !operation.PureRead {
		t.Error("seat status must be a pure GET for operators and sessions")
	}
}

func TestSeatRoutesLockoutResponseMatchesFrozenSchema(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-4-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	compiler := load.NewCompiler(pkg)
	f := newWiringFixture(t)
	for i, route := range []struct{ path, name, method string }{
		{"seat/configure", "seat.configure", http.MethodPost},
		{"seat/pause", "seat.pause", http.MethodPost},
		{"seat/report", "seat.report", http.MethodPost},
		{"seat/start", "seat.start", http.MethodPost},
		{"seat/status?seat=example-seat", "seat.status", http.MethodGet},
		{"session/stop", "session.stop", http.MethodPost},
	} {
		t.Run(route.name, func(t *testing.T) {
			f := f
			f.t = t
			body := ""
			if route.method == http.MethodPost {
				body = `{"schema_version":1}`
			}
			send := func(bearer string) *httptest.ResponseRecorder {
				req := request(route.method, "/v1/"+route.path, body, bearer)
				req.RemoteAddr = fmt.Sprintf("192.0.2.%d:1", i+1)
				return respond(f.h, req)
			}
			for range 5 {
				f.ok(send("example-unknown"), http.StatusUnauthorized, nil)
			}
			response := send(wiringOperator)
			f.ok(response, http.StatusConflict, nil)
			var wire any
			if err := json.Unmarshal(response.Body.Bytes(), &wire); err != nil {
				t.Fatal(err)
			}
			for _, prefix := range []string{"op.", "cli."} {
				schema, err := compiler.Compile("urn:agent-bus:contract:" + prefix + route.name + ".response:1")
				if err != nil {
					t.Fatal(err)
				}
				if err := schema.Validate(wire); err != nil {
					t.Errorf("%s: %v", prefix, err)
				}
			}
		})
	}
}

func TestSeatLockoutVectorsCoverFrozenResponses(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-4-contracts")
	report := validate.Run(pkg, validate.Options{LoadFindings: findings})
	if len(report.Errors) != 0 {
		t.Fatal(report.Errors)
	}
}

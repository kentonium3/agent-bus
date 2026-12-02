package run

import (
	"encoding/json"
	"net/http"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestFixtureHeartbeatsStartAtAcknowledgement(t *testing.T) {
	pkg, findings := load.Load("../../../docs/design/slice-1-contracts")
	if len(findings) != 0 {
		t.Fatalf("load Slice 1: %+v", findings)
	}
	var events []string
	steps := fixtureHeartbeatSteps(pkg.Fixtures["team"].Steps)
	for _, step := range steps {
		switch {
		case step.HTTP != nil && step.HTTP.Path == "/v1/governance/acknowledge":
			events = append(events, "ack "+step.HTTP.Actor)
		case step.HTTP != nil && step.HTTP.Path == "/v1/observation/report":
			events = append(events, "seed readiness")
		case step.Harness != nil && step.Harness.Action == "heartbeat":
			var args heartbeatArgs
			if err := json.Unmarshal(step.Harness.Args, &args); err != nil {
				t.Fatal(err)
			}
			kind := "refresh"
			switch {
			case args.Readiness != nil:
				kind = "refresh and report"
			case args.Read:
				kind = "read"
			}
			events = append(events, kind+" "+args.Actor)
		}
	}
	want := []string{
		"ack lead", "read lead", "ack worker", "refresh worker", "ack reviewer", "refresh reviewer",
		"seed readiness", "refresh and report worker",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("fixture heartbeat ordering = %q, want %q", events, want)
	}
}

func TestTeamFixtureKeepsLeadAliveDuringSetup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const lease, setupDelay = 6 * time.Second, 7 * time.Second
		var mu sync.Mutex
		var joined, deadline, firstSend time.Time
		catalogue := &model.Catalogue{Codes: []model.CodeEntry{{Code: "session_expired"}}}
		catalogue.IndexCodes()
		x := &executor{ctx: t.Context(), cli: "managed", catalogue: catalogue, heartbeats: make(map[string]heartbeat)}
		x.vars.seed(map[string]match.Value{"lead.session_bearer": {V: "synthetic-session", Secret: true}})
		x.httpClient = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			defer mu.Unlock()
			resp := jsonResponse(`{"code":"ok"}`)
			now := time.Now()
			switch req.URL.Path {
			case "/v1/governance/acknowledge":
				joined, deadline = now, now.Add(lease)
				resp.StatusCode = http.StatusCreated
			case "/v1/message/read":
				if now.Before(deadline) && req.Header.Get("Authorization") == "Bearer synthetic-session" && req.URL.RawQuery == "wait_seconds=0" {
					deadline = now.Add(lease)
				} else {
					resp.StatusCode = http.StatusUnauthorized
				}
			case "/v1/message/send":
				firstSend = now
				if now.Before(deadline) {
					resp.StatusCode = http.StatusCreated
				} else {
					resp = jsonResponse(`{"code":"session_expired"}`)
					resp.StatusCode = http.StatusUnauthorized
				}
			default:
				t.Errorf("unexpected request %s", req.URL.Path)
			}
			return resp, nil
		})}
		defer x.stopHeartbeats()
		fixture := &model.Fixture{Name: "different-fixture", Steps: testSteps(t, `[
			{"http":{"actor":"lead","method":"POST","path":"/v1/governance/acknowledge"},
			 "expect":{"status":201,"body":{"code":"ok"}}},
			{"harness":{"action":"wait","args":{"seconds":7}}},
			{"harness":{"action":"heartbeat","args":{"actor":"lead","read":true,"every_seconds":1}}}
		]`)}
		if err := x.runFixture(t.Context(), fixture); err != nil {
			t.Fatal(err)
		}
		vector := testSteps(t, `[
			{"http":{"actor":"lead","method":"POST","path":"/v1/message/send","auth":{"bearer":"lead.session_bearer"}},
			 "expect":{"status":201,"body":{"code":"ok"}}}
		]`)
		err := x.runSteps(t.Context(), vector, nil, "/vectors/8")
		elapsed := firstSend.Sub(joined)
		t.Logf("lease %s, acknowledgement to step 0 %s", lease, elapsed)
		if elapsed != setupDelay || err != nil {
			t.Fatalf("step 0 after delayed setup: %v", err)
		}
	})
}

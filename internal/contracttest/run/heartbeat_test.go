package run

import (
	"net/http"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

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
		fixture := &model.Fixture{Name: "team", Steps: testSteps(t, `[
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

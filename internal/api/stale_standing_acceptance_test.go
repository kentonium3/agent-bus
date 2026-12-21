package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Risk guarded: a stale project acknowledgement cuts a seat off from its lead
// (spec.md US2 scenarios 1 and 2; quickstart rows 8 and 10; D97, D99). On the
// real server, after the instructions of both roles change and nobody
// re-acknowledges, the lead's ordinary message reaches the stale worker, whose
// read carries the acknowledgement_stale reminder, and a stale lead assigns to
// the stale worker, which begins and finishes the work.
func TestStaleProjectStandingKeepsLeadAndWorkerConnected(t *testing.T) {
	f := newHandoverFixture(t, platform.SystemClock{}, false)

	// Republish with changed instructions for both roles; neither re-acknowledges.
	policy, _ := f.publication(2)
	export := policy["export"].(map[string]any)
	roles := export["roles"].([]core.RoleEntry)
	roles[0].Grants = []string{"send", "wake", "work"}
	export["roles"] = append(roles, core.RoleEntry{Role: "lead", Limit: 1, Capacity: 1, Instructions: "Assign work, revised.", Grants: []string{"send", "assign"}})
	var plan struct {
		ProjectDigest string `json:"project_digest"`
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	policy["approved_digest"] = plan.ProjectDigest
	f.ok(f.post("governance/publish", wiringOperator, "stale-both", policy), 200, nil)

	read := func(bearer string) (ids []string) {
		t.Helper()
		w := respond(f.h, request(http.MethodGet, "/v1/message/read", "", bearer))
		var envelope struct {
			Warnings []struct{ Code contract.Code }
			Data     struct {
				Items []struct{ Message struct{ ID, Kind string } }
			}
		}
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &envelope) != nil {
			t.Fatalf("message.read by %s = %d %s", bearer, w.Code, w.Body)
		}
		if !slices.ContainsFunc(envelope.Warnings, func(w struct{ Code contract.Code }) bool { return w.Code == contract.WarnAcknowledgementStale }) {
			t.Fatalf("stale %s read lacks acknowledgement_stale: %s", bearer, w.Body)
		}
		for _, item := range envelope.Data.Items {
			ids = append(ids, item.Message.ID)
		}
		return ids
	}
	read(hoLead) // the lead is stale too

	// Row 10: an ordinary project message to the stale worker is delivered and read.
	var sent struct{ Message struct{ ID string } }
	f.ok(f.post("message/send", hoLead, "stale-question", map[string]any{
		"kind": "question", "body": "Example question.", "project": wiringProject, "session": f.lead, "to": []string{f.worker},
	}), 201, &sent)
	if !slices.Contains(read(hoWorker), sent.Message.ID) {
		t.Fatal("the stale worker's inbox lacks the lead's question")
	}

	// Row 8: both stale, the assignment succeeds and the worker begins and finishes it.
	var work struct {
		Message  struct{ ID string }
		Delivery struct{ ID string }
	}
	f.ok(f.post("work/assign", hoLead, "stale-assign", map[string]any{
		"assignee": f.worker, "subject": "Example", "body": "Example work.", "allow_not_wake_ready": true,
	}), 201, &work)
	f.ok(f.post("work/begin", hoWorker, "stale-begin", map[string]any{"delivery": work.Delivery.ID}), 200, nil)
	f.ok(f.post("work/finish", hoWorker, "stale-finish", map[string]any{
		"request": work.Message.ID, "outcome": "completed", "body": "Done.",
	}), 201, nil)
}

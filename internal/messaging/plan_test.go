package messaging

import (
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestPlanShape(t *testing.T) {
	assertRequestShape(t, "plan", planShape)
}

func TestMessagePlan(t *testing.T) {
	f := newMessagingTest(t)
	for _, tc := range []struct{ intent, kind, command, capability string }{
		{"finish_work", "reply", "agent-bus work finish", "work"},
		{"ask", "question", "agent-bus message send", "send"},
		{"report_progress", "progress", "agent-bus message send", "send"},
		{"report_blocker", "blocker", "agent-bus message send", "send"},
		{"reply_discussion", "reply", "agent-bus message reply", "respond"},
	} {
		t.Run(tc.intent, func(t *testing.T) {
			query := map[string]string{"intent": tc.intent}
			allowed, denied := principal(workerID, tc.capability), principal(workerID)
			f.refused("message.plan", denied, nil, query, contract.CodeForbidden, data{"capability": tc.capability}, "")
			result := f.ok("message.plan", allowed, nil, query)
			want := data{"intent": tc.intent, "kind": tc.kind, "command": tc.command, "scope_kind": "project"}
			if !reflect.DeepEqual(result.Data, want) || *result.Scope != (contract.Scope{Project: exampleProject, Session: allowed.SessionID}) {
				t.Fatalf("plan = %+v, want %v", result, want)
			}
		})
	}
	f.refused("message.plan", principal(workerID), nil, map[string]string{"intent": "unknown"}, contract.CodeRequestInvalid, data{
		"pointer": "/intent", "reason": "unknown_intent",
		"valid_intents": []string{"assign_work", "finish_work", "ask", "report_progress", "report_blocker", "reply_discussion"},
	}, "")
}

func TestMessagePlanAssign(t *testing.T) {
	f := newMessagingTest(t)
	query := map[string]string{"intent": "assign_work"}
	current := false
	f.service.deps.Members.(*fakeMembers).CurrentLeadFunc = func(_ *storage.Tx, id, project string, _ time.Time) (bool, error) {
		return current && id == leadID && project == exampleProject, nil
	}
	f.refused("message.plan", principal(leadID, "assign"), nil, query, contract.CodeForbidden, data{"capability": "lead"}, "")
	current = true
	for _, tc := range []struct {
		name, session, missing string
		grants                 []string
	}{
		{name: "worker without assign", session: workerID, missing: "lead"},
		{name: "worker with assign", session: workerID, missing: "lead", grants: []string{"assign"}},
		{name: "lead without assign", session: leadID, missing: "assign"},
		{name: "lead with assign", session: leadID, grants: []string{"assign"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := principal(tc.session, tc.grants...)
			if tc.missing != "" {
				f.refused("message.plan", caller, nil, query, contract.CodeForbidden, data{"capability": tc.missing}, "")
				return
			}
			result := f.ok("message.plan", caller, nil, query)
			want := data{"intent": "assign_work", "kind": "request", "command": "agent-bus work assign", "scope_kind": "project"}
			if !reflect.DeepEqual(result.Data, want) || *result.Scope != (contract.Scope{Project: exampleProject, Session: leadID}) {
				t.Fatalf("plan = %+v, want %v", result, want)
			}
		})
	}
}

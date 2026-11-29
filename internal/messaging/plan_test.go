package messaging

import (
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestPlanShape(t *testing.T) {
	assertRequestShape(t, "plan", planShape)
}

func TestMessagePlan(t *testing.T) {
	f := newMessagingTest(t)
	for _, tc := range []struct{ intent, kind, command, capability string }{
		{"assign_work", "request", "agent-bus work assign", "lead"},
		{"finish_work", "reply", "agent-bus work finish", "work"},
		{"ask", "question", "agent-bus message send", "send"},
		{"report_progress", "progress", "agent-bus message send", "send"},
		{"report_blocker", "blocker", "agent-bus message send", "send"},
		{"reply_discussion", "reply", "agent-bus message reply", "respond"},
	} {
		t.Run(tc.intent, func(t *testing.T) {
			query := map[string]string{"intent": tc.intent}
			allowed, denied := principal(workerID, tc.capability), principal(workerID)
			if tc.capability == "lead" {
				allowed, denied = principal(leadID), principal(workerID, "assign")
			}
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

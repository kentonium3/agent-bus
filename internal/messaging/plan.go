package messaging

import (
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

var planShape = object(contract.RequiredMember("intent", boundedText(0, 64)))

type messagePlan struct{ intent, kind, command, capability string }

var messagePlans = [...]messagePlan{
	{"assign_work", "request", "agent-bus work assign", "assign"},
	{"finish_work", "reply", "agent-bus work finish", "work"},
	{"ask", "question", "agent-bus message send", "send"},
	{"report_progress", "progress", "agent-bus message send", "send"},
	{"report_blocker", "blocker", "agent-bus message send", "send"},
	{"reply_discussion", "reply", "agent-bus message reply", "respond"},
}

func (s *Service) plan(c *op.Call) (contract.Result, error) {
	intent := c.Query["intent"]
	index := slices.IndexFunc(messagePlans[:], func(plan messagePlan) bool {
		return plan.intent == intent
	})
	if index == -1 {
		valid := make([]string, 0, len(messagePlans))
		for _, plan := range messagePlans {
			valid = append(valid, plan.intent)
		}
		return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(data{
			"pointer": "/intent", "reason": "unknown_intent", "valid_intents": valid,
		})
	}
	plan := messagePlans[index]
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	if intent == "assign_work" {
		currentLead, err := s.deps.Members.CurrentLead(c.Tx, caller.ID, caller.Project, c.Now)
		if err != nil {
			return contract.Result{}, err
		}
		if !currentLead {
			return contract.Result{}, contract.Refuse(contract.CodeForbidden).WithData(data{"capability": "lead"})
		}
	}
	if !slices.Contains(c.Principal.Grants, plan.capability) {
		return contract.Result{}, contract.Refuse(contract.CodeForbidden).WithData(data{"capability": plan.capability})
	}
	return contract.Result{Code: contract.CodeOK, Data: data{
		"intent": intent, "kind": plan.kind, "command": plan.command, "scope_kind": "project",
	}, Scope: &contract.Scope{Project: caller.Project, Session: c.Principal.SessionID}}, nil
}

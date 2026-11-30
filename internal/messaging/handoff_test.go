package messaging

import (
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestOperatorHandoffPrecedesRoleRouting(t *testing.T) {
	for _, tc := range []struct {
		name, pointer string
		to            []string
		found, live   bool
		stale         bool
	}{
		{name: "live role", to: []string{"role:operator"}, pointer: "/to/0", found: true, live: true},
		{name: "worker first", to: []string{workerID, "role:operator"}, pointer: "/to/1", found: true, live: true},
		{name: "operator first", to: []string{"role:operator", workerID}, pointer: "/to/0", found: true, live: true},
		{name: "vacant role", to: []string{"role:operator"}, pointer: "/to/0", found: true},
		{name: "absent role", to: []string{"role:operator"}, pointer: "/to/0"},
		{name: "stale sender", to: []string{"role:operator"}, found: true, live: true, stale: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMessagingTest(t)
			f.publish("question", workerID, otherID)
			operator := f.sessions[otherID]
			operator.Role = "operator"
			f.sessions[otherID] = operator
			roleCalls, liveCalls := 0, 0
			f.service.deps.Policy.(*fakePolicy).RoleFunc = func(_ *storage.Tx, _, role string) (core.RoleEntry, bool, error) {
				roleCalls++
				return core.RoleEntry{Grants: []string{"respond"}}, role == "operator" && tc.found, nil
			}
			f.service.deps.Members.(*fakeMembers).LiveInRoleFunc = func(_ *storage.Tx, _, role string) ([]string, error) {
				liveCalls++
				if tc.live && role == "operator" {
					return []string{operator.ID}, nil
				}
				return nil, nil
			}
			setCurrent(f, !tc.stale)
			code := contract.CodeChoiceRequired
			var want any = data{"pointer": tc.pointer, "choices": []data{{
				"number": 1, "label": "Ask the operator directly; the bus has no verified route to a human in slice 1",
				"command": nil, "approver": "operator",
			}}}
			if tc.stale {
				code, want = contract.CodeAcknowledgementRequired, nil
			}
			before := f.storedRows()
			f.refused("message.send", principal(leadID, "send"), discussionBody("question", tc.to...), nil, code, want, "")
			f.assertRowsUnchanged(before)
			if roleCalls != 0 || liveCalls != 0 {
				t.Fatalf("operator handoff consulted role policy %d times and live members %d times", roleCalls, liveCalls)
			}
		})
	}
}

package membership

import (
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	joinLabel           = "Join %s as %s"
	waitAssignmentLabel = "Wait to be assigned"
	approveLabel        = "Operator approves this join"
	waitApprovalLabel   = "Wait for approval"
	acknowledgeLabel    = "Acknowledge the presented instructions"
	readPolicyLabel     = "Read the presented instructions"

	readPolicyCommand  = "agent-bus session join --conversation %s --project %s --role %s"
	menuJoinCommand    = readPolicyCommand + " --from-intent %s"
	approveCommand     = "agent-bus project configure --project %s --approve-intent %s --role %s"
	acknowledgeCommand = "agent-bus governance acknowledge --conversation %s --intent %s --digest %s"
	leaveCommand       = "agent-bus session leave --conversation %s"
)

func (s *Service) occupiedSlots(tx *storage.Tx) (map[core.IntentScope]int, error) {
	return s.occupiedSlotsAt(tx, tx.Now())
}

// occupiedSlotsAt counts the sessions that hold a role slot at now. Each is
// judged by its effective state, so one past its retirement deadline that the
// sweep has not reached holds none.
func (s *Service) occupiedSlotsAt(tx *storage.Tx, now time.Time) (map[core.IntentScope]int, error) {
	records, err := s.sessions(tx, func(r sessionRecord) bool { return !r.departed() })
	if err != nil {
		return nil, err
	}
	occupied := make(map[core.IntentScope]int)
	for i := range records {
		if _, err := s.effective(tx, &records[i], now); err != nil {
			return nil, err
		}
		if !records[i].departed() {
			occupied[core.IntentScope{Project: records[i].Project, Role: records[i].Role}]++
		}
	}
	return occupied, nil
}

func (s *Service) menuChoices(tx *storage.Tx, r intentRecord) ([]intentChoice, error) {
	roles, err := s.deps.Policies.Roles(tx)
	if err != nil {
		return nil, err
	}
	occupied, err := s.occupiedSlots(tx)
	if err != nil {
		return nil, err
	}
	var choices []intentChoice
	for _, role := range roles {
		if occupied[core.IntentScope{Project: role.Project, Role: role.Role}] < role.Limit {
			command := fmt.Sprintf(menuJoinCommand, r.ConversationRef, role.Project, role.Role, r.ID)
			choices = append(choices, intentChoice{Number: len(choices) + 1, Label: fmt.Sprintf(joinLabel, role.Project, role.Role), Command: &command, Approver: "agent"})
		}
	}
	return append(choices, intentChoice{Number: len(choices) + 1, Label: waitAssignmentLabel, Approver: "agent"}), nil
}

func approvalChoices(r intentRecord) []intentChoice {
	command := fmt.Sprintf(approveCommand, r.Scope.Project, r.ID, r.Scope.Role)
	return []intentChoice{
		{Number: 1, Label: approveLabel, Command: &command, Approver: "operator"},
		{Number: 2, Label: waitApprovalLabel, Approver: "agent"},
	}
}

func acknowledgementChoices(r intentRecord) []intentChoice {
	command := fmt.Sprintf(acknowledgeCommand, r.ConversationRef, r.ID, *r.PresentedDigest)
	return []intentChoice{{Number: 1, Label: acknowledgeLabel, Command: &command, Approver: "agent"}}
}

func readPolicyChoice(r intentRecord) intentChoice {
	command := fmt.Sprintf(readPolicyCommand, r.ConversationRef, r.Scope.Project, r.Scope.Role)
	return intentChoice{Number: 1, Label: readPolicyLabel, Command: &command, Approver: "agent"}
}

func staleChoices(r intentRecord) []intentChoice {
	if r.State == intentApproval {
		return approvalChoices(r)
	}
	if r.State != intentAck {
		return r.Choices
	}
	choices := append([]intentChoice{readPolicyChoice(r)}, r.Choices...)
	for i := 1; i < len(choices); i++ {
		choices[i].Number = i + 1
	}
	return choices
}

func choiceRequired(r intentRecord, choices []intentChoice) *contract.Refusal {
	return contract.Refuse(contract.CodeChoiceRequired).WithData(map[string]any{"choices": choices, "intent": r.view()})
}

func offerChoices(r intentRecord) []intentChoice {
	const answer = "agent-bus session join --conversation %s --from-intent %s --choice %s"
	accept := fmt.Sprintf(answer, r.ConversationRef, r.ID, "accept_offer")
	decline := fmt.Sprintf(answer, r.ConversationRef, r.ID, "decline_offer")
	return []intentChoice{
		{Number: 1, Label: "Accept the offer", Command: &accept, Approver: "agent"},
		{Number: 2, Label: "Decline the offer", Command: &decline, Approver: "agent"},
	}
}

func workspaceChoices(r intentRecord) []intentChoice {
	mapClone := fmt.Sprintf("agent-bus project configure --project %s --approve-workspace %s", r.Scope.Project, r.ID)
	useClone := fmt.Sprintf(readPolicyCommand, r.ConversationRef, r.Scope.Project, r.Scope.Role)
	cancel := fmt.Sprintf("agent-bus session cancel --intent %s", r.ID)
	return []intentChoice{
		{Number: 1, Label: "Map this clone", Command: &mapClone, Approver: "operator"},
		{Number: 2, Label: "Use the approved clone", Command: &useClone, Approver: "agent"},
		{Number: 3, Label: "Cancel", Command: &cancel, Approver: "agent"},
	}
}

func choiceConflict(r intentRecord) *contract.Refusal {
	refusal := contract.Refuse(contract.CodeStateConflict)
	if r.ID != "" {
		return refusal.WithData(map[string]any{"intent": r.view(), "choices": staleChoices(r)})
	}
	return refusal
}

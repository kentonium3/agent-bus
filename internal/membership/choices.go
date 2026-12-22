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
	holdersCommand     = "agent-bus session status --project %s"
	fullRoleMessage    = "All slots for %s in %s are held (%d of %d). The limit is an admin setting."
)

type fullRole struct {
	Project  string `json:"project"`
	Role     string `json:"role"`
	Limit    int    `json:"limit"`
	Holders  int    `json:"holders"`
	Message  string `json:"message"`
	Command  string `json:"command"`
	Approver string `json:"approver"`
}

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

// joinMenu computes the menu for an open intent as it is now. Each published
// role is a choice or a full role, in published order (AD-6). A reply never
// shows the choices saved on an available intent (AD-7).
func (s *Service) joinMenu(tx *storage.Tx, r intentRecord) ([]intentChoice, []fullRole, error) {
	roles, err := s.deps.Policies.Roles(tx)
	if err != nil {
		return nil, nil, err
	}
	occupied, err := s.occupiedSlots(tx)
	if err != nil {
		return nil, nil, err
	}
	var choices []intentChoice
	full := []fullRole{}
	for _, role := range roles {
		holders := occupied[core.IntentScope{Project: role.Project, Role: role.Role}]
		if holders < role.Limit {
			command := fmt.Sprintf(menuJoinCommand, r.ConversationRef, role.Project, role.Role, r.ID)
			choices = append(choices, intentChoice{Number: len(choices) + 1, Label: fmt.Sprintf(joinLabel, role.Project, role.Role), Command: &command, Approver: "agent"})
			continue
		}
		full = append(full, fullRole{Project: role.Project, Role: role.Role, Limit: role.Limit, Holders: holders,
			Message: fmt.Sprintf(fullRoleMessage, role.Role, role.Project, holders, role.Limit),
			Command: fmt.Sprintf(holdersCommand, role.Project), Approver: "operator"})
	}
	return append(choices, intentChoice{Number: len(choices) + 1, Label: waitAssignmentLabel, Approver: "agent"}), full, nil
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

func choiceRequired(r intentRecord, choices []intentChoice) *contract.Refusal {
	return contract.Refuse(contract.CodeChoiceRequired).WithData(map[string]any{"choices": choices, "intent": r.view()})
}

// staleAnswer refuses an answer that does not fit the caller's newest intent
// and returns that intent's choices as they are now and, for a menu, the full
// roles. The answers to an offer are built from its current scope, so an
// offer saved before K-16 never shows an answer that names no role.
func (s *Service) staleAnswer(tx *storage.Tx, code contract.Code, r intentRecord) error {
	refusal := contract.Refuse(code)
	if r.ID == "" {
		return refusal
	}
	data := map[string]any{"intent": r.view(), "choices": r.Choices}
	switch r.State {
	case intentAvailable:
		choices, full, err := s.joinMenu(tx, r)
		if err != nil {
			return err
		}
		data["choices"], data["full_roles"] = choices, full
	case intentOffered:
		data["choices"] = offerChoices(r)
	case intentApproval:
		data["choices"] = approvalChoices(r)
	case intentAck:
		choices := append([]intentChoice{readPolicyChoice(r)}, r.Choices...)
		for i := 1; i < len(choices); i++ {
			choices[i].Number = i + 1
		}
		data["choices"] = choices
	}
	return refusal.WithData(data)
}

// offerChoices names the offered project and role in both answers, so a
// command kept from an earlier offer cannot answer a different one (K-16).
func offerChoices(r intentRecord) []intentChoice {
	answer := fmt.Sprintf(menuJoinCommand, r.ConversationRef, r.Scope.Project, r.Scope.Role, r.ID) + " --choice "
	accept, decline := answer+"accept_offer", answer+"decline_offer"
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

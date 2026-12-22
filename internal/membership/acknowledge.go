package membership

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type acknowledgeBody struct {
	Intent string `json:"intent"`
	Digest string `json:"digest"`
	Scope  string `json:"scope"`
}

func (body acknowledgeBody) checkIntentForm() error {
	if body.Scope != "" {
		return contract.Refuse(contract.CodeForbidden)
	}
	if body.Intent == "" {
		return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{"pointer": "/intent", "reason": "missing"})
	}
	return nil
}

func sessionWritePolicy(_ json.RawMessage, p op.Principal) op.Policy {
	policy := joinPolicy(nil, p)
	if p.Kind == op.Session {
		policy.Renew = op.RenewOnSuccess
	}
	return policy
}

func (s *Service) acknowledgeRetryScope(c *op.Call) ([]any, error) {
	var body acknowledgeBody
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return nil, err
	}
	if c.Principal.Kind == op.Session {
		return []any{"session", c.Principal.SessionID}, nil
	}
	if err := body.checkIntentForm(); err != nil {
		return nil, err
	}
	r, err := s.ownedAcknowledgementIntent(c, body.Intent)
	if err != nil {
		return nil, err
	}
	return []any{"base", c.Principal.AgentID, r.ConversationRef}, nil
}

func (s *Service) ownedAcknowledgementIntent(c *op.Call, id string) (intentRecord, error) {
	r, ok, err := s.loadIntent(c.Tx, id)
	if err == nil && (!ok || r.Principal.Agent != c.Principal.AgentID) {
		err = contract.Refuse(contract.CodeNotFound)
	}
	return r, err
}

func (s *Service) acknowledge(c *op.Call) (contract.Result, error) {
	var body acknowledgeBody
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	if c.Principal.Kind == op.Session {
		return s.acknowledgeSession(c, body)
	}
	if err := body.checkIntentForm(); err != nil {
		return contract.Result{}, err
	}
	r, err := s.ownedAcknowledgementIntent(c, body.Intent)
	if err != nil {
		return contract.Result{}, err
	}
	var seat seatRecord
	if r.LaunchID != nil {
		seat, err = s.intentSeat(c, r, r.Session != nil)
		if err != nil || r.Principal.Base != c.Principal.CredentialID {
			if err == nil {
				err = contract.Refuse(contract.CodeStateConflict)
			}
			return contract.Result{}, err
		}
	}
	if r.State == "cancelled" {
		return contract.Result{}, cancelledJoin(r)
	}
	if r.State == intentApproval {
		return contract.Result{}, choiceRequired(r, approvalChoices(r))
	}
	if r.State != intentAck || r.PresentedDigest == nil || *r.PresentedDigest != body.Digest {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	var continuation sessionRecord
	if r.Session != nil {
		continuation, _, err = s.loadSession(c.Tx, *r.Session)
		if err != nil {
			return contract.Result{}, err
		}
		if _, err := s.retainedLaunchSeat(c.Tx, continuation); err != nil {
			return contract.Result{}, err
		}
	}
	policy, err := s.intentPolicy(c.Tx, r)
	if err != nil {
		return contract.Result{}, err
	}
	if r.Session == nil && !r.workspaceMapped() && r.LaunchID == nil {
		r.State, r.PresentedDigest = intentWorkspace, nil
		r.Choices = workspaceChoices(r)
		if err := s.saveIntent(c.Tx, &r); err != nil {
			return contract.Result{}, err
		}
		return contract.Result{}, choiceRequired(r, r.Choices).Committing()
	}
	approvalID, needsApproval, err := s.requiredApproval(c.Tx, r, policy)
	if err != nil {
		return contract.Result{}, err
	}
	if needsApproval {
		r.waitForApproval()
		if err := s.saveIntent(c.Tx, &r); err != nil {
			return contract.Result{}, err
		}
		return contract.Result{}, choiceRequired(r, r.Choices).Committing()
	}
	if policy.Digest != *r.PresentedDigest {
		if err := r.present(policy); err != nil {
			return contract.Result{}, err
		}
		if err := s.saveIntent(c.Tx, &r); err != nil {
			return contract.Result{}, err
		}
		// The refusal schema carries choices only. A join read returns the replacement policy.
		return contract.Result{}, choiceRequired(r, []intentChoice{readPolicyChoice(r)}).Committing()
	}
	if r.Session != nil {
		return s.acknowledgeContinuity(c, r, continuation, body.Digest)
	}
	if err := s.conversationFree(c.Tx, r.Principal.Agent, r.ConversationRef, c.Now); err != nil {
		return contract.Result{}, err
	}
	if err := s.checkJoinHash(c.Tx, r.BearerSHA256); err != nil {
		return contract.Result{}, err
	}
	if seat.ID != "" {
		open, err := s.seatSlot(c.Tx, seat, policy.Role.Limit, false)
		if err != nil {
			return contract.Result{}, err
		}
		if !open {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
	} else {
		occupied, err := s.occupiedSlots(c.Tx)
		if err != nil {
			return contract.Result{}, err
		}
		if occupied[*r.Scope] >= policy.Role.Limit {
			return contract.Result{}, s.returnToMenu(c.Tx, &r)
		}
	}
	return s.mint(c, &r, approvalID, seat)
}

func (s *Service) returnToMenu(tx *storage.Tx, r *intentRecord) error {
	if err := s.resetToMenu(tx, r); err != nil {
		return err
	}
	return choiceRequired(*r, r.Choices).Committing()
}

func (s *Service) resetToMenu(tx *storage.Tx, r *intentRecord) error {
	choices, err := s.menuChoices(tx, *r)
	if err != nil {
		return err
	}
	r.State, r.Scope, r.PresentedDigest, r.Choices = intentAvailable, nil, nil, choices
	r.Offer = nil
	if r.Workspace != nil {
		r.Workspace.MappingID = nil
	}
	return s.saveIntent(tx, r)
}

// conversationFree refuses a fresh session while the agent's conversation has
// a holder that is live or away at now, in any project or role. The holder is
// judged by its effective state: one whose hold has ended no longer holds it.
// An away holder keeps its conversation; only its own bearer brings it back.
func (s *Service) conversationFree(tx *storage.Tx, agent, conversation string, now time.Time) error {
	return s.owned.In(tx).Scan("session_by_conversation", []any{agent, conversation}, func(_ []any, raw []byte) error {
		var index sessionByConversationRecord
		if err := json.Unmarshal(raw, &index); err != nil {
			return err
		}
		r, ok, err := s.loadSession(tx, index.Target)
		if err != nil || !ok {
			return err
		}
		if _, err := s.effective(tx, &r, now); err != nil {
			return err
		}
		if r.live() || r.State == "away" {
			return contract.Refuse(contract.CodeStateConflict).WithCommand(fmt.Sprintf(leaveCommand, conversation))
		}
		return nil
	})
}

func (s *Service) mint(c *op.Call, r *intentRecord, approvalID string, seat seatRecord) (contract.Result, error) {
	id, err := contract.NewID('s')
	if err != nil {
		return contract.Result{}, err
	}
	session := sessionRecord{
		RecordMeta: storage.RecordMeta{ID: id},
		Agent:      r.Principal.Agent, ConversationRef: r.ConversationRef, Project: r.Scope.Project, Role: r.Scope.Role,
		State: "idle", Presence: "idle", Restriction: "none", Incarnation: 1,
	}
	if seat.ID != "" {
		if err := s.bindSeat(c, seat, &session); err != nil {
			return contract.Result{}, err
		}
	}
	if _, err := s.deps.Credentials.CreateSession(c.Tx, r.BearerSHA256, session.Agent, id); err != nil {
		return contract.Result{}, err
	}
	if err := s.startSessionLease(c, &session); err != nil {
		return contract.Result{}, err
	}
	if err := s.putSessionByConversation(c.Tx, session.Agent, session.ConversationRef, id); err != nil {
		return contract.Result{}, err
	}
	ack, err := s.putAcknowledgement(c.Tx, id, projectScope, *r.PresentedDigest, c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	if approvalID != "" {
		if err := s.deps.Policies.ConsumeApproval(c.Tx, approvalID); err != nil {
			return contract.Result{}, err
		}
	}
	r.Session = &id
	if err := s.closeIntent(c.Tx, r, intentJoined); err != nil {
		return contract.Result{}, err
	}
	view, err := s.arrived(c, &session)
	if err != nil {
		return contract.Result{}, err
	}
	data := map[string]any{"intent": r.view(), "session": view, "acknowledgement": map[string]any{
		"digest": ack.Digest, "state": ack.State, "acknowledged_at": ack.AcknowledgedAt,
	}}
	return contract.Result{Code: contract.CodeOK, Data: data, Warnings: acknowledgementWarnings(c.Body, data)}, nil
}

func (s *Service) startSessionLease(c *op.Call, r *sessionRecord) error {
	lease, _, err := s.expiryFor(c.Tx, r.Project)
	if err != nil {
		return err
	}
	deadline := c.Now.Add(lease)
	r.LeaseDeadline = contract.FormatTime(deadline)
	if err := s.saveSession(c.Tx, r); err != nil {
		return err
	}
	return s.replaceLeaseDeadline(c.Tx, r.ID, nil, deadline)
}

func (s *Service) arrived(c *op.Call, r *sessionRecord) (core.SessionView, error) {
	lead, err := s.CurrentLead(c.Tx, r.ID, r.Project, c.Now)
	if err != nil {
		return core.SessionView{}, err
	}
	if lead {
		if err := s.deps.LeadHook.LeadArrived(c.Tx, r.Project, r.ID, c.Now); err != nil {
			return core.SessionView{}, err
		}
	}
	s.recordIdle(c.Tx, r.ID, c.Now, false)
	return s.sessionView(c.Tx, r)
}

func acknowledgementWarnings(_ json.RawMessage, data any) []contract.Code {
	// Seated launches expose readiness through their seat state. Preserve the
	// ordinary join warning on both the initial mint and receipt replay.
	switch result := data.(type) {
	case map[string]any:
		if session, ok := result["session"].(core.SessionView); ok && session.Seat == nil {
			return []contract.Code{contract.WarnWakeNotObserved}
		}
	case json.RawMessage:
		var saved struct{ Session *core.SessionView }
		if json.Unmarshal(result, &saved) == nil && saved.Session != nil && saved.Session.Seat == nil {
			return []contract.Code{contract.WarnWakeNotObserved}
		}
	}
	return nil
}

// Continuity still requires the session's own bearer on session.join. The
// base bearer can accept the presented policy without rotating credentials,
// for a session the join itself would take back: the resume decision judges
// it, never a state test of its own.
func (s *Service) acknowledgeContinuity(c *op.Call, intent intentRecord, session sessionRecord, digest string) (contract.Result, error) {
	if session.Agent != c.Principal.AgentID ||
		session.ConversationRef != intent.ConversationRef || session.Project != intent.Scope.Project || session.Role != intent.Scope.Role {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if _, err := s.advance(c.Tx, &session, c.Now); err != nil {
		return contract.Result{}, err
	}
	if session.live() {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if refusal, err := s.resumeDecision(c.Tx, session, c.Now); err != nil {
		return contract.Result{}, err
	} else if refusal != nil {
		return contract.Result{}, refusal
	}
	if intent.Workspace != nil && intent.Workspace.Reference != "" {
		if intent.Principal.Base != c.Principal.CredentialID {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
		if _, err := s.resolveContinuityWorkspace(c.Tx, intent, intent.Workspace.Reference); err != nil {
			return contract.Result{}, err
		}
	}
	ack, err := s.putAcknowledgement(c.Tx, session.ID, projectScope, digest, c.Now)
	return contract.Result{Code: contract.CodeOK, Data: ack}, err
}

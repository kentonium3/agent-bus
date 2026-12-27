package membership

import (
	"encoding/json"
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
	if r.State != intentAck || r.PresentedDigest == nil {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if *r.PresentedDigest != body.Digest {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithCommand(changedDigestCommand(r, seat))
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
		refusal := choiceRequired(r, []intentChoice{readPolicyChoice(r)}).Committing()
		if r.LaunchID != nil {
			refusal = refusal.WithCommand(changedDigestCommand(r, seat))
		}
		return contract.Result{}, refusal
	}
	if r.Session != nil {
		return s.acknowledgeContinuity(c, r, continuation, body.Digest)
	}
	if err := s.conversationFree(c.Tx, r.Principal.Agent, r.ConversationRef, r.Scope, c.Now); err != nil {
		return contract.Result{}, err
	}
	if err := s.checkJoinHash(c.Tx, r.BearerSHA256); err != nil {
		return contract.Result{}, err
	}
	// The mint adds a holder, so it is compared in its own transaction. A
	// launch leaves its own reservation out and keeps it when refused.
	room, err := s.roleOccupancy(c.Tx, *r.Scope, seat.ID, c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	if !room.open() {
		if seat.ID != "" {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(room.data())
		}
		return contract.Result{}, s.returnToMenu(c.Tx, &r, room)
	}
	return s.mint(c, &r, approvalID, seat)
}

// returnToMenu refuses an acknowledgement whose role has no room and puts the
// intent back at the menu. The refusal states the comparison (FR-015).
func (s *Service) returnToMenu(tx *storage.Tx, r *intentRecord, room occupancy) error {
	full, err := s.resetToMenu(tx, r)
	if err != nil {
		return err
	}
	data := room.data()
	data["choices"], data["intent"], data["full_roles"] = r.Choices, r.view(), full
	return contract.Refuse(contract.CodeChoiceRequired).Committing().WithData(data)
}

func (s *Service) resetToMenu(tx *storage.Tx, r *intentRecord) ([]fullRole, error) {
	choices, full, err := s.joinMenu(tx, *r)
	if err != nil {
		return nil, err
	}
	r.State, r.Scope, r.PresentedDigest, r.Choices = intentAvailable, nil, nil, choices
	r.Offer = nil
	if r.Workspace != nil {
		r.Workspace.MappingID = nil
	}
	return full, s.saveIntent(tx, r)
}

// conversationFree refuses a fresh session in scope while the agent's
// conversation is held (conversationHeld): only the holder's own bearer
// brings it back.
func (s *Service) conversationFree(tx *storage.Tx, agent, conversation string, scope *core.IntentScope, now time.Time) error {
	held, err := s.conversationHeld(tx, agent, conversation, "", scope, now)
	if err != nil || held == nil {
		return err
	}
	return held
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
	} else if err := s.nameSeat(c, r, &session); err != nil {
		return contract.Result{}, s.nameRefused(c.Tx, r, err)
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

func acknowledgementWarnings(_ json.RawMessage, data any) []contract.Warning {
	// A launch exposes readiness through its seat state. A join without one
	// is named too (D135), so the launch decides, not the seat. Preserve the
	// ordinary join warning on both the initial mint and receipt replay.
	switch result := data.(type) {
	case map[string]any:
		if intent, ok := result["intent"].(core.IntentView); ok && intent.LaunchID == nil {
			return []contract.Warning{{Code: contract.WarnWakeNotObserved}}
		}
	case json.RawMessage:
		var saved struct {
			Intent  *core.IntentView
			Session *core.SessionView
		}
		if json.Unmarshal(result, &saved) == nil && saved.Session != nil && saved.Intent != nil && saved.Intent.LaunchID == nil {
			return []contract.Warning{{Code: contract.WarnWakeNotObserved}}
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

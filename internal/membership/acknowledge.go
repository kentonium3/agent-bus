package membership

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var acknowledgeShape = versioned(required("intent", intentIDShape), required("digest", shaShape))

type acknowledgeBody struct {
	Intent string `json:"intent"`
	Digest string `json:"digest"`
}

func (s *Service) acknowledgeRetryScope(c *op.Call) ([]any, error) {
	var body acknowledgeBody
	if err := json.Unmarshal(c.Body, &body); err != nil {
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
	r, err := s.ownedAcknowledgementIntent(c, body.Intent)
	if err != nil {
		return contract.Result{}, err
	}
	if r.State == intentApproval {
		return contract.Result{}, choiceRequired(r, r.Choices)
	}
	if r.State != intentAck || r.PresentedDigest == nil || *r.PresentedDigest != body.Digest {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	role, ok, err := s.deps.Policies.Role(c.Tx, r.Scope.Project, r.Scope.Role)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	var approval core.ApprovalView
	if role.NeedsApproval {
		approval, ok, err = s.deps.Policies.Approval(c.Tx, r.ID)
		if err != nil {
			return contract.Result{}, err
		}
		if !ok || approval.State != "approved" {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
	}
	if err := s.checkJoinHash(c.Tx, r.BearerSHA256); err != nil {
		return contract.Result{}, err
	}
	occupied, err := s.occupiedSlots(c.Tx)
	if err != nil {
		return contract.Result{}, err
	}
	if occupied[*r.Scope] >= role.Limit {
		return contract.Result{}, s.returnToMenu(c.Tx, &r)
	}
	return s.mint(c, &r, approval.ID)
}

func (s *Service) returnToMenu(tx *storage.Tx, r *intentRecord) error {
	choices, err := s.menuChoices(tx, *r)
	if err != nil {
		return err
	}
	r.State, r.Scope, r.PresentedDigest, r.Choices = intentAvailable, nil, nil, choices
	if err := s.saveIntent(tx, r); err != nil {
		return err
	}
	return choiceRequired(*r, choices).Committing()
}

func (s *Service) mint(c *op.Call, r *intentRecord, approvalID string) (contract.Result, error) {
	id, err := contract.NewID('s')
	if err != nil {
		return contract.Result{}, err
	}
	session := sessionRecord{
		RecordMeta: storage.RecordMeta{ID: id},
		Agent:      r.Principal.Agent, ConversationRef: r.ConversationRef, Project: r.Scope.Project, Role: r.Scope.Role,
		State: "idle", Presence: "idle", Restriction: "none", Incarnation: 1,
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
	ack := acknowledgementRecord{
		RecordMeta: storage.RecordMeta{ID: id + "/project"},
		Session:    id, Scope: "project", State: "current", Digest: *r.PresentedDigest,
		AcknowledgedAt: contract.FormatTime(c.Now),
	}
	if err := s.owned.In(c.Tx).PutRecord("acknowledgements", []any{id, ack.Scope}, &ack); err != nil {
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
	if r.Role == "lead" {
		if err := s.deps.LeadHook.LeadArrived(c.Tx, r.Project, r.ID, c.Now); err != nil {
			return core.SessionView{}, err
		}
	}
	s.recordIdle(c.Tx, r.ID, c.Now, false)
	return s.sessionView(c.Tx, r)
}

func acknowledgementWarnings(json.RawMessage, any) []contract.Code {
	return []contract.Code{contract.WarnWakeNotObserved}
}

package governance

import (
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type approvalRecord struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	BoundTo    string `json:"bound_to"`
	ApprovedBy string `json:"approved_by"`
	ApprovedAt string `json:"approved_at"`
	State      string `json:"state"`
	Base       string `json:"base,omitempty"`
	Project    string `json:"project,omitempty"`
	Role       string `json:"role,omitempty"`
	Reference  string `json:"workspace_ref,omitempty"`
	// Set on a seat grant only: the seat, the launch and the operator's approval time.
	Basis *seatGrantBasis `json:"basis,omitempty"`
}

func (s *Service) configure(c *op.Call) (contract.Result, error) {
	var req struct{ Action, Project, Intent, Role string }
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	switch req.Action {
	case "approve_intent":
		return s.approve(c, req.Project, req.Intent, req.Role)
	case "approve_workspace":
		return s.approveWorkspace(c, req.Project, req.Intent)
	}

	bucket := s.owned.In(c.Tx)
	key := []any{req.Project}
	raw, exists, err := bucket.Get("projects", key)
	if err != nil {
		return contract.Result{}, err
	}
	view := struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}{req.Project, true}
	code := contract.CodeOK
	if exists {
		if err := json.Unmarshal(raw, &view); err != nil {
			return contract.Result{}, err
		}
		code = contract.CodeUnchanged
	} else if err := bucket.PutRecord("projects", key, view); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: code, Data: map[string]any{"project": view}}, nil
}

func (s *Service) approve(c *op.Call, project, id, role string) (contract.Result, error) {
	intent, exists, err := s.deps.Intents.Intent(c.Tx, project, id)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	if intent.ID != id || intent.Scope == nil || *intent.Scope != (core.IntentScope{Project: project, Role: role}) {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if intent.State != "awaiting_approval" && intent.State != "awaiting_acknowledgement" {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}

	bucket := s.owned.In(c.Tx)
	ref := intent.ApprovalReference()
	if intent.State == "awaiting_acknowledgement" && ref != "" {
		approval, exists, err := s.approvalByID(c.Tx, ref)
		if err != nil {
			return contract.Result{}, err
		}
		if exists && intent.MatchesApproval(approval.view()) {
			return approvalResult(contract.CodeUnchanged, approval, intent.WithApprovalReference("")), nil
		}
	}

	var oldKeys [][]any
	if err := s.scanIntentApprovals(c.Tx, id, func(key []any, _ approvalRecord) {
		oldKeys = append(oldKeys, key)
	}); err != nil {
		return contract.Result{}, err
	}
	if intent.State == "awaiting_acknowledgement" && ref == "" && len(oldKeys) == 0 {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}

	approvalID, err := contract.NewID('p')
	if err != nil {
		return contract.Result{}, err
	}
	intent, err = s.deps.Intents.ApproveIntent(c.Tx, project, id, approvalID)
	if err != nil {
		return contract.Result{}, err
	}
	for _, key := range oldKeys {
		if err := bucket.Delete("approvals", key); err != nil {
			return contract.Result{}, err
		}
	}
	approval := approvalRecord{ID: approvalID, Kind: "intent", BoundTo: id, ApprovedBy: c.Principal.CredentialID,
		ApprovedAt: contract.FormatTime(c.Now), State: "approved", Project: project, Role: role}
	if err := bucket.PutRecord("approvals", []any{approvalID}, approval); err != nil {
		return contract.Result{}, err
	}
	return approvalResult(contract.CodeOK, approval, intent), nil
}

func approvalResult(code contract.Code, approval approvalRecord, intent core.IntentView) contract.Result {
	return contract.Result{Code: code, Data: map[string]any{
		"approval": map[string]any{"id": approval.ID, "intent": approval.BoundTo, "state": approval.State},
		"intent":   intent,
	}}
}

// ReferencedApproval reads the row at the membership-owned approval reference.
func (s *Service) ReferencedApproval(tx *storage.Tx, intent core.IntentView) (core.ApprovalView, bool, error) {
	record, exists, err := s.approvalByID(tx, intent.ApprovalReference())
	return record.view(), exists, err
}

func (s *Service) approvalByID(tx *storage.Tx, id string) (approvalRecord, bool, error) {
	var approval approvalRecord
	raw, exists, err := s.owned.In(tx).Get("approvals", []any{id})
	if err != nil || !exists {
		return approval, false, err
	}
	err = json.Unmarshal(raw, &approval)
	return approval, err == nil, err
}

func (s *Service) approvalFor(tx *storage.Tx, id string) (approvalRecord, bool, error) {
	var found approvalRecord
	err := s.scanIntentApprovals(tx, id, func(key []any, approval approvalRecord) {
		if key[0] == approval.ID {
			found = approval
		}
	})
	return found, found.ID != "", err
}

func (s *Service) scanIntentApprovals(tx *storage.Tx, id string, visit func([]any, approvalRecord)) error {
	return s.owned.In(tx).Scan("approvals", nil, func(key []any, raw []byte) error {
		var approval approvalRecord
		if err := json.Unmarshal(raw, &approval); err != nil {
			return err
		}
		if approval.Kind == "intent" && approval.BoundTo == id {
			visit(key, approval)
		}
		return nil
	})
}

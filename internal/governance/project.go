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
	if intent.Scope == nil || intent.Scope.Role != role {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}

	approval, exists, err := s.approvalFor(c.Tx, id)
	if err != nil {
		return contract.Result{}, err
	}
	code := contract.CodeUnchanged
	switch {
	case intent.State == "awaiting_approval" && !exists:
		approvalID, err := contract.NewID('p')
		if err != nil {
			return contract.Result{}, err
		}
		intent, err = s.deps.Intents.ApproveIntent(c.Tx, project, id, approvalID)
		if err != nil {
			return contract.Result{}, err
		}
		approval = approvalRecord{ID: approvalID, Kind: "intent", BoundTo: id, ApprovedBy: c.Principal.CredentialID,
			ApprovedAt: contract.FormatTime(c.Now), State: "approved"}
		if err := s.owned.In(c.Tx).PutRecord("approvals", []any{approvalID}, approval); err != nil {
			return contract.Result{}, err
		}
		code = contract.CodeOK
	case intent.State == "awaiting_acknowledgement" && exists:
	default:
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	return approvalResult(code, approval, intent), nil
}

func approvalResult(code contract.Code, approval approvalRecord, intent core.IntentView) contract.Result {
	return contract.Result{Code: code, Data: map[string]any{
		"approval": map[string]any{"id": approval.ID, "intent": approval.BoundTo, "state": approval.State},
		"intent":   intent,
	}}
}

func (s *Service) approvalFor(tx *storage.Tx, id string) (approvalRecord, bool, error) {
	var found approvalRecord
	err := s.owned.In(tx).Scan("approvals", nil, func(_ []any, raw []byte) error {
		var approval approvalRecord
		if err := json.Unmarshal(raw, &approval); err != nil {
			return err
		}
		if approval.Kind == "intent" && approval.BoundTo == id {
			found = approval
		}
		return nil
	})
	return found, found.ID != "", err
}

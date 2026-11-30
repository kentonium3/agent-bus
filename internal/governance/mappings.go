package governance

import (
	"encoding/json"
	"errors"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) approveWorkspace(c *op.Call, project, id string) (contract.Result, error) {
	if s.deps.WorkspaceIntents == nil {
		return contract.Result{}, errors.New("governance workspace intent owner is not wired")
	}
	request, exists, err := s.deps.WorkspaceIntents.WorkspaceIntent(c.Tx, project, id)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	intent := request.Intent
	if intent.ID != id || intent.Scope == nil || intent.Scope.Project != project ||
		intent.State != "choosing_workspace" || request.Base == "" || request.Reference == "" {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	approval, err := s.recordWorkspaceMapping(c.Tx, id, request.Base, project, request.Reference, c.Principal.CredentialID)
	if err != nil {
		return contract.Result{}, err
	}
	intent, err = s.deps.WorkspaceIntents.ApproveWorkspace(c.Tx, project, id, approval.ID)
	if err != nil {
		return contract.Result{}, err
	}
	return approvalResult(contract.CodeOK, approval, intent), nil
}

// ResolveWorkspace reuses a matching approval or approves the first reference
// for a base and project. The caller's write transaction serializes the scan
// and insert with other joins and operator approvals.
func (s *Service) ResolveWorkspace(tx *storage.Tx, intent, base, project, reference string) (string, bool, error) {
	if reference == "" {
		return "", false, nil
	}
	var id string
	var hasMapping bool
	err := s.owned.In(tx).Scan("approvals", nil, func(_ []any, raw []byte) error {
		var approval approvalRecord
		if err := json.Unmarshal(raw, &approval); err != nil {
			return err
		}
		if approval.Kind == "workspace_mapping" && approval.State == "approved" &&
			approval.Base == base && approval.Project == project {
			hasMapping = true
			if id == "" && approval.Reference == reference {
				id = approval.ID
			}
		}
		return nil
	})
	if err != nil {
		return "", false, err
	}
	if hasMapping {
		return id, id != "", nil
	}
	approval, err := s.recordWorkspaceMapping(tx, intent, base, project, reference, "first_use")
	return approval.ID, err == nil, err
}

func (s *Service) recordWorkspaceMapping(tx *storage.Tx, intent, base, project, reference, approver string) (approvalRecord, error) {
	id, err := contract.NewID('p')
	if err != nil {
		return approvalRecord{}, err
	}
	approval := approvalRecord{
		ID: id, Kind: "workspace_mapping", BoundTo: intent, ApprovedBy: approver,
		ApprovedAt: contract.FormatTime(tx.Now()), State: "approved", Base: base, Project: project, Reference: reference,
	}
	if err := s.owned.In(tx).PutRecord("approvals", []any{id}, approval); err != nil {
		return approvalRecord{}, err
	}
	return approval, nil
}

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
	mappingID, err := contract.NewID('p')
	if err != nil {
		return contract.Result{}, err
	}
	approval := approvalRecord{
		ID: mappingID, Kind: "workspace_mapping", BoundTo: id, ApprovedBy: c.Principal.CredentialID,
		ApprovedAt: contract.FormatTime(c.Now), State: "approved", Base: request.Base, Project: project, Reference: request.Reference,
	}
	if err := s.owned.In(c.Tx).PutRecord("approvals", []any{mappingID}, approval); err != nil {
		return contract.Result{}, err
	}
	intent, err = s.deps.WorkspaceIntents.ApproveWorkspace(c.Tx, project, id, mappingID)
	if err != nil {
		return contract.Result{}, err
	}
	return approvalResult(contract.CodeOK, approval, intent), nil
}

// MappedWorkspace matches an approved reference against the authenticated base.
func (s *Service) MappedWorkspace(tx *storage.Tx, base, project, reference string) (string, bool, error) {
	if reference == "" {
		return "", false, nil
	}
	var id string
	err := s.owned.In(tx).Scan("approvals", nil, func(_ []any, raw []byte) error {
		var approval approvalRecord
		if err := json.Unmarshal(raw, &approval); err != nil {
			return err
		}
		if id == "" && approval.Kind == "workspace_mapping" && approval.State == "approved" &&
			approval.Base == base && approval.Project == project && approval.Reference == reference {
			id = approval.ID
		}
		return nil
	})
	return id, id != "" && err == nil, err
}

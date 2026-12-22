package governance

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) currentRevision(tx *storage.Tx, project string) (uint64, error) {
	raw, exists, err := s.owned.In(tx).Get("policy_current", []any{project})
	if err != nil || !exists {
		return 0, err
	}
	var index struct {
		Target uint64 `json:"target"`
	}
	err = json.Unmarshal(raw, &index)
	return index.Target, err
}

func (s *Service) currentPolicy(tx *storage.Tx, project string) (policyRecord, policyExport, bool, error) {
	var record policyRecord
	var policy policyExport
	revision, err := s.currentRevision(tx, project)
	if err != nil || revision == 0 {
		return record, policy, false, err
	}
	record, err = s.policyAt(tx, project, revision)
	if err != nil {
		return record, policy, false, err
	}
	err = json.Unmarshal(record.Policy, &policy)
	return record, policy, err == nil, err
}

func (s *Service) policyAt(tx *storage.Tx, project string, revision uint64) (policyRecord, error) {
	var record policyRecord
	raw, exists, err := s.owned.In(tx).Get("policies", []any{project, revision})
	if err != nil {
		return record, err
	}
	if !exists {
		return record, errors.New("current policy record is missing")
	}
	err = json.Unmarshal(raw, &record)
	return record, err
}

func (s *Service) Current(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
	record, _, exists, err := s.currentPolicy(tx, project)
	if err != nil || !exists {
		return core.PolicyView{}, false, err
	}
	digests := make(map[string]string, len(record.Roles))
	for _, role := range record.Roles {
		digests[role.Role] = role.Digest
	}
	return core.PolicyView{Digest: record.ProjectDigest, Expiry: s.presented(project), RoleDigests: digests}, true, nil
}

func (s *Service) Role(tx *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
	_, policy, exists, err := s.currentPolicy(tx, project)
	if err != nil || !exists {
		return core.RoleEntry{}, false, err
	}
	for _, entry := range policy.Roles {
		if entry.Role == role {
			return s.withAdminValues(project, entry.entry()), true, nil
		}
	}
	return core.RoleEntry{}, false, nil
}

// ProjectRoles returns the current policy's role entries for one project, in
// policy order. A project with no policy has no roles.
func (s *Service) ProjectRoles(tx *storage.Tx, project string) ([]core.RoleEntry, error) {
	_, policy, exists, err := s.currentPolicy(tx, project)
	if err != nil || !exists {
		return []core.RoleEntry{}, err
	}
	roles := make([]core.RoleEntry, len(policy.Roles))
	for i, role := range policy.Roles {
		roles[i] = s.withAdminValues(project, role.entry())
	}
	return roles, nil
}

func (s *Service) Roles(tx *storage.Tx) ([]core.ProjectRole, error) {
	roles := []core.ProjectRole{}
	err := s.owned.In(tx).Scan("policy_current", nil, func(key []any, _ []byte) error {
		project := key[0].(string)
		_, policy, _, err := s.currentPolicy(tx, project)
		if err != nil {
			return err
		}
		for _, entry := range policy.Roles {
			role := s.withAdminValues(project, entry.entry())
			roles = append(roles, core.ProjectRole{Project: project, Role: role.Role, Limit: role.Limit, NeedsApproval: role.NeedsApproval})
		}
		return nil
	})
	slices.SortFunc(roles, func(a, b core.ProjectRole) int {
		if a.Project != b.Project {
			return strings.Compare(a.Project, b.Project)
		}
		return strings.Compare(a.Role, b.Role)
	})
	return roles, err
}

func (s *Service) Approval(tx *storage.Tx, id string) (core.ApprovalView, bool, error) {
	record, exists, err := s.approvalFor(tx, id)
	if err != nil || !exists {
		return core.ApprovalView{}, false, err
	}
	return record.view(), true, nil
}

func (r approvalRecord) view() core.ApprovalView {
	return core.ApprovalView{ID: r.ID, Kind: r.Kind, BoundTo: r.BoundTo, ApprovedBy: r.ApprovedBy,
		ApprovedAt: r.ApprovedAt, State: r.State, Project: r.Project, Role: r.Role}
}

func (s *Service) ConsumeApproval(tx *storage.Tx, id string) error {
	bucket := s.owned.In(tx)
	key := []any{id}
	raw, exists, err := bucket.Get("approvals", key)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("approval record is missing")
	}
	var approval approvalRecord
	if err := json.Unmarshal(raw, &approval); err != nil {
		return err
	}
	if approval.State == "consumed" {
		return nil
	}
	approval.State = "consumed"
	return bucket.PutRecord("approvals", key, approval)
}

func (s *Service) Project(tx *storage.Tx, project string) (bool, error) {
	_, exists, err := s.owned.In(tx).Get("projects", []any{project})
	return exists, err
}

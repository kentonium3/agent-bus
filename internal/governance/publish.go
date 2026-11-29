package governance

import (
	"encoding/json"
	"net/http"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type publicationRequest struct {
	Export           json.RawMessage `json:"export"`
	ApprovedDigest   string          `json:"approved_digest"`
	ExpectedRevision uint64          `json:"expected_revision"`
}

type policyRecord struct {
	ID            string          `json:"id"`
	Project       string          `json:"project"`
	ProjectDigest string          `json:"project_digest"`
	Roles         []RoleDigest    `json:"roles"`
	Policy        json.RawMessage `json:"policy"`
}

func (s *Service) governanceOps() []op.Op {
	keyed := func(json.RawMessage, op.Principal) op.Policy {
		return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}
	}
	unkeyed := func(json.RawMessage, op.Principal) op.Policy {
		return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
	}
	return []op.Op{
		{Name: "governance.plan", Method: http.MethodPost, Bearers: op.Operator, Policy: unkeyed, Owner: "governance", OK: http.StatusOK, Shape: planShape, Handle: s.plan},
		{Name: "governance.publish", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "governance", OK: http.StatusOK, Shape: publishShape, Handle: s.publish},
		{Name: "project.configure", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "governance", OK: http.StatusOK, Shape: configureShape, Handle: s.configure},
	}
}

func (s *Service) compileForProject(tx *storage.Tx, raw json.RawMessage) (Compiled, error) {
	compiled, err := s.deps.Source.Compile(raw)
	if err != nil {
		return Compiled{}, err
	}
	exists, err := s.Project(tx, compiled.Project)
	if err == nil && !exists {
		err = contract.Refuse(contract.CodeNotFound)
	}
	return compiled, err
}

func (s *Service) plan(c *op.Call) (contract.Result, error) {
	var req publicationRequest
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	compiled, err := s.compileForProject(c.Tx, req.Export)
	if err != nil {
		return contract.Result{}, err
	}
	revision, err := s.currentRevision(c.Tx, compiled.Project)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"project": compiled.Project, "project_digest": compiled.ProjectDigest,
		"roles": compiled.RoleDigests, "expected_revision": revision}}, nil
}

func (s *Service) publish(c *op.Call) (contract.Result, error) {
	var req publicationRequest
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	compiled, err := s.compileForProject(c.Tx, req.Export)
	if err != nil {
		return contract.Result{}, err
	}
	if compiled.ProjectDigest != req.ApprovedDigest {
		return contract.Result{}, contract.Refuse(contract.CodeApprovalStale)
	}
	project := compiled.Project
	revision, err := s.currentRevision(c.Tx, project)
	if err != nil {
		return contract.Result{}, err
	}
	if revision != req.ExpectedRevision {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if revision != 0 {
		return contract.Result{}, contract.Refuse(contract.CodeUnsupported).WithData(map[string]any{"supported": []string{"first_publication"}})
	}

	const firstRevision uint64 = 1
	bucket := s.owned.In(c.Tx)
	record := policyRecord{ID: project + "/1", Project: project, ProjectDigest: compiled.ProjectDigest, Roles: compiled.RoleDigests, Policy: compiled.Policy}
	if err := bucket.PutRecord("policies", []any{project, firstRevision}, record); err != nil {
		return contract.Result{}, err
	}
	for _, role := range compiled.Roles {
		record := map[string]any{"id": project + "/" + role.Role, "project": project, "role": role}
		if err := bucket.PutRecord("roles", []any{project, role.Role}, record); err != nil {
			return contract.Result{}, err
		}
	}
	if err := bucket.PutIndex("policy_current", []any{project}, firstRevision); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"project": project, "revision": firstRevision,
		"project_digest": compiled.ProjectDigest, "roles": compiled.RoleDigests}}, nil
}

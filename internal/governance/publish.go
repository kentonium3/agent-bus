package governance

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var roleRemovedDigest = fmt.Sprintf("%x", sha256.Sum256([]byte("agent-bus: role removed")))

type publicationRequest struct {
	Export           json.RawMessage `json:"export"`
	ApprovedDigest   string          `json:"approved_digest"`
	ExpectedRevision uint64          `json:"expected_revision"`
}

type policyRecord struct {
	ID            string          `json:"id"`
	Generation    uint64          `json:"generation,omitempty"`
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
		{Name: "governance.plan", Method: http.MethodPost, Bearers: op.Operator, Policy: unkeyed, Owner: "governance", OK: http.StatusOK, Shape: planShape, Obsolete: obsoleteExport, Handle: s.plan},
		{Name: "governance.publish", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "governance", OK: http.StatusOK, Shape: publishShape, Obsolete: obsoleteExport, Handle: s.publish},
		{Name: "project.configure", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "governance", OK: http.StatusOK, Shape: configureShape, Handle: s.configure},
		{Name: "program.configure", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "governance", OK: http.StatusOK, Shape: programConfigureShape, Obsolete: obsoleteProgram, Handle: s.configureProgram},
		{Name: "governance.inspect", Method: http.MethodGet, Bearers: op.Operator | op.Session, Policy: unkeyed, Owner: "governance", OK: http.StatusOK, Shape: inspectShape, Handle: s.inspect},
		{Name: "governance.status", Method: http.MethodGet, Bearers: op.Operator | op.Session, Policy: unkeyed, Owner: "governance", OK: http.StatusOK, Shape: statusShape, Handle: s.status},
		s.limitsOp(),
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
	var previous policyRecord
	if revision != 0 {
		previous, err = s.policyAt(c.Tx, project, revision)
		if err != nil {
			return contract.Result{}, err
		}
	}

	nextRevision := revision + 1
	bucket := s.owned.In(c.Tx)
	record := policyRecord{ID: fmt.Sprintf("%s/%d", project, nextRevision), Generation: c.Tx.WriteGeneration(),
		Project: project, ProjectDigest: compiled.ProjectDigest, Roles: compiled.RoleDigests, Policy: compiled.Policy}
	if err := bucket.PutRecord("policies", []any{project, nextRevision}, record); err != nil {
		return contract.Result{}, err
	}
	roles := make(map[string]bool, len(compiled.Roles))
	for _, role := range compiled.Roles {
		roles[role.Role] = true
	}
	for _, role := range previous.Roles {
		if !roles[role.Role] {
			if err := bucket.Delete("roles", []any{project, role.Role}); err != nil {
				return contract.Result{}, err
			}
		}
	}
	for _, role := range compiled.Roles {
		record := map[string]any{"id": project + "/" + role.Role, "project": project, "role": role}
		if err := bucket.PutRecord("roles", []any{project, role.Role}, record); err != nil {
			return contract.Result{}, err
		}
	}
	if err := bucket.PutIndex("policy_current", []any{project}, nextRevision); err != nil {
		return contract.Result{}, err
	}
	if revision != 0 {
		if err := s.notifyRepublication(c, record); err != nil {
			return contract.Result{}, err
		}
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"project": project, "revision": nextRevision,
		"project_digest": compiled.ProjectDigest, "roles": compiled.RoleDigests}}, nil
}

func (s *Service) notifyRepublication(c *op.Call, record policyRecord) error {
	if s.deps.Acknowledgements == nil || s.deps.Notifier == nil {
		return errors.New("governance republication owners are not wired")
	}
	var policy policyExport
	if err := json.Unmarshal(record.Policy, &policy); err != nil {
		return err
	}
	restoreGeneration, err := c.Tx.LastRestoreGeneration()
	if err != nil {
		return err
	}
	const scope = "project"
	project := record.Project
	byScope := map[struct{ role, base string }]string{}
	digests := map[string]string{}
	digestFor := func(session, role string) (string, error) {
		if s.deps.Sessions == nil {
			return "", errors.New("governance session owner is not wired")
		}
		sessionProject, sessionRole, base, _, exists, err := s.deps.Sessions.SessionScope(c.Tx, session)
		if err != nil {
			return "", err
		}
		if !exists || sessionProject != project || sessionRole != role {
			return "", errors.New("affected session is outside the published policy scope")
		}
		key := struct{ role, base string }{role, base}
		digest, cached := byScope[key]
		if !cached {
			digest = roleRemovedDigest
			if i := slices.IndexFunc(policy.Roles, func(entry PolicyRole) bool { return entry.Role == role }); i >= 0 {
				view, err := effective(policy, policy.Roles[i], base, c.Now, record.Generation, restoreGeneration)
				if err != nil {
					return "", err
				}
				digest = view.Digest
			}
			byScope[key] = digest
		}
		digests[session] = digest
		return digest, nil
	}
	sessions, err := s.deps.Acknowledgements.MarkStale(c.Tx, project, scope, digestFor, c.Now)
	if err != nil {
		return err
	}
	for _, session := range sessions {
		if _, err := s.deps.Notifier.PublishInstructionChanged(c.Tx, project, session, scope, digests[session]); err != nil {
			return err
		}
	}
	return nil
}

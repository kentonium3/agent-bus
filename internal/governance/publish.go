package governance

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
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
		{Name: "governance.plan", Method: http.MethodPost, Bearers: op.Operator, Policy: unkeyed, Owner: "governance", OK: http.StatusOK, Shape: planShape, Handle: s.plan},
		{Name: "governance.publish", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "governance", OK: http.StatusOK, Shape: publishShape, Handle: s.publish},
		{Name: "project.configure", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "governance", OK: http.StatusOK, Shape: configureShape, Handle: s.configure},
		{Name: "program.configure", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "governance", OK: http.StatusOK, Shape: programConfigureShape, Handle: s.configureProgram},
		{Name: "governance.inspect", Method: http.MethodGet, Bearers: op.Operator | op.Session, Policy: unkeyed, Owner: "governance", OK: http.StatusOK, Shape: inspectShape, Handle: s.inspect},
		{Name: "governance.status", Method: http.MethodGet, Bearers: op.Operator | op.Session, Policy: unkeyed, Owner: "governance", OK: http.StatusOK, Shape: statusShape, Handle: s.status},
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
	previous, previousPolicy, _, err := s.currentPolicy(c.Tx, project)
	if err != nil {
		return contract.Result{}, err
	}

	nextRevision := revision + 1
	bucket := s.owned.In(c.Tx)
	record := policyRecord{ID: fmt.Sprintf("%s/%d", project, nextRevision), Project: project, ProjectDigest: compiled.ProjectDigest, Roles: compiled.RoleDigests, Policy: compiled.Policy}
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
		if err := s.notifyRepublication(c, project, previous, previousPolicy); err != nil {
			return contract.Result{}, err
		}
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"project": project, "revision": nextRevision,
		"project_digest": compiled.ProjectDigest, "roles": compiled.RoleDigests}}, nil
}

type republicationAcknowledgements interface {
	MarkStaleWithOutgoing(tx *storage.Tx, project, scope string, digestFor func(session, role string) (outgoing, incoming string, err error), at time.Time) ([]string, error)
}

func (s *Service) notifyRepublication(c *op.Call, project string, previous policyRecord, previousPolicy policyExport) error {
	acknowledgements, ok := s.deps.Acknowledgements.(republicationAcknowledgements)
	if !ok || s.deps.Notifier == nil {
		return errors.New("governance republication owners are not wired")
	}
	restoreGeneration, err := c.Tx.LastRestoreGeneration()
	if err != nil {
		return err
	}
	const scope = "project"
	digests := map[string]string{}
	digestFor := func(session, role string) (outgoing, incoming string, err error) {
		if s.deps.Sessions == nil {
			return "", "", errors.New("governance session owner is not wired")
		}
		sessionProject, sessionRole, base, exists, err := s.deps.Sessions.SessionScope(c.Tx, session)
		if err != nil {
			return "", "", err
		}
		if !exists || sessionProject != project || sessionRole != role {
			return "", "", errors.New("affected session is outside the published policy scope")
		}
		outgoing = roleRemovedDigest
		if i := slices.IndexFunc(previousPolicy.Roles, func(entry core.RoleEntry) bool { return entry.Role == role }); i >= 0 {
			view, err := effective(previousPolicy, previousPolicy.Roles[i], base, c.Now, previous.Generation, restoreGeneration)
			if err != nil {
				return "", "", err
			}
			outgoing = view.Digest
		}
		view, hasRole, err := s.EffectivePolicy(c.Tx, project, role, base, c.Now)
		if err != nil {
			return "", "", err
		}
		incoming = view.Digest
		if !hasRole {
			incoming = roleRemovedDigest
		}
		digests[session] = incoming
		return outgoing, incoming, nil
	}
	sessions, err := acknowledgements.MarkStaleWithOutgoing(c.Tx, project, scope, digestFor, c.Now)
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

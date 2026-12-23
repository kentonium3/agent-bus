package governance

import (
	"errors"
	"strings"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/governance/admission"
)

func (s *Service) readScope(c *op.Call) (project, role, base, conversation string, err error) {
	project, role = c.Query["project"], c.Query["role"]
	if c.Principal.Kind == op.Operator {
		if project == "" {
			err = invalid("/project", "missing")
		}
		return project, role, "", "", err
	}
	if s.deps.Sessions == nil {
		return "", "", "", "", errors.New("governance session owner is not wired")
	}
	ownProject, ownRole, base, conversation, exists, err := s.deps.Sessions.SessionScope(c.Tx, c.Principal.SessionID)
	if err != nil {
		return "", "", "", "", err
	}
	if !exists || project != "" && project != ownProject || role != "" && role != ownRole {
		return "", "", "", "", contract.Refuse(contract.CodeNotMember)
	}
	return ownProject, ownRole, base, conversation, nil
}

func (s *Service) inspect(c *op.Call) (contract.Result, error) {
	selectedBase, hasBase := c.Query["base"]
	if hasBase && c.Principal.Kind != op.Operator {
		return contract.Result{}, invalid("/base", "not_allowed")
	}
	project, role, base, conversation, err := s.readScope(c)
	if err != nil {
		return contract.Result{}, err
	}
	if role == "" {
		return contract.Result{}, invalid("/role", "missing")
	}
	if hasBase {
		if s.deps.Bases == nil {
			return contract.Result{}, errors.New("governance base lookup is not wired")
		}
		exists, err := s.deps.Bases.BaseExists(c.Tx, selectedBase)
		if err != nil {
			return contract.Result{}, err
		}
		if !exists {
			return contract.Result{}, contract.Refuse(contract.CodeNotFound)
		}
		base = selectedBase
	}
	view, exists, err := s.EffectivePolicy(c.Tx, project, role, base, c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	scope, digest, directives := "project", view.Digest, []string{view.Role.Instructions}
	if programID, selected := strings.CutPrefix(c.Query["scope"], "program:"); selected {
		program, exists, err := s.Program(c.Tx, programID)
		if err != nil {
			return contract.Result{}, err
		}
		if !exists {
			return contract.Result{}, contract.Refuse(contract.CodeNotFound)
		}
		if !admission.Admits(program.Projects, program.RoleFilter, project, role) {
			return contract.Result{}, contract.Refuse(contract.CodeNotMember)
		}
		scope, digest, directives = c.Query["scope"], program.Digest, program.Directives
	}
	data := map[string]any{
		"project": project, "role": role, "scope": scope, "digest": digest,
		"directives": directives, "grants": append([]string{}, view.Role.Grants...),
	}
	// Repo pointers are a project fact, served beside the instructions and
	// outside every acknowledgement digest (AD-11).
	if len(view.Repos) != 0 {
		data["repos"] = view.Repos
	}
	if c.Principal.Kind == op.Session {
		data["acknowledge_command"] = "agent-bus governance acknowledge --conversation " + conversation + " --scope " + scope + " --digest " + digest
	}
	return contract.Result{Code: contract.CodeOK, Scope: &contract.Scope{Project: project, Session: c.Principal.SessionID}, Data: data}, nil
}

func (s *Service) status(c *op.Call) (contract.Result, error) {
	project, _, _, _, err := s.readScope(c)
	if err != nil {
		return contract.Result{}, err
	}
	revision, err := s.currentRevision(c.Tx, project)
	if err != nil {
		return contract.Result{}, err
	}
	if revision == 0 {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	record, _, _, err := s.currentPolicy(c.Tx, project)
	if err != nil {
		return contract.Result{}, err
	}
	if s.deps.Sessions == nil {
		return contract.Result{}, errors.New("governance session owner is not wired")
	}
	standing, err := s.deps.Sessions.Standing(c.Tx, project)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Scope: &contract.Scope{Project: project}, Data: map[string]any{
		"project": project, "revision": revision, "project_digest": record.ProjectDigest, "sessions": append([]SessionStanding{}, standing...),
	}}, nil
}

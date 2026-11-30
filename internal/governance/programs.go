package governance

import (
	"encoding/json"
	"errors"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) Program(tx *storage.Tx, id string) (ProgramView, bool, error) {
	var view ProgramView
	raw, exists, err := s.owned.In(tx).Get("programs", []any{id})
	if err != nil || !exists {
		return view, false, err
	}
	err = json.Unmarshal(raw, &view)
	return view, err == nil, err
}

func (s *Service) configureProgram(c *op.Call) (contract.Result, error) {
	var req struct {
		Program    string   `json:"program"`
		Projects   []string `json:"projects"`
		Directives []string `json:"directives"`
	}
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	slices.Sort(req.Projects)
	for _, project := range req.Projects {
		exists, err := s.Project(c.Tx, project)
		if err != nil {
			return contract.Result{}, err
		}
		if !exists {
			return contract.Result{}, contract.Refuse(contract.CodeNotFound)
		}
	}
	digest, err := digestOf(req)
	if err != nil {
		return contract.Result{}, err
	}
	previous, exists, err := s.Program(c.Tx, req.Program)
	if err != nil {
		return contract.Result{}, err
	}
	if exists && previous.Digest == digest {
		return contract.Result{Code: contract.CodeUnchanged, Data: map[string]any{"program": previous}}, nil
	}
	next := ProgramView{ID: req.Program, Projects: req.Projects, Directives: req.Directives, Digest: digest, Revision: previous.Revision + 1}
	if err := s.owned.In(c.Tx).PutRecord("programs", []any{req.Program}, next); err != nil {
		return contract.Result{}, err
	}
	if exists {
		if err := s.markProgramStale(c, previous, next); err != nil {
			return contract.Result{}, err
		}
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"program": next}}, nil
}

func (s *Service) markProgramStale(c *op.Call, previous, next ProgramView) error {
	if s.deps.Acknowledgements == nil {
		return errors.New("governance acknowledgement owner is not wired")
	}
	scope := "program:" + next.ID
	projects := slices.Concat(previous.Projects, next.Projects)
	slices.Sort(projects)
	for _, project := range slices.Compact(projects) {
		digests := map[string]string{}
		if _, included := slices.BinarySearch(next.Projects, project); included {
			policy, _, err := s.Current(c.Tx, project)
			if err != nil {
				return err
			}
			for role := range policy.RoleDigests {
				digests[role] = next.Digest
			}
		}
		digestFor := func(_ string, role string) (string, error) { return digests[role], nil }
		if _, err := s.deps.Acknowledgements.MarkStale(c.Tx, project, scope, digestFor, c.Now); err != nil {
			return err
		}
	}
	return nil
}

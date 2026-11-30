package governance

import (
	"encoding/json"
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
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"program": next}}, nil
}

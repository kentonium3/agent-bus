package governance

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance/admission"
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
		Program    string              `json:"program"`
		Projects   []string            `json:"projects"`
		Directives []string            `json:"directives"`
		RoleFilter []RoleFilterEntry   `json:"role_filter,omitempty"`
		Floors     *core.ProgramFloors `json:"floors,omitempty"`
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
	if len(req.RoleFilter) == 0 {
		req.RoleFilter = nil
	}
	slices.SortFunc(req.RoleFilter, func(a, b RoleFilterEntry) int { return cmp.Compare(a.Project, b.Project) })
	for _, entry := range req.RoleFilter {
		slices.Sort(entry.Roles)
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
	next := ProgramView{ID: req.Program, Projects: req.Projects, Directives: req.Directives, Digest: digest, Revision: previous.Revision + 1, RoleFilter: req.RoleFilter, Floors: req.Floors}
	if err := s.owned.In(c.Tx).PutRecord("programs", []any{req.Program}, next); err != nil {
		return contract.Result{}, err
	}
	if exists && s.deps.ProgramStanding != nil && s.deps.Notifier != nil {
		if err := s.notifyProgramChange(c, next); err != nil {
			return contract.Result{}, err
		}
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"program": next}}, nil
}

// ProgramFloors returns the highest floor of each kind over the programs that
// contain project, or 0 when none sets it. Manager applies the floor (P3).
func (s *Service) ProgramFloors(tx *storage.Tx, project string) (unresponsiveWindows, leadAbsentSeconds int, err error) {
	err = s.owned.In(tx).Scan("programs", nil, func(_ []any, raw []byte) error {
		var view ProgramView
		if err := json.Unmarshal(raw, &view); err != nil || view.Floors == nil || !slices.Contains(view.Projects, project) {
			return err
		}
		unresponsiveWindows = max(unresponsiveWindows, view.Floors.UnresponsiveWindows)
		leadAbsentSeconds = max(leadAbsentSeconds, view.Floors.LeadAbsentSeconds)
		return nil
	})
	return unresponsiveWindows, leadAbsentSeconds, err
}

func (s *Service) notifyProgramChange(c *op.Call, program ProgramView) error {
	holders, err := s.deps.ProgramStanding.ProgramHolders(c.Tx, program.ID)
	if err != nil {
		return err
	}
	slices.SortFunc(holders, func(a, b ProgramHolder) int { return cmp.Compare(a.Session, b.Session) })
	for _, holder := range holders {
		if holder.Digest == program.Digest || !admission.Admits(program.Projects, program.RoleFilter, holder.Project, holder.Role) {
			continue
		}
		deadline, err := contract.ParseTime(holder.LeaseDeadline)
		if err != nil {
			return err
		}
		if !deadline.After(c.Now) {
			continue
		}
		current, err := s.deps.ProgramStanding.Current(c.Tx, holder.Session)
		if err != nil {
			return err
		}
		if current {
			if _, err := s.deps.Notifier.PublishInstructionChanged(c.Tx, holder.Project, holder.Session, "program:"+program.ID, program.Digest); err != nil {
				return err
			}
		}
	}
	return nil
}

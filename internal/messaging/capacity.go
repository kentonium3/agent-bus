package messaging

import (
	"cmp"
	"encoding/json"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Capacity proposals are advisory: they write only messaging/capacity, never
// governance, policy or roster state. One live proposal per (project, role,
// proposer); a new one replaces it with a new ID.
var (
	capacityRequestShape = versioned(contract.RequiredMember("role", slugShape),
		contract.RequiredMember("proposed_capacity", &contract.Shape{Kind: contract.Integer, HasMin: true, HasMax: true, Max: 64}),
		contract.RequiredMember("reason", boundedText(1, 2000)))
	capacityReadShape = object()
)

type capacityRecord struct {
	storage.RecordMeta
	Project          string `json:"project"`
	Role             string `json:"role"`
	Proposer         string `json:"proposer"`
	ProposedCapacity int    `json:"proposed_capacity"`
	Reason           string `json:"reason"`
	At               string `json:"at"`
}

func (r capacityRecord) view() data {
	return data{"id": r.ID, "role": r.Role, "proposer": r.Proposer,
		"proposed_capacity": r.ProposedCapacity, "reason": r.Reason, "at": r.At}
}

func (s *Service) capacityOps() []op.Op {
	return []op.Op{
		{Name: "capacity.request", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, Grant: "send", OK: 200,
			Shape: capacityRequestShape, Handle: s.requestCapacity, Project: s.staleWarning},
		{Name: "capacity.read", Method: "GET", Bearers: op.Session, Owner: "messaging", Policy: readPolicy, OK: 200,
			Shape: capacityReadShape, Handle: s.readCapacity},
	}
}

func (s *Service) requestCapacity(c *op.Call) (contract.Result, error) {
	var request struct {
		Role             string
		ProposedCapacity int `json:"proposed_capacity"`
		Reason           string
	}
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	if _, found, err := s.deps.Policy.Role(c.Tx, caller.Project, request.Role); err != nil || !found {
		if err == nil {
			err = contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/role", "reason": "format"})
		}
		return contract.Result{}, err
	}
	id, err := contract.NewID('m')
	if err != nil {
		return contract.Result{}, err
	}
	defer c.Tx.Change(c.Tx.CurrentChange())
	c.Tx.Change(storage.Change{By: "command", Name: "capacity.request", Actor: &caller.ID})
	r := capacityRecord{Project: caller.Project, Role: request.Role, Proposer: caller.ID,
		ProposedCapacity: request.ProposedCapacity, Reason: request.Reason, At: contract.FormatTime(c.Now)}
	r.ID = "cp-" + id[2:]
	if err := s.owned.In(c.Tx).PutRecord("capacity", []any{r.Project, r.Role, r.Proposer}, r); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: data{"proposal": r.view()}}, nil
}

// staleWarning adds the D99 reminder to a successful capacity.request, fresh or
// replayed. Capacity follows D97 (agent-bus#250): a stale acknowledgement
// warns and never refuses. The pipeline adds the same warning to capacity.read.
func (s *Service) staleWarning(c *op.Call, result contract.Result) (contract.Result, error) {
	stale, err := s.deps.AcknowledgementStale(c.Tx, c.Principal.SessionID)
	for _, command := range stale {
		result.Warnings = append(result.Warnings, contract.Warning{Code: contract.WarnAcknowledgementStale, Command: command})
	}
	return result, err
}

func (s *Service) readCapacity(c *op.Call) (contract.Result, error) {
	caller, err := s.caller(c)
	if err != nil {
		return contract.Result{}, err
	}
	var records []capacityRecord
	err = s.owned.In(c.Tx).Scan("capacity", []any{caller.Project}, func(_ []any, raw []byte) error {
		var r capacityRecord
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		records = append(records, r)
		return nil
	})
	if err != nil {
		return contract.Result{}, err
	}
	slices.SortStableFunc(records, func(a, b capacityRecord) int {
		return cmp.Or(cmp.Compare(a.Role, b.Role), cmp.Compare(a.At, b.At))
	})
	proposals := make([]data, 0, len(records))
	for _, r := range records {
		proposals = append(proposals, r.view())
	}
	roles, err := s.deps.Policy.ProjectRoles(c.Tx, caller.Project)
	if err != nil {
		return contract.Result{}, err
	}
	effective := make([]data, 0, len(roles))
	for _, role := range roles {
		effective = append(effective, data{"role": role.Role, "capacity": role.Capacity})
	}
	return contract.Result{Code: contract.CodeOK, Data: data{"proposals": proposals, "effective": effective},
		Scope: &contract.Scope{Project: caller.Project, Session: caller.ID}}, nil
}

package status

import (
	"cmp"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

var wakeStatusShape = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
	{Name: "project", Shape: contract.PatternedString(`^[a-z][a-z0-9-]{0,47}$`)},
	{Name: "session", Shape: sessionID},
	{Name: "include_departed", Shape: enum("true", "false")},
}}

func (s *Service) wakeStatusOp() op.Op {
	return op.Op{Name: "wake.status", Method: http.MethodGet, Bearers: op.Session | op.Operator, Owner: "status",
		OK: http.StatusOK, Shape: wakeStatusShape, Handle: s.wakeStatus,
		Policy: func(_ json.RawMessage, p op.Principal) op.Policy {
			policy := op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
			if p.Kind == op.Session {
				policy.Renew = op.RenewOnSuccess
			}
			return policy
		},
	}
}

func (s *Service) wakeSelection(c *op.Call) (string, []core.WakeSession, error) {
	project, id := c.Query["project"], c.Query["session"]
	caller := c.Principal.SessionID
	var own core.WakeSession
	if c.Principal.Kind == op.Session {
		session, found, err := s.deps.Wake(c.Tx, caller)
		if err != nil {
			return "", nil, err
		}
		if !found {
			return "", nil, contract.Refuse(contract.CodeNotMember)
		}
		own = session
		if id == caller || id == "" && project == "" {
			if project != "" && project != own.Project {
				return "", nil, contract.Refuse(contract.CodeNotMember)
			}
			return own.Project, []core.WakeSession{own}, nil
		}
	}
	var target core.WakeSession
	if id != "" {
		session, found, err := s.deps.Wake(c.Tx, id)
		if err != nil {
			return "", nil, err
		}
		if !found || project != "" && project != session.Project ||
			c.Principal.Kind == op.Session && session.Project != own.Project {
			return "", nil, contract.Refuse(contract.CodeNotFound)
		}
		target, project = session, session.Project
	}
	if c.Principal.Kind == op.Session {
		if project != own.Project {
			return "", nil, contract.Refuse(contract.CodeNotMember)
		}
		lead, err := s.deps.CurrentLead(c.Tx, caller, project, c.Now)
		if err != nil {
			return "", nil, err
		}
		if !lead {
			return "", nil, contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "lead"})
		}
	}
	if id != "" {
		return project, []core.WakeSession{target}, nil
	}
	if project == "" {
		return "", nil, contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]string{"pointer": "/project", "reason": "missing"})
	}
	found, err := s.deps.ProjectExists(c.Tx, project)
	if err != nil {
		return "", nil, err
	}
	if !found {
		return "", nil, contract.Refuse(contract.CodeNotFound)
	}
	sessions, err := s.deps.WakeProject(c.Tx, project)
	return project, sessions, err
}

type wakeStatusItem struct {
	core.WakeSession
	Readiness      *core.ReadinessView `json:"readiness"`
	LastNotifiedAt *string             `json:"last_notified_at"`
}

func (s *Service) wakeStatus(c *op.Call) (contract.Result, error) {
	project, sessions, err := s.wakeSelection(c)
	if err != nil {
		return contract.Result{}, err
	}
	slices.SortFunc(sessions, func(a, b core.WakeSession) int {
		return cmp.Or(cmp.Compare(a.Role, b.Role), cmp.Compare(a.Session, b.Session))
	})
	items := make([]wakeStatusItem, 0, len(sessions))
	for _, session := range sessions {
		if c.Query["include_departed"] != "true" && (session.State == "left" || session.State == "retired") {
			continue
		}
		item := wakeStatusItem{WakeSession: session}
		readiness, err := s.Readiness(c.Tx, session.Session, c.Now)
		if err != nil {
			return contract.Result{}, err
		}
		if readiness.Value != nil {
			item.Readiness = &readiness
		}
		notified, err := s.LastNotified(c.Tx, session.Session)
		if err != nil {
			return contract.Result{}, err
		}
		if notified != nil {
			at := contract.FormatTime(*notified)
			item.LastNotifiedAt = &at
		}
		items = append(items, item)
	}
	return contract.Result{Code: contract.CodeOK, Scope: &contract.Scope{Project: project},
		Data: map[string]any{"sessions": items}}, nil
}

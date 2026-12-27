package membership

import (
	"cmp"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

const (
	reasonLeadTaken   = "lead_taken"
	reasonRoleFull    = "role_full"
	reasonNameTooLong = "name_too_long"
)

// joinPair is one published role in the join.choices answer (D134). Reason is
// set exactly when the role is not accepting.
type joinPair struct {
	Project   string `json:"project"`
	Role      string `json:"role"`
	Accepting bool   `json:"accepting"`
	Reason    string `json:"reason,omitempty"`
}

// joinChoicesOp is the read the operator's join form is built from. It takes
// the credential session.join takes and writes nothing (C-006).
func (s *Service) joinChoicesOp() op.Op {
	return op.Op{Name: "join.choices", Method: "GET", Bearers: op.Base | op.Session, Owner: "membership",
		OK: 200, PureRead: true, Shape: object(), Handle: s.joinChoices}
}

// joinChoices lists every role the join menu would list, from the same policy
// read, with the answer admission would give: the one count, so a reserved
// place and a role held at 1 by its commitments count (R2-new2). Projects keep
// the policy read's order, and in each project lead comes first (D1).
//
// A pair that is not accepting says why, the first that applies (D135): the
// project is full, then the role is, then the asking agent's name would not
// fit a seat id. The last is this agent's alone; the join menu does not list it.
func (s *Service) joinChoices(c *op.Call) (contract.Result, error) {
	roles, err := s.deps.Policies.Roles(c.Tx)
	if err != nil {
		return contract.Result{}, err
	}
	projectOrder := make(map[string]int)
	for i, role := range roles {
		if _, seen := projectOrder[role.Project]; !seen {
			projectOrder[role.Project] = i
		}
	}
	roles = slices.Clone(roles)
	slices.SortStableFunc(roles, func(a, b core.ProjectRole) int {
		if a.Project != b.Project {
			return cmp.Compare(projectOrder[a.Project], projectOrder[b.Project])
		}
		return leadLast(a) - leadLast(b)
	})
	occupied, err := s.occupancies(c.Tx, "", c.Tx.Now())
	if err != nil {
		return contract.Result{}, err
	}
	agent, _, err := loadMembershipRecord[agentRecord](s, c.Tx, "agents", c.Principal.AgentID)
	if err != nil {
		return contract.Result{}, err
	}
	pairs := make([]joinPair, 0, len(roles))
	for _, role := range roles {
		room, err := s.roomIn(c.Tx, occupied, core.IntentScope{Project: role.Project, Role: role.Role}, role.Limit)
		if err != nil {
			return contract.Result{}, err
		}
		pair := joinPair{Project: role.Project, Role: role.Role, Accepting: room.open()}
		switch {
		case room.projectFull():
			pair.Reason = reasonProjectFull
		case !pair.Accepting && leadLast(role) == 0:
			pair.Reason = reasonLeadTaken
		case !pair.Accepting:
			pair.Reason = reasonRoleFull
		default:
			if _, _, err := s.nextName(c.Tx, agent.Machine, role.Project, role.Role); nameTooLong(err) {
				pair.Accepting, pair.Reason = false, reasonNameTooLong
			} else if err != nil {
				return contract.Result{}, err
			}
		}
		pairs = append(pairs, pair)
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"pairs": pairs}}, nil
}

// leadLast is 0 for the lead role and 1 for any other.
func leadLast(role core.ProjectRole) int {
	if isLeadRole(role.Role) {
		return 0
	}
	return 1
}

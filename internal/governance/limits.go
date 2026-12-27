package governance

import (
	"encoding/json"
	"net/http"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// limitsOp is the operator's read of every project's seat maximum and role
// limits. It is a pure read with no write surface: the values change only in
// the admin settings file, which the controller reads at start.
func (s *Service) limitsOp() op.Op {
	return op.Op{Name: "project.limits", Method: http.MethodGet, Bearers: op.Operator, Owner: "governance", OK: http.StatusOK, PureRead: true,
		Policy: func(json.RawMessage, op.Principal) op.Policy {
			return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
		},
		Shape: object(false), Handle: s.limits}
}

type limitValue struct {
	Value  *int   `json:"value"` // null: no limit
	Source string `json:"source"`
}

type roleLimit struct {
	Role   string `json:"role"`
	Limit  int    `json:"limit"`
	Source string `json:"source"`
}

type projectLimits struct {
	Project     string      `json:"project"`
	SeatMaximum limitValue  `json:"seat_maximum"`
	Roles       []roleLimit `json:"roles"`
}

// limits lists the known projects in store order, each with its roles in
// policy order. A project with no policy has no roles. A project or role that
// only the settings file names is left out: the settings check reports it.
// Known limit: the values are the configured ones, so a role that active
// commitments hold at one still shows its configured limit.
func (s *Service) limits(c *op.Call) (contract.Result, error) {
	projects := []projectLimits{}
	err := s.owned.In(c.Tx).Scan("projects", nil, func(key []any, _ []byte) error {
		entry := projectLimits{Project: key[0].(string), Roles: []roleLimit{}}
		maximum, set := s.deps.Settings.SeatMaximum(entry.Project)
		if entry.SeatMaximum.Source = maximum.Source; set {
			entry.SeatMaximum.Value = &maximum.Value
		}
		roles, err := s.ProjectRoles(c.Tx, entry.Project)
		for _, role := range roles {
			limit := s.deps.Settings.RoleLimit(entry.Project, role.Role)
			entry.Roles = append(entry.Roles, roleLimit{role.Role, limit.Value, limit.Source})
		}
		projects = append(projects, entry)
		return err
	})
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"projects": projects}}, err
}

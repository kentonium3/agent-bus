package status

import (
	"encoding/json"
	"net/http"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

// wakeSelfOp serves a session its own presence and wake readiness for the
// status line (agent-bus#223). It is a pure read: it renews no lease and
// changes no session record, so a seat whose status line keeps polling still
// lapses on schedule. It takes no selector; the bearer is the only subject.
func (s *Service) wakeSelfOp() op.Op {
	return op.Op{Name: "wake.self", Method: http.MethodGet, Bearers: op.Session, Owner: "status",
		OK: http.StatusOK, PureRead: true, Shape: &contract.Shape{Kind: contract.ObjectKind}, Handle: s.wakeSelf,
		Policy: func(json.RawMessage, op.Principal) op.Policy {
			return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
		},
	}
}

func (s *Service) wakeSelf(c *op.Call) (contract.Result, error) {
	own, found, err := s.deps.Wake(c.Tx, c.Principal.SessionID)
	if err != nil {
		return contract.Result{}, err
	}
	if !found {
		return contract.Result{}, contract.Refuse(contract.CodeNotMember)
	}
	readiness, err := s.Readiness(c.Tx, own.Session, c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	data := struct {
		Presence  string              `json:"presence"`
		Readiness *core.ReadinessView `json:"readiness"`
	}{Presence: own.Presence}
	if readiness.Value != nil {
		data.Readiness = &readiness
	}
	return contract.Result{Code: contract.CodeOK, Scope: &contract.Scope{Project: own.Project}, Data: data}, nil
}

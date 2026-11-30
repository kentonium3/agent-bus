package status

import (
	"net/http"
	"regexp"
	"strconv"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

const StatusOperation = "controller.status"

var statusQuery = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
	{Name: "family", Shape: &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^[a-z][a-z_]{0,47}/[a-z][a-z_]{0,47}$`)}},
	{Name: "after", Shape: &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}(/[a-z0-9][a-z0-9_.-]{0,63}){0,3}$`)}},
	{Name: "limit", Shape: &contract.Shape{Kind: contract.Integer, Min: 1, Max: 100, HasMin: true, HasMax: true}},
}, Check: func(obj *contract.Object) *contract.Refusal {
	if !obj.Has("family") && (obj.Has("after") || obj.Has("limit")) {
		return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]string{"pointer": "/family", "reason": "missing"})
	}
	return nil
}}

func (s *Service) StatusOp() op.Op {
	return op.Op{Name: StatusOperation, Method: http.MethodGet, Bearers: op.Operator, OK: http.StatusOK, Shape: statusQuery,
		Handle: func(c *op.Call) (contract.Result, error) {
			limit, _ := strconv.Atoi(c.Query["limit"])
			data, err := s.Status(c.Tx, c.Now, StatusQuery{Family: c.Query["family"], After: c.Query["after"], Limit: limit})
			return contract.Result{Code: contract.CodeOK, Data: data}, err
		}}
}

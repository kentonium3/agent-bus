package api

import (
	"net/http"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func healthOps() []op.Op {
	shape := &contract.Shape{Kind: contract.ObjectKind}
	return []op.Op{
		{Name: "health.live", Method: http.MethodGet, OK: http.StatusOK, Shape: shape,
			Handle: func(*op.Call) (contract.Result, error) {
				return contract.Result{Code: contract.CodeOK, Data: map[string]string{"process": "live"}}, nil
			}},
		{Name: "health.ready", Method: http.MethodGet, OK: http.StatusOK, Shape: shape,
			Handle: func(call *op.Call) (contract.Result, error) {
				return contract.Result{Code: contract.CodeOK, Data: struct {
					Store      string `json:"store"`
					Generation uint64 `json:"generation"`
				}{Store: "ready", Generation: call.Tx.Generation()}}, nil
			}},
	}
}

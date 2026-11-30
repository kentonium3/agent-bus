package api

import (
	"bytes"
	"net/http"
	"regexp"
	"strconv"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/status"
)

const statusOperation = "controller.status"

var statusQuery = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
	{Name: "family", Shape: &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^[a-z][a-z_]{0,47}/[a-z][a-z_]{0,47}$`)}},
	{Name: "after", Shape: &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}(/[a-z0-9][a-z0-9_.-]{0,63}){0,3}$`)}},
	{Name: "limit", Shape: &contract.Shape{Kind: contract.Integer, Min: 1, Max: 100, HasMin: true, HasMax: true}},
}, Check: func(obj *contract.Object) *contract.Refusal {
	if !obj.Has("family") && (obj.Has("after") || obj.Has("limit")) {
		return invalid("pointer", "/family", "not_allowed")
	}
	return nil
}}

func statusOp(service *status.Service) op.Op {
	return op.Op{Name: statusOperation, Method: http.MethodGet, Bearers: op.Operator, OK: http.StatusOK, Shape: statusQuery,
		Handle: func(c *op.Call) (contract.Result, error) {
			limit, _ := strconv.Atoi(c.Query["limit"])
			data, err := service.Status(c.Tx, c.Now, status.StatusQuery{Family: c.Query["family"], After: c.Query["after"], Limit: limit})
			return contract.Result{Code: contract.CodeOK, Data: data}, err
		}}
}

func writePage(w http.ResponseWriter, data any) error {
	var page bytes.Buffer
	if err := status.RenderPage(&page, data.(status.StatusData)); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(page.Bytes())
	return nil
}

package api

import (
	"mime"
	"net/http"
	"strings"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func routes(ops []op.Op) map[string]op.Op {
	table := make(map[string]op.Op)
	for _, operation := range ops {
		noun, verb, ok := strings.Cut(operation.Name, ".")
		path := "/v1/" + noun + "/" + strings.ReplaceAll(verb, "_", "-")
		if !ok || noun == "" || verb == "" || operation.Method == "" || operation.Shape == nil || (operation.Handle == nil) == (operation.Outside == nil) {
			panic("invalid HTTP operation descriptor")
		}
		if operation.Outside != nil && (operation.Bearers != op.Operator || operation.Scope != nil ||
			operation.Wait != nil || (operation.Policy != nil && operation.Policy(nil, op.Principal{Kind: op.Operator}) != noRetry)) {
			panic("invalid outside operation descriptor")
		}
		if _, exists := table[path]; exists {
			panic("duplicate HTTP route")
		}
		table[path] = operation
	}
	return table
}

func checkTransport(r *http.Request, operation op.Op) *contract.Refusal {
	if r.Method != operation.Method {
		refusal := contract.Refuse(contract.CodeMethodNotAllowed)
		refusal.Header.Set("Allow", operation.Method)
		return refusal
	}
	if r.Method == http.MethodPost {
		media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		charset, specified := params["charset"]
		if err != nil || media != "application/json" || specified && !strings.EqualFold(charset, "utf-8") {
			return invalid("header", "Content-Type", "content_type")
		}
	}
	return nil
}

func invalid(field, value, reason string) *contract.Refusal {
	return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]string{field: value, "reason": reason})
}

package api

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var retryKeySyntax = regexp.MustCompile(`^[A-Za-z0-9_-]{16,128}$`)

func checkRetryHeader(rule op.HeaderRule, values []string) (string, error) {
	const name = "Idempotency-Key"
	if rule == op.HeaderForbidden {
		if len(values) != 0 {
			return "", invalid("header", name, "not_allowed")
		}
		return "", nil
	}
	if len(values) == 0 {
		return "", invalid("header", name, "missing")
	}
	if len(values) != 1 || !retryKeySyntax.MatchString(values[0]) {
		return "", invalid("header", name, "format")
	}
	return values[0], nil
}

type retryIntent struct {
	scope       []any
	key, digest string
}

func findRetry(operation op.Op, call *op.Call, source op.KeySource, key string) (retryIntent, *storage.Reservation, error) {
	retry := retryIntent{key: key}
	if source == op.KeyFromObservationID {
		var body struct {
			ObservationID string `json:"observation_id"`
		}
		if err := json.Unmarshal(call.Body, &body); err != nil {
			return retry, nil, err
		}
		retry.key = body.ObservationID
	}
	var err error
	retry.scope, err = retryScope(operation, call)
	if err != nil {
		return retry, nil, err
	}
	if retry.scope == nil {
		return retry, nil, errors.New("operation returned no retry scope")
	}
	body := call.Body
	if len(call.Query) != 0 {
		body, err = contract.Canonical(map[string]any{"body": call.Body, "query": call.Query})
		if err != nil {
			return retry, nil, err
		}
	}
	retry.digest, err = contract.IntentSHA256(operation.Name, body)
	if err != nil {
		return retry, nil, err
	}
	saved, _, err := call.Tx.Reservation(retry.scope, retry.key)
	if err == nil && saved != nil && (saved.Operation != operation.Name || saved.IntentSHA256 != retry.digest) {
		err = contract.Refuse(contract.CodeRetryKeyReused)
	}
	return retry, saved, err
}

func retryScope(operation op.Op, call *op.Call) ([]any, error) {
	if operation.Scope != nil {
		return operation.Scope(call)
	}
	p := call.Principal
	switch {
	case p.Kind == op.Session && operation.Name != "session.join":
		return []any{"session", p.SessionID}, nil
	case p.Kind == op.Operator:
		return []any{"operator", p.CredentialID}, nil
	case p.Kind == op.Registration:
		return []any{"registration", p.CredentialID}, nil
	default:
		return nil, errors.New("operation requires a retry scope")
	}
}

func (h *handler) replay(operation op.Op, call *op.Call, retry retryIntent, saved *storage.Reservation) (contract.Result, int, error) {
	var result contract.Result
	switch operation.Name {
	case "message.send", "message.reply", "work.assign", "work.begin", "work.finish":
		current, grants, err := h.app.Membership.EffectiveStanding(call.Tx, call.Principal.SessionID)
		if err != nil {
			return result, 0, err
		}
		if !slices.Contains(grants, operation.Grant) {
			return result, 0, forbidden(operation.Grant)
		}
		if !current {
			return result, 0, contract.Refuse(contract.CodeAcknowledgementRequired)
		}
	}
	if err := checkGrant(operation, call.Principal); err != nil {
		return result, 0, err
	}
	result = contract.Result{Code: contract.Code(saved.Result.Code), Data: saved.Result.Data}
	call.Pending = saved.State == storage.ReceiptPending
	if operation.Warnings != nil {
		result.Warnings = operation.Warnings(call.Body, saved.Result.Data)
	}
	if operation.Replay != nil {
		var err error
		result, err = operation.Replay(call, result)
		if err != nil {
			return result, 0, err
		}
	}
	result.Replayed = true
	return result, saved.Result.HTTPStatus, call.Tx.Replay(retry.scope, retry.key)
}

func (retry retryIntent) reserve(operation op.Op, tx *storage.Tx, result *contract.Result, status int, pending bool) error {
	data, err := contract.Canonical(result.Data)
	if err != nil {
		return err
	}
	result.Data = json.RawMessage(data)
	reserve := tx.Reserve
	if pending {
		reserve = tx.ReservePending
	}
	return reserve(retry.scope, retry.key, storage.Reservation{
		Operation: operation.Name, IntentSHA256: retry.digest, Owner: operation.Owner,
		Result: storage.ReservedResult{
			Status: contract.Status(result.Code), Code: string(result.Code), HTTPStatus: status, Data: data,
		},
	})
}

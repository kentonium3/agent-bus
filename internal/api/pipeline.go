package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type reply struct {
	status    int
	result    contract.Result
	body      []byte
	pollUntil time.Time
}

func (h *handler) snapshot(ctx context.Context, operation op.Op, input requestInput, scanning bool) (reply, error) {
	var out reply
	var outside *op.Call
	get := operation.Method == http.MethodGet
	finish := func(result contract.Result, status int) {
		if get && operation.Outside == nil && operation.Name != statusOperation {
			var scope contract.Scope
			if result.Scope != nil {
				scope = *result.Scope
			}
			if scope.Origin == "" {
				scope.Origin = h.origin
			}
			result.Scope = &scope
		} else {
			result.Scope = nil
		}
		out.status, out.result, out.body = status, result, contract.Envelope(operation.Name, result)
	}
	writable := operation.Bearers != 0 && operation.Outside == nil && operation.Name != statusOperation
	run := h.store.Update
	if !writable {
		run = h.store.View
	}
	err := run(func(tx *storage.Tx) error {
		if writable {
			if err := h.beforeWrite(tx); err != nil {
				return err
			}
		}
		tx.SetNow(h.clock.Now())
		if err := ctx.Err(); err != nil {
			return err
		}
		started := time.Now()
		call := &op.Call{Tx: tx, Now: tx.Now(), Body: input.body}
		if operation.Bearers != 0 {
			if err := h.authorize(operation, call, input.authorization, get && !scanning); err != nil {
				return err
			}
		}
		if get {
			if input.getBody {
				return invalid("pointer", "", "not_allowed")
			}
			query, refusal := contract.DecodeQuery(input.rawQuery, operation.Shape)
			if refusal != nil {
				return refusal
			}
			call.Query = query
		} else if _, refusal := contract.Decode(input.body, operation.Shape); refusal != nil {
			return refusal
		}

		if operation.Outside != nil {
			outside = call
			return nil
		}
		var wait time.Duration
		if operation.Wait != nil {
			wait = operation.Wait(call)
		}
		result, status, err := h.invoke(operation, call, input.retryKeys)
		if fallback, ok := err.(storage.RollbackThen); ok {
			return storage.RollbackThen(func(fresh *storage.Tx) error {
				if err := h.beforeWrite(fresh); err != nil {
					return err
				}
				return fallback(fresh)
			})
		}
		if err != nil {
			return err
		}
		if wait > 0 {
			empty, err := emptyPoll(result.Data)
			if err != nil {
				return err
			}
			if empty {
				out.pollUntil = started.Add(wait)
			} else if scanning && call.Principal.Kind == op.Session {
				if err := h.renewRead(call); err != nil {
					return err
				}
			}
		}
		finish(result, status)
		return nil
	})
	if outside != nil && err == nil {
		if err := ctx.Err(); err != nil {
			return reply{}, err
		}
		outside.Tx, outside.Now = nil, h.clock.Now()
		result, status, err := h.invoke(operation, outside, input.retryKeys)
		if err != nil {
			return reply{}, err
		}
		finish(result, status)
	}
	return out, err
}

var noRetry = op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}

func unkeyedPolicy(json.RawMessage, op.Principal) op.Policy { return noRetry }

var bearerSyntax = regexp.MustCompile(`^[A-Za-z0-9._~+/-]+=*$`)

func (h *handler) authorize(operation op.Op, call *op.Call, headers []string, renewRead bool) error {
	if len(headers) != 1 {
		return contract.Refuse(contract.CodeUnauthenticated)
	}
	scheme, secret, _ := strings.Cut(headers[0], " ")
	secret = strings.TrimLeft(secret, " ")
	if !strings.EqualFold(scheme, "Bearer") || !bearerSyntax.MatchString(secret) {
		return contract.Refuse(contract.CodeUnauthenticated)
	}
	p, err := h.app.Authenticator.Lookup(call.Tx, operation.Bearers, secret)
	if err != nil {
		return err
	}
	if operation.Bearers == op.Registration && p.Kind != op.Registration {
		return contract.Refuse(contract.CodeUnauthenticated)
	}
	if p.Kind == op.Session && operation.Bearers&op.Session != 0 {
		state, _, err := h.app.SessionGate.State(call.Tx, p.SessionID)
		if err != nil {
			return err
		}
		p.SessionState = state
	}
	join := operation.Name == "session.join"
	if p.Kind&operation.Bearers == 0 || join && p.Kind == op.Session && p.SessionState != "gone" {
		switch {
		case operation.Bearers&op.Base != 0:
			return forbidden("base")
		case operation.Bearers&op.Session != 0:
			return forbidden("session")
		default:
			return forbidden("operator")
		}
	}
	call.Principal = p
	change := commandChange(operation.Name, p)
	call.Tx.Change(change)
	if p.Kind != op.Session {
		return nil
	}
	view, err := h.app.SessionGate.Authorize(call.Tx, p.SessionID, call.Now)
	if join {
		// Only gone sessions reach this check. Authorization applies due retirement.
		var refusal *contract.Refusal
		if errors.As(err, &refusal) {
			switch refusal.Code {
			case contract.CodeSessionExpired:
				return nil
			case contract.CodeNotMember:
				return forbidden("base").Committing()
			}
		}
		return err
	}
	if err != nil {
		return err
	}
	if operation.Method == http.MethodPost && view.LeaseDeadline != "" {
		deadline, err := contract.ParseTime(view.LeaseDeadline)
		if err != nil {
			return err
		}
		call.RenewalTime = h.writeRenewalTime(call, deadline)
	}
	call.Tx.SetNow(call.Now)
	call.Tx.Change(change)
	call.Principal.Grants, err = h.app.SessionGate.Grants(call.Tx, p.SessionID)
	if err == nil && renewRead {
		err = h.renewRead(call)
	}
	return err
}

func commandChange(name string, p op.Principal) storage.Change {
	actor := p.CredentialID
	if p.Kind == op.Session {
		actor = p.SessionID
	}
	change := storage.Change{By: "command", Name: name}
	if actor != "" {
		change.Actor = &actor
	}
	return change
}

func forbidden(capability string) *contract.Refusal {
	return contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": capability})
}

func checkGrant(operation op.Op, p op.Principal) error {
	if p.Kind == op.Session && operation.Grant != "" && !slices.Contains(p.Grants, operation.Grant) {
		return forbidden(operation.Grant)
	}
	return nil
}

func (h *handler) invoke(operation op.Op, call *op.Call, headers []string) (contract.Result, int, error) {
	policy := noRetry
	if operation.Policy != nil {
		policy = operation.Policy(call.Body, call.Principal)
	}
	var result contract.Result
	handle := operation.Handle
	if operation.Outside != nil {
		if policy != noRetry {
			return result, 0, errors.New("outside operation requires an unkeyed policy")
		}
		handle = operation.Outside
	}
	var retry retryIntent
	if operation.Method == http.MethodPost {
		key, err := checkRetryHeader(policy.Header, headers)
		if err != nil {
			return result, 0, err
		}
		if policy.Key != op.KeyNone {
			var saved *storage.Reservation
			retry, saved, err = findRetry(operation, call, policy.Key, key)
			if err != nil {
				return result, 0, err
			}
			if saved != nil {
				return replay(operation, call, retry, saved)
			}
		}
	}
	if err := checkGrant(operation, call.Principal); err != nil {
		return result, 0, err
	}
	result, err := handle(call)
	if err != nil {
		return result, 0, err
	}
	switch result.Code {
	case "":
		return result, 0, errors.New("operation returned no result code")
	case contract.CodeOK, contract.CodeUnchanged:
	default:
		return result, 0, contract.Refuse(result.Code).WithData(result.Data)
	}
	if operation.Method == http.MethodPost {
		if err := h.renewWrite(call, policy.Renew); err != nil {
			return result, 0, err
		}
	}
	status := contract.HTTPStatus(result.Code, operation.OK)
	if retry.scope != nil {
		call.Tx.SetNow(call.Now)
		call.Tx.Change(commandChange(operation.Name, call.Principal))
		err = retry.reserve(operation, call.Tx, &result, status)
	}
	return result, status, err
}

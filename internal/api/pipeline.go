package api

import (
	"cmp"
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
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type reply struct {
	status         int
	result         contract.Result
	body           []byte
	pollUntil      time.Time
	hostedSeat     string
	hostedProvider string
	away           bool // a refused recheck found the caller away, not gone
}

// snapshot runs one request against the store. scanning marks a held poll's
// intermediate rescan, which does not renew a live caller. recheck marks every
// snapshot after the first of a held poll: an internal re-authorization that
// never returns an away session (D109).
func (h *handler) snapshot(ctx context.Context, operation op.Op, input requestInput, scanning, admitted, recheck bool) (reply, error) {
	var out reply
	var outside *op.Call
	var lockoutWrite, admissionWrite func(*storage.Tx) error
	kind := membership.FirstAdmission
	if recheck {
		kind = membership.Recheck
	}
	get := operation.Method == http.MethodGet
	finish := func(result contract.Result, status int) {
		if get && operation.Outside == nil && (!operation.PureRead || result.Scope != nil) {
			var scope contract.Scope
			if result.Scope != nil {
				scope = *result.Scope
			}
			scope.Origin = cmp.Or(scope.Origin, h.origin)
			result.Scope = &scope
		} else {
			result.Scope = nil
		}
		out.status, out.result, out.body = status, result, contract.Envelope(operation.Name, result)
	}
	writable := operation.Bearers != 0 && operation.Outside == nil && operation.Name != status.StatusOperation && !operation.PureRead
	run := h.store.Update
	if !writable {
		run = status.CounterView(h.store)
	}
	// admit marks the writable rerun of a read-only request's authorization: it
	// commits the due transitions and any in-place return, and nothing else.
	admit := false
	pass := func(tx *storage.Tx) (err error) {
		lockoutWrite, admissionWrite = nil, nil
		if writable {
			if err := h.app.beforeWrite(tx); err != nil {
				return err
			}
		}
		defer func() {
			refusal, refused := errors.AsType[*contract.Refusal](err)
			if !writable {
				// A stale read returns a plain error, even when CounterView ends with busy.
				if err != nil && !refused {
					lockoutWrite = nil
				}
				return
			}
			fallback, replace := err.(storage.RollbackThen)
			if !replace && (lockoutWrite != nil || admissionWrite != nil) && refused && !refusal.Commit {
				fallback = func(*storage.Tx) error { return refusal.Committing() }
			}
			if fallback != nil {
				// The rejected work is rolled back and never replayed. Admission
				// is: a refused operation still returns the away session.
				lockout, admission := lockoutWrite, admissionWrite
				err = storage.RollbackThen(func(fresh *storage.Tx) error {
					if err := h.app.beforeWrite(fresh); err != nil {
						return err
					}
					for _, write := range []func(*storage.Tx) error{lockout, admission} {
						if write != nil {
							if err := write(fresh); err != nil {
								return err
							}
						}
					}
					return fallback(fresh)
				})
			}
		}()
		tx.SetNow(h.clock.Now())
		if err := ctx.Err(); err != nil {
			return err
		}
		started := input.poll.Now()
		call := &op.Call{Tx: tx, Now: tx.Now(), Body: input.body, CheckOnly: input.checkOnly, HostedAdmitted: admitted, Held: input.held}
		if operation.Bearers != 0 {
			renewRead := get && !scanning && !operation.PureRead && !admit
			if err := h.authorize(operation, call, input, renewRead, writable, kind, &lockoutWrite, &admissionWrite); err != nil {
				if recheck && call.Principal.Kind == op.Session {
					// Authorization applied what was due, so the stored state is current.
					state, _, _ := h.app.SessionGate.State(tx, call.Principal.SessionID)
					out.away = state == "away"
				}
				return err
			}
		}
		if admit {
			return nil
		}
		queryShape := operation.WriteQuery
		if get {
			if input.getBody {
				return invalid("pointer", "", "not_allowed")
			}
			queryShape = operation.Shape
		} else {
			if operation.Obsolete != nil {
				// Syntax and duplicate members are refused first, as for any body.
				parsed, refusal := contract.Decode(input.body, anyBody)
				if refusal == nil {
					refusal = operation.Obsolete(parsed)
				}
				if refusal != nil {
					return refusal
				}
			}
			if _, refusal := contract.Decode(input.body, operation.Shape); refusal != nil {
				if operation.Explain != nil {
					if err := operation.Explain(call, refusal); err != nil {
						return err
					}
				}
				return refusal
			}
		}
		if get || queryShape != nil {
			query, refusal := contract.DecodeQuery(input.rawQuery, queryShape)
			if refusal != nil {
				return refusal
			}
			call.Query = query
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
		if err != nil {
			return err
		}
		if call.HostedStartSeat != "" {
			if admitted {
				return hostedAdmissionRefusal(call.HostedStartSeat, nil)
			}
			out.hostedSeat, out.hostedProvider = call.HostedStartSeat, call.HostedStartProvider
			return nil
		}
		if operation.Project != nil {
			result, err = operation.Project(call, result)
			if err != nil {
				return err
			}
		}
		if get && call.Principal.Kind == op.Session && h.app.Membership != nil {
			// StaleAcknowledgements orders the project before the admitted programs.
			stale, err := h.app.Membership.StaleAcknowledgements(call.Tx, call.Principal.SessionID)
			if err != nil {
				return err
			}
			for _, scope := range stale {
				result.Warnings = append(result.Warnings, contract.Warning{Code: contract.WarnAcknowledgementStale, Command: scope.NextStep})
			}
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
		return err
	}
	err := run(pass)
	if !writable && errors.Is(err, membership.ErrAdmissionWrite) {
		writable, admit = true, true
		err = h.store.Update(pass)
		writable, admit = false, false
		if lockoutWrite = nil; err == nil {
			if err = run(pass); errors.Is(err, membership.ErrAdmissionWrite) {
				err = errors.New("admission did not settle in its write transaction")
			}
		}
	}
	if !writable && lockoutWrite != nil {
		if writeErr := h.store.Update(func(tx *storage.Tx) error {
			if err := h.app.beforeWrite(tx); err != nil {
				return err
			}
			return lockoutWrite(tx)
		}); writeErr != nil {
			return reply{}, writeErr
		}
	}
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

// anyBody parses a body without judging its members.
var anyBody = &contract.Shape{Kind: contract.Any}

var noRetry = op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}

var bearerSyntax = regexp.MustCompile(`^[A-Za-z0-9._~+/-]+=*$`)

func (h *handler) authorize(operation op.Op, call *op.Call, input requestInput, renewRead, writable bool, kind membership.Admission, lockoutWrite, admissionWrite *func(*storage.Tx) error) error {
	service := h.app.Identity
	// A session subject is a second credential with its own failure counter.
	keys := []string{identity.LockoutKey(input.peer, operation.Bearers)}
	if operation.SessionSubject {
		keys = append(keys, identity.LockoutKey(input.peer, op.Session))
	}
	updateLockout := func(key string, update func(*storage.Tx, string) error) error {
		if writable {
			if err := update(call.Tx, key); err != nil {
				return err
			}
		}
		change, earlier := call.Tx.CurrentChange(), *lockoutWrite
		*lockoutWrite = func(tx *storage.Tx) error {
			if earlier != nil {
				if err := earlier(tx); err != nil {
					return err
				}
			}
			tx.SetNow(h.clock.Now())
			tx.Change(change)
			return update(tx, key)
		}
		return nil
	}
	if service != nil {
		for _, key := range keys {
			if err := service.CheckLockout(call.Tx, key); err != nil {
				return err
			}
		}
	}
	// countFailure counts an unknown presentation against one counter.
	countFailure := func(key string, actor op.Principal, err error) error {
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if service == nil || !ok || refusal.Code != contract.CodeUnauthenticated || errors.Is(err, identity.ErrKnownCredential) {
			return err
		}
		call.Tx.Change(commandChange(operation.Name, actor))
		if writable {
			if err := service.RecordAuthFailure(call.Tx, key); err != nil {
				return err
			}
			return refusal.Committing()
		}
		if err := updateLockout(key, service.RecordAuthFailure); err != nil {
			return err
		}
		return refusal.Committing()
	}
	p, err := h.lookupBearer(call, operation.Bearers, input.authorization)
	if err == nil && operation.Bearers == op.Registration && p.Kind != op.Registration {
		err = contract.Refuse(contract.CodeUnauthenticated)
	}
	if err != nil {
		return countFailure(keys[0], op.Principal{}, err)
	}
	change := commandChange(operation.Name, p)
	call.Tx.Change(change)
	clearFailures := func() error {
		if service == nil {
			return nil
		}
		for _, key := range keys {
			hasFailures, err := service.HasAuthFailures(call.Tx, key)
			if err != nil {
				return err
			}
			if hasFailures {
				if err := updateLockout(key, service.ClearAuthFailures); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if p.Kind == op.Session && operation.Bearers&op.Session != 0 {
		state, _, err := h.app.SessionGate.State(call.Tx, p.SessionID)
		if err != nil {
			return err
		}
		p.SessionState = state
	}
	join := operation.Name == "session.join" && !membership.IsLaunchChannelConfirmation(call.Body)
	wrongKind := func() *contract.Refusal {
		switch {
		case operation.Bearers&op.Base != 0:
			return forbidden("base")
		case operation.Bearers&op.Session != 0:
			return forbidden("session")
		default:
			return forbidden("operator")
		}
	}
	// A continuity join admits an away, gone or retired session, never a left
	// one. A stored live row is judged after admission applies what is due.
	if p.Kind&operation.Bearers == 0 || join && p.Kind == op.Session && p.SessionState == "left" {
		return wrongKind()
	}
	call.Principal = p
	if operation.SessionSubject {
		// The subject is looked up and never passed to the session gate, which
		// would return an away session in place. It is checked against the body
		// here, before any saved receipt can be served. The header's value goes
		// to the lookup and nowhere else.
		subject, err := h.lookupBearer(call, op.Session, input.sessionAuthorization)
		if err != nil {
			return countFailure(keys[1], p, err)
		}
		var body struct{ Agent, Session string }
		_ = json.Unmarshal(call.Body, &body)
		if subject.Kind != op.Session || subject.AgentID != body.Agent || subject.SessionID != body.Session {
			return contract.Refuse(contract.CodeUnauthenticated)
		}
		call.Subject = &subject
	}
	if !join || p.Kind != op.Session {
		if err := clearFailures(); err != nil {
			return err
		}
	}
	if p.Kind != op.Session {
		return nil
	}
	if join {
		kind = membership.JoinAdmission
	}
	view, wrote, err := h.app.SessionGate.Authorize(call.Tx, p.SessionID, call.Now, kind)
	if wrote && writable {
		now := call.Now
		*admissionWrite = func(tx *storage.Tx) error {
			tx.SetNow(now)
			tx.Change(change)
			// Only the admission state is replayed; its answer was already given.
			_, _, err := h.app.SessionGate.Authorize(tx, p.SessionID, now, kind)
			if _, refused := errors.AsType[*contract.Refusal](err); refused {
				return nil
			}
			return err
		}
	}
	if join {
		// Authorization applies every due transition first. An away or gone
		// session answers session_expired, and the join handler decides the
		// continuity. A caller that is still live is refused as before.
		if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
			switch refusal.Code {
			case contract.CodeSessionExpired:
				return clearFailures()
			case contract.CodeNotMember:
				if sessionRetired(refusal) {
					return refusal.Committing()
				}
				return forbidden("base").Committing()
			}
		}
		if err == nil {
			return wrongKind()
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

// lookupBearer resolves the one Bearer credential among a header's values.
func (h *handler) lookupBearer(call *op.Call, route op.BearerKind, values []string) (op.Principal, error) {
	if len(values) == 1 {
		scheme, secret, _ := strings.Cut(values[0], " ")
		secret = strings.TrimLeft(secret, " ")
		if strings.EqualFold(scheme, "Bearer") && bearerSyntax.MatchString(secret) {
			return h.app.Authenticator.Lookup(call.Tx, route, secret)
		}
	}
	return op.Principal{}, contract.Refuse(contract.CodeUnauthenticated)
}

// sessionRetired reports the tagged refusal of a session that cannot resume
// (A-6). It reaches the client unchanged; a plain not_member does not.
func sessionRetired(refusal *contract.Refusal) bool {
	switch data := refusal.Data.(type) {
	case map[string]any:
		return data["reason"] == "session_retired"
	case map[string]string:
		return data["reason"] == "session_retired"
	}
	return false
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
	if operation.Method == http.MethodPost && operation.Policy != nil {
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
	if operation.Method == http.MethodPost || operation.PureRead {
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
				return h.replay(operation, call, retry, saved)
			}
		}
	}
	if err := checkGrant(operation, call.Principal); err != nil {
		return result, 0, err
	}
	result, err := handle(call)
	if err != nil || call.HostedStartSeat != "" {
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
		err = retry.reserve(operation, call.Tx, &result, status, call.Pending)
	}
	return result, status, err
}

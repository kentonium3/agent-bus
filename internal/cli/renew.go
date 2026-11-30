package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func (run *writeRun) renewalKind() string {
	if run.attempt.Scope.Conversation != nil {
		return "session"
	}
	return "base"
}

func (run *writeRun) renewalPredecessor(st bearerStore) string {
	if conversation := run.attempt.Scope.Conversation; conversation != nil {
		session, _ := st.sessionFor(*conversation)
		return sha256Hex(jsonValue(session))
	}
	if st.Base != nil {
		return sha256Hex(jsonValue(st.Base))
	}
	return sha256Hex(jsonValue(st.Operator))
}

func (run *writeRun) replayRenewal(ctx context.Context) (Reply, bool) {
	a := &run.attempt
	var body map[string]json.RawMessage
	_ = json.Unmarshal(a.Intent.Body, &body)
	hash := fieldString(body, "bearer_sha256")
	p := run.store.pending(a.Ref)
	invalid := localReply(a.Operation, contract.Refuse(contract.CodeOutcomeUnknown))
	if p == nil {
		// Promotion can be durable while the attempt still awaits settlement.
		if sha256Hex([]byte(run.bearer)) != hash {
			return invalid, false
		}
		return run.transmit(ctx, run.bearer)
	}
	// Keep a stale attempt from falling back to a replacement credential.
	proof, err := readOwnerFile(run.client.local.predecessor(a.Ref))
	if err != nil || string(proof) != run.renewalPredecessor(run.store) ||
		p.Kind != run.renewalKind() || sha256Hex([]byte(p.Bearer)) != hash {
		return invalid, false
	}

	run.renewalBearer = p.Bearer
	reply, sent := run.transmit(ctx, p.Bearer)
	if reply.Code == contract.CodeUnauthenticated {
		return run.transmit(ctx, run.bearer)
	}
	return reply, sent
}

func (run *writeRun) matchesRenewal(reply Reply) bool {
	var result struct {
		Credential struct{ ID, Kind string }
	}
	kind := run.renewalKind()
	// A base renewal must name our stored credential. A session reply has no
	// session id and we have no trusted session credential id, so authentication
	// binds the reply to the current or pending bearer. Both kinds must match.
	return json.Unmarshal(reply.Data, &result) == nil && result.Credential.Kind == kind &&
		(kind == "session" || run.store.Base != nil && result.Credential.ID == run.store.Base.ID)
}

func (run *writeRun) renewalReplyExposesSecret(reply Reply) bool {
	// The shared decoder accepts extra reply fields. Examine decoded strings
	// before forwarding the envelope, including escaped text and object keys.
	decoder := json.NewDecoder(bytes.NewReader(reply.Raw))
	for {
		token, err := decoder.Token()
		if err != nil {
			return err != io.EOF
		}
		if value, ok := token.(string); ok {
			for _, secret := range []string{run.bearer, run.renewalBearer, run.attempt.Key} {
				if secret != "" && strings.Contains(value, secret) {
					return true
				}
			}
		}
	}
}

func (run *writeRun) promoteRenewal(matches func(string) bool) error {
	a, l := &run.attempt, run.client.local
	invalid := contract.Refuse(contract.CodeResponseInvalid)
	kind := run.renewalKind()
	err := l.mutateBearers(func(st *bearerStore) (bool, error) {
		if st.tuple() != run.store.tuple() || run.renewalPredecessor(*st) != run.renewalPredecessor(run.store) {
			return false, invalid
		}
		p := st.pending(a.Ref)
		if p == nil && matches(run.bearer) {
			return false, nil
		}
		if p == nil || p.Kind != kind || !matches(p.Bearer) {
			return false, invalid
		}
		if kind == "base" {
			st.Base.Bearer = p.Bearer
		} else {
			next := run.session
			next.Bearer = p.Bearer
			if !st.replaceSessionIf(run.session, next) {
				return false, invalid
			}
		}
		return st.dropPending(a.Ref), nil
	})
	if err == nil {
		published("promoted")
	}
	return err
}

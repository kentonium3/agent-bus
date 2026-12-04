package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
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
	proof, err := platform.ReadOwnerFile(run.client.local.predecessor(a.Ref))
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
	var data, credential map[string]json.RawMessage
	if json.Unmarshal(reply.Data, &data) != nil || json.Unmarshal(data["credential"], &credential) != nil {
		return false
	}
	kind := run.renewalKind()
	// A base renewal must name our stored credential. A session reply has no
	// session id and we have no trusted session credential id, so authentication
	// binds the reply to the current or pending bearer. Both kinds must match.
	if fieldString(credential, "kind") != kind {
		return false
	}
	id := fieldString(credential, "id")
	return kind == "session" || id != "" && run.store.Base != nil && id == run.store.Base.ID
}

func (run *writeRun) renewalReplyExposesSecret(reply Reply) bool {
	var secrets []string
	if run.attempt.Key != "" {
		secrets = append(secrets, run.attempt.Key)
	}
	addBearer := func(bearer string) {
		if bearer != "" {
			secrets = append(secrets, bearer, sha256Hex([]byte(bearer)))
		}
	}
	// The submitted hash is covered by the pending bearer (or the already promoted bearer on replay).
	addBearer(run.bearer)
	addBearer(run.renewalBearer)
	if run.store.Operator != nil {
		addBearer(run.store.Operator.Bearer)
	}
	if run.store.Base != nil {
		addBearer(run.store.Base.Bearer)
	}
	for _, session := range run.store.Sessions {
		addBearer(session.Bearer)
	}
	for _, pending := range run.store.Pending {
		addBearer(pending.Bearer)
	}
	for _, secret := range secrets {
		if bytes.Contains(reply.Raw, []byte(secret)) {
			return true
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(reply.Raw))
	decoder.UseNumber()
	for {
		token, err := decoder.Token()
		if err != nil {
			return err != io.EOF
		}
		value, _ := token.(string)
		if number, ok := token.(json.Number); ok {
			value = number.String()
		}
		for _, secret := range secrets {
			if strings.Contains(value, secret) {
				return true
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

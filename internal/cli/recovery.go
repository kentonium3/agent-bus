package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func (c *Client) callWithRotation(ctx context.Context, cmd command, input Request, destination target, session *sessionEntry, bearer *string) (Reply, error) {
	reply, err := callTarget(ctx, cmd, input, destination, *bearer)
	if err == nil && reply.Code == contract.CodeUnauthenticated && session.Session != "" {
		if _, next, err := c.recoverSession(ctx, *session, ""); err == nil && next.Session != "" {
			*session, *bearer = next, next.Bearer
			return callTarget(ctx, cmd, input, destination, *bearer)
		}
	}
	return reply, err
}

func (c *Client) ReplayAttempt(ctx context.Context, ref string) (Reply, error) {
	return c.replay(ctx, ref, command{}, false, nil)
}

func (c *Client) replay(ctx context.Context, ref string, expected command, discard bool, stderr io.Writer) (Reply, error) {
	a, err := c.local.readAttempt(ref)
	if errors.Is(err, os.ErrNotExist) || err == nil && expected.operation != "" && a.Operation != expected.operation {
		return Reply{}, usage(expected)
	}
	if err != nil {
		return Reply{}, err
	}
	if discard {
		err := c.local.settle(ref, true, true)
		return resultReply(a.Operation, contract.Result{Code: contract.CodeOK, Data: map[string]any{
			"attempt": ref, "effects": []map[string]string{{"kind": "attempt", "target": ref, "result": "applied"}},
		}}), err
	}
	return c.replayRecord(ctx, a, stderr, sessionEntry{})
}

func (c *Client) replayRecord(ctx context.Context, a attemptRecord, stderr io.Writer, rotating sessionEntry) (Reply, error) {
	cmd, _ := commandFor(a.Operation)
	conversation := ""
	if a.Scope.Conversation != nil {
		conversation = *a.Scope.Conversation
	}
	selection := cmd
	if cmd.bearer == joinBearer && a.Scope.Session == nil {
		selection.bearer = baseBearer
	}
	run, cfg, err := c.writeTarget(selection, "", conversation, stderr)
	run.cmd, run.attempt = cmd, a
	if cfg.Origin != "" && cfg.Origin != a.Scope.Origin {
		return Reply{}, contract.Refuse(contract.CodeInsecureEndpoint)
	}
	if !run.matchesMembership() {
		reply := localReply(a.Operation, contract.Refuse(contract.CodeNotMember).WithData(map[string]string{"reason": "membership_changed"}))
		return withAttempt(reply, cmd, a.Ref, true), c.record(&a, "pending_reconciliation")
	}
	if err != nil {
		return Reply{}, err
	}
	if cmd.bearer == registrationBearer {
		if a.Local.Registration == nil || a.Local.RegistrationDigest == nil {
			return Reply{}, contract.Refuse(contract.CodeRecordCorrupt)
		}
		run.bearer, _, err = registrationCredential(*a.Local.Registration, a.Local.RegistrationDigest)
		if err != nil {
			return Reply{}, err
		}
	}
	if rotating.Session != "" && run.session != rotating {
		return Reply{}, contract.Refuse(contract.CodeUnauthenticated)
	}
	reply, sent := run.dispatch(ctx, true)
	if rotating.Session != "" {
		reply = verifiedRotation(rotating, reply)
	}
	return run.finish(reply, sent, true)
}

func verifiedRotation(old sessionEntry, reply Reply) Reply {
	if reply.Code == contract.CodeOK {
		var view membershipView
		_ = json.Unmarshal(reply.Data, &view)
		if view.Session == nil || view.Session.ID != old.Session || view.Intent.State != "joined" {
			return localReply(reply.Operation, contract.Refuse(contract.CodeOutcomeUnknown))
		}
	}
	return reply
}

func (run *writeRun) matchesMembership() bool {
	scope := run.attempt.Scope
	p := run.store.pending(run.attempt.Ref)
	// A cleared stale join may replay with the base bearer only while there is no replacement membership.
	return scope.Session == nil || run.session.Session == *scope.Session && run.session.Project == *scope.Project ||
		run.cmd.bearer == joinBearer && run.session.Session == "" && p != nil && p.ReplacesSession == nil
}

func (c *Client) Recover(ctx context.Context, conversation string) (Reply, error) {
	st, err := c.local.loadBearers()
	if err != nil {
		return Reply{}, err
	}
	old, _ := st.sessionFor(conversation)
	reply, _, err := c.recoverSession(ctx, old, "")
	return reply, err
}

func (c *Client) recoverSession(ctx context.Context, old sessionEntry, exclude string) (Reply, sessionEntry, error) {
	reply, next, err := c.replayRotation(ctx, old, exclude)
	if err == nil && reply.Code == "" {
		reply = localReply("session.join", contract.Refuse(contract.CodeUnauthenticated))
	}
	return reply, next, err
}

func (c *Client) replayRotation(ctx context.Context, old sessionEntry, exclude string) (Reply, sessionEntry, error) {
	st, err := c.local.loadBearers()
	if err != nil {
		return Reply{}, sessionEntry{}, err
	}
	for _, p := range st.Pending {
		if p.Kind != "session" || p.Attempt == exclude || old.Session == "" ||
			!sameString(p.ConversationRef, &old.ConversationRef) || !sameString(p.ReplacesSession, &old.Session) {
			continue
		}
		a, err := c.local.readAttempt(p.Attempt)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return Reply{}, sessionEntry{}, err
		}
		if a.Operation != "session.join" || !sameString(a.Scope.Conversation, &old.ConversationRef) {
			return Reply{}, sessionEntry{}, contract.Refuse(contract.CodeRecordCorrupt)
		}
		reply, err := c.replayRecord(ctx, a, nil, old)
		if err != nil || reply.Code != contract.CodeOK {
			return reply, sessionEntry{}, err
		}
		st, err := c.local.loadBearers()
		next, _ := st.sessionFor(old.ConversationRef)
		if next.Session == old.Session && next.Project == old.Project {
			return reply, next, err
		}
		return reply, sessionEntry{}, err
	}
	return Reply{}, sessionEntry{}, nil
}

package cli

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func (c *Client) Join(ctx context.Context, conversation string, scope *JoinScope) (Reply, error) {
	return c.Call(ctx, joinRequest(conversation, scope))
}

func joinRequest(conversation string, scope *JoinScope) Request {
	body := map[string]any{"schema_version": 1, "conversation_ref": conversation}
	if scope != nil {
		body["project"], body["role"] = scope.Project, scope.Role
	}
	return Request{Operation: "session.join", Conversation: conversation, Body: jsonValue(body)}
}

type attachJoinMode uint8

const (
	ordinaryWrite attachJoinMode = iota
	firstAttachJoin
	continuityAttachJoin
)

// AttachJoin starts or resumes a join before a session has been minted.
func (c *Client) AttachJoin(ctx context.Context, conversation string, scope *JoinScope) (Reply, error) {
	return c.executeWriteMode(ctx, writeCommand{Request: joinRequest(conversation, scope)}, firstAttachJoin)
}

// AttachRecover replays a pending session rotation before attach reconnects.
// A zero reply means there was no matching retained attempt.
func (c *Client) AttachRecover(ctx context.Context, conversation string) (Reply, error) {
	st, err := c.local.loadBearers()
	if err != nil {
		return Reply{}, err
	}
	old, _ := st.sessionFor(conversation)
	reply, _, err := c.replayRotation(ctx, old, st.Pending)
	return reply, err
}

// AttachRejoin rotates the current session's bearer after expiry. The attach
// path must preserve the stored membership if the server refuses continuity.
func (c *Client) AttachRejoin(ctx context.Context, conversation string) (Reply, error) {
	if reply, err := c.AttachRecover(ctx, conversation); err != nil || reply.Code != "" {
		return reply, err
	}
	return c.executeWriteMode(ctx, writeCommand{Request: joinRequest(conversation, nil)}, continuityAttachJoin)
}

func (c *Client) Acknowledge(
	ctx context.Context,
	conversation, intentID, digest string,
	channelNonce *string,
) (Reply, error) {
	req := Request{Operation: "governance.acknowledge", Conversation: conversation,
		Body: jsonValue(map[string]any{"schema_version": 1, "intent": intentID, "digest": digest})}
	w := writeCommand{Request: req}
	if channelNonce != nil {
		w.Options = map[string]string{"channel-nonce": *channelNonce}
	}
	return c.executeWrite(ctx, w)
}

type statusSession struct{ ID, State string }

func probeSession(
	ctx context.Context,
	dst target,
	bearer, project, session string,
	departed bool,
) (Reply, []statusSession) {
	cmd, _ := commandFor("session.status")
	input := Request{Query: map[string]string{"project": project, "session": session}}
	if departed {
		input.Query["include_departed"] = "true"
	}
	reply, _ := callTarget(ctx, cmd, input, dst, bearer)
	var result struct{ Sessions []statusSession }
	if reply.Code == contract.CodeOK {
		_ = json.Unmarshal(reply.Data, &result)
	}
	return reply, result.Sessions
}

func (run *writeRun) dispatch(ctx context.Context, replay bool) (Reply, bool) {
	if run.cmd.operation == "identity.renew" {
		if replay {
			return run.replayRenewal(ctx)
		}
		return run.transmit(ctx, run.bearer)
	}
	reply, sent := run.transmit(ctx, run.bearer)
	if run.continuity {
		return run.verifiedRotation(reply), sent
	}
	if run.session.Session == "" || run.bound && !replay {
		return reply, sent
	}
	join := run.cmd.bearer == joinBearer
	if join && replay {
		if reply.Code == contract.CodeUnauthenticated && run.store.Base != nil {
			run.bearer = run.store.Base.Bearer
			return run.transmit(ctx, run.bearer)
		}
		return reply, sent
	}
	if !run.bound && reply.Code == contract.CodeUnauthenticated {
		// Recover only attempts that preceded this write, so nested locks cannot cycle.
		recovery, next, err := run.client.replayRotation(ctx, run.session, run.store.Pending)
		if join && err == nil && recovery.Status == "ok" {
			// The refused triggering request could not register its prospective bearer.
			run.recoveredJoin = true
			return recovery, sent
		}
		if err == nil && next.Session != "" {
			run.session, run.bearer = next, next.Bearer
			return run.transmit(ctx, run.bearer)
		}
		if err != nil || recovery.Status == "uncertain" {
			return reply, sent
		}
	}
	if !join || !run.staleJoin(ctx, reply) || run.store.Base == nil {
		return reply, sent
	}
	cleared := false
	err := run.client.local.mutateBearers(func(st *bearerStore) (bool, error) {
		p := st.pending(run.attempt.Ref)
		if p != nil && st.Base != nil && st.tuple() == run.store.tuple() && st.removeSessionIf(run.session) {
			cleared, p.ReplacesSession, run.bearer, run.store.Base = true, nil, st.Base.Bearer, st.Base
		}
		return cleared, nil
	})
	if err != nil || !cleared {
		return reply, sent
	}
	run.session = sessionEntry{}
	return run.transmit(ctx, run.bearer)
}

func (run *writeRun) staleJoin(ctx context.Context, reply Reply) bool {
	switch reply.Code {
	case contract.CodeUnauthenticated, contract.CodeNotMember:
		return true
	case contract.CodeForbidden:
		var data struct{ Capability string }
		if json.Unmarshal(reply.Data, &data) != nil || data.Capability != "base" {
			return false
		}
		old := run.session
		probe, sessions := probeSession(ctx, run.dst, run.bearer, old.Project, old.Session, false)
		if probe.Code == contract.CodeNotMember {
			return true
		}
		for _, s := range sessions {
			if run.stderr != nil && s.ID == old.Session && (s.State == "idle" || s.State == "working") {
				fmt.Fprintf(
					run.stderr,
					"agent-bus: this conversation still has a live session %s; run agent-bus session leave with the same --conversation before joining another scope.\n",
					old.Session,
				)
				break
			}
		}
	}
	return false
}

package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"sync"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func (c *Client) ReplayAttempt(ctx context.Context, ref string) (Reply, error) {
	return c.replay(ctx, ref, command{}, false, nil, sessionEntry{})
}

func (c *Client) replay(
	ctx context.Context,
	ref string,
	expected command,
	discard bool,
	stderr io.Writer,
	rotating sessionEntry,
	attach ...bool,
) (Reply, error) {
	return c.replayThen(ctx, ref, expected, discard, stderr, rotating, false, attach...)
}

// errAttemptGone reports that an attempt, or the entry of one, went after
// the caller chose it: replayThen with reportGone, when the record was gone
// or marked discarded as read under its lock, and enrolment's check of the
// current join (prepareSecret). Nothing was sent.
var errAttemptGone = errors.New("attempt is gone")

func (c *Client) replayThen(
	ctx context.Context,
	ref string,
	expected command,
	discard bool,
	stderr io.Writer,
	rotating sessionEntry,
	reportGone bool,
	attach ...bool,
) (Reply, error) {
	if !attemptRef.Pattern.MatchString(ref) {
		return Reply{}, usage(expected)
	}
	unlock, err := c.local.lockAttempt(ref, true)
	if err != nil {
		return Reply{}, err
	}
	unlock = sync.OnceFunc(unlock)
	defer unlock()
	a, err := c.local.readAttempt(ref)
	if binding, tool := ctx.Value(toolReplayBinding{}).(toolReplayBinding); tool && err == nil {
		if a.Operation != binding.operation {
			cmd, _ := commandFor(binding.operation)
			return Reply{}, usage(cmd)
		}
		if a.Operation == "message.reconcile" {
			var intent struct{ Facet string }
			if json.Unmarshal(a.Intent.Body, &intent) != nil || intent.Facet != "consumption" {
				cmd, _ := commandFor(a.Operation)
				return Reply{}, usage(cmd)
			}
		}
		session, bound := ctx.Value(sessionBindingKey{}).(sessionBinding)
		if !bound || session.entry.ConversationRef != binding.conversation ||
			!sameString(a.Scope.Conversation, &binding.conversation) ||
			!sameString(a.Scope.Session, &session.entry.Session) || !sameString(a.Scope.Project, &session.entry.Project) {
			return Reply{}, contract.Refuse(contract.CodeNotMember)
		}
	}
	// A record marked discarded is never sent (AD-10).
	marked := err == nil && a.State == "discarded"
	if rotating.Session != "" {
		if errors.Is(err, os.ErrNotExist) || marked {
			return Reply{}, nil
		}
		if err == nil && (a.Operation != "session.join" || !sameString(a.Scope.Conversation, &rotating.ConversationRef)) {
			return Reply{}, contract.Refuse(contract.CodeRecordCorrupt)
		}
	}
	if reportGone && (errors.Is(err, os.ErrNotExist) || marked) {
		return Reply{}, errAttemptGone
	}
	if errors.Is(err, os.ErrNotExist) || err == nil && expected.operation != "" && a.Operation != expected.operation {
		return Reply{}, usage(expected)
	}
	if err != nil {
		return Reply{}, err
	}
	if discard || marked {
		if !marked {
			if reply, err := c.unfinishedJoin(a); reply.Code != "" || err != nil {
				return reply, err
			}
		}
		if _, err := c.discardAttempt(&a); err != nil {
			return Reply{}, err
		}
		if !discard {
			// The clean-up is finished. Answer as for an unknown attempt.
			return Reply{}, usage(expected)
		}
		return resultReply(a.Operation, contract.Result{Code: contract.CodeOK, Data: map[string]any{
			"attempt": ref, "effects": []map[string]string{{"kind": "attempt", "target": ref, "result": "applied"}},
		}}), nil
	}

	// A saved replacement of unknown history is never sent from its record:
	// only the operator's typed start may replace that conversation (D126, S4).
	// A body this cannot read is one the server's request shape refuses.
	var saved map[string]any
	if a.Operation == "seat.configure" && json.Unmarshal(a.Intent.Body, &saved) == nil && saved["replace_unknown_history"] == true {
		seat, _ := saved["seat"].(string)
		return Reply{}, contract.Refuse(contract.CodeUsageInvalid).WithCommand("agent-bus start --seat " + seat + " --new")
	}

	// A hosted seat replay uses the same receipt and launch fences as start.
	var start startIntent
	if a.Operation == "seat.start" && json.Unmarshal(a.Intent.Body, &start) == nil && start.Digest == hostedStartDigest {
		unlock()
		return c.seatWrite(ctx, writeCommand{Request: Request{Operation: a.Operation},
			Options: map[string]string{"attempt": ref}, Stderr: stderr})
	}

	// Confirm the record on disk before it is sent again (AD-3).
	if err := c.local.confirmAttempt(ref); err != nil {
		return Reply{}, err
	}
	cmd, _ := commandFor(a.Operation)
	if a.Local.Output != nil {
		// The folder can have changed since the attempt was recorded.
		if refusal, _ := errors.AsType[*contract.Refusal](c.local.checkSecretOutput(*a.Local.Output, true)); refusal != nil {
			return withAttempt(localReply(a.Operation, refusal), cmd, ref, false), nil
		}
	}
	conversation := ""
	if a.Scope.Conversation != nil {
		conversation = *a.Scope.Conversation
	}
	selection := cmd
	if cmd.bearer == joinBearer && a.Scope.Session == nil {
		selection.bearer = baseBearer
	}
	run, cfg, err := c.writeTarget(ctx, selection, nil, conversation, stderr)
	run.cmd, run.attempt = cmd, a
	if failure, _ := errors.AsType[*contract.Refusal](err); err != nil &&
		(cfg.Origin == "" || failure == nil || failure.Code != contract.CodeCredentialMissing) {
		return Reply{}, err
	}
	if cfg.Origin != a.Scope.Origin {
		return Reply{}, contract.Refuse(contract.CodeInsecureEndpoint)
	}
	if !run.matchesMembership() {
		// The operator reconciles this attempt, so the reply names it and offers no command (D111).
		refusal := contract.Refuse(contract.CodeNotMember).WithData(map[string]string{"reason": "membership_changed", "actor": "operator"})
		reply := localReply(a.Operation, refusal)
		reply.Attempt, reply.Raw = jsonValue(a.Ref), contract.RefusalEnvelope(a.Operation, refusal, a.Ref)
		return reply, c.record(&a, "pending_reconciliation")
	}
	if err != nil {
		return Reply{}, err
	}
	if cmd.operation == "governance.acknowledge" {
		if err := run.retainAcknowledgement(); err != nil {
			return Reply{}, err
		}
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
	if len(attach) != 0 && attach[0] {
		if p := run.store.pending(a.Ref); p != nil && p.Intent != nil {
			ctx = WithAttachIntent(ctx, *p.Intent)
		}
	}
	pinned := ctx.Value(attachIntentKey{}) != nil
	if pinned && ((!run.bound && rotating.Session == "") || run.session.Session == "" || cmd.operation != "session.join") {
		return Reply{}, contract.Refuse(contract.CodeNotMember)
	}
	reply, sent := run.dispatch(ctx, true)
	if pinned {
		reply = run.verifiedRotation(run.verifyAttachIntent(ctx, reply), true)
	} else if rotating.Session != "" {
		reply = run.verifiedRotation(reply, attach...)
	}
	if cmd.operation == "session.join" && (len(attach) == 0 || !attach[0]) {
		var data map[string]json.RawMessage
		if json.Unmarshal(reply.Data, &data) == nil && data["launch_proof"] != nil {
			delete(data, "launch_proof")
			reply.Data = jsonValue(data)
			var envelope map[string]json.RawMessage
			if json.Unmarshal(reply.Raw, &envelope) != nil || envelope == nil {
				reply = localReply(cmd.operation, contract.Refuse(contract.CodeResponseInvalid))
			} else {
				envelope["data"] = reply.Data
				reply.Raw = jsonValue(envelope)
			}
		}
	}
	return run.finish(reply, sent, true)
}

// unfinishedJoin refuses the discard of an unfinished acknowledgement of a
// first join while no session is saved for its conversation: the record is
// the way back to a session that the bus created or can still create (D117).
// The caller holds the attempt lock. A reply without a code refuses nothing.
func (c *Client) unfinishedJoin(a attemptRecord) (Reply, error) {
	if a.Operation != "governance.acknowledge" || a.Scope.Conversation == nil {
		return Reply{}, nil
	}
	// One read decides: a store that can't be read allows nothing.
	st, err := c.local.loadBearers()
	if err != nil {
		return Reply{}, err
	}
	earlier, firstJoin := c.acknowledgementOwnerIn(&st, a)
	if saved, _ := st.sessionFor(*a.Scope.Conversation); earlier || !firstJoin || saved.Session != "" {
		return Reply{}, nil
	}
	advance := "agent-bus enroll advance --conversation " + *a.Scope.Conversation
	choice := func(number int, label, command string) map[string]any {
		return map[string]any{"number": number, "label": label, "command": command, "approver": "agent"}
	}
	refusal := contract.Refuse(contract.CodeStateConflict).WithCommand(advance).WithData(map[string]any{"reason": "unfinished_join", "choices": []any{
		choice(1, "Recover the session or continue the join", advance),
		choice(2, "Give up the join", "agent-bus session cancel --intent "+ackIntent(a)),
	}})
	reply := localReply(a.Operation, refusal)
	reply.Attempt, reply.Command, reply.Raw = jsonValue(a.Ref), advance, contract.RefusalEnvelope(a.Operation, refusal, a.Ref)
	return reply, nil
}

// joinEntry returns the entry in st that names the join intent, itself or
// as the credential copy of an acknowledgement record that names it.
func (l *Local) joinEntry(st *bearerStore, intent string) *pendingEntry {
	for _, p := range st.Pending {
		named := p.Intent
		if named == nil {
			if record, err := l.readAttempt(p.Attempt); err == nil && record.Operation == "governance.acknowledge" {
				named = optionalString(ackIntent(record))
			}
		}
		if p.Kind == "session" && sameString(named, &intent) {
			return &p
		}
	}
	return nil
}

// refusedCancel names the way on when the bus refuses a session cancel with
// a bare state_conflict: the join has joined, expired or been replaced, and
// enroll advance settles all three (D117). The conversation comes from the
// entry or the record that named the intent before the request was sent.
// Without one, the refusal stays as the bus sent it.
func (run *writeRun) refusedCancel(reply Reply) Reply {
	if run.attempt.Operation != "session.cancel" || reply.Code != contract.CodeStateConflict || string(reply.Data) != "null" {
		return reply
	}
	p := run.client.local.joinEntry(&run.store, ackIntent(run.attempt))
	if p == nil || p.ConversationRef == nil {
		return reply
	}
	way := "agent-bus enroll advance --conversation " + *p.ConversationRef
	reply = localReply(reply.Operation, contract.Refuse(reply.Code).WithCommand(way))
	reply.Command = way
	return reply
}

// discardAttempt gives up an attempt in the fixed order of AD-10. The caller
// holds the attempt lock. A failure before the record is deleted returns an
// error, and the same call can be made again. It reports whether the record
// was marked: a marked record is never sent.
func (c *Client) discardAttempt(a *attemptRecord) (marked bool, err error) {
	l := c.local
	// 1. Confirm the store, so that a credential it already holds isn't lost
	// once the record no longer recovers it.
	if err := l.withBearersLocked(func(*bearerStore) (bool, error) { return false, nil }); err != nil {
		return false, err
	}
	// 2. Mark the record.
	if err := c.writeRecord(a, "discarded"); err != nil {
		return false, err
	}
	// 3. Drop the pending entry. An entry with an intent is a join that waits
	// for approval, so it stays unless another entry has the same intent and
	// credential, or the credential is the conversation's stored session's.
	if err := l.mutateBearers(func(st *bearerStore) (bool, error) {
		if p := st.pending(a.Ref); p != nil && p.Intent != nil &&
			!slices.ContainsFunc(st.Sessions, func(s sessionEntry) bool {
				return s.Bearer == p.Bearer && sameString(p.ConversationRef, &s.ConversationRef)
			}) && !slices.ContainsFunc(st.Pending, func(other pendingEntry) bool {
			return other.Attempt != p.Attempt && sameString(other.Intent, p.Intent) && other.Bearer == p.Bearer
		}) {
			return false, nil
		}
		return st.dropPending(a.Ref), nil
	}); err != nil {
		return true, err
	}
	// 4. Delete the record. If only the confirmation fails, a record that
	// reappears is already marked.
	path := l.attemptFile(a.Ref)
	if unlinkAttempt(path) != nil {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return true, unsafeLocation("attempts")
		}
	}
	_ = os.Remove(l.predecessor(a.Ref))
	published("settled")
	return true, nil
}

func (run *writeRun) verifyAttachIntent(ctx context.Context, reply Reply) Reply {
	id, _ := ctx.Value(attachIntentKey{}).(string)
	if id == "" {
		return reply
	}
	if reply.Status == "ok" && ctx.Err() != nil {
		return localReply(reply.Operation, contract.Refuse(contract.CodeOutcomeUnknown))
	}
	var view membershipView
	_ = json.Unmarshal(reply.Data, &view)
	if view.Intent.ID != "" && view.Intent.ID != id ||
		reply.Status == "ok" && view.Intent.State == "joined" && !run.matchesRotation(reply) {
		return localReply(reply.Operation, contract.Refuse(contract.CodeNotMember))
	}
	if reply.Status == "ok" {
		if view.Intent.ID != id {
			return localReply(reply.Operation, contract.Refuse(contract.CodeOutcomeUnknown))
		}
		switch view.Intent.State {
		case "cancelled", "expired", "superseded":
			return localReply(reply.Operation, contract.Refuse(contract.CodeStateConflict).WithData(reply.Data))
		}
	}
	return reply
}

func (run *writeRun) verifiedRotation(reply Reply, attach ...bool) Reply {
	if reply.Status == "ok" && !run.matchesRotation(reply) &&
		!((run.continuity || len(attach) != 0 && attach[0]) && rotationWait(reply, run.session)) {
		return localReply(reply.Operation, contract.Refuse(contract.CodeOutcomeUnknown))
	}
	return reply
}

func rotationWait(reply Reply, old sessionEntry) bool {
	var view struct {
		membershipView
		Policy *struct {
			Digest string
			Policy struct {
				Project string
				Role    struct{ Role string }
			}
		}
	}
	if json.Unmarshal(reply.Data, &view) != nil || view.Session != nil || !intentID.Pattern.MatchString(view.Intent.ID) ||
		view.Intent.Scope == nil || view.Intent.Scope.Project != old.Project || view.Intent.Scope.Role != old.Role {
		return false
	}
	if view.Intent.State == "awaiting_approval" {
		return view.Intent.LaunchID != nil && contract.ValidLaunchID(*view.Intent.LaunchID) && view.Policy == nil
	}
	return view.Intent.State == "awaiting_acknowledgement" && view.Policy != nil &&
		view.Policy.Policy.Project == old.Project && view.Policy.Policy.Role.Role == old.Role &&
		hexDigest.Pattern.MatchString(view.Policy.Digest)
}

func (run *writeRun) matchesRotation(reply Reply) bool {
	if run.cmd.operation == "identity.renew" {
		return run.matchesRenewal(reply)
	}
	old := run.session
	var view membershipView
	_ = json.Unmarshal(reply.Data, &view)
	return view.Session != nil && view.Session.ID == old.Session && view.Session.Project == old.Project &&
		view.Session.Role == old.Role && view.Intent.State == "joined"
}

func (run *writeRun) matchesMembership() bool {
	scope := run.attempt.Scope
	p := run.store.pending(run.attempt.Ref)
	if run.cmd.bearer == joinBearer && p == nil {
		// A crash after promotion can leave the attempt journal behind.
		var body map[string]json.RawMessage
		_ = json.Unmarshal(run.attempt.Intent.Body, &body)
		if scope.Conversation == nil {
			return false
		}
		current, found := run.store.sessionFor(*scope.Conversation)
		if !found || sha256Hex([]byte(current.Bearer)) != fieldString(body, "bearer_sha256") {
			return false
		}
	}
	// A cleared stale join may replay with the base bearer only while there is no replacement membership.
	return scope.Session == nil || run.session.Session == *scope.Session && run.session.Project == *scope.Project ||
		run.cmd.bearer == joinBearer && run.session.Session == "" && p != nil && p.ReplacesSession == nil
}

func (c *Client) replayRotation(
	ctx context.Context,
	old sessionEntry,
	pending []pendingEntry,
	attach ...bool,
) (Reply, sessionEntry, error) {
	for _, p := range pending {
		if p.Kind != "session" || old.Session == "" ||
			!sameString(p.ConversationRef, &old.ConversationRef) || !sameString(p.ReplacesSession, &old.Session) {
			continue
		}
		reply, err := c.replay(ctx, p.Attempt, command{}, false, nil, old, attach...)
		if err == nil && reply.Code == "" {
			continue
		}
		if err != nil || reply.Status != "ok" {
			return reply, sessionEntry{}, err
		}
		if len(attach) != 0 && attach[0] && rotationWait(reply, old) {
			return reply, sessionEntry{}, nil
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

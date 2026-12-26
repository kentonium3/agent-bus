package cli

import (
	"context"
	"errors"
	"os"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// enrollRecover replays the unfinished acknowledgements of the join that this
// client acknowledged last, newest first (D117). A newer record means that the
// client went on to a newer join, so an older join's record is never replayed
// in the same run. Replay remains the replay writer, and no refusal settles a
// record here: the server can still run the original request later, so only
// the facts in a reply remove one (agent-bus#272). over gets the reply that
// named the join as over. A record whose join has no entry left is passed over
// when it is for another project or role than requested or last named (D107):
// there is no join to continue, and the record stays.
func (c *Client) enrollRecover(ctx context.Context, conversation, rerun string, requested JoinScope, over *Reply) (contract.Result, bool, error) {
	var newest attemptRecord
	tried := map[string]bool{}
	for {
		// The list is read again each time: a reply may have removed other records.
		records, err := c.local.attempts(func(a attemptRecord) bool {
			if a.Operation != "governance.acknowledge" || a.State == "settled" || a.State == "discarded" || !sameString(a.Scope.Conversation, &conversation) {
				return false
			}
			// Only a first join's acknowledgement is recovered here; any other is the operator's (D111).
			st, err := c.local.loadBearers()
			earlier, firstJoin := c.acknowledgementOwnerIn(&st, a)
			if err != nil || earlier || !firstJoin {
				return false
			}
			// A pending join in another scope is refused before the replays, or by the
			// guard that every replay passes (D107).
			intent, scope := ackIntent(a), st.pending(a.Ref).Scope
			if scope == nil || slices.ContainsFunc(st.Pending, func(p pendingEntry) bool { return p.matchesJoin(&conversation, &intent, nil) }) {
				return true
			}
			_, err = c.local.NamedRoleConflict(conversation, *scope)
			return err == nil && !scopeConflict(requested, scope)
		})
		if err != nil {
			return contract.Result{}, true, err
		}
		if newest.Ref == "" && len(records) != 0 {
			newest = records[0]
		}
		join := ackIntent(newest)
		if len(records) != 0 && ackIntent(records[0]) != join && records[0].Created > newest.Created {
			// The client went on to a newer join during this run.
			return contract.Result{}, true, &contract.Refusal{Code: contract.CodeBusy, Command: rerun, RetryAfter: 1}
		}
		next := slices.IndexFunc(records, func(a attemptRecord) bool { return ackIntent(a) == join && !tried[a.Ref] })
		if next < 0 {
			// The run proceeds to its pending-join path.
			return contract.Result{}, false, nil
		}
		ref := records[next].Ref
		tried[ref] = true
		published("chosen")
		reply, err := c.replayThen(ctx, ref, command{}, false, nil, sessionEntry{}, true)
		if err == errAttemptGone {
			// Another caller settled or discarded the attempt after this run listed
			// it, so nothing was sent for it. Every other error is this caller's own.
			err = &contract.Refusal{Code: contract.CodeBusy, Command: rerun, RetryAfter: 1}
		}
		if err != nil {
			return contract.Result{}, true, err
		}
		switch reply.Code {
		case contract.CodeOK:
			state, err := c.local.ReadConversation(conversation)
			if err != nil {
				return contract.Result{}, true, err
			}
			if state.Session == "" {
				return contract.Result{}, true, contract.Refuse(contract.CodeResponseInvalid)
			}
			if !producedBy(reply, state) {
				return contract.Result{}, true, contract.Refuse(contract.CodeStateConflict).WithCommand(rerun)
			}
			result, err := c.enrollSession(ctx, conversation, state.Session, 0)
			return result, true, err
		case contract.CodeChoiceRequired, contract.CodeStateConflict:
			// The record stays unless the reply showed that its join is over.
			if ended, _ := joinFacts(reply); ended.ID == join {
				*over = reply
			}
			continue
		case contract.CodeBusy, contract.CodeInterrupted:
			reply.Command = rerun
		}
		return contract.Result{}, true, enrollRefusal(reply, rerun)
	}
}

// acknowledgementOwner reports whether an acknowledgement attempt carries a
// mark of an earlier session, and whether it is a first join's: it has its
// own pending entry, the credential copy, and no mark (D117). The join's own
// entry may be gone. The marks are a journal session, a predecessor file (also
// one that can't be read) and a candidate for the intent that replaces a
// session or whose retained join journal names one (also one that can't be
// read). An earlier client's stale-join fallback kept the old intent and
// cleared the replacement, so the journal of that join is the only mark left.
func (c *Client) acknowledgementOwner(a attemptRecord) (earlier, firstJoin bool) {
	st, err := c.local.loadBearers()
	earlier, firstJoin = c.acknowledgementOwnerIn(&st, a)
	return earlier || err != nil, firstJoin
}

// acknowledgementOwnerIn is acknowledgementOwner on a store that was read.
func (c *Client) acknowledgementOwnerIn(st *bearerStore, a attemptRecord) (earlier, firstJoin bool) {
	if _, err := platform.ReadOwnerFile(c.local.predecessor(a.Ref)); a.Scope.Session != nil || !errors.Is(err, os.ErrNotExist) {
		return true, false
	}
	intent := ackIntent(a)
	for _, p := range st.Pending {
		if p.Kind == "session" && sameString(p.ConversationRef, a.Scope.Conversation) && sameString(p.Intent, &intent) {
			join, unread := c.local.readAttempt(p.Attempt)
			earlier = earlier || p.ReplacesSession != nil || join.Scope.Session != nil || unread != nil && !errors.Is(unread, os.ErrNotExist)
		}
	}
	own := st.pending(a.Ref)
	return earlier, !earlier && own != nil && own.Intent == nil && sameString(own.ConversationRef, a.Scope.Conversation)
}

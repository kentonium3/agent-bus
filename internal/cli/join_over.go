package cli

import (
	"encoding/json"
	"slices"

	"github.com/kentonium3/agent-bus/internal/core"
)

// joinFacts reads what a complete reply says about the conversation's joins
// (D117): the join that is over, and the join that is open. An open join
// means that every other first join of the conversation is over. A reply that
// the bus marked as replayed never says which join is open now, and a state
// that the client doesn't know says nothing.
func joinFacts(reply Reply) (over core.IntentView, open string) {
	var result membershipView
	if json.Unmarshal(reply.Data, &result) != nil || !intentID.Pattern.MatchString(result.Intent.ID) {
		return over, ""
	}
	switch result.Intent.State {
	case "cancelled", "expired", "superseded":
		over = result.Intent
	case "offered", "available", "choosing_workspace", "awaiting_approval", "awaiting_acknowledgement":
		if !reply.Replayed {
			open = result.Intent.ID
		}
	}
	return over, open
}

// ackIntent returns the join intent that an acknowledgement's or a cancel's record names.
func ackIntent(a attemptRecord) string {
	var body struct{ Intent string }
	_ = json.Unmarshal(a.Intent.Body, &body)
	return body.Intent
}

// copyKept reports whether p is the credential copy of an acknowledgement
// whose record isn't confirmed gone. Such a copy stays (D117).
func (l *Local) copyKept(p pendingEntry) bool {
	a, err := l.readAttempt(p.Attempt)
	return p.Intent == nil && (err != nil || a.Operation == "governance.acknowledge") && !l.attemptGone(p.Attempt)
}

// dropRecord removes another command's record under its attempt lock. The
// lock is tried once and never waited for, because the caller may hold its
// own attempt lock. The record goes only if still holds for it as read under
// the lock. A busy or changed record stays for the next clean-up.
func (c *Client) dropRecord(ref string, dropPending bool, still func(attemptRecord) bool) {
	unlock, err := c.local.lockAttemptWithin(ref, true, 0)
	if err != nil {
		return
	}
	defer unlock()
	if a, err := c.local.readAttempt(ref); err == nil && still(a) {
		_ = c.local.settle(ref, dropPending)
	}
}

// dropAcknowledgements removes the unfinished acknowledgements of the first
// joins of conversation that over selects by intent, each with its copy: the
// record first. It considers only a copy that is in before, the store as the
// command read it before it sent its request, and never own, the caller's
// record. A record with a mark of an earlier session stays the operator's
// (D111).
func (c *Client) dropAcknowledgements(before *bearerStore, conversation, own string, over func(intent string) bool) {
	for _, p := range before.Pending {
		if p.Attempt == own || p.Kind != "session" || p.Intent != nil || !sameString(p.ConversationRef, &conversation) {
			continue
		}
		c.dropRecord(p.Attempt, true, func(a attemptRecord) bool {
			if a.Operation != "governance.acknowledge" || a.State == "settled" || a.State == "discarded" ||
				!sameString(a.Scope.Conversation, &conversation) || !over(ackIntent(a)) {
				return false
			}
			_, firstJoin := c.acknowledgementOwner(a)
			return firstJoin
		})
	}
}

// dropFirstJoins cleans up once session is saved for conversation (D117). It
// touches only what was in before, the store as read before the request that
// showed the session, and does nothing unless that session is still saved.
//
// With intent, an acknowledgement of that join returned the session: the
// join's other unfinished acknowledgements go, and own is the caller's
// record. The reply may be a saved one, so it says nothing about other joins.
//
// Without intent, the bus showed the session as live, so no first join of the
// conversation is open: every unfinished acknowledgement and every unanswered
// session.join of a first join goes, and then their entries in one store
// change, if they still name the intent they named in before. The bus showed
// the session after before was read, so those joins stay over even if the
// saved session changes meanwhile, and a record of the session's own join can
// only return that session. The caller holds no attempt lock.
func (c *Client) dropFirstJoins(before *bearerStore, conversation, session, intent, own string) error {
	saved := func(st *bearerStore) bool {
		current, _ := st.sessionFor(conversation)
		return session != "" && current.Session == session
	}
	left := func(p pendingEntry) bool {
		return p.Kind == "session" && p.ReplacesSession == nil && sameString(p.ConversationRef, &conversation)
	}
	st, err := c.local.loadBearers()
	if err != nil || !saved(&st) || !slices.ContainsFunc(before.Pending, left) {
		return err
	}
	c.dropAcknowledgements(before, conversation, own, func(named string) bool { return intent == "" || named == intent })
	if intent != "" {
		return nil
	}
	for _, p := range before.Pending {
		if left(p) {
			c.dropRecord(p.Attempt, false, func(a attemptRecord) bool {
				return a.Operation == "session.join" && a.Scope.Session == nil && sameString(a.Scope.Conversation, &conversation)
			})
		}
	}
	return c.local.mutateBearers(func(st *bearerStore) (bool, error) {
		size := len(st.Pending)
		if saved(st) {
			st.Pending = slices.DeleteFunc(st.Pending, func(p pendingEntry) bool {
				old := before.pending(p.Attempt)
				return left(p) && old != nil && sameString(old.Intent, p.Intent) && c.local.attemptGone(p.Attempt)
			})
		}
		return size != len(st.Pending), nil
	})
}

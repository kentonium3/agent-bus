package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// enrollRecover reads the existing journal; replay remains the replay writer.
func (c *Client) enrollRecover(ctx context.Context, conversation, rerun string) (contract.Result, bool, error) {
	path, err := c.local.stateFile("attempts", "candidate", ".json", false)
	if err != nil {
		return contract.Result{}, true, err
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if errors.Is(err, os.ErrNotExist) {
		return contract.Result{}, false, nil
	}
	if err != nil {
		return contract.Result{}, true, unsafeLocation("attempts")
	}
	var newest attemptRecord
	for _, entry := range entries {
		ref, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !attemptRef.Pattern.MatchString(ref) {
			continue
		}
		a, err := c.local.readAttempt(ref)
		// Settlement can remove a journal entry between listing and reading it.
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return contract.Result{}, true, err
		}
		if a.Operation != "governance.acknowledge" || a.State == "settled" || a.State == "discarded" || !sameString(a.Scope.Conversation, &conversation) {
			continue
		}
		// Only a first join's acknowledgement is recovered here; any other is the operator's (D111).
		if earlier, firstJoin := c.acknowledgementOwner(a); earlier || !firstJoin {
			continue
		}
		// Multiple retained acknowledgements: replay the newest, without merging them.
		if a.Created > newest.Created || a.Created == newest.Created && a.Ref > newest.Ref {
			newest = a
		}
	}
	if newest.Ref == "" {
		return contract.Result{}, false, nil
	}
	// Only choice_required and state_conflict settle the attempt: the server's
	// handler sends them after it found no saved receipt, so the original request
	// minted no session (it may have committed a choice_required). Any other
	// reply says nothing about that request and keeps the only record that
	// recovers a minted session. The replay holds the attempt lock through the
	// check and the delete, so that no other process replays the record in
	// between (agent-bus#270).
	published("chosen")
	conclusive := false
	reply, err := c.replayThen(ctx, newest.Ref, command{}, false, nil, sessionEntry{}, func(reply Reply) error {
		if reply.Code != contract.CodeChoiceRequired && reply.Code != contract.CodeStateConflict {
			return nil
		}
		conclusive = true
		// A writer that overlapped the scan has published its marks by now.
		if earlier, _ := c.acknowledgementOwner(newest); earlier {
			return nil
		}
		return c.local.settle(newest.Ref, false, false)
	})
	// Another caller settled the attempt while this one waited for its lock, so
	// nothing was sent for it: use the session that caller saved, or look again.
	_, gone := c.local.readAttempt(newest.Ref)
	waited := err != nil && errors.Is(gone, os.ErrNotExist)
	if err != nil && !waited {
		return contract.Result{}, true, err
	}
	if waited || reply.Code == contract.CodeOK {
		state, err := c.local.ReadConversation(conversation)
		if err != nil {
			return contract.Result{}, true, err
		}
		if state.Session == "" {
			if waited {
				return c.enrollRecover(ctx, conversation, rerun)
			}
			return contract.Result{}, true, contract.Refuse(contract.CodeResponseInvalid)
		}
		result, err := c.enrollSession(ctx, conversation, state.Session, 0)
		return result, true, err
	}
	if conclusive {
		// The run proceeds to its pending-join path.
		return contract.Result{}, false, nil
	}
	if reply.Code == contract.CodeBusy || reply.Code == contract.CodeInterrupted {
		reply.Command = rerun
	}
	return contract.Result{}, true, enrollRefusal(reply, rerun)
}

// acknowledgementOwner reports whether an acknowledgement attempt carries a
// mark of an earlier session, and whether a first-join candidate holds its
// intent. The marks are a journal session, a predecessor file (also one that
// can't be read) and a candidate for the intent that replaces a session or
// whose retained join journal names one (also one that can't be read). An
// earlier client's stale-join fallback kept the old intent and cleared the
// replacement, so the journal of that join is the only mark left.
func (c *Client) acknowledgementOwner(a attemptRecord) (earlier, firstJoin bool) {
	if _, err := platform.ReadOwnerFile(c.local.predecessor(a.Ref)); a.Scope.Session != nil || !errors.Is(err, os.ErrNotExist) {
		return true, false
	}
	var body map[string]json.RawMessage
	_ = json.Unmarshal(a.Intent.Body, &body)
	intent := fieldString(body, "intent")
	st, err := c.local.loadBearers()
	for _, p := range st.Pending {
		if p.Kind == "session" && sameString(p.ConversationRef, a.Scope.Conversation) && sameString(p.Intent, &intent) {
			join, unread := c.local.readAttempt(p.Attempt)
			earlier, firstJoin = earlier || p.ReplacesSession != nil || join.Scope.Session != nil || unread != nil && !errors.Is(unread, os.ErrNotExist), true
		}
	}
	return earlier || err != nil, firstJoin && !earlier
}

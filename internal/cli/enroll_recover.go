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

// enrollRecover reads the existing journal; ReplayAttempt remains the replay writer.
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
	reply, err := c.ReplayAttempt(ctx, newest.Ref)
	if err != nil {
		return contract.Result{}, true, err
	}
	if reply.Code == contract.CodeOK {
		state, err := c.local.ReadConversation(conversation)
		if err != nil {
			return contract.Result{}, true, err
		}
		if state.Session == "" {
			return contract.Result{}, true, contract.Refuse(contract.CodeResponseInvalid)
		}
		result, err := c.enrollSession(ctx, conversation, state.Session, 0)
		return result, true, err
	}
	if contract.Status(reply.Code) == "uncertain" {
		return contract.Result{}, true, enrollRefusal(reply, rerun)
	}
	// Replay retains refusals for the explicit --attempt interface; enrollment
	// settles a definite refusal before proceeding to its pending-join path.
	// A writer that overlapped the scan has published its marks by now.
	if earlier, _ := c.acknowledgementOwner(newest); earlier {
		return contract.Result{}, false, nil
	}
	if err := c.local.settle(newest.Ref, false, false); err != nil {
		return contract.Result{}, true, err
	}
	return contract.Result{}, false, nil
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

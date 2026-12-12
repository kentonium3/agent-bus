package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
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
	if err := c.local.settle(newest.Ref, false, false); err != nil {
		return contract.Result{}, true, err
	}
	return contract.Result{}, false, nil
}

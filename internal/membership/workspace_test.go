package membership

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestFirstUseWorkspaceJoin(t *testing.T) {
	s, store, principal := joinStore(t, governance.Families()...)
	s.SetWorkspaces(governance.New(store.Owner("governance"), nil, governance.Deps{}))

	body := joinRequest("worker")
	delete(body, "workspace_ref")
	omitted, _ := mustJoin(t, s, store, principal, 1, body)
	if omitted.Intent.State != intentWorkspace {
		t.Fatalf("join without a reference: got %s, want %s", omitted.Intent.State, intentWorkspace)
	}
	body["workspace_ref"] = "example-first-clone"
	first, _ := mustJoin(t, s, store, principal, 2, body)
	if first.Intent.State != intentAck || first.Intent.ID != omitted.Intent.ID {
		t.Fatalf("first reference on the existing intent: got %+v", first.Intent)
	}

	body["conversation_ref"] = "example-other-conversation"
	body["bearer_sha256"] = exampleOtherHash
	body["workspace_ref"] = "example-other-clone"
	different, _ := mustJoin(t, s, store, principal, 3, body)
	if different.Intent.State != intentWorkspace {
		t.Fatalf("join with a different reference: got %s, want %s", different.Intent.State, intentWorkspace)
	}
}

func TestConcurrentFirstUseWorkspaceJoins(t *testing.T) {
	s, store, principal := joinStore(t, governance.Families()...)
	owner := store.Owner("governance")
	s.SetWorkspaces(governance.New(owner, nil, governance.Deps{}))

	type attempt struct {
		reference string
		result    contract.Result
		err       error
	}
	start := make(chan struct{})
	ready := make(chan struct{}, 2)
	results := make(chan attempt, 2)
	for i, hash := range []string{exampleJoinHash, exampleOtherHash} {
		reference := fmt.Sprintf("example-clone-%d", i)
		body := joinRequest("worker")
		body["conversation_ref"] = fmt.Sprintf("example-conversation-%d", i)
		body["bearer_sha256"], body["workspace_ref"] = hash, reference
		go func() {
			ready <- struct{}{}
			<-start
			result, err := callMembership(t, store, principal, exampleTime, s.join, body)
			results <- attempt{reference, result, err}
		}()
	}
	<-ready
	<-ready
	close(start)
	attempts := []attempt{<-results, <-results}
	byState := make(map[string]attempt, len(attempts))
	for _, attempt := range attempts {
		if attempt.err != nil || attempt.result.Code != contract.CodeOK {
			t.Fatalf("join for %s: %+v, %v", attempt.reference, attempt.result, attempt.err)
		}
		byState[attempt.result.Data.(joinData).Intent.State] = attempt
	}
	winner, approved := byState[intentAck]
	loser, choosing := byState[intentWorkspace]
	if !approved || !choosing {
		t.Fatalf("wanted one approved join and one choosing_workspace join, got %+v", byState)
	}

	mustView(t, store, func(tx *storage.Tx) error {
		winningIntent := readIntent(t, s, tx, winner.result.Data.(joinData).Intent.ID)
		losingIntent := readIntent(t, s, tx, loser.result.Data.(joinData).Intent.ID)
		if winningIntent.State != intentAck || winningIntent.Workspace == nil || winningIntent.Workspace.MappingID == nil ||
			losingIntent.State != intentWorkspace || losingIntent.Workspace == nil || losingIntent.Workspace.MappingID != nil {
			t.Fatalf("persisted intents: winner=%+v, loser=%+v", winningIntent, losingIntent)
		}
		count := 0
		err := owner.In(tx).Scan("approvals", nil, func(_ []any, raw []byte) error {
			count++
			var approval map[string]any
			if err := json.Unmarshal(raw, &approval); err != nil {
				return err
			}
			if approval["id"] != *winningIntent.Workspace.MappingID || approval["kind"] != "workspace_mapping" ||
				approval["approved_by"] != "first_use" || approval["state"] != "approved" ||
				approval["bound_to"] != winningIntent.ID || approval["base"] != principal.CredentialID ||
				approval["project"] != exampleProject || approval["workspace_ref"] != winner.reference {
				t.Errorf("approval does not match the winning join: %+v", approval)
			}
			return nil
		})
		if count != 1 {
			t.Errorf("stored approvals: got %d, want 1", count)
		}
		return err
	})
}

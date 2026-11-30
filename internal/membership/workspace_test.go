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

func TestScopedJoinUsesPendingMenuReference(t *testing.T) {
	for _, tc := range []struct {
		name, recorded, presented, wantState, wantReference string
		menuAnswer, otherBase                               bool
		lateReference                                       string
	}{
		{name: "verbatim menu", recorded: "recorded", wantState: intentAck, wantReference: "recorded", menuAnswer: true},
		{name: "verbatim menu after unscoped retry", lateReference: "recorded", wantState: intentAck, wantReference: "recorded", menuAnswer: true},
		{name: "scope only", recorded: "recorded", wantState: intentAck, wantReference: "recorded"},
		{name: "explicit override", recorded: "recorded", presented: "explicit", wantState: intentAck, wantReference: "explicit", menuAnswer: true},
		{name: "no stored reference", wantState: intentWorkspace, menuAnswer: true},
		{name: "other base", recorded: "recorded", wantState: intentWorkspace, otherBase: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, principal := joinStore(t, governance.Families()...)
			owner := store.Owner("governance")
			s.SetWorkspaces(governance.New(owner, nil, governance.Deps{}))
			menuBody := joinRequest("")
			if tc.recorded != "" {
				menuBody["workspace_ref"] = tc.recorded
			}
			menu, _ := mustJoin(t, s, store, principal, 1, menuBody)
			if tc.lateReference != "" {
				menuBody["workspace_ref"] = tc.lateReference
				reused, _ := mustJoin(t, s, store, principal, 2, menuBody)
				if reused.Intent.ID != menu.Intent.ID || reused.Intent.State != intentAvailable {
					t.Fatalf("unscoped retry did not reuse the available intent: %+v", reused.Intent)
				}
			}
			body := joinRequest("worker")
			delete(body, "workspace_ref")
			if tc.presented != "" {
				body["workspace_ref"] = tc.presented
			}
			if tc.otherBase {
				principal.CredentialID = exampleID('c', 2)
				body["from_intent"] = menu.Intent.ID
				refuseMembership(t, store, principal, s.join, body, contract.CodeNotFound, "", false)
				delete(body, "from_intent")
			}
			if tc.menuAnswer {
				body["from_intent"] = menu.Intent.ID
			}
			scoped, _ := mustJoin(t, s, store, principal, 3, body)
			if scoped.Intent.State != tc.wantState {
				t.Fatalf("scoped join state = %s, want %s", scoped.Intent.State, tc.wantState)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, scoped.Intent.ID)
				if tc.wantReference == "" {
					if r.Workspace != nil {
						t.Fatalf("scoped intent picked up workspace %+v", r.Workspace)
					}
					return nil
				}
				if r.Workspace == nil || r.Workspace.Reference != tc.wantReference || r.Workspace.MappingID == nil {
					t.Fatalf("scoped intent workspace = %+v, want mapping for %q", r.Workspace, tc.wantReference)
				}
				raw, ok, err := owner.In(tx).Get("approvals", []any{*r.Workspace.MappingID})
				if err != nil || !ok {
					t.Fatalf("first-use mapping missing: %v", err)
				}
				var mapping map[string]any
				if err := json.Unmarshal(raw, &mapping); err != nil {
					return err
				}
				if mapping["approved_by"] != "first_use" || mapping["workspace_ref"] != tc.wantReference ||
					mapping["base"] != principal.CredentialID || mapping["bound_to"] != scoped.Intent.ID {
					t.Fatalf("wrong first-use mapping: %+v", mapping)
				}
				return nil
			})
		})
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

package membership

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// ownedScopes says which roles own commitments, one scope at a time.
type ownedScopes struct {
	*fakeLeadHook
	owned map[core.IntentScope]bool
}

func (o ownedScopes) RoleOwnsCommitments(_ *storage.Tx, project, role string) (bool, error) {
	return o.owned[core.IntentScope{Project: project, Role: role}], nil
}

// joinChoicesStore is the join fixture with three projects. The roles are in
// the order the policy reader gives them: by project, then by role name, so
// example-orchard lists a role before its lead.
func joinChoicesStore(t *testing.T) (*Service, *storage.Store, op.Principal) {
	t.Helper()
	s, store, p := joinStore(t)
	published := []core.ProjectRole{
		{Project: "example-harbor", Role: "lead", Limit: 1},
		{Project: "example-harbor", Role: "worker", Limit: 2},
		{Project: "example-meadow", Role: "lead", Limit: 1},
		{Project: "example-meadow", Role: "worker", Limit: 1},
		{Project: "example-orchard", Role: "auditor", Limit: 1},
		{Project: "example-orchard", Role: "lead", Limit: 1},
		{Project: "example-orchard", Role: "steward", Limit: 2},
		{Project: "example-pier", Role: "lead", Limit: 2},
	}
	policies := s.deps.Policies.(*fakePolicies)
	policies.RolesFunc = func(*storage.Tx) ([]core.ProjectRole, error) { return published, nil }
	policies.RoleFunc = func(_ *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
		for _, r := range published {
			if r.Project == project && r.Role == role {
				return core.RoleEntry{Role: role, Limit: r.Limit, Instructions: "Example instructions"}, true, nil
			}
		}
		return core.RoleEntry{}, false, nil
	}
	s.deps.LeadHook = ownedScopes{&fakeLeadHook{}, map[core.IntentScope]bool{{Project: "example-orchard", Role: "steward"}: true}}

	lease, launchDeadline := exampleTime.Add(time.Hour), contract.FormatTime(exampleTime.Add(time.Minute))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		for n, scope := range []core.IntentScope{
			{Project: "example-harbor", Role: "worker"},
			{Project: "example-meadow", Role: "lead"},
			{Project: "example-meadow", Role: "worker"},
			{Project: "example-orchard", Role: "steward"},
			{Project: "example-pier", Role: "lead"},
		} {
			id, conversation := exampleID('s', n+1), fmt.Sprintf("example-holder-%d", n+1)
			r := sessionRecord{RecordMeta: storage.RecordMeta{ID: id}, Agent: p.AgentID, ConversationRef: conversation,
				Project: scope.Project, Role: scope.Role, State: "idle", Presence: "idle", Restriction: "none",
				LeaseDeadline: contract.FormatTime(lease), Incarnation: 1}
			if err := s.saveSession(tx, &r); err != nil {
				return err
			}
			if err := s.replaceDeadline(tx, core.RuleSessionLease, id, nil, &lease); err != nil {
				return err
			}
			if err := s.putSessionByConversation(tx, p.AgentID, conversation, id); err != nil {
				return err
			}
		}
		// A live launch reserves the auditor's one place: no holder yet.
		workspace := "/example"
		if err := s.saveSeat(tx, seatRecord{RecordMeta: storage.RecordMeta{ID: "seat-a"}, State: "starting",
			seatConfiguration: seatConfiguration{Project: "example-orchard", Role: "auditor", Machine: "example", Backend: "terminal", Provider: "claude_code", Workspace: &workspace},
			Reservation: &seatLaunch{seatLaunchView: seatLaunchView{ID: exampleID('l', 1), Conversation: "example-launched", Mode: "new",
				ReservedAt: contract.FormatTime(exampleTime), Deadline: launchDeadline, Dispatch: "completed", Process: "alive"},
				Launcher: exampleID('c', 9), Proof: exampleJoinHash}}); err != nil {
			return err
		}
		// Another conversation's open intent, waiting to be assigned.
		return s.saveIntent(tx, &intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 7)}, State: intentAvailable,
			Principal: intentPrincipal{Agent: p.AgentID, Base: p.CredentialID}, ConversationRef: "example-other-conversation",
			Hat: s.deps.Hat, Origin: s.deps.Origin, Choices: []intentChoice{}, Deadline: contract.FormatTime(lease), BearerSHA256: exampleJoinHash})
	})
	return s, store, p
}

// intentBytes is every stored join intent, key and raw record, in scan order.
func intentBytes(t *testing.T, s *Service, store *storage.Store) (generation uint64, intents [][]byte) {
	t.Helper()
	mustView(t, store, func(tx *storage.Tx) error {
		generation = tx.Generation()
		return s.owned.In(tx).Scan("join_intents", nil, func(key []any, raw []byte) error {
			intents = append(intents, append([]byte(fmt.Sprint(key)+"="), raw...))
			return nil
		})
	})
	return generation, intents
}

// Risk: reading the choices writes something, so a look at the form starts,
// supersedes or queues a join (C-006); a role whose last place is reserved, or
// one held at 1 by its commitments, is shown as accepting and the scoped join
// that follows is refused (R2-new2); a pair that is not accepting is dropped,
// so the operator never learns why a project is missing (FR-004); or the pairs
// come in the policy reader's order and not lead first (D1).
//
// The reserved auditor (no holder, limit 1) and the steward (one holder,
// setting 2, held at 1) are open by the join menu's holder count, so both rows
// fail if the read copies the menu.
//
// Post-merge review F6: example-pier's lead has one holder and a limit of 2.
// It accepts another holder, so it is listed as accepting (slice 1's admission
// capacity); the row fails if "lead" is read as "taken once anyone holds it".
func TestJoinChoicesWritesNothing(t *testing.T) {
	s, store, p := joinChoicesStore(t)
	generationBefore, intentsBefore := intentBytes(t, s, store)
	if len(intentsBefore) != 1 {
		t.Fatalf("fixture intents = %d, want the other conversation's one", len(intentsBefore))
	}

	var result contract.Result
	// A read-only transaction, as the transport gives a PureRead operation:
	// any write fails the call.
	mustView(t, store, func(tx *storage.Tx) (err error) {
		tx.SetNow(exampleTime.Add(time.Second))
		result, err = s.joinChoices(&op.Call{Tx: tx, Now: tx.Now(), Principal: p})
		return err
	})

	generationAfter, intentsAfter := intentBytes(t, s, store)
	if generationAfter != generationBefore {
		t.Errorf("store generation %d -> %d: the read wrote", generationBefore, generationAfter)
	}
	if len(intentsAfter) != len(intentsBefore) || !bytes.Equal(intentsAfter[0], intentsBefore[0]) {
		t.Errorf("join intents changed:\nbefore %s\nafter  %s", intentsBefore, intentsAfter)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		for _, project := range []string{"example-harbor", "example-meadow", "example-orchard", "example-pier"} {
			// One waiting agent: the other conversation's intent, which names no project.
			if waiting, err := s.Waiting(tx, project); err != nil || len(waiting) != 1 {
				t.Errorf("waiting for %s = %+v, %v; want only the fixture's entry", project, waiting, err)
			}
		}
		return nil
	})

	want := []joinPair{
		{Project: "example-harbor", Role: "lead", Accepting: true},
		{Project: "example-harbor", Role: "worker", Accepting: true},
		{Project: "example-meadow", Role: "lead", Reason: "lead_taken"},
		{Project: "example-meadow", Role: "worker", Reason: "role_full"},
		{Project: "example-orchard", Role: "lead", Accepting: true},
		{Project: "example-orchard", Role: "auditor", Reason: "role_full"},
		{Project: "example-orchard", Role: "steward", Reason: "role_full"},
		{Project: "example-pier", Role: "lead", Accepting: true},
	}
	data, _ := result.Data.(map[string]any)
	if got, _ := data["pairs"].([]joinPair); result.Code != contract.CodeOK || !reflect.DeepEqual(got, want) {
		t.Fatalf("join.choices = %s, %+v\nwant %+v", result.Code, result.Data, want)
	}
}

// Risk (NFR-004, FR-007): the form shows the wrong reason. A full project is
// stated before a held lead, because a free lead place would not help; and a
// pair with room that this agent's name cannot fit is not accepting for it,
// while a full pair keeps its own reason.
func TestJoinChoicesReasons(t *testing.T) {
	s, store, _ := joinChoicesStore(t)
	s.deps.Policies = limitedPolicies{s.deps.Policies.(*fakePolicies), map[string]int{"example-meadow": 2}}
	// 30 characters: no pair of the fixture leaves room for it.
	long := namedAgent(t, s, store, 22, "example-machine-abcdefghijklmn", "claude_code")
	var result contract.Result
	mustView(t, store, func(tx *storage.Tx) (err error) {
		tx.SetNow(exampleTime.Add(time.Second))
		result, err = s.joinChoices(&op.Call{Tx: tx, Now: tx.Now(), Principal: long})
		return err
	})
	want := []joinPair{
		{Project: "example-harbor", Role: "lead", Reason: "name_too_long"},
		{Project: "example-harbor", Role: "worker", Reason: "name_too_long"},
		{Project: "example-meadow", Role: "lead", Reason: "project_full"},
		{Project: "example-meadow", Role: "worker", Reason: "project_full"},
		{Project: "example-orchard", Role: "lead", Reason: "name_too_long"},
		{Project: "example-orchard", Role: "auditor", Reason: "role_full"},
		{Project: "example-orchard", Role: "steward", Reason: "role_full"},
		{Project: "example-pier", Role: "lead", Reason: "name_too_long"},
	}
	if got, _ := result.Data.(map[string]any)["pairs"].([]joinPair); !reflect.DeepEqual(got, want) {
		t.Fatalf("join.choices = %+v\nwant %+v", got, want)
	}
}

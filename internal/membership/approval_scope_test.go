package membership

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func assertApprovalChoices(t *testing.T, id, role string, choices []intentChoice) {
	t.Helper()
	command := fmt.Sprintf("agent-bus project configure --project example-project --approve-intent %s --role %s", id, role)
	if len(choices) != 2 ||
		choices[0].Number != 1 || choices[0].Approver != "operator" || choices[0].Label != "Operator approves this join" ||
		choices[0].Command == nil || *choices[0].Command != command ||
		choices[1].Number != 2 || choices[1].Approver != "agent" || choices[1].Label != "Wait for approval" || choices[1].Command != nil {
		t.Fatalf("approval choices = %+v, want %q and wait", choices, command)
	}
}

func assertApprovalWait(t *testing.T, s *Service, store *storage.Store, id string, choices []intentChoice) {
	t.Helper()
	mustView(t, store, func(tx *storage.Tx) error {
		r := readIntent(t, s, tx, id)
		if r.State != intentApproval || r.PresentedDigest != nil || r.Session != nil {
			t.Fatalf("expected waiting intent with no digest or session, got %+v", r)
		}
		assertApprovalChoices(t, id, r.Scope.Role, choices)
		assertApprovalChoices(t, id, r.Scope.Role, r.Choices)
		return nil
	})
}

func TestInvalidApprovalFirstContact(t *testing.T) {
	for _, tc := range []struct {
		name, project, role string
		read                bool
	}{
		{name: "legacy acknowledgement"},
		{name: "legacy equal-digest read", read: true},
		{name: "scope-only mint guard", project: exampleProject, role: "worker"},
		{name: "mismatched equal-digest read", project: "other-project", role: "lead", read: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, p := joinStore(t)
			body := joinRequest("lead")
			join, _ := mustJoin(t, s, store, p, 1, body)
			id := join.Intent.ID
			approval := enableApproval(t, s, store, id)
			approval.Project, approval.Role = tc.project, tc.role
			enableMint(s)
			s.deps.LeadHook = &fakeLeadHook{LeadArrivedFunc: func(*storage.Tx, string, string, time.Time) error { return nil }}

			var choices []intentChoice
			if tc.read {
				got, _ := mustJoin(t, s, store, p, 3, body)
				if got.Intent.ID != id || got.Intent.State != intentApproval || got.Policy != nil || got.Session != nil {
					t.Fatalf("join read = %+v", got)
				}
				choices = got.Choices
			} else {
				got := refuseMembership(t, store, p, s.acknowledge, ackRequest(id), contract.CodeChoiceRequired, "", true)
				data := got.Data.(map[string]any)
				if data["intent"].(core.IntentView).State != intentApproval {
					t.Fatalf("acknowledgement refusal = %+v", data)
				}
				choices = data["choices"].([]intentChoice)
			}
			assertApprovalWait(t, s, store, id, choices)
			mustView(t, store, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, id)
				occupied, err := s.occupiedSlots(tx)
				if err == nil && (len(occupied) != 0 || r.Approval == nil || *r.Approval != approval.ID || approval.State != "approved") {
					t.Fatalf("recovery changed the grant or created a session: approval=%+v intent=%+v slots=%v", approval, r, occupied)
				}
				return err
			})
		})
	}
}

func TestApprovalRequirementAdded(t *testing.T) {
	for _, entry := range []string{"join read", "old-digest acknowledgement"} {
		t.Run(entry, func(t *testing.T) {
			s, store, p := joinStore(t)
			body := joinRequest("worker")
			initial, _ := mustJoin(t, s, store, p, 1, body)
			if initial.Intent.State != intentAck || initial.Policy == nil {
				t.Fatalf("initial join = %+v", initial)
			}
			changeJoinDigest(s)
			setWorkerApprovalRequirement(s, true)

			id := initial.Intent.ID
			if entry == "join read" {
				got, _ := mustJoin(t, s, store, p, 3, body)
				assertApprovalWait(t, s, store, id, got.Choices)
				if got.Intent.ID != id || got.Intent.State != intentApproval || got.Policy != nil || got.Session != nil {
					t.Fatalf("join read after approval became required = %+v", got)
				}
				return
			}
			refusal := refuseMembership(t, store, p, s.acknowledge, ackRequest(id), contract.CodeChoiceRequired, "", true)
			data := refusal.Data.(map[string]any)
			assertApprovalWait(t, s, store, id, data["choices"].([]intentChoice))
			if intent := data["intent"].(core.IntentView); intent.ID != id || intent.State != intentApproval {
				t.Fatalf("acknowledgement after approval became required = %+v", data)
			}
		})
	}
}

func TestApprovalRequirementRemoved(t *testing.T) {
	s, store, p := joinStore(t)
	body := joinRequest("worker")
	setWorkerApprovalRequirement(s, true)
	initial, _ := mustJoin(t, s, store, p, 1, body)
	id := initial.Intent.ID
	assertApprovalWait(t, s, store, id, initial.Choices)
	changeJoinDigest(s)
	setWorkerApprovalRequirement(s, false)

	got, _ := mustJoin(t, s, store, p, 3, body)
	if got.Intent.ID != id || got.Intent.State != intentAck || got.Policy == nil || got.Session != nil {
		t.Fatalf("join read after approval was dropped = %+v", got)
	}
	policy := got.Policy.(map[string]any)
	if *policy["digest"].(*string) != exampleOtherHash || policy["policy"].(map[string]any)["role"].(core.RoleEntry).NeedsApproval {
		t.Fatalf("presented policy = %+v, want current optional-role policy", policy)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		r := readIntent(t, s, tx, id)
		if r.State != intentAck || r.PresentedDigest == nil || *r.PresentedDigest != exampleOtherHash {
			t.Fatalf("stored intent after approval was dropped = %+v", r)
		}
		return nil
	})
}

func setWorkerApprovalRequirement(s *Service, needsApproval bool) {
	policies := s.deps.Policies.(*fakePolicies)
	role := policies.RoleFunc
	policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
		entry, ok, err := role(tx, project, name)
		if project == exampleProject && name == "worker" {
			entry.NeedsApproval = needsApproval
		}
		return entry, ok, err
	}
}

func TestRefreshStoredApprovalChoices(t *testing.T) {
	for _, entry := range []string{"pending read", "premature acknowledgement", "stale menu"} {
		t.Run(entry, func(t *testing.T) {
			s, store, p := joinStore(t)
			body := joinRequest("lead")
			join, _ := mustJoin(t, s, store, p, 1, body)
			id := join.Intent.ID
			mustUpdate(t, store, exampleTime.Add(2*time.Second), func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, id)
				oldCommand := strings.TrimSuffix(*r.Choices[0].Command, " --role lead")
				r.Choices[0].Command = &oldCommand
				return s.saveIntent(tx, &r)
			})

			var choices []intentChoice
			switch entry {
			case "pending read":
				got, _ := mustJoin(t, s, store, p, 3, body)
				choices = got.Choices
			case "premature acknowledgement":
				got := refuseMembership(t, store, p, s.acknowledge, ackRequest(id), contract.CodeChoiceRequired, "", false)
				choices = got.Data.(map[string]any)["choices"].([]intentChoice)
			case "stale menu":
				body["from_intent"] = id
				got := refuseMembership(t, store, p, s.join, body, contract.CodeChoiceRequired, "", false)
				choices = got.Data.(map[string]any)["choices"].([]intentChoice)
			}
			assertApprovalChoices(t, id, "lead", choices)
		})
	}
}

func wireScopeApprovalTest(t *testing.T) (*Service, *storage.Store, *storage.Owned, op.Principal, func(*op.Call) (contract.Result, error)) {
	t.Helper()
	s, store, base := joinStore(t, governance.Families()...)
	owner := store.Owner("governance")
	gov := governance.New(owner, nil, governance.Deps{Intents: s})
	s.SetWorkspaces(gov)
	policies := s.deps.Policies.(*fakePolicies)
	policies.ApprovalFunc = gov.Approval
	policies.ConsumeApprovalFunc = gov.ConsumeApproval
	enableMint(s)
	s.deps.LeadHook = &fakeLeadHook{LeadArrivedFunc: func(*storage.Tx, string, string, time.Time) error { return nil }}
	for _, operation := range gov.Ops() {
		if operation.Name == "project.configure" {
			return s, store, owner, base, operation.Handle
		}
	}
	t.Fatal("missing project.configure")
	return nil, nil, nil, op.Principal{}, nil
}

func seedScopeGrant(tx *storage.Tx, owner *storage.Owned, grant core.ApprovalView) error {
	body := map[string]any{"id": grant.ID, "bound_to": grant.BoundTo, "kind": grant.Kind, "state": grant.State,
		"approved_by": exampleID('c', 2), "approved_at": contract.FormatTime(exampleTime)}
	if grant.Project != "" {
		body["project"], body["role"] = grant.Project, grant.Role
	}
	return owner.In(tx).PutRecord("approvals", []any{grant.ID}, body)
}

func checkScopeGrants(t *testing.T, owner *storage.Owned, tx *storage.Tx, intent, mapping string, ids ...string) error {
	t.Helper()
	var bound []string
	mappingKept := false
	err := owner.In(tx).Scan("approvals", nil, func(_ []any, raw []byte) error {
		var grant struct {
			ID, Kind string
			BoundTo  string `json:"bound_to"`
		}
		if err := json.Unmarshal(raw, &grant); err != nil {
			return err
		}
		if grant.BoundTo == intent {
			switch grant.Kind {
			case "intent":
				bound = append(bound, grant.ID)
			case "workspace_mapping":
				mappingKept = mappingKept || grant.ID == mapping
			}
		}
		return nil
	})
	if err == nil && (!mappingKept || !slices.Equal(bound, ids)) {
		t.Fatalf("intent grants = %v, want %v, mapping preserved = %t", bound, ids, mappingKept)
	}
	return err
}

func TestConfigureScopedApprovalFullMatch(t *testing.T) {
	for _, tc := range []string{"pointer ID", "bound intent", "state", "project", "role", "legacy", "already waiting legacy", "full match"} {
		t.Run(tc, func(t *testing.T) {
			s, store, owner, base, configure := wireScopeApprovalTest(t)
			operator := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 2)}
			joined, _ := mustJoin(t, s, store, base, 1, joinRequest("lead"))
			id := joined.Intent.ID
			grant := core.ApprovalView{ID: exampleID('p', 1), Kind: "intent", BoundTo: id, State: "approved", Project: exampleProject, Role: "lead"}
			ref := grant.ID
			switch tc {
			case "pointer ID":
				ref = exampleID('p', 2)
			case "bound intent":
				grant.BoundTo = exampleID('j', 2)
			case "state":
				grant.State = "consumed"
			case "project":
				grant.Project = "other-project"
			case "role":
				grant.Role = "worker"
			case "legacy", "already waiting legacy":
				grant.Project, grant.Role = "", ""
			}

			var mapping string
			mustUpdate(t, store, exampleTime.Add(2*time.Second), func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, id)
				mapping = *r.Workspace.MappingID
				if tc != "already waiting legacy" {
					policy, err := s.intentPolicy(tx, r)
					if err != nil {
						return err
					}
					if err := r.present(policy); err != nil {
						return err
					}
				}
				r.Approval = &ref
				if err := s.saveIntent(tx, &r); err != nil {
					return err
				}
				if err := seedScopeGrant(tx, owner, grant); err != nil {
					return err
				}
				if tc == "legacy" {
					extra := grant
					extra.ID = exampleID('p', 3)
					return seedScopeGrant(tx, owner, extra)
				}
				return nil
			})

			request := map[string]any{"action": "approve_intent", "schema_version": 1, "project": exampleProject, "role": "lead", "intent": id}
			if tc == "legacy" {
				// Force an error on the final approval write, after the pointer update and deletions.
				badOperator := operator
				badOperator.CredentialID = "example-invalid-approver"
				if _, err := callMembership(t, store, badOperator, exampleTime.Add(3*time.Second), configure, request); err == nil {
					t.Fatal("replacement with invalid approver succeeded")
				}
				mustView(t, store, func(tx *storage.Tx) error {
					r := readIntent(t, s, tx, id)
					if r.Approval == nil || *r.Approval != ref || r.State != intentAck {
						t.Fatalf("failed replacement changed intent: %+v", r)
					}
					return checkScopeGrants(t, owner, tx, id, mapping, grant.ID, exampleID('p', 3))
				})
			}

			want := contract.CodeOK
			if tc == "full match" {
				want = contract.CodeUnchanged
			}
			got, err := callMembership(t, store, operator, exampleTime.Add(4*time.Second), configure, request)
			if err != nil || got.Code != want {
				t.Fatalf("approve = %+v, %v, want %s", got, err, want)
			}
			approved := got.Data.(map[string]any)["approval"].(map[string]any)["id"].(string)
			if (approved == grant.ID) != (tc == "full match") {
				t.Fatalf("approve returned %s with old grant %s and expected code %s", approved, grant.ID, want)
			}
			before := generation(t, store)
			again, err := callMembership(t, store, operator, exampleTime.Add(5*time.Second), configure, request)
			if err != nil || again.Code != contract.CodeUnchanged || generation(t, store) != before ||
				again.Data.(map[string]any)["approval"].(map[string]any)["id"] != approved {
				t.Fatalf("repeat approve = %+v, %v", again, err)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, id)
				if r.State != intentAck || r.Approval == nil || *r.Approval != approved {
					t.Fatalf("approval did not move intent pointer: %+v", r)
				}
				if err := checkScopeGrants(t, owner, tx, id, mapping, approved); err != nil {
					return err
				}
				if tc == "bound intent" {
					if _, ok, err := owner.In(tx).Get("approvals", []any{grant.ID}); err != nil || !ok {
						t.Fatalf("approval bound to another intent did not survive: %v", err)
					}
				}
				return nil
			})
			mustAcknowledge(t, s, store, base, id)
		})
	}
}

func TestApprovalScopeAfterLosingSlot(t *testing.T) {
	const otherProject = "other-project"
	for _, tc := range []struct {
		name, project, role string
		needsApproval       bool
	}{
		{"role only", exampleProject, "reviewer", true},
		{"project only", otherProject, "lead", true},
		{"optional role", exampleProject, "worker", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, store, owner, base, configure := wireScopeApprovalTest(t)
			operator := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 2)}
			policies := s.deps.Policies.(*fakePolicies)
			current, role := policies.CurrentFunc, policies.RoleFunc
			policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
				if project == otherProject {
					project = exampleProject
				}
				return current(tx, project)
			}
			policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
				if project == otherProject {
					project = exampleProject
				}
				entry, found, err := role(tx, project, name)
				if name == "reviewer" {
					entry.NeedsApproval = true
				}
				return entry, found, err
			}

			join, _ := mustJoin(t, s, store, base, 1, joinRequest("lead"))
			id := join.Intent.ID
			request := map[string]any{"schema_version": 1, "action": "approve_intent", "project": exampleProject, "role": "lead", "intent": id}
			approve := func(second int) string {
				t.Helper()
				got, err := callMembership(t, store, operator, exampleTime.Add(time.Duration(second)*time.Second), configure, request)
				if err != nil || got.Code != contract.CodeOK {
					t.Fatalf("approve = %+v, %v", got, err)
				}
				return got.Data.(map[string]any)["approval"].(map[string]any)["id"].(string)
			}
			oldID := approve(2)
			var mapping string
			mustView(t, store, func(tx *storage.Tx) error {
				mapping = *readIntent(t, s, tx, id).Workspace.MappingID
				return nil
			})
			seedSession(t, s, store, 1, "gone", "lead", exampleTime.Add(time.Minute))
			refuseMembership(t, store, base, s.acknowledge, ackRequest(id), contract.CodeChoiceRequired, "", true)

			offer := map[string]any{"selection": selectionHandle(tc.project, id), "project": tc.project, "role": tc.role}
			if _, err := callMembership(t, store, operator, exampleTime.Add(11*time.Second), s.offer, offer); err != nil {
				t.Fatal(err)
			}
			answer := joinRequest(tc.role)
			answer["project"], answer["from_intent"], answer["choice"] = tc.project, id, "accept_offer"
			resumed, _ := mustJoin(t, s, store, base, 12, answer)
			wantState := intentAck
			if tc.needsApproval {
				wantState = intentApproval
			}
			if resumed.Intent.ID != id || resumed.Intent.State != wantState {
				t.Fatalf("re-offer returned %+v, want %s on %s", resumed, wantState, id)
			}
			if tc.project == exampleProject && tc.needsApproval {
				refuseMembership(t, store, operator, configure, request, contract.CodeStateConflict, "", false)
			}

			checkGrant := func(wantID, project, role, state string) {
				t.Helper()
				mustView(t, store, func(tx *storage.Tx) error {
					if err := checkScopeGrants(t, owner, tx, id, mapping, wantID); err != nil {
						return err
					}
					grant, ok, err := policies.Approval(tx, id)
					if err == nil && (!ok || grant.ID != wantID || grant.Project != project || grant.Role != role || grant.State != state) {
						t.Fatalf("unexpected grant %+v", grant)
					}
					return err
				})
			}
			checkGrant(oldID, exampleProject, "lead", "approved")

			if tc.needsApproval {
				request["project"], request["role"] = tc.project, tc.role
				newID := approve(13)
				if newID == oldID {
					t.Fatalf("re-approval reused old ID %s", oldID)
				}
				mustAcknowledge(t, s, store, base, id)
				checkGrant(newID, tc.project, tc.role, "consumed")
			} else {
				mustAcknowledge(t, s, store, base, id)
				checkGrant(oldID, exampleProject, "lead", "approved")
			}
		})
	}
}

func TestWorkspaceApprovalDoesNotGrantLegacyScope(t *testing.T) {
	s, store, p := joinStore(t)
	intent, _ := mustJoin(t, s, store, p, 1, joinRequest("lead"))
	id := intent.Intent.ID
	grant := enableApproval(t, s, store, id)
	grant.Project, grant.Role = "", ""
	mustUpdate(t, store, exampleTime.Add(3*time.Second), func(tx *storage.Tx) error {
		r := readIntent(t, s, tx, id)
		r.Workspace.MappingID = nil
		return s.saveIntent(tx, &r)
	})
	refused := refuseMembership(t, store, p, s.acknowledge, ackRequest(id), contract.CodeChoiceRequired, "", true)
	if state := refused.Data.(map[string]any)["intent"].(core.IntentView).State; state != intentWorkspace {
		t.Fatalf("first contact state = %s, want workspace selection", state)
	}

	mapping := exampleID('p', 2)
	mustUpdate(t, store, exampleTime.Add(11*time.Second), func(tx *storage.Tx) error {
		intent, err := s.ApproveWorkspace(tx, id, mapping, tx.Now())
		if err == nil && intent.State != intentApproval {
			t.Fatalf("workspace approval moved intent to %s, want %s", intent.State, intentApproval)
		}
		return err
	})
	got, _ := mustJoin(t, s, store, p, 12, joinRequest("lead"))
	assertApprovalWait(t, s, store, id, got.Choices)
	mustView(t, store, func(tx *storage.Tx) error {
		r := readIntent(t, s, tx, id)
		if !r.workspaceMapped() || *r.Workspace.MappingID != mapping ||
			r.Approval == nil || *r.Approval != grant.ID || grant.State != "approved" {
			t.Fatalf("workspace mapping changed the grant: %+v", r)
		}
		return nil
	})
}

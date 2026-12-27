package membership

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func ackRequest(id string) map[string]any {
	return map[string]any{"schema_version": 1, "intent": id, "digest": exampleJoinHash}
}

func enableMint(s *Service) {
	s.deps.Credentials.(*fakeCredentials).CreateSessionFunc = func(*storage.Tx, string, string, string) (string, error) {
		return exampleID('c', 10), nil
	}
}

func mustAcknowledge(t *testing.T, s *Service, store *storage.Store, p op.Principal, id string) contract.Result {
	t.Helper()
	result, err := callMembership(t, store, p, exampleTime.Add(4*time.Second), s.acknowledge, ackRequest(id))
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("acknowledge = %#v, %v", result, err)
	}
	return result
}

func enableApproval(t *testing.T, s *Service, store *storage.Store, id string) *core.ApprovalView {
	t.Helper()
	approval := core.ApprovalView{ID: exampleID('p', 1), Kind: "intent", BoundTo: id, State: "approved",
		Project: exampleProject, Role: "lead"}
	mustUpdate(t, store, exampleTime.Add(2*time.Second), func(tx *storage.Tx) error {
		_, err := s.ApproveIntent(tx, exampleProject, id, approval.ID)
		return err
	})
	policies := s.deps.Policies.(*fakePolicies)
	policies.ApprovalFunc = func(_ *storage.Tx, intent string) (core.ApprovalView, bool, error) {
		return approval, intent == approval.BoundTo, nil
	}
	policies.ConsumeApprovalFunc = func(tx *storage.Tx, id string) error {
		if id != approval.ID || approval.State != "approved" {
			t.Fatalf("unexpected approval consumption %q (%s)", id, approval.State)
		}
		tx.OnCommitted(func() { approval.State = "consumed" })
		return nil
	}
	return &approval
}

func TestAcknowledgeGuards(t *testing.T) {
	for _, name := range []string{"unknown", "other agent", "awaiting approval", "digest", "approval", "hash", "slot"} {
		t.Run(name, func(t *testing.T) {
			s, store, p := joinStore(t)
			intent, _ := mustJoin(t, s, store, p, 1, joinRequest("lead"))
			body := ackRequest(intent.Intent.ID)
			code := contract.CodeStateConflict
			var approval *core.ApprovalView
			switch name {
			case "unknown":
				body["intent"], code = exampleID('j', 1), contract.CodeNotFound
			case "other agent":
				p.AgentID, code = exampleID('a', 2), contract.CodeNotFound
			case "awaiting approval":
				code = contract.CodeChoiceRequired
			default:
				approval = enableApproval(t, s, store, intent.Intent.ID)
			}
			switch name {
			case "digest":
				body["digest"] = exampleOtherHash
				s.deps.Policies.(*fakePolicies).ApprovalFunc = nil
			case "approval":
				approval.State, s.deps.Credentials = "consumed", nil
				code = contract.CodeChoiceRequired
			case "hash":
				s.deps.Credentials.(*fakeCredentials).HashTakenFunc = func(*storage.Tx, string) (bool, error) { return true, nil }
				seedSession(t, s, store, 1, "gone", "lead", exampleTime.Add(time.Minute))
			case "slot":
				code = contract.CodeChoiceRequired
				seedSession(t, s, store, 1, "gone", "lead", exampleTime.Add(time.Minute))
				before := generation(t, store)
				repeat, _ := mustJoin(t, s, store, p, 3, joinRequest("lead"))
				if repeat.Intent.ID != intent.Intent.ID || repeat.Intent.State != intentAck ||
					repeat.Policy == nil || generation(t, store) != before {
					t.Fatalf("pending join after role filled: %#v", repeat)
				}
			}
			command := ""
			if name == "digest" {
				command = fmt.Sprintf(readPolicyCommand, exampleConversation, exampleProject, "lead")
			}
			r := refuseMembership(t, store, p, s.acknowledge, body, code, command, name == "slot" || name == "approval")
			switch name {
			case "awaiting approval":
				if !reflect.DeepEqual(r.Data, map[string]any{"intent": intent.Intent, "choices": intent.Choices}) {
					t.Fatalf("approval refusal data = %#v", r.Data)
				}
			case "approval":
				assertApprovalWait(t, s, store, intent.Intent.ID, r.Data.(map[string]any)["choices"].([]intentChoice))
			case "slot":
				mustView(t, store, func(tx *storage.Tx) error {
					stored := readIntent(t, s, tx, intent.Intent.ID)
					if stored.State != intentAvailable || stored.Scope != nil || stored.PresentedDigest != nil ||
						stored.Deadline != intent.Intent.Deadline || stored.UpdatedAt != contract.FormatTime(exampleTime.Add(10*time.Second)) ||
						stored.Approval == nil || approval.State != "approved" || len(stored.Choices) != 3 {
						t.Fatalf("slot refusal stored intent/approval: %#v, %#v", stored, approval)
					}
					if !reflect.DeepEqual(r.Data, map[string]any{"intent": stored.view(), "choices": stored.Choices, "full_roles": []fullRole{wantFullRole("lead", 1, 1)},
						"limit": 1, "occupancy": 1, "source": "admin_settings"}) {
						t.Fatalf("slot refusal data = %#v", r.Data)
					}
					return checkDeadline(t, s, tx, core.RuleIntentDeadline, stored.ID, stored.Deadline, true)
				})
			default:
				if r.Data != nil {
					t.Fatalf("unexpected guard refusal data %#v", r.Data)
				}
				if name == "hash" && approval.State != "approved" {
					t.Fatalf("hash guard consumed approval")
				}
			}
		})
	}
}

func TestArrivedSkipsUnpublishedLead(t *testing.T) {
	s, store := sessionStore(t)
	id := seedSession(t, s, store, 1, "idle", "lead", exampleTime.Add(time.Minute))
	s.deps.Policies.(*fakePolicies).RoleFunc = func(*storage.Tx, string, string) (core.RoleEntry, bool, error) {
		return core.RoleEntry{}, false, nil
	}
	s.deps.LeadHook = &fakeLeadHook{LeadArrivedFunc: func(*storage.Tx, string, string, time.Time) error {
		t.Fatal("unpublished lead triggered LeadArrived")
		return nil
	}}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		record := readSession(t, s, tx, id)
		view, err := s.arrived(&op.Call{Tx: tx, Now: exampleTime}, &record)
		if err == nil && view.ID != id {
			t.Fatalf("arrived session = %q, want %q", view.ID, id)
		}
		return err
	})
}

func TestAcknowledgeMint(t *testing.T) {
	for _, role := range []string{"lead", "worker"} {
		t.Run(role, func(t *testing.T) {
			s, store, p := joinStore(t)
			intent, _ := mustJoin(t, s, store, p, 1, joinRequest(role))
			var approval *core.ApprovalView
			if role == "lead" {
				approval = enableApproval(t, s, store, intent.Intent.ID)
			}
			var credentialSession string
			s.deps.Credentials.(*fakeCredentials).CreateSessionFunc = func(_ *storage.Tx, hash, agent, session string) (string, error) {
				if hash != exampleJoinHash || agent != p.AgentID || credentialSession != "" || !contract.ValidSessionID(session) {
					t.Fatalf("unexpected credential creation")
				}
				credentialSession = session
				return exampleID('c', 10), nil
			}
			at := exampleTime.Add(4 * time.Second)
			arrivals := 0
			s.deps.LeadHook = &fakeLeadHook{LeadArrivedFunc: func(tx *storage.Tx, project, id string, when time.Time) error {
				if project != exampleProject || id != credentialSession || when != at ||
					readIntent(t, s, tx, intent.Intent.ID).State != intentJoined {
					t.Fatalf("unexpected lead arrival")
				}
				arrivals++
				return nil
			}}
			result := mustAcknowledge(t, s, store, p, intent.Intent.ID)
			data := result.Data.(map[string]any)
			view := data["session"].(core.SessionView)
			if view.ID != credentialSession || view.Agent != p.AgentID || view.ConversationRef != exampleConversation ||
				view.Role != role || view.Project != exampleProject || view.State != "idle" || view.Presence != "idle" ||
				view.Incarnation != 1 || view.Seat == nil || *view.Seat != "example-"+exampleProject+"-"+role+"-1" || view.RetireDeadline != nil || view.LastNotifiedAt != nil ||
				view.LeaseDeadline != contract.FormatTime(at.Add(time.Minute)) ||
				!slices.Equal(result.Warnings, []contract.Warning{{Code: contract.WarnWakeNotObserved}}) ||
				!slices.Equal(result.Warnings, acknowledgementWarnings(nil, data)) {
				t.Fatalf("mint result: %#v", result)
			}
			if role == "lead" && (arrivals != 1 || approval.State != "consumed") || role != "lead" && arrivals != 0 {
				t.Fatalf("arrivals = %d, approval = %#v", arrivals, approval)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				stored := readIntent(t, s, tx, intent.Intent.ID)
				if stored.State != intentJoined || stored.Session == nil || *stored.Session != view.ID ||
					!reflect.DeepEqual(stored.view(), data["intent"]) {
					t.Fatalf("minted intent: %#v", stored)
				}
				if err := checkDeadline(t, s, tx, core.RuleIntentDeadline, stored.ID, stored.Deadline, false); err != nil {
					return err
				}
				due, err := s.Due(tx, at.Add(time.Hour))
				if err != nil {
					return err
				}
				if len(due) != 1 || due[0].Rule != core.RuleSessionLease || due[0].Subject != view.ID || !due[0].Deadline.Equal(at.Add(time.Minute)) {
					t.Fatalf("minted deadlines: %v", due)
				}
				bucket := s.owned.In(tx)
				raw, ok, err := bucket.Get("acknowledgements", []any{view.ID, "project"})
				if err != nil || !ok {
					t.Fatalf("acknowledgement lookup: %t, %v", ok, err)
				}
				var ack acknowledgementRecord
				if err := json.Unmarshal(raw, &ack); err != nil {
					return err
				}
				if ack.ID != view.ID+"/project" || ack.Session != view.ID || ack.Scope != "project" ||
					ack.State != "current" || ack.Digest != exampleJoinHash || ack.AcknowledgedAt != contract.FormatTime(at) ||
					!reflect.DeepEqual(data["acknowledgement"], map[string]any{"digest": ack.Digest, "state": ack.State, "acknowledged_at": ack.AcknowledgedAt}) {
					t.Fatalf("acknowledgement record = %#v", ack)
				}
				_, ok, err = bucket.Get("session_by_conversation", []any{p.AgentID, exampleConversation, exampleProject, role})
				if !ok {
					t.Fatal("missing conversation index")
				}
				return err
			})
		})
	}
}

func TestMintAcknowledgesEffectivePolicy(t *testing.T) {
	s, store, base := joinStore(t)
	enableMint(s)
	s.SetEffective(fakeEffective(func(_ *storage.Tx, project, role, baseID string, _ time.Time) (core.PolicyView, bool, error) {
		if project != exampleProject || role != "worker" || baseID != base.CredentialID {
			t.Fatalf("effective scope = %s/%s/%s", project, role, baseID)
		}
		return core.PolicyView{Digest: exampleOtherHash, Role: core.RoleEntry{
			Role: role, Limit: 1, Instructions: "Example instructions", Grants: []string{"observe"},
		}, Repos: []core.RepoPointer{{Repo: "example-org/example", AgentsMD: "AGENTS.md"}}}, true, nil
	}))
	intent, _ := mustJoin(t, s, store, base, 1, joinRequest("worker"))
	policy := intent.Policy.(map[string]any)
	role := policy["policy"].(map[string]any)["role"].(core.RoleEntry)
	if *policy["digest"].(*string) != exampleOtherHash || !slices.Equal(role.Grants, []string{"observe"}) {
		t.Fatalf("presented policy = %+v", policy)
	}
	// Risk guarded (C-9): the join result drops the repo pointers, so attach
	// has none to show; they ride beside the role under the same digest.
	if got, _ := json.Marshal(policy["policy"].(map[string]any)["repos"]); string(got) != `[{"repo":"example-org/example","agents_md":"AGENTS.md"}]` {
		t.Fatalf("presented repos = %s", got)
	}
	body := ackRequest(intent.Intent.ID)
	refuseMembership(t, store, base, s.acknowledge, body, contract.CodeStateConflict, fmt.Sprintf(readPolicyCommand, exampleConversation, exampleProject, "worker"), false)
	body["digest"] = exampleOtherHash
	result, err := callMembership(t, store, base, exampleTime.Add(2*time.Second), s.acknowledge, body)
	if err != nil {
		t.Fatal(err)
	}
	session := result.Data.(map[string]any)["session"].(core.SessionView)
	mustView(t, store, func(tx *storage.Tx) error {
		tx.SetNow(exampleTime)
		current, grants, err := s.EffectiveStanding(tx, session.ID)
		if err == nil && (!current || !slices.Equal(grants, []string{"observe"})) {
			t.Fatalf("minted standing current=%v, grants=%v", current, grants)
		}
		return err
	})
}

func TestJoinRejoinContinuity(t *testing.T) {
	s, store, p := joinStore(t)
	intent, _ := mustJoin(t, s, store, p, 1, joinRequest("lead"))
	enableApproval(t, s, store, intent.Intent.ID)
	enableMint(s)
	arrivals := 0
	s.deps.LeadHook = &fakeLeadHook{LeadArrivedFunc: func(*storage.Tx, string, string, time.Time) error {
		arrivals++
		return nil
	}}
	view := mustAcknowledge(t, s, store, p, intent.Intent.ID).Data.(map[string]any)["session"].(core.SessionView)
	lease, err := contract.ParseTime(view.LeaseDeadline)
	if err != nil {
		t.Fatal(err)
	}
	mustUpdate(t, store, lease, func(tx *storage.Tx) error {
		return lapseToGone(tx, s, view.ID, lease)
	})
	body := joinRequest("lead")
	body["bearer_sha256"] = exampleOtherHash
	refuseMembership(t, store, p, s.join, body, contract.CodeStateConflict, "", false)
	base := p
	p.Kind, p.SessionID, p.CredentialID = op.Session, view.ID, exampleID('c', 10)
	refuseMembership(t, store, p, s.join, joinRequest("worker"), contract.CodeStateConflict, "", false)
	pending, _ := mustJoin(t, s, store, base, 70, joinRequest("worker"))
	if pending.Intent.State != intentAck || pending.Session != nil {
		t.Fatalf("base bearer did not start a separate scoped intent: %#v", pending)
	}
	swaps := 0
	s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(_ *storage.Tx, old, hash string) (string, error) {
		if old != p.CredentialID || hash != exampleOtherHash {
			t.Fatal("wrong credential replacement")
		}
		swaps++
		return exampleID('c', 11), nil
	}
	rejoined, _ := mustJoin(t, s, store, p, 71, body)
	if rejoined.Intent.State != intentJoined || rejoined.Session == nil || rejoined.Session.ID != view.ID ||
		rejoined.Session.State != "idle" || rejoined.Session.Presence != "idle" || rejoined.Session.Incarnation != 2 ||
		rejoined.Session.RetireDeadline != nil || rejoined.Policy != nil || rejoined.Choices == nil || len(rejoined.Choices) != 0 ||
		swaps != 1 || arrivals != 2 {
		t.Fatalf("rejoin: %#v, swaps = %d, arrivals = %d", rejoined, swaps, arrivals)
	}
	refuseMembership(t, store, base, s.acknowledge, ackRequest(pending.Intent.ID), contract.CodeStateConflict, "", false)
	mustView(t, store, func(tx *storage.Tx) error {
		due, err := s.Due(tx, exampleTime.AddDate(1, 0, 0))
		if err == nil && (len(due) != 1 || due[0].Rule != core.RuleSessionLease ||
			due[0].Subject != view.ID || contract.FormatTime(due[0].Deadline) != rejoined.Session.LeaseDeadline) {
			t.Fatalf("rejoin deadlines: %v", due)
		}
		record := readIntent(t, s, tx, rejoined.Intent.ID)
		if record.Principal.Base != base.CredentialID {
			t.Fatalf("rejoined intent lacks the base credential ID")
		}
		return err
	})
}

func TestLegacyUnmappedIntentCannotMint(t *testing.T) {
	s, store, p := joinStore(t)
	intent, _ := mustJoin(t, s, store, p, 1, joinRequest("worker"))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readIntent(t, s, tx, intent.Intent.ID)
		r.Workspace = nil
		return s.saveIntent(tx, &r)
	})
	refuseMembership(t, store, p, s.acknowledge, ackRequest(intent.Intent.ID), contract.CodeChoiceRequired, "", true)
}

func TestScopedApprovalStillRequiresWorkspace(t *testing.T) {
	for _, reference := range []string{"", "example-unmapped"} {
		t.Run(reference, func(t *testing.T) {
			s, store, p := joinStore(t)
			body := joinRequest("lead")
			intent, _ := mustJoin(t, s, store, p, 1, body)
			approval := enableApproval(t, s, store, intent.Intent.ID)
			enableMint(s)
			s.deps.LeadHook = &fakeLeadHook{LeadArrivedFunc: func(*storage.Tx, string, string, time.Time) error { return nil }}
			mustUpdate(t, store, exampleTime.Add(3*time.Second), func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, intent.Intent.ID)
				r.Workspace = nil
				if reference != "" {
					r.Workspace = &intentWorkspaceRecord{Reference: reference}
				}
				return s.saveIntent(tx, &r)
			})
			refusal := refuseMembership(t, store, p, s.acknowledge, ackRequest(intent.Intent.ID), contract.CodeChoiceRequired, "", true)
			data := refusal.Data.(map[string]any)
			if data["intent"].(core.IntentView).State != intentWorkspace || len(data["choices"].([]intentChoice)) == 0 {
				t.Fatalf("workspace selection = %#v", data)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, intent.Intent.ID)
				if r.State != intentWorkspace || r.Session != nil || r.PresentedDigest != nil ||
					r.Approval == nil || *r.Approval != approval.ID || approval.State != "approved" {
					t.Fatalf("intent lost its approval or minted: %#v", r)
				}
				return nil
			})
			if reference != "" {
				body["workspace_ref"] = reference
				mustUpdate(t, store, exampleTime.Add(11*time.Second), func(tx *storage.Tx) error {
					_, err := s.ApproveWorkspace(tx, intent.Intent.ID, exampleID('p', 81), tx.Now())
					return err
				})
			}
			resumed, _ := mustJoin(t, s, store, p, 12, body)
			if resumed.Intent.ID != intent.Intent.ID || resumed.Intent.State != intentAck || resumed.Policy == nil {
				t.Fatalf("join after workspace selection = %#v", resumed)
			}
			_, err := callMembership(t, store, p, exampleTime.Add(13*time.Second), s.acknowledge, ackRequest(intent.Intent.ID))
			if err != nil || approval.State != "consumed" {
				t.Fatalf("mint after workspace selection: %v, approval = %s", err, approval.State)
			}
		})
	}
}

func TestAcknowledgeChangedDigestRequiresRead(t *testing.T) {
	s, store, p := joinStore(t)
	enableMint(s)
	body := joinRequest("worker")
	intent, _ := mustJoin(t, s, store, p, 1, body)
	changeJoinDigest(s)
	refusal := refuseMembership(t, store, p, s.acknowledge, ackRequest(intent.Intent.ID), contract.CodeChoiceRequired, "", true)
	choices := refusal.Data.(map[string]any)["choices"].([]intentChoice)
	command := fmt.Sprintf(readPolicyCommand, exampleConversation, exampleProject, "worker")
	if len(choices) != 1 || choices[0].Command == nil || *choices[0].Command != command {
		t.Fatalf("choices = %#v, want only the policy read", choices)
	}
	replacement, _ := mustJoin(t, s, store, p, 11, body)
	ackCommand := fmt.Sprintf(acknowledgeCommand, exampleConversation, intent.Intent.ID, exampleOtherHash)
	if replacement.Policy == nil || *replacement.Policy.(map[string]any)["digest"].(*string) != exampleOtherHash ||
		len(replacement.Choices) != 1 || *replacement.Choices[0].Command != ackCommand {
		t.Fatalf("replacement policy = %#v", replacement)
	}
	ack := ackRequest(intent.Intent.ID)
	ack["digest"] = exampleOtherHash
	result, err := callMembership(t, store, p, exampleTime.Add(12*time.Second), s.acknowledge, ack)
	if err != nil || result.Data.(map[string]any)["session"].(core.SessionView).State != "idle" {
		t.Fatalf("acknowledge replacement policy: %#v, %v", result, err)
	}
}

func changeJoinDigest(s *Service) {
	policies := s.deps.Policies.(*fakePolicies)
	current := policies.CurrentFunc
	policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
		policy, ok, err := current(tx, project)
		policy.RoleDigests["worker"] = exampleOtherHash
		return policy, ok, err
	}
}

func TestContinuityResolvesWorkspace(t *testing.T) {
	// A stale rejoin resumes without an acknowledgement (D97), so the former
	// "acknowledge" case, a workspace recheck at acknowledgement, is gone.
	for _, name := range []string{"current", "stale", "omitted"} {
		t.Run(name, func(t *testing.T) {
			s, store, base := joinStore(t)
			enableMint(s)
			body := joinRequest("worker")
			intent, _ := mustJoin(t, s, store, base, 1, body)
			session := mustAcknowledge(t, s, store, base, intent.Intent.ID).Data.(map[string]any)["session"].(core.SessionView)
			lease, err := contract.ParseTime(session.LeaseDeadline)
			if err != nil {
				t.Fatal(err)
			}
			mustUpdate(t, store, lease, func(tx *storage.Tx) error {
				return lapseToGone(tx, s, session.ID, lease)
			})
			sessionPrincipal := base
			sessionPrincipal.Kind, sessionPrincipal.SessionID, sessionPrincipal.CredentialID = op.Session, session.ID, exampleID('c', 10)
			s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
				return exampleID('c', 11), nil
			}
			if name != "current" {
				changeJoinDigest(s)
			}
			body["bearer_sha256"] = exampleOtherHash
			checkGone := func() {
				t.Helper()
				mustView(t, store, func(tx *storage.Tx) error {
					if r := readSession(t, s, tx, session.ID); r.State != "gone" || r.Incarnation != 1 {
						t.Fatalf("session after refusal: %#v", r)
					}
					return nil
				})
			}
			if name == "current" || name == "stale" {
				body["workspace_ref"] = "example-unmapped"
				refuseMembership(t, store, sessionPrincipal, s.join, body, contract.CodeStateConflict, "", false)
				checkGone()
				body["workspace_ref"] = "example-workspace"
			} else if name == "omitted" {
				delete(body, "workspace_ref")
			}
			rejoined, _ := mustJoin(t, s, store, sessionPrincipal, 66, body)
			if rejoined.Session == nil || rejoined.Session.ID != session.ID ||
				rejoined.Session.State != "idle" || rejoined.Session.Incarnation != 2 {
				t.Fatalf("rejoin = %#v", rejoined)
			}
			mustView(t, store, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, rejoined.Intent.ID)
				if r.Workspace == nil || r.Workspace.Reference != "example-workspace" ||
					r.Workspace.MappingID == nil || *r.Workspace.MappingID != exampleID('p', 90) {
					t.Fatalf("rejoined intent workspace = %#v", r.Workspace)
				}
				return nil
			})
		})
	}
}

// Risk: a base-bearer join that names an away holder's conversation mints a
// second session there, and the holder can still return in place (review r1).
func TestMintRefusesConversationOfAwayHolder(t *testing.T) {
	s, store, p := joinStore(t)
	intent, _ := mustJoin(t, s, store, p, 1, joinRequest("lead"))
	enableApproval(t, s, store, intent.Intent.ID)
	enableMint(s)
	s.deps.LeadHook = &fakeLeadHook{LeadArrivedFunc: func(*storage.Tx, string, string, time.Time) error { return nil }}
	view := mustAcknowledge(t, s, store, p, intent.Intent.ID).Data.(map[string]any)["session"].(core.SessionView)
	lease, err := contract.ParseTime(view.LeaseDeadline)
	if err != nil {
		t.Fatal(err)
	}
	conversations := func() (ids []string) {
		mustView(t, store, func(tx *storage.Tx) error {
			return s.owned.In(tx).Scan("session_by_conversation", []any{view.Agent, exampleConversation}, func(_ []any, raw []byte) error {
				var index sessionByConversationRecord
				err := json.Unmarshal(raw, &index)
				ids = append(ids, index.Target)
				return err
			})
		})
		return ids
	}
	sessionCount := func() (n int) {
		mustView(t, store, func(tx *storage.Tx) error {
			records, err := s.sessions(tx, func(sessionRecord) bool { return true })
			n = len(records)
			return err
		})
		return n
	}
	for _, c := range []struct {
		name  string
		swept bool
	}{{"stored live, lease lapsed, unswept", false}, {"stored away", true}} {
		if c.swept {
			mustUpdate(t, store, lease, func(tx *storage.Tx) error {
				return s.Apply(tx, core.Due{Deadline: lease, Rule: core.RuleSessionLease, Subject: view.ID})
			})
		}
		body := joinRequest("worker")
		body["bearer_sha256"] = exampleOtherHash
		result, err := callMembership(t, store, p, lease.Add(time.Second), s.join, body)
		if err != nil {
			// The join itself may refuse; then nothing can be minted.
			requireRefusal(t, err, contract.CodeStateConflict, false)
			continue
		}
		pending := result.Data.(joinData)
		_, err = callMembership(t, store, p, lease.Add(2*time.Second), s.acknowledge, ackRequest(pending.Intent.ID))
		refusal := requireRefusal(t, err, contract.CodeStateConflict, false)
		if want := core.LeaveCommand(exampleConversation); refusal.Command != want {
			t.Fatalf("%s: command = %q, want %q", c.name, refusal.Command, want)
		}
		if got := conversations(); len(got) != 1 || got[0] != view.ID || sessionCount() != 1 {
			t.Fatalf("%s: conversation index = %v, sessions = %d; want only %s", c.name, got, sessionCount(), view.ID)
		}
	}

	// Past held_until, unswept: the holder is effectively gone and no longer
	// blocks a fresh session in another role, as before the away state.
	body := joinRequest("worker")
	body["bearer_sha256"] = exampleOtherHash
	at := lease.Add(AwayHold + time.Second)
	result, err := callMembership(t, store, p, at, s.join, body)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := callMembership(t, store, p, at, s.acknowledge, ackRequest(result.Data.(joinData).Intent.ID)); err != nil {
		t.Fatalf("mint beside an effectively gone holder: %v", err)
	}
	if sessionCount() != 2 {
		t.Fatalf("sessions = %d, want the gone holder and the new one", sessionCount())
	}
}

package membership

import (
	"encoding/json"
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
	approval := core.ApprovalView{ID: exampleID('p', 1), BoundTo: id, State: "approved"}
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
			r := refuseMembership(t, store, p, s.acknowledge, body, code, "", name == "slot")
			switch name {
			case "awaiting approval":
				if !reflect.DeepEqual(r.Data, map[string]any{"intent": intent.Intent, "choices": intent.Choices}) {
					t.Fatalf("approval refusal data = %#v", r.Data)
				}
			case "slot":
				mustView(t, store, func(tx *storage.Tx) error {
					stored := readIntent(t, s, tx, intent.Intent.ID)
					if stored.State != intentAvailable || stored.Scope != nil || stored.PresentedDigest != nil ||
						stored.Deadline != intent.Intent.Deadline || stored.UpdatedAt != contract.FormatTime(exampleTime.Add(10*time.Second)) ||
						stored.Approval == nil || approval.State != "approved" || len(stored.Choices) != 3 {
						t.Fatalf("slot refusal stored intent/approval: %#v, %#v", stored, approval)
					}
					if !reflect.DeepEqual(r.Data, map[string]any{"intent": stored.view(), "choices": stored.Choices}) {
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
				view.Incarnation != 1 || view.Seat != nil || view.RetireDeadline != nil || view.LastNotifiedAt != nil ||
				view.LeaseDeadline != contract.FormatTime(at.Add(time.Minute)) ||
				!slices.Equal(result.Warnings, []contract.Code{contract.WarnWakeNotObserved}) ||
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
		}}, true, nil
	}))
	intent, _ := mustJoin(t, s, store, base, 1, joinRequest("worker"))
	policy := intent.Policy.(map[string]any)
	role := policy["policy"].(map[string]any)["role"].(core.RoleEntry)
	if *policy["digest"].(*string) != exampleOtherHash || !slices.Equal(role.Grants, []string{"observe"}) {
		t.Fatalf("presented policy = %+v", policy)
	}
	body := ackRequest(intent.Intent.ID)
	refuseMembership(t, store, base, s.acknowledge, body, contract.CodeStateConflict, "", false)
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
		return s.Apply(tx, core.Due{Deadline: lease, Rule: core.RuleSessionLease, Subject: view.ID})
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
	refuseMembership(t, store, p, s.acknowledge, ackRequest(intent.Intent.ID), contract.CodeStateConflict, "", false)
}
